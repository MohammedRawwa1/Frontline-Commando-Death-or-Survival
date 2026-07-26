// Death or Survival - interactive campaign + Spec Ops: Survival.
// All outcomes are server-authoritative; this file is presentation only.

const $ = (id) => document.getElementById(id);

// Module-level state shared between initStory and exported helpers
let _storyApi = null;
let _encounterSessionId = null;
let _onDeployToCombat = null;
let _deployBtn = null;
let _typing = null;
let _timer = null;
let _encounterPoll = null;
let _localEncounterSessionId = null;
let _cutsceneManager = null;
let _lastNodeId = null;

// ─── Import cutscene system (lazy — not all pages load it)
let _cutsceneModule = null;
async function _getCutsceneModule() {
  if (!_cutsceneModule) {
    try {
      _cutsceneModule = await import('./cutscene.js');
    } catch {
      return null;
    }
  }
  return _cutsceneModule;
}

// ─── Resume from Combat ──────────────────────────────────────────
// Called by app.js after a campaign combat encounter is resolved.
// Re-fetches story state so the player can make their choice.
export function resumeFromCombat() {
  $("story").hidden = false;
  $("encounter-hud").hidden = true;
  if (_deployBtn) _deployBtn.style.display = "none";
  if (!_storyApi) return;
  _storyApi.storyState().then(st => {
    // Re-init render via the story-btn click for clean state
    const btn = $("story-btn");
    if (btn) btn.click();
  }).catch(() => {
    // Fallback: push event manually
    const ev = $("story-events");
    if (ev) {
      const line = document.createElement("div");
      line.textContent = "\u26a0 SIGNAL LOST - refresh failed";
      ev.prepend(line);
    }
  });
}

// ─── Getter for current encounter session ID ──────────────────
// Used by app.js to know which session to connect to.
export function getEncounterSessionId() {
  return _encounterSessionId;
}

export function initStory(api, onDeployToCombat) {
  const btn = $("story-btn");
  if (!btn) return;

  _storyApi = api;
  _onDeployToCombat = onDeployToCombat || null;
  _deployBtn = $("encounter-deploy-btn");

  // ─── Init Cutscene Manager ────────────────────────────────────
  _getCutsceneModule().then(mod => {
    if (mod && mod.CutsceneManager) {
      const canvas = document.getElementById("game-canvas");
      _cutsceneManager = new mod.CutsceneManager(api, canvas, null);
    }
  }).catch(() => {});

  // ─── Deploy Button Click ──────────────────────────────────────
  if (_deployBtn) {
    _deployBtn.addEventListener("click", () => {
      if (_onDeployToCombat && _localEncounterSessionId) {
        // Hide the story modal so the game canvas is visible
        $("story").hidden = true;
        // Stop polling (WebSocket takes over real-time state)
        stopEncounterPoll();
        // Launch into combat
        _onDeployToCombat(_localEncounterSessionId);
      }
    });
  }

  btn.addEventListener("click", async () => {
    $("story").hidden = false;
    $("specops").hidden = true;
    stopEncounterPoll();
    try {
      render(await api.storyState());
    } catch {
      pushEvent("SIGNAL LOST - deploy first", false);
    }
  });

  $("story-restart").addEventListener("click", async () => {
    clearTimer();
    stopEncounterPoll();
    $("story-events").innerHTML = "";
    try {
      render(await api.storyRestart($("story-difficulty").value));
      pushEvent(`NEW CAMPAIGN - ${$("story-difficulty").value.toUpperCase()}`, true);
    } catch (err) {
      pushEvent(String(err.message || err).toUpperCase(), false);
    }
  });

  // Close button
  $("story-close-btn")?.addEventListener("click", () => {
    $("story").hidden = true;
    stopEncounterPoll();
  });

  function clearTimer() {
    if (_timer) {
      cancelAnimationFrame(_timer);
      _timer = null;
    }
    $("story-timer").hidden = true;
  }

  function startTimer(ms) {
    const fill = $("story-timer-fill");
    $("story-timer").hidden = false;
    const started = performance.now();
    const tick = (now) => {
      const left = Math.max(0, 1 - (now - started) / ms);
      fill.style.width = `${left * 100}%`;
      if (left <= 0) {
        choose("timeout");
        return;
      }
      _timer = requestAnimationFrame(tick);
    };
    _timer = requestAnimationFrame(tick);
  }

  async function choose(id) {
    clearTimer();
    try {
      const result = await api.storyChoose(id);
      $("story-events").innerHTML = "";
      (result.events || []).forEach((e) => pushEvent(e, false));
      if (result.xp_awarded > 0) pushEvent(`+${result.xp_awarded} XP`, true);
      if (result.timed_out) {
        document.body.classList.add("shake");
        setTimeout(() => document.body.classList.remove("shake"), 400);
      }
      stopEncounterPoll();
      $("encounter-hud").hidden = true;

      // ─── Play cutscene on node transition ─────────────────────
      const newState = result.state;
      if (_cutsceneManager && _lastNodeId && newState && !newState.ended) {
        const fromNode = _lastNodeId;
        const toNode = newState.node_id;
        if (fromNode !== toNode) {
          try {
            const mod = await _getCutsceneModule();
            if (mod && mod.getCutsceneForTransition) {
              const scene = mod.getCutsceneForTransition(fromNode, toNode);
              if (scene) {
                // Temporarily hide the story panel
                const storyPanel = $("story");
                const wasHidden = storyPanel.hidden;
                storyPanel.hidden = true;
                // Play the cutscene
                await _cutsceneManager.play(scene);
                // Restore story panel
                storyPanel.hidden = wasHidden;
              }
            }
          } catch (csErr) {
            console.warn("[Story] Cutscene error:", csErr);
          }
        }
      }
      _lastNodeId = newState?.node_id || null;

      // Render the new state
      render(newState);
      // If the new state has an encounter, start polling
      if (result.encounter) {
        startEncounterPoll(result.encounter.session_id);
      }
    } catch (err) {
      if (err.status === 409) {
        pushEvent("\u26a0 ENCOUNTER NOT RESOLVED - eliminate all hostiles first", false);
      } else {
        pushEvent(String(err.message || err).toUpperCase(), false);
      }
    }
  }

  function pushEvent(text, gain) {
    const line = document.createElement("div");
    line.textContent = `\u26a0 ${text}`;
    if (gain) line.className = "gain";
    $("story-events").prepend(line);
  }

  // ─── Encounter Polling ──────────────────────────────────────────

  function stopEncounterPoll() {
    if (_encounterPoll) {
      clearInterval(_encounterPoll);
      _encounterPoll = null;
    }
    _localEncounterSessionId = null;
    _encounterSessionId = null;
    $("encounter-hud").hidden = true;
    if (_deployBtn) _deployBtn.style.display = "none";
  }

  function startEncounterPoll(sessionId) {
    _localEncounterSessionId = sessionId;
    _encounterSessionId = sessionId;
    $("encounter-hud").hidden = false;
    // Show the deploy button when encounter is active
    if (_deployBtn) _deployBtn.style.display = "block";
    // Poll immediately then every 2 seconds
    pollEncounter();
    _encounterPoll = setInterval(pollEncounter, 2000);
  }

  async function pollEncounter() {
    if (!_localEncounterSessionId) return;
    try {
      const data = await api.encounterState(_localEncounterSessionId);
      const enc = data.encounters?.[0];
      if (!enc) return;

      // Update phase label
      const phaseEl = $("encounter-phase");
      if (phaseEl) phaseEl.textContent = enc.phase_label || "";
      if (phaseEl && enc.phase) phaseEl.className = enc.phase;

      // Update dialogue (only if changed)
      const dialogueEl = $("encounter-dialogue");
      if (dialogueEl) {
        if (enc.dialogue && enc.dialogue !== dialogueEl.dataset.last) {
          dialogueEl.textContent = `"${enc.dialogue}"`;
          dialogueEl.dataset.last = enc.dialogue;
        }
        if (!enc.dialogue) {
          dialogueEl.textContent = "";
          dialogueEl.dataset.last = "";
        }
      }

      // Alarm warning
      const alarmEl = $("encounter-alarm");
      if (alarmEl) alarmEl.hidden = !enc.alarm_raised;

      // Enemies
      const enemyBox = $("encounter-enemies");
      if (enemyBox) {
        enemyBox.innerHTML = "";
        if (enc.enemies) {
          for (const e of enc.enemies) {
            const tag = document.createElement("div");
            tag.className = `enemy-tag enemy-type-${e.type || "grunt"}`;
            if (!e.alive) tag.classList.add("dead");
            if (e.detected && e.alive) tag.classList.add("detected");
            if (e.phase) tag.classList.add(e.phase);

            const nameSpan = document.createElement("span");
            nameSpan.className = "name";
            nameSpan.textContent = e.name || e.type || "??";
            tag.appendChild(nameSpan);

            const hpSpan = document.createElement("span");
            hpSpan.className = "hp";
            hpSpan.textContent = `HP ${e.health}/${e.max_health}`;
            tag.appendChild(hpSpan);

            const statusSpan = document.createElement("span");
            statusSpan.className = "status";
            if (!e.alive) statusSpan.textContent = "KIA";
            else if (e.phase === "combat") statusSpan.textContent = "ENGAGED";
            else if (e.phase === "alert") statusSpan.textContent = "ALERT";
            else if (e.phase === "suspicious") statusSpan.textContent = "SUSPICIOUS";
            else if (e.phase === "patrol") statusSpan.textContent = "PATROL";
            else statusSpan.textContent = "?";
            tag.appendChild(statusSpan);

            enemyBox.appendChild(tag);
          }
        }
      }

      // Check if resolved - if so, unlock choices and stop polling
      if (enc.phase === "resolved") {
        const phaseEl2 = $("encounter-phase");
        if (phaseEl2) phaseEl2.textContent = "\u2705 AREA SECURE - All hostiles eliminated";
        if (alarmEl) alarmEl.hidden = true;
        if (dialogueEl) dialogueEl.textContent = "";
        stopEncounterPoll();
        // Re-fetch story state to unlock choices
        try {
          const st = await api.storyState();
          render(st);
        } catch { /* ignore */ }
      }
    } catch {
      stopEncounterPoll();
    }
  }

  // ─── Rendering ─────────────────────────────────────────────────

  function render(state) {
    const actEl = $("story-act");
    if (actEl) actEl.textContent = `${state.act || ""}  [${(state.difficulty || "regular").toUpperCase()}]`;
    const titleEl = $("story-title");
    if (titleEl) titleEl.textContent = state.title || "";
    const intelEl = $("story-intel");
    if (intelEl) intelEl.textContent = `INTEL ${state.intel || 0}/${state.intel_total || 3}`;
    renderSquad(state.squad || []);
    typewriter($("story-briefing"), state.briefing || "");

    // Show encounter HUD if combat is active
    if (state.combat_active && state.encounter) {
      startEncounterPoll(state.encounter.session_id);
    } else {
      $("encounter-hud").hidden = true;
    }

    const box = $("story-choices");
    box.innerHTML = "";
    if (state.ended) {
      const restart = document.createElement("button");
      restart.textContent = `ENDING: ${(state.ending || "").toUpperCase()} - PLAY AGAIN`;
      restart.addEventListener("click", () => $("story-restart").click());
      box.appendChild(restart);
      return;
    }
    for (const c of state.choices || []) {
      const b = document.createElement("button");
      b.textContent = c.locked && c.min_level ? `${c.label} [LVL ${c.min_level}]` : c.label;
      b.disabled = !!c.locked;
      b.addEventListener("click", () => choose(c.id));
      box.appendChild(b);
    }
    if (state.timed_ms > 0 && !state.combat_active) startTimer(state.timed_ms);
  }

  function renderSquad(alive) {
    const roster = ["ghost", "viper", "doc"];
    const el = $("story-squad");
    if (el) {
      el.innerHTML = roster
        .map((m) => `<span class="${alive.includes(m) ? "" : "kia"}">${m.toUpperCase()}</span>`)
        .join(" \u00b7 ");
    }
  }

  function typewriter(el, text) {
    if (!el) return;
    if (_typing) clearInterval(_typing);
    el.textContent = "";
    let i = 0;
    _typing = setInterval(() => {
      el.textContent = text.slice(0, ++i);
      if (i >= text.length) {
        clearInterval(_typing);
        _typing = null;
      }
    }, 12);
  }
}

// ═════════════════════════════════════════════════════════════════════
// SPEC OPS: SURVIVAL MODE
// ═════════════════════════════════════════════════════════════════════

export function initSpecOps(api, getGameClient, onBossDeploy) {
  const btn = $("specops-btn");
  if (!btn) return;

  btn.addEventListener("click", async () => {
    $("specops").hidden = false;
    $("story").hidden = true;
    try {
      renderState(await api.survivalState());
    } catch {
      logLine("SIGNAL LOST - deploy first", false);
    }
  });

  $("specops-start").addEventListener("click", async () => {
    try {
      const st = await api.survivalStart($("specops-loadout").value);
      $("specops-log").innerHTML = "";
      logLine(`RUN STARTED - ${st.loadout.toUpperCase()} LOADOUT`, true);
      renderState(st);
    } catch (err) {
      logLine(String(err.message || err).toUpperCase(), false);
    }
  });

  $("specops-close-btn").addEventListener("click", () => {
    $("specops").hidden = true;
  });

  $("specops-wave").addEventListener("click", async () => {
    try {
      const r = await api.survivalWave();        // ── Boss Encounter Detection ───────────────────────────────
      if (r.is_boss_wave && r.boss_encounter) {
        const boss = r.boss_encounter;
        logLine(`⚠️ BOSS WAVE ${r.wave} — ${boss.warning_title || ''}`, false);
        logLine(`🎯 ${boss.boss_label || ''}`, false);
        logLine(`💀 Eliminate all hostiles to survive!`, false);

        const gc = typeof getGameClient === 'function' ? getGameClient() : null;
        if (gc && gc.encounterPresets) {
          const preset = gc.encounterPresets[boss.encounter_preset] || {};
          gc.encounterWarning = {
            wave: boss.wave,
            active: boss.active && !boss.resolved,
            title: boss.warning_title || preset.title || '⚠️ BOSS ENCOUNTER',
            subtitle: boss.warning_subtitle || preset.subtitle || '',
            icon: preset.icon || '☠️',
            boss_label: boss.boss_label || preset.boss_label || '',
            encounter_preset: boss.encounter_preset,
            session_id: boss.session_id,
            resolved: boss.resolved,
            triggerTime: performance.now(),
            duration: 8000,
          };
          if (gc.audio && typeof gc.audio.playEncounterAlarm === 'function') {
            gc.audio.playEncounterAlarm();
          }
        }

        $("specops-status").textContent = `⚠️ BOSS WAVE ${r.wave} — ${boss.warning_title || 'FIGHTING'}  •  ${boss.boss_label || ''}`;
        $("specops-wave").hidden = true;
        $("specops-wave").textContent = "⚔ IN COMBAT";

        // Auto-deploy to WebSocket combat if session_id is available
        if (boss.session_id && !boss.resolved && typeof onBossDeploy === 'function') {
          // Hide spec ops panel and show game canvas for real-time combat
          $("specops").hidden = true;
          onBossDeploy(boss.session_id);
        }

        if (boss.session_id) {
          startBossPoll(boss, gc);
        }
        return;
      }

      // ── Normal Wave Resolution ─────────────────────────────────
      if (r.survived) {
        logLine(`WAVE ${r.wave} HELD - power ${r.power} vs threat ${r.threat} (+${r.xp_awarded} XP)`, true);
        renderState({ active: true, wave: r.wave, best_wave: r.best_wave });

        const gc = typeof getGameClient === 'function' ? getGameClient() : null;
        if (gc && gc.encounterWarning && gc.encounterWarning.active) {
          gc.encounterWarning.active = false;
        }
        stopBossPoll();
      } else {
        logLine(`WAVE ${r.wave} OVERRAN YOU - power ${r.power} vs threat ${r.threat}`, false);
        logLine(`RUN OVER - BEST WAVE: ${r.best_wave}`, false);
        renderState({ active: false, wave: 0, best_wave: r.best_wave });

        const gc = typeof getGameClient === 'function' ? getGameClient() : null;
        if (gc) gc.encounterWarning = null;
        stopBossPoll();
      }
    } catch (err) {
      logLine(String(err.message || err).toUpperCase(), false);
    }
  });

  // ─── Boss Encounter Polling ──────────────────────────────────
  let bossPoll = null;
  let bossPollSessionId = null;

  function startBossPoll(boss, gc) {
    stopBossPoll();
    bossPollSessionId = boss.session_id;
    pollBossStatus(gc);
    bossPoll = setInterval(() => pollBossStatus(gc), 3000);
  }

  function stopBossPoll() {
    if (bossPoll) {
      clearInterval(bossPoll);
      bossPoll = null;
    }
    bossPollSessionId = null;
  }

  async function pollBossStatus(gc) {
    if (!bossPollSessionId) return;
    try {
      const data = await api.encounterState(bossPollSessionId);
      const enc = data.encounters?.[0];
      if (!enc) return;

      const phaseLabel = enc.phase_label || '';
      if (phaseLabel) {
        $("specops-status").textContent = `⚠️ BOSS WAVE — ${phaseLabel.toUpperCase()}`;
      }

      if (enc.phase === 'resolved') {
        logLine(`✅ BOSS ENCOUNTER RESOLVED — Area secure!`, true);
        stopBossPoll();

        try {
          const completeResult = await api.request("POST", "/survival/boss-complete", { json: {} });
          if (completeResult.survived) {
            logLine(`BOSS WAVE ${completeResult.wave} COMPLETE! +${completeResult.xp_awarded || 0} XP`, true);
            if (completeResult.coins_awarded > 0 || completeResult.diamonds_awarded > 0) {
              logLine(`💰 +${completeResult.coins_awarded || 0} war-cn +${completeResult.diamonds_awarded || 0} war-$$`, true);
            }
          }
        } catch { /* best-effort */ }

        if (gc) gc.encounterWarning = null;

        $("specops-wave").hidden = false;
        $("specops-wave").textContent = "⚔ Next Wave";
        try {
          const st = await api.survivalState();
          renderState(st);
        } catch { /* ignore */ }
      }
    } catch {
      stopBossPoll();
      $("specops-wave").hidden = false;
      $("specops-wave").textContent = "⚔ Next Wave";
    }
  }

  function renderState(st) {
    $("specops-status").textContent =
      st.active
        ? `RUN ACTIVE - WAVE ${st.wave} CLEARED - BEST ${st.best_wave}`
        : `NO ACTIVE RUN - BEST WAVE ${st.best_wave || 0}`;
    $("specops-wave").hidden = !st.active;
  }

  function logLine(text, ok) {
    const line = document.createElement("div");
    line.textContent = `\u26a0 ${text}`;
    if (ok) line.className = "gain";
    $("specops-log").prepend(line);
  }
}
