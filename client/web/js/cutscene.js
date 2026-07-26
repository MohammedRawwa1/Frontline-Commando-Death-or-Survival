// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — CUTSCENE ENGINE
// ═════════════════════════════════════════════════════════════════════
// Cinematic narrative sequences inspired by Call of Duty: Modern Warfare 3.
//
// Modes:
//   BRIEFING  — Full-screen mission briefing with character portrait, 
//               typewriter text, and tactical map overlay
//   DIALOGUE  — Two-character conversation with portrait switching,
//               subtitle text (MW3 style), and ambient background
//   ACTION    — Overhead tactical view with unit icons moving on a grid
//               (like MW3's mission briefing animations)
//   TRANSITION — Fade to black with text overlay (scene change)
//   LOADING   — Mission title + loading tips + progress bar
//
// Usage:
//   const cm = new CutsceneManager(api, canvas, audio);
//   await cm.play(sceneDefinition);
//
// Scene Definition:
//   {
//     type: "briefing",              // briefing | dialogue | action | transition | loading
//     title: "Operation: ...",
//     subtitle: "ACT I - ...",
//     dialogue: [...],               // array of { speaker, text, side?, emotion? }
//     background: "#0a0d14",         // CSS color or gradient
//     music: "briefing_theme",       // optional audio key
//     duration: 5000,                // for transitions / loading screens
//     onComplete: () => {},          // callback when cutscene finishes
//     characters: {                  // for briefing/dialogue modes
//       ghost:  { name: "GHOST",  title: "ASSAULT", color: "#4a9eff", icon: "👻" },
//       viper:  { name: "VIPER",  title: "RECON",   color: "#4caf7d", icon: "🐍" },
//       doc:    { name: "DOC",    title: "MEDIC",    color: "#d4a844", icon: "💊" },
//       korr:   { name: "GEN. KORR", title: "DAWN COMMANDER", color: "#e0563a", icon: "⭐" },
//       oracle: { name: "ORACLE", title: "ASSET",    color: "#a855f7", icon: "🔮" },
//       voss:   { name: "DIR. VOSS", title: "FIRST LIGHT", color: "#e03a3a", icon: "👁️" },
//     },
//     slides: [                      // for briefing mode — text slides
//       { speaker: "ghost", text: "The situation is FUBAR...", image: null }
//     ],
//     units: [                       // for action mode — tactical units
//       { id: "player", label: "WOLF-1", x: 100, y: 200, icon: "🔷", color: "#4a9eff" },
//       { id: "enemy1", label: "DAWN-1", x: 500, y: 180, icon: "🔴", color: "#e0563a" }
//     ],
//     waypoints: [                   // for action mode — movement paths
//       { unitId: "player", points: [[100,200], [200,180], [300,150]], duration: 3000 }
//     ],
//     tip: "Tip: Use cover to avoid enemy fire.",  // for loading screens
//     progress: 0.35,                // 0-1 loading progress
//   }
// ═════════════════════════════════════════════════════════════════════

const DEFAULT_CHARACTERS = {
  ghost:  { name: "GHOST",  title: "ASSAULT", color: "#4a9eff", icon: "👻", rank: "SGT" },
  viper:  { name: "VIPER",  title: "RECON",   color: "#4caf7d", icon: "🐍", rank: "CPL" },
  doc:    { name: "DOC",    title: "MEDIC",    color: "#d4a844", icon: "💊", rank: "LT" },
  player: { name: "YOU",    title: "COMMANDER", color: "#ffffff", icon: "🎖️", rank: "CPT" },
  korr:   { name: "GEN. KORR",   title: "DAWN COMMANDER",  color: "#e0563a", icon: "⭐", rank: "GEN" },
  oracle: { name: "ORACLE",      title: "SYNDICATE ASSET", color: "#a855f7", icon: "🔮", rank: "CIV" },
  voss:   { name: "DIR. VOSS",   title: "FIRST LIGHT",     color: "#e03a3a", icon: "👁️", rank: "DRC" },
  korso:  { name: "SGT. KORSO",  title: "7TH INFANTRY",    color: "#4a9eff", icon: "🎖️", rank: "SGT" },
  elena:  { name: "ELENA",       title: "CONTACT",          color: "#a855f7", icon: "📖", rank: "CIV" },
  narrator: { name: "///", title: "battlefield relay", color: "#5a6a7c", icon: "📡", rank: "SYS" },
};

// ─── Load Tips (MW3-style) ─────────────────────────────────────────
const LOAD_TIPS = [
  "Use cover to avoid enemy fire. Peeking exposes you to less damage.",
  "Headshots deal 2x damage. Aim for the head in firefights.",
  "Switch to your sidearm when your primary runs dry — faster than reloading.",
  "Suppressors reduce noise range. Enemies won't hear your shots as far.",
  "The UAV killstreak reveals all enemy positions on your minimap.",
  "Stick with your squad. Lone wolves don't survive the frontline.",
  "Use grenades to flush enemies out of cover before breaching.",
  "Reload behind cover — never in the open.",
  "Check your corners. Room clearing saves lives.",
  "Armor reduces damage by 0.5% per defense point, up to 80% max.",
  "Daily missions reset every 24 hours. Don't miss your rewards.",
  "Battle Pass XP is earned by playing matches — no grind required.",
  "Prestige resets your level but keeps your inventory and credits.",
  "The higher your difficulty, the better your rewards — and the deadlier the enemy.",
  "Collect intel in campaign missions to unlock bonus lore and rewards.",
  "Vehicles take reduced damage from small arms. Use rockets or grenades.",
  "Sprint conserves ammo but makes you louder to enemies.",
  "Your squad members can be lost permanently in campaign. Choose wisely.",
  "Some weapons have hidden stats. Check the gunsmith for details.",
  "In survival mode, each wave gets harder. Prepare accordingly.",
];

// ─── Cutscene Manager ──────────────────────────────────────────────

export class CutsceneManager {
  constructor(api, canvas, audio) {
    this.api = api;
    this.canvas = canvas || document.getElementById("game-canvas");
    this.audio = audio || null;
    this._container = null;
    this._overlay = null;
    this._active = false;
    this._rafId = null;
    this._resolve = null;
    this._reject = null;
    this._characters = { ...DEFAULT_CHARACTERS };
    this._currentTyping = null;
    this._loadTips = [...LOAD_TIPS];
  }

  /**
   * Register or override character definitions.
   */
  registerCharacters(chars) {
    Object.assign(this._characters, chars);
  }

  /**
   * Play a cutscene scene.
   * Returns a Promise that resolves when the cutscene completes.
   */
  play(scene) {
    return new Promise((resolve, reject) => {
      if (this._active) {
        this._cleanup();
      }
      this._active = true;
      this._resolve = resolve;
      this._reject = reject;

      try {
        switch (scene.type) {
          case "briefing":
            this._playBriefing(scene);
            break;
          case "dialogue":
            this._playDialogue(scene);
            break;
          case "action":
            this._playAction(scene);
            break;
          case "transition":
            this._playTransition(scene);
            break;
          case "loading":
            this._playLoading(scene);
            break;
          default:
            this._complete();
        }
      } catch (err) {
        console.warn("[Cutscene] Error:", err);
        this._complete();
      }
    });
  }

  /**
   * Skip the current cutscene immediately.
   */
  skip() {
    if (this._active) {
      this._cleanup();
      this._complete();
    }
  }

  /**
   * Clean up all cutscene DOM elements.
   */
  _cleanup() {
    if (this._rafId) {
      cancelAnimationFrame(this._rafId);
      this._rafId = null;
    }
    if (this._currentTyping) {
      clearInterval(this._currentTyping);
      this._currentTyping = null;
    }
    // Clean up progress interval (loading screen)
    if (this._progressInterval) {
      clearInterval(this._progressInterval);
      this._progressInterval = null;
    }
    // Clean up extra listeners (keyboard handlers for Briefing/Dialogue modes)
    if (this._cleanupExtra) {
      this._cleanupExtra();
      this._cleanupExtra = null;
    }
    if (this._container && this._container.parentNode) {
      this._container.parentNode.removeChild(this._container);
    }
    if (this._overlay && this._overlay.parentNode) {
      this._overlay.parentNode.removeChild(this._overlay);
    }
    this._container = null;
    this._overlay = null;
    this._active = false;
  }

  _complete() {
    this._cleanup();
    const resolve = this._resolve;
    this._resolve = null;
    if (resolve) resolve();
  }

  // ─── MODE: BRIEFING ───────────────────────────────────────────────
  // Full-screen mission briefing with character portrait, typewriter text,
  // and tactical map overlay. MW3 pre-mission style.

  _playBriefing(scene) {
    this._container = this._createContainer();
    const chars = scene.characters || this._characters;
    const slides = scene.dialogue || scene.slides || [];
    const title = scene.title || "OPERATION ORDER";
    const subtitle = scene.subtitle || "";

    // Background
    this._container.style.background = scene.background || "linear-gradient(135deg, #080b12 0%, #0a0d14 30%, #0e121c 70%, #0a0d14 100%)";
    this._container.style.display = "flex";
    this._container.style.flexDirection = "column";
    this._container.style.alignItems = "center";
    this._container.style.justifyContent = "center";
    this._container.style.padding = "48px";

    // Scanline overlay for cinematic feel
    const scanlines = document.createElement("div");
    scanlines.style.cssText = "position:absolute;top:0;left:0;width:100%;height:100%;pointer-events:none;background:repeating-linear-gradient(0deg,transparent,transparent 2px,rgba(0,0,0,0.03) 2px,rgba(0,0,0,0.03) 4px);z-index:1;";
    this._container.appendChild(scanlines);

    // Vignette
    const vignette = document.createElement("div");
    vignette.style.cssText = "position:absolute;top:0;left:0;width:100%;height:100%;pointer-events:none;background:radial-gradient(ellipse at center,transparent 50%,rgba(0,0,0,0.6) 100%);z-index:1;";
    this._container.appendChild(vignette);

    // Letterbox bars
    const letterboxTop = document.createElement("div");
    letterboxTop.style.cssText = "position:absolute;top:0;left:0;width:100%;height:60px;background:rgba(0,0,0,0.85);z-index:2;border-bottom:1px solid rgba(255,255,255,0.05);";
    this._container.appendChild(letterboxTop);

    const letterboxBot = document.createElement("div");
    letterboxBot.style.cssText = "position:absolute;bottom:0;left:0;width:100%;height:60px;background:rgba(0,0,0,0.85);z-index:2;border-top:1px solid rgba(255,255,255,0.05);";
    this._container.appendChild(letterboxBot);

    // Content wrapper
    const wrapper = document.createElement("div");
    wrapper.style.cssText = "position:relative;z-index:3;width:100%;max-width:800px;display:flex;flex-direction:column;align-items:center;";

    // Decorative top line
    const topLine = document.createElement("div");
    topLine.style.cssText = "width:120px;height:2px;background:linear-gradient(90deg,transparent,var(--accent,#e0563a),transparent);margin-bottom:24px;";
    wrapper.appendChild(topLine);

    // Title
    const titleEl = document.createElement("div");
    titleEl.style.cssText = "font-family:'Orbitron',monospace;font-size:28px;font-weight:900;color:var(--accent,#e0563a);letter-spacing:8px;text-align:center;text-shadow:0 0 40px rgba(224,86,58,0.3);margin-bottom:8px;";
    titleEl.textContent = title.toUpperCase();
    wrapper.appendChild(titleEl);

    // Subtitle
    if (subtitle) {
      const subEl = document.createElement("div");
      subEl.style.cssText = "font-family:'Share Tech Mono',monospace;font-size:11px;color:var(--text-dim,#5a6a7c);letter-spacing:4px;text-align:center;margin-bottom:32px;";
      subEl.textContent = subtitle.toUpperCase();
      wrapper.appendChild(subEl);
    }

    // Slide area — portrait + text
    const slideArea = document.createElement("div");
    slideArea.style.cssText = "display:flex;gap:32px;width:100%;min-height:300px;align-items:flex-start;margin-bottom:32px;";

    // Portrait column
    const portraitCol = document.createElement("div");
    portraitCol.style.cssText = "flex-shrink:0;width:160px;display:flex;flex-direction:column;align-items:center;padding-top:20px;";

    const portraitFrame = document.createElement("div");
    portraitFrame.style.cssText = `
      width:120px;height:120px;border-radius:50%;
      border:3px solid rgba(255,255,255,0.1);
      background:rgba(255,255,255,0.03);
      display:flex;align-items:center;justify-content:center;
      font-size:56px;margin-bottom:12px;
      transition:all 0.4s ease;
      box-shadow:0 0 30px rgba(0,0,0,0.3);
    `;
    portraitFrame.id = "cs-portrait-frame";
    portraitFrame.textContent = "🎖️";
    portraitCol.appendChild(portraitFrame);

    const speakerName = document.createElement("div");
    speakerName.id = "cs-speaker-name";
    speakerName.style.cssText = "font-family:'Orbitron',monospace;font-size:13px;font-weight:700;color:var(--text-bright,#f0f4ff);letter-spacing:2px;text-align:center;margin-bottom:2px;";
    speakerName.textContent = "///";
    portraitCol.appendChild(speakerName);

    const speakerTitle = document.createElement("div");
    speakerTitle.id = "cs-speaker-title";
    speakerTitle.style.cssText = "font-family:'Share Tech Mono',monospace;font-size:9px;color:var(--text-dim,#5a6a7c);letter-spacing:2px;text-align:center;text-transform:uppercase;";
    speakerTitle.textContent = "";
    portraitCol.appendChild(speakerTitle);

    slideArea.appendChild(portraitCol);

    // Text column
    const textCol = document.createElement("div");
    textCol.style.cssText = "flex:1;padding-top:24px;";

    const slideIndicator = document.createElement("div");
    slideIndicator.id = "cs-slide-indicator";
    slideIndicator.style.cssText = "font-family:'Share Tech Mono',monospace;font-size:10px;color:var(--text-dim,#5a6a7c);letter-spacing:2px;margin-bottom:12px;";
    slideIndicator.textContent = slides.length > 0 ? `1 / ${slides.length}` : "";
    textCol.appendChild(slideIndicator);

    const dialogueText = document.createElement("div");
    dialogueText.id = "cs-dialogue-text";
    dialogueText.style.cssText = `
      font-family:'Rajdhani',sans-serif;font-size:18px;line-height:1.7;
      color:var(--text,#d0dae8);min-height:120px;
      text-shadow:0 2px 10px rgba(0,0,0,0.5);
    `;
    textCol.appendChild(dialogueText);

    slideArea.appendChild(textCol);
    wrapper.appendChild(slideArea);

    // Bottom bar — skip hint + continue
    const bottomBar = document.createElement("div");
    bottomBar.style.cssText = "width:100%;display:flex;justify-content:space-between;align-items:center;padding-top:16px;border-top:1px solid rgba(255,255,255,0.06);";

    const skipHint = document.createElement("div");
    skipHint.style.cssText = "font-family:'Share Tech Mono',monospace;font-size:10px;color:var(--text-dim,#5a6a7c);letter-spacing:2px;";
    skipHint.textContent = "[SPACE/SKIP]";
    bottomBar.appendChild(skipHint);

    const continueBtn = document.createElement("button");
    continueBtn.textContent = slides.length <= 1 ? "► CONTINUE" : "► NEXT";
    continueBtn.style.cssText = `
      padding:8px 24px;background:rgba(224,86,58,0.15);border:1px solid var(--accent,#e0563a);
      border-radius:6px;color:var(--accent,#e0563a);font-family:'Rajdhani',sans-serif;
      font-size:12px;font-weight:700;letter-spacing:2px;cursor:pointer;
      transition:all 0.2s;pointer-events:auto;text-transform:uppercase;
    `;
    continueBtn.onmouseenter = () => { continueBtn.style.background = "rgba(224,86,58,0.25)"; };
    continueBtn.onmouseleave = () => { continueBtn.style.background = "rgba(224,86,58,0.15)"; };
    bottomBar.appendChild(continueBtn);

    wrapper.appendChild(bottomBar);
    this._container.appendChild(wrapper);

    // Slide playback state
    let currentSlide = 0;
    let isTypingDone = false;
    let isFinished = false;

    const showSlide = (index) => {
      if (index >= slides.length) {
        // End of briefing
        isFinished = true;
        continueBtn.textContent = "► COMPLETE BRIEFING";
        return;
      }
      const slide = slides[index];
      const char = chars[slide.speaker] || null;

      // Update portrait
      if (char) {
        portraitFrame.textContent = char.icon || "🎖️";
        portraitFrame.style.borderColor = char.color || "rgba(255,255,255,0.1)";
        portraitFrame.style.boxShadow = `0 0 30px ${char.color}22`;
        speakerName.textContent = char.name || slide.speaker.toUpperCase();
        speakerName.style.color = char.color || "#f0f4ff";
        speakerTitle.textContent = char.title || char.rank || "";
      } else {
        portraitFrame.textContent = "📡";
        portraitFrame.style.borderColor = "rgba(255,255,255,0.1)";
        portraitFrame.style.boxShadow = "0 0 30px rgba(0,0,0,0.3)";
        speakerName.textContent = slide.speaker?.toUpperCase() || "///";
        speakerName.style.color = "#f0f4ff";
        speakerTitle.textContent = "";
      }

      // Slide indicator
      slideIndicator.textContent = `${index + 1} / ${slides.length}`;

      // Typewriter text
      isTypingDone = false;
      if (this._currentTyping) clearInterval(this._currentTyping);
      dialogueText.textContent = "";
      const text = slide.text || "";
      let i = 0;
      this._currentTyping = setInterval(() => {
        dialogueText.textContent = text.slice(0, ++i);
        if (i >= text.length) {
          clearInterval(this._currentTyping);
          this._currentTyping = null;
          isTypingDone = true;
          continueBtn.textContent = index < slides.length - 1 ? "► NEXT" : "► COMPLETE BRIEFING";
        }
      }, 15);
    };

    continueBtn.onclick = () => {
      if (!isTypingDone && !isFinished) {
        // Finish current typing instantly
        if (this._currentTyping) {
          clearInterval(this._currentTyping);
          this._currentTyping = null;
        }
        if (currentSlide < slides.length) {
          dialogueText.textContent = slides[currentSlide]?.text || "";
          isTypingDone = true;
          continueBtn.textContent = currentSlide < slides.length - 1 ? "► NEXT" : "► COMPLETE BRIEFING";
        }
        return;
      }
      if (isFinished) {
        this._complete();
        return;
      }
      currentSlide++;
      if (currentSlide >= slides.length) {
        isFinished = true;
        continueBtn.textContent = "► COMPLETE BRIEFING";
        return;
      }
      showSlide(currentSlide);
    };

    // Keyboard skip
    const keyHandler = (e) => {
      if (e.key === " " || e.key === "Enter" || e.key === "Escape") {
        e.preventDefault();
        continueBtn.click();
      }
    };
    document.addEventListener("keydown", keyHandler);

    // Store cleanup reference
    this._cleanupExtra = () => {
      document.removeEventListener("keydown", keyHandler);
    };

    // Show first slide
    if (slides.length > 0) {
      showSlide(0);
    } else {
      isFinished = true;
      continueBtn.textContent = "► COMPLETE";
    }
  }

  // ─── MODE: DIALOGUE ───────────────────────────────────────────────
  // Two-character conversation with portrait switching, subtitle text.

  _playDialogue(scene) {
    this._container = this._createContainer();
    const chars = scene.characters || this._characters;
    const lines = scene.dialogue || [];
    const title = scene.title || "";

    this._container.style.background = scene.background || "linear-gradient(135deg, #080b12 0%, #0a0d14 50%, #0e121c 100%)";
    this._container.style.display = "flex";
    this._container.style.flexDirection = "column";
    this._container.style.alignItems = "center";
    this._container.style.justifyContent = "center";
    this._container.style.padding = "40px";

    // Letterbox
    const lb = document.createElement("div");
    lb.style.cssText = "position:absolute;top:0;left:0;width:100%;height:80px;background:rgba(0,0,0,0.9);z-index:2;border-bottom:1px solid rgba(255,255,255,0.05);";
    this._container.appendChild(lb);
    const lb2 = document.createElement("div");
    lb2.style.cssText = "position:absolute;bottom:0;left:0;width:100%;height:80px;background:rgba(0,0,0,0.9);z-index:2;border-top:1px solid rgba(255,255,255,0.05);";
    this._container.appendChild(lb2);

    // Vignette
    const vig = document.createElement("div");
    vig.style.cssText = "position:absolute;top:0;left:0;width:100%;height:100%;pointer-events:none;background:radial-gradient(ellipse at center,transparent 40%,rgba(0,0,0,0.7) 100%);z-index:1;";
    this._container.appendChild(vig);

    // Title bar
    if (title) {
      const tb = document.createElement("div");
      tb.style.cssText = "position:absolute;top:90px;left:50%;transform:translateX(-50%);z-index:3;font-family:'Orbitron',monospace;font-size:13px;color:var(--text-dim,#5a6a7c);letter-spacing:4px;text-transform:uppercase;";
      tb.textContent = title;
      this._container.appendChild(tb);
    }

    // Dialogue area — center
    const centerArea = document.createElement("div");
    centerArea.style.cssText = "position:relative;z-index:3;width:100%;max-width:700px;display:flex;flex-direction:column;align-items:center;gap:16px;";

    // Split-screen portraits
    const portraitRow = document.createElement("div");
    portraitRow.style.cssText = "display:flex;justify-content:center;gap:80px;width:100%;margin-bottom:24px;";

    // Left portrait
    const leftPortrait = document.createElement("div");
    leftPortrait.style.cssText = "display:flex;flex-direction:column;align-items:center;opacity:0.4;transition:all 0.4s ease;";
    const leftIcon = document.createElement("div");
    leftIcon.style.cssText = "width:80px;height:80px;border-radius:50%;border:2px solid rgba(255,255,255,0.1);display:flex;align-items:center;justify-content:center;font-size:36px;background:rgba(255,255,255,0.03);transition:all 0.4s ease;";
    leftIcon.id = "cs-left-icon";
    leftPortrait.appendChild(leftIcon);
    const leftName = document.createElement("div");
    leftName.style.cssText = "font-family:'Orbitron',monospace;font-size:11px;font-weight:700;letter-spacing:2px;margin-top:8px;transition:all 0.4s ease;";
    leftName.id = "cs-left-name";
    leftPortrait.appendChild(leftName);
    portraitRow.appendChild(leftPortrait);

    // Right portrait
    const rightPortrait = document.createElement("div");
    rightPortrait.style.cssText = "display:flex;flex-direction:column;align-items:center;opacity:0.4;transition:all 0.4s ease;";
    const rightIcon = document.createElement("div");
    rightIcon.style.cssText = "width:80px;height:80px;border-radius:50%;border:2px solid rgba(255,255,255,0.1);display:flex;align-items:center;justify-content:center;font-size:36px;background:rgba(255,255,255,0.03);transition:all 0.4s ease;";
    rightIcon.id = "cs-right-icon";
    rightPortrait.appendChild(rightIcon);
    const rightName = document.createElement("div");
    rightName.style.cssText = "font-family:'Orbitron',monospace;font-size:11px;font-weight:700;letter-spacing:2px;margin-top:8px;transition:all 0.4s ease;";
    rightName.id = "cs-right-name";
    rightPortrait.appendChild(rightName);
    portraitRow.appendChild(rightPortrait);

    centerArea.appendChild(portraitRow);

    // Subtitle text (MW3-style — centered, letterboxed)
    const subtitleEl = document.createElement("div");
    subtitleEl.id = "cs-subtitle";
    subtitleEl.style.cssText = `
      position:absolute;bottom:-40px;left:0;width:100%;text-align:center;
      font-family:'Rajdhani',sans-serif;font-size:20px;line-height:1.6;
      color:var(--text-bright,#f0f4ff);min-height:60px;
      text-shadow:0 2px 12px rgba(0,0,0,0.8);
      padding:0 40px;
    `;
    centerArea.appendChild(subtitleEl);

    this._container.appendChild(centerArea);

    // Bottom skip
    const skipBar = document.createElement("div");
    skipBar.style.cssText = "position:absolute;bottom:90px;left:50%;transform:translateX(-50%);z-index:4;font-family:'Share Tech Mono',monospace;font-size:10px;color:var(--text-dim,#5a6a7c);letter-spacing:2px;cursor:pointer;pointer-events:auto;";
    skipBar.textContent = "[SPACE/CLICK TO ADVANCE]";
    this._container.appendChild(skipBar);

    // Dialogue state
    let currentLine = 0;
    let isTyping = false;

    const showLine = (index) => {
      if (index >= lines.length) {
        this._complete();
        return;
      }
      const line = lines[index];
      const char = chars[line.speaker] || null;
      const side = line.side || (index % 2 === 0 ? "left" : "right");

      // Update portraits
      const leftActive = side === "left";
      leftPortrait.style.opacity = leftActive ? "1" : "0.35";
      rightPortrait.style.opacity = !leftActive ? "1" : "0.35";

      if (leftActive && char) {
        leftIcon.textContent = char.icon || "🎖️";
        leftIcon.style.borderColor = char.color || "rgba(255,255,255,0.1)";
        leftIcon.style.boxShadow = `0 0 20px ${char.color}33`;
        leftName.textContent = char.name || line.speaker.toUpperCase();
        leftName.style.color = char.color || "#f0f4ff";
      } else if (!leftActive && char) {
        rightIcon.textContent = char.icon || "🎖️";
        rightIcon.style.borderColor = char.color || "rgba(255,255,255,0.1)";
        rightIcon.style.boxShadow = `0 0 20px ${char.color}33`;
        rightName.textContent = char.name || line.speaker.toUpperCase();
        rightName.style.color = char.color || "#f0f4ff";
      }

      // Typewriter subtitle
      isTyping = true;
      if (this._currentTyping) clearInterval(this._currentTyping);
      subtitleEl.textContent = "";
      const text = line.text || "";
      let i = 0;
      this._currentTyping = setInterval(() => {
        subtitleEl.textContent = text.slice(0, ++i);
        if (i >= text.length) {
          clearInterval(this._currentTyping);
          this._currentTyping = null;
          isTyping = false;
          skipBar.textContent = "[SPACE/CLICK FOR NEXT]";
        }
      }, 18);
    };

    const advance = () => {
      if (isTyping) {
        // Complete current line instantly
        if (this._currentTyping) {
          clearInterval(this._currentTyping);
          this._currentTyping = null;
        }
        if (currentLine < lines.length) {
          subtitleEl.textContent = lines[currentLine]?.text || "";
        }
        isTyping = false;
        skipBar.textContent = "[SPACE/CLICK FOR NEXT]";
        return;
      }
      currentLine++;
      skipBar.textContent = "[SKIPPING...]";
      showLine(currentLine);
    };

    // Click to advance
    skipBar.onclick = (e) => { e.stopPropagation(); advance(); };
    this._container.onclick = (e) => { if (e.target === this._container) advance(); };

    // Keyboard
    const keyHandler = (e) => {
      if (e.key === " " || e.key === "Enter") {
        e.preventDefault();
        advance();
      }
      if (e.key === "Escape") {
        e.preventDefault();
        this._complete();
      }
    };
    document.addEventListener("keydown", keyHandler);
    this._cleanupExtra = () => document.removeEventListener("keydown", keyHandler);

    // Show first line
    showLine(0);
  }

  // ─── MODE: ACTION / TACTICAL ──────────────────────────────────────
  // Overhead tactical view with unit icons moving on a grid.

  _playAction(scene) {
    this._container = this._createContainer();
    this._container.style.background = scene.background || "#080b12";
    this._container.style.display = "flex";
    this._container.style.alignItems = "center";
    this._container.style.justifyContent = "center";
    this._container.style.overflow = "hidden";

    // Canvas for tactical view
    const canvas = document.createElement("canvas");
    canvas.width = Math.min(window.innerWidth, 900);
    canvas.height = Math.min(window.innerHeight, 600);
    canvas.style.cssText = "width:100%;height:100%;object-fit:contain;";
    this._container.appendChild(canvas);
    const ctx = canvas.getContext("2d");

    // Title overlay
    if (scene.title) {
      const titleEl = document.createElement("div");
      titleEl.style.cssText = `position:absolute;top:24px;left:50%;transform:translateX(-50%);z-index:3;
        font-family:'Orbitron',monospace;font-size:18px;font-weight:700;
        color:var(--text-bright,#f0f4ff);letter-spacing:6px;
        text-shadow:0 0 30px rgba(0,0,0,0.8);
        pointer-events:none;text-align:center;`;
      titleEl.textContent = scene.title.toUpperCase();
      this._container.appendChild(titleEl);
    }

    // Subtitle
    if (scene.subtitle) {
      const subEl = document.createElement("div");
      subEl.style.cssText = `position:absolute;top:54px;left:50%;transform:translateX(-50%);z-index:3;
        font-family:'Share Tech Mono',monospace;font-size:10px;
        color:var(--text-dim,#5a6a7c);letter-spacing:4px;
        pointer-events:none;text-align:center;`;
      subEl.textContent = scene.subtitle.toUpperCase();
      this._container.appendChild(subEl);
    }

    // Legend
    const legend = document.createElement("div");
    legend.style.cssText = `position:absolute;bottom:60px;right:24px;z-index:3;
      display:flex;flex-direction:column;gap:4px;
      background:rgba(0,0,0,0.6);border:1px solid rgba(255,255,255,0.06);
      border-radius:6px;padding:8px 12px;pointer-events:none;`;
    const units = scene.units || [];
    units.forEach(u => {
      const row = document.createElement("div");
      row.style.cssText = "display:flex;align-items:center;gap:6px;font-family:'Share Tech Mono',monospace;font-size:10px;";
      row.innerHTML = `<span style="font-size:14px;">${u.icon || "🔷"}</span><span style="color:${u.color || "#fff"};">${u.label || u.id}</span>`;
      legend.appendChild(row);
    });
    this._container.appendChild(legend);

    // Skip button
    const skipBtn = document.createElement("button");
    skipBtn.textContent = "► CONTINUE";
    skipBtn.style.cssText = `position:absolute;bottom:60px;left:50%;transform:translateX(-50%);z-index:4;
      padding:8px 32px;background:rgba(224,86,58,0.15);border:1px solid var(--accent,#e0563a);
      border-radius:6px;color:var(--accent,#e0563a);font-family:'Rajdhani',sans-serif;
      font-size:13px;font-weight:700;letter-spacing:2px;cursor:pointer;
      transition:all 0.2s;pointer-events:auto;text-transform:uppercase;display:none;`;
    this._container.appendChild(skipBtn);

    // Tactical grid animation
    const waypoints = scene.waypoints || [];
    const unitPositions = {};
    units.forEach(u => { unitPositions[u.id] = [u.x, u.y]; });

    let animStart = performance.now();
    let animDuration = Math.max(...waypoints.map(w => w.duration || 3000), 3000);
    let waypointProgress = {}; // { unitId: { waypointIndex, startTime, from, to } }
    let animComplete = false;

    const drawGrid = () => {
      const w = canvas.width;
      const h = canvas.height;
      ctx.clearRect(0, 0, w, h);

      // Dark background with grid
      ctx.fillStyle = "#0a0d14";
      ctx.fillRect(0, 0, w, h);

      // Grid lines
      ctx.strokeStyle = "rgba(255,255,255,0.03)";
      ctx.lineWidth = 1;
      for (let x = 0; x < w; x += 40) {
        ctx.beginPath();
        ctx.moveTo(x, 0);
        ctx.lineTo(x, h);
        ctx.stroke();
      }
      for (let y = 0; y < h; y += 40) {
        ctx.beginPath();
        ctx.moveTo(0, y);
        ctx.lineTo(w, y);
        ctx.stroke();
      }

      // Map border glow
      ctx.strokeStyle = "rgba(224,86,58,0.08)";
      ctx.lineWidth = 2;
      ctx.strokeRect(20, 20, w - 40, h - 40);

      // Draw waypoint trails
      waypoints.forEach(wp => {
        const pts = wp.points;
        if (pts.length < 2) return;
        ctx.strokeStyle = "rgba(255,255,255,0.06)";
        ctx.lineWidth = 1;
        ctx.setLineDash([4, 4]);
        ctx.beginPath();
        ctx.moveTo(pts[0][0], pts[0][1]);
        for (let i = 1; i < pts.length; i++) {
          ctx.lineTo(pts[i][0], pts[i][1]);
        }
        ctx.stroke();
        ctx.setLineDash([]);
      });

      // Draw units
      units.forEach(u => {
        let [x, y] = unitPositions[u.id];
        const wp = waypoints.find(w => w.unitId === u.id);
        if (wp && wp.points.length > 1) {
          const prog = waypointProgress[u.id];
          if (prog) {
            const t = Math.min(1, (performance.now() - prog.startTime) / (wp.duration || 3000));
            const idx = prog.waypointIndex;
            const from = wp.points[idx];
            const to = wp.points[Math.min(idx + 1, wp.points.length - 1)];
            x = from[0] + (to[0] - from[0]) * t;
            y = from[1] + (to[1] - from[1]) * t;
            unitPositions[u.id] = [x, y];
          }
        }

        // Unit glow
        const gradient = ctx.createRadialGradient(x, y, 0, x, y, 20);
        gradient.addColorStop(0, u.color + "44");
        gradient.addColorStop(1, u.color + "00");
        ctx.fillStyle = gradient;
        ctx.beginPath();
        ctx.arc(x, y, 20, 0, Math.PI * 2);
        ctx.fill();

        // Unit icon
        ctx.font = "24px serif";
        ctx.textAlign = "center";
        ctx.textBaseline = "middle";
        ctx.fillText(u.icon || "🔷", x, y);

        // Label
        ctx.font = "10px 'Share Tech Mono', monospace";
        ctx.fillStyle = u.color || "#fff";
        ctx.textAlign = "center";
        ctx.textBaseline = "top";
        ctx.fillText(u.label || u.id, x, y + 18);
      });
    };

    // Initialize waypoint progress
    waypoints.forEach(wp => {
      waypointProgress[wp.unitId] = {
        waypointIndex: 0,
        startTime: performance.now(),
        from: wp.points[0],
        to: wp.points[1] || wp.points[0],
      };
    });

    const animate = () => {
      drawGrid();

      // Update waypoint progress
      let allDone = true;
      waypoints.forEach(wp => {
        const prog = waypointProgress[wp.unitId];
        if (!prog) return;
        const elapsed = performance.now() - prog.startTime;
        const dur = wp.duration || 3000;
        if (elapsed >= dur) {
          if (prog.waypointIndex < wp.points.length - 2) {
            prog.waypointIndex++;
            prog.startTime = performance.now();
            prog.from = wp.points[prog.waypointIndex];
            prog.to = wp.points[prog.waypointIndex + 1];
            allDone = false;
          }
        } else {
          allDone = false;
        }
      });

      // Check if all waypoints complete + duration passed
      const elapsed = performance.now() - animStart;
      if (elapsed >= animDuration && allDone) {
        if (!animComplete) {
          animComplete = true;
          // Show skip button
          skipBtn.style.display = "block";
          skipBtn.onclick = () => this._complete();
          // Keyboard
          const kh = (e) => {
            if (e.key === " " || e.key === "Enter" || e.key === "Escape") {
              e.preventDefault();
              this._complete();
              document.removeEventListener("keydown", kh);
            }
          };
          document.addEventListener("keydown", kh);
        }
        // Keep rendering but stopped
        this._rafId = requestAnimationFrame(animate);
        return;
      }

      this._rafId = requestAnimationFrame(animate);
    };

    animate();
  }

  // ─── MODE: TRANSITION ─────────────────────────────────────────────
  // Fade to black with text overlay. MW3 scene change style.

  _playTransition(scene) {
    this._container = this._createContainer();
    this._container.style.cssText = `
      position:fixed;top:0;left:0;width:100%;height:100%;
      z-index:500;display:flex;align-items:center;justify-content:center;
      background:#000;flex-direction:column;gap:16px;
    `;

    // Fade in
    this._container.style.opacity = "0";
    this._container.style.transition = "opacity 0.8s ease";
    requestAnimationFrame(() => { this._container.style.opacity = "1"; });

    // Title
    if (scene.title) {
      const titleEl = document.createElement("div");
      titleEl.style.cssText = `
        font-family:'Orbitron',monospace;font-size:32px;font-weight:900;
        color:var(--accent,#e0563a);letter-spacing:12px;text-align:center;
        text-shadow:0 0 60px rgba(224,86,58,0.3);
        opacity:0;transform:translateY(20px);
        transition:all 0.8s ease 0.3s;
      `;
      titleEl.textContent = scene.title.toUpperCase();
      this._container.appendChild(titleEl);
      requestAnimationFrame(() => {
        titleEl.style.opacity = "1";
        titleEl.style.transform = "translateY(0)";
      });
    }

    // Subtitle
    if (scene.subtitle) {
      const subEl = document.createElement("div");
      subEl.style.cssText = `
        font-family:'Share Tech Mono',monospace;font-size:12px;
        color:var(--text-dim,#5a6a7c);letter-spacing:6px;text-align:center;
        opacity:0;transition:all 0.8s ease 0.6s;
      `;
      subEl.textContent = scene.subtitle.toUpperCase();
      this._container.appendChild(subEl);
      requestAnimationFrame(() => { subEl.style.opacity = "1"; });
    }

    // Duration
    const duration = scene.duration || 3000;

    // Audio effect if available
    if (this.audio && scene.music && typeof this.audio.playMusic === "function") {
      this.audio.playMusic(scene.music);
    }

    // Auto-complete after duration
    setTimeout(() => {
      this._container.style.opacity = "0";
      setTimeout(() => {
        this._complete();
      }, 800);
    }, duration);
  }

  // ─── MODE: LOADING SCREEN ─────────────────────────────────────────
  // MW3-style loading screen with mission title, progress bar, and tip.

  _playLoading(scene) {
    this._container = this._createContainer();
    this._container.style.cssText = `
      position:fixed;top:0;left:0;width:100%;height:100%;
      z-index:500;display:flex;align-items:center;justify-content:center;
      background:radial-gradient(ellipse at center,#0e121c 0%,#080b12 100%);
    `;

    // Scanlines
    const scan = document.createElement("div");
    scan.style.cssText = "position:absolute;top:0;left:0;width:100%;height:100%;pointer-events:none;background:repeating-linear-gradient(0deg,transparent,transparent 2px,rgba(0,0,0,0.05) 2px,rgba(0,0,0,0.05) 4px);";
    this._container.appendChild(scan);

    // Content
    const content = document.createElement("div");
    content.style.cssText = `
      position:relative;z-index:2;text-align:center;
      display:flex;flex-direction:column;align-items:center;gap:24px;
      max-width:500px;
    `;

    // Ordnance icon (animated)
    const icon = document.createElement("div");
    icon.style.cssText = "font-size:64px;animation:pulse 2s infinite;";
    icon.textContent = "⚔️";
    content.appendChild(icon);

    // Style for pulse
    const style = document.createElement("style");
    style.textContent = `@keyframes csPulse { 0%,100% { opacity:0.6;transform:scale(1); } 50% { opacity:1;transform:scale(1.1); } }`;
    document.head.appendChild(style);
    icon.style.animation = "csPulse 1.5s ease-in-out infinite";

    // Title
    if (scene.title) {
      const titleEl = document.createElement("div");
      titleEl.style.cssText = `
        font-family:'Orbitron',monospace;font-size:24px;font-weight:900;
        color:var(--text-bright,#f0f4ff);letter-spacing:6px;
        text-shadow:0 0 30px rgba(0,0,0,0.5);
      `;
      titleEl.textContent = scene.title.toUpperCase();
      content.appendChild(titleEl);
    }

    // Progress bar (MW3 style)
    const barContainer = document.createElement("div");
    barContainer.style.cssText = `
      width:300px;height:4px;background:rgba(255,255,255,0.05);
      border-radius:2px;overflow:hidden;position:relative;
    `;
    const barFill = document.createElement("div");
    barFill.style.cssText = `
      height:100%;width:0%;background:linear-gradient(90deg,var(--accent,#e0563a),var(--gold,#d4a844));
      border-radius:2px;transition:width 0.3s ease;
    `;
    barContainer.appendChild(barFill);
    content.appendChild(barContainer);

    // Tip text
    const tips = scene.tips || this._loadTips;
    const tipText = scene.tip || tips[Math.floor(Math.random() * tips.length)];
    const tipEl = document.createElement("div");
    tipEl.style.cssText = `
      font-family:'Rajdhani',sans-serif;font-size:14px;
      color:var(--text-dim,#5a6a7c);line-height:1.6;
      max-width:420px;text-align:center;
    `;
    tipEl.innerHTML = `💡 ${tipText}`;
    content.appendChild(tipEl);

    // Decorative line
    const line = document.createElement("div");
    line.style.cssText = "width:80px;height:1px;background:linear-gradient(90deg,transparent,var(--text-dim),transparent);";
    content.appendChild(line);

    // Location label
    if (scene.subtitle) {
      const loc = document.createElement("div");
      loc.style.cssText = "font-family:'Share Tech Mono',monospace;font-size:10px;color:var(--text-dim,#5a6a7c);letter-spacing:4px;text-transform:uppercase;";
      loc.textContent = scene.subtitle;
      content.appendChild(loc);
    }

    this._container.appendChild(content);

    // Animate progress bar to target
    const target = scene.progress || 0.85;
    let current = 0;
    this._progressInterval = setInterval(() => {
      current += 0.02 + Math.random() * 0.03;
      if (current >= target) {
        current = target;
        clearInterval(this._progressInterval);
        this._progressInterval = null;
        // Complete after a brief pause
        setTimeout(() => {
          if (!this._active) return; // was skipped
          this._container.style.opacity = "0";
          this._container.style.transition = "opacity 0.5s ease";
          setTimeout(() => this._complete(), 500);
        }, 600);
      }
      barFill.style.width = `${current * 100}%`;
    }, 100);
  }

  // ─── Container Factory ────────────────────────────────────────────

  _createContainer() {
    // Remove any existing cutscene containers
    const existing = document.getElementById("cs-container");
    if (existing) existing.parentNode.removeChild(existing);

    const container = document.createElement("div");
    container.id = "cs-container";
    container.style.cssText = `
      position:fixed;top:0;left:0;width:100%;height:100%;
      z-index:500;pointer-events:auto;
    `;
    document.body.appendChild(container);
    return container;
  }
}

// ─── Scene Definitions ──────────────────────────────────────────────
// Pre-defined cutscene scripts for campaign node transitions.
// Maps node IDs → { from → to: scene }

export const CAMPAIGN_CUTSCENES = {
  // ─── ACT I TRANSITIONS ──────────────────────────────────────────
  "a1_wake→a1_breach": {
    type: "briefing",
    title: "BREACH AND CLEAR",
    subtitle: "ACT I — ASHES OF THE OLD WORLD",
    dialogue: [
      { speaker: "ghost", text: "Metro station's crawling with Dawn. I count at least a dozen signatures. Command says we push through or we don't push at all." },
      { speaker: "viper", text: "There's a service tunnel on the east side. Tight, dark, but it bypasses the main killbox." },
      { speaker: "doc", text: "We don't have time for the scenic route. Every minute we waste, the mole gets further away." },
      { speaker: "player", text: "Ghost, stack left. Viper, right. Doc, you're with me. Flash and clear — on my count." },
      { speaker: "narrator", text: "Intel suggests the mole's trail leads through the metro system. The Dawn has turned the tunnels into a fortress. Your squad moves into position. Three fingers. Two. One." },
    ],
    characters: {
      ghost: { name: "GHOST", title: "ASSAULT — IRON WOLVES", color: "#4a9eff", icon: "👻", rank: "SGT" },
      viper: { name: "VIPER", title: "RECON — IRON WOLVES", color: "#4caf7d", icon: "🐍", rank: "CPL" },
      doc: { name: "DOC", title: "MEDIC — IRON WOLVES", color: "#d4a844", icon: "💊", rank: "LT" },
      player: { name: "YOU", title: "TASK FORCE COMMANDER", color: "#ffffff", icon: "🎖️", rank: "CPT" },
      narrator: { name: "///", title: "BATTLEFIELD RELAY", color: "#5a6a7c", icon: "📡", rank: "SYS" },
    },
  },

  "a1_safehouse→a1_pursuit": {
    type: "briefing",
    title: "NIGHT PURSUIT",
    subtitle: "ACT I — ASHES OF THE OLD WORLD",
    dialogue: [
      { speaker: "ghost", text: "Got a hit. The mole's signal just pinged south — industrial district. They're moving fast, probably heading for extraction." },
      { speaker: "viper", text: "We've got company. Syndicate operatives are tracking the same signal. Three of them, professional, well-equipped." },
      { speaker: "doc", text: "Then it's a race. First one to the mole gets the answers." },
      { speaker: "player", text: "Then let's make sure we're faster. Viper, take point. Ghost, cover the rear. Nobody fires until I give the word." },
      { speaker: "narrator", text: "The chase leads through rain-slicked streets and abandoned factories. Someone is playing a very dangerous game — and they've been ahead of you the entire time." },
    ],
  },

  // ─── ACT II TRANSITIONS ──────────────────────────────────────────
  "a2_yard→a2_betrayal": {
    type: "dialogue",
    title: "THE BETRAYAL — ACT II",
    subtitle: "THE TRUTH COMES TO LIGHT",
    dialogue: [
      { speaker: "viper", text: "Good work in the control room. The data's solid. We've got their entire supply chain.", side: "left" },
      { speaker: "ghost", text: "Too solid. Look at the timestamps on these logs. Someone's been feeding the Dawn our positions — in real time.", side: "right" },
      { speaker: "viper", text: "That's impossible. The encryption on our net is military grade.", side: "left" },
      { speaker: "ghost", text: "Unless the mole is someone inside our net. Someone with access to everything.", side: "right" },
      { speaker: "viper", text: "...What are you saying?", side: "left" },
      { speaker: "ghost", text: "I'm saying the biometrics on this dead-drop message match yours.", side: "right" },
    ],
    characters: {
      viper: { name: "VIPER", title: "RECON — IRON WOLVES", color: "#4caf7d", icon: "🐍", rank: "CPL" },
      ghost: { name: "GHOST", title: "ASSAULT — IRON WOLVES", color: "#4a9eff", icon: "👻", rank: "SGT" },
    },
  },

  "a2_betrayal→a3_aftermath": {
    type: "transition",
    title: "SERPENT'S NEST — THE AFTERMATH",
    subtitle: "THE DAWN KNOWS EVERYTHING. YOU'VE BEEN COMPROMISED SINCE DAY ONE.",
    duration: 4000,
  },

  // ─── ACT III TRANSITIONS ──────────────────────────────────────────
  "a3_ridge_approach→a3_armor": {
    type: "action",
    title: "SHADOW RIDGE — ARMORED ASSAULT",
    subtitle: "TWO BRADLEYS. ONE CHANCE.",
    units: [
      { id: "player", label: "WOLF SQUAD", x: 100, y: 400, icon: "🔷", color: "#4a9eff" },
      { id: "enemy1", label: "BRADLEY-1", x: 600, y: 200, icon: "🔺", color: "#e0563a" },
      { id: "enemy2", label: "BRADLEY-2", x: 650, y: 350, icon: "🔺", color: "#e0563a" },
      { id: "infantry", label: "DAWN TROOPERS", x: 500, y: 300, icon: "🔴", color: "#e03a3a" },
    ],
    waypoints: [
      { unitId: "player", points: [[100, 400], [250, 350], [350, 300], [400, 280]], duration: 4000 },
      { unitId: "enemy1", points: [[600, 200], [550, 220], [500, 250]], duration: 3000 },
    ],
  },

  "a3_siege→a3_survival": {
    type: "briefing",
    title: "THE UPLINK — VICTORY",
    subtitle: "ACT III — DEATH OR SURVIVAL",
    dialogue: [
      { speaker: "ghost", text: "Uplink's secure. The ridge is ours. Colonel Hayes is on the line — wants to commend you personally." },
      { speaker: "doc", text: "Casualties are... manageable. We lost good people, but the Dawn lost more." },
      { speaker: "player", text: "Patch me through to command. We need to know what's next." },
      { speaker: "narrator", text: "The ridge falls silent. The battle is over. But as the dust settles, a new picture emerges — one that suggests the Dawn was never the real enemy." },
    ],
  },

  "a3_siege→a3_death": {
    type: "transition",
    title: "THE RIDGE IS LOST",
    subtitle: "SURVIVORS: NONE. THE UPLINK FALLS SILENT.",
    duration: 5000,
  },

  // ─── ACT IV TRANSITIONS ──────────────────────────────────────────
  "a3_survival→a4_debrief": {
    type: "transition",
    title: "GHOST PROTOCOL — ACT IV",
    subtitle: "THE MISSION CONTINUES. THE ENEMY EVOLVES.",
    duration: 3000,
  },

  "a4_safe_house→a4_bank_ext": {
    type: "briefing",
    title: "OPERATION: VAULT EXTRACTION",
    subtitle: "ACT IV — GHOST PROTOCOL",
    dialogue: [
      { speaker: "elena", text: "The bank is a fortress inside a fortress. Twenty-four guards, a vault door from the Cold War, and a prize that could end this whole damn war." },
      { speaker: "ghost", text: "What's the way in?" },
      { speaker: "elena", text: "Three options: Front door, but you'll die. Roof, but you'll need a fast rope. Sewer, but it's a one-way trip." },
      { speaker: "player", text: "We'll take the roof. Ghost, you're on point. Doc, secure the exfil. Let's go get Oracle." },
    ],
    characters: {
      elena: { name: "ELENA", title: "WOLF INTELLIGENCE — VERENTIA", color: "#a855f7", icon: "📖", rank: "CIV" },
      ghost: { name: "GHOST", title: "ASSAULT — IRON WOLVES", color: "#4a9eff", icon: "👻", rank: "SGT" },
      player: { name: "YOU", title: "TASK FORCE COMMANDER", color: "#ffffff", icon: "🎖️", rank: "CPT" },
    },
  },

  // ─── ACT V TRANSITIONS ──────────────────────────────────────────
  "a4_epilogue→a5_mobilize": {
    type: "transition",
    title: "CRIMSON DAWN — ACT V",
    subtitle: "THE DAWN'S STRONGHOLD AWAITS. FORT CASTELLUM WILL NOT FALL EASILY.",
    duration: 3000,
  },

  "a5_convoy→a5_desert_fort": {
    type: "action",
    title: "FORT CASTELLUM — ASSAULT APPROACH",
    subtitle: "THE DAWN'S MAIN FORCE WAITS BEHIND THESE WALLS",
    units: [
      { id: "player", label: "WOLF ARMOR", x: 80, y: 350, icon: "🔷", color: "#4a9eff" },
      { id: "tank1", label: "M1 ABRAMS", x: 120, y: 400, icon: "🟦", color: "#4a9eff" },
      { id: "tank2", label: "M1 ABRAMS", x: 150, y: 320, icon: "🟦", color: "#4a9eff" },
      { id: "fort", label: "FORT CASTELLUM", x: 700, y: 300, icon: "🏰", color: "#e0563a" },
      { id: "aa", label: "AA BATTERIES", x: 650, y: 200, icon: "🔺", color: "#e03a3a" },
      { id: "aa2", label: "AA BATTERIES", x: 680, y: 400, icon: "🔺", color: "#e03a3a" },
    ],
    waypoints: [
      { unitId: "player", points: [[80, 350], [200, 350], [350, 330], [450, 300]], duration: 5000 },
      { unitId: "tank1", points: [[120, 400], [220, 380], [350, 360], [450, 320]], duration: 5000 },
    ],
  },

  // ─── ACT VI TRANSITIONS ──────────────────────────────────────────
  "a5_epilogue→a6_jungle": {
    type: "transition",
    title: "THE WOLVES DEN — ACT VI",
    subtitle: "DEEP IN THE VERDE BASIN. FIRST LIGHT'S SECRETS AWAIT.",
    duration: 3000,
  },

  "a6_lab→a6_revelation": {
    type: "dialogue",
    title: "THE FIRST LIGHT — REVELATION",
    subtitle: "DIRECTOR VOSS SPEAKS",
    dialogue: [
      { speaker: "voss", text: "You've arrived. I was beginning to wonder if the Wolves were as effective as the files claimed.", side: "left" },
      { speaker: "player", text: "Who are you? What is First Light?", side: "right" },
      { speaker: "voss", text: "First Light has existed since the dawn of civilization. We are not a conspiracy — we are the hand that guides.", side: "left" },
      { speaker: "player", text: "You're behind the Dawn? The Syndicate? All of it?", side: "right" },
      { speaker: "voss", text: "Every war, every revolution, every leap forward — we were there. You can destroy this facility, kill me, burn every file. It changes nothing. There are others. There are always others.", side: "left" },
      { speaker: "player", text: "Then I'll find them. Every last one.", side: "right" },
      { speaker: "voss", text: "I hope you do. The truth is far worse than you imagine.", side: "left" },
    ],
    characters: {
      voss: { name: "DIR. VOSS", title: "FIRST LIGHT RESEARCH", color: "#e03a3a", icon: "👁️", rank: "DRC" },
      player: { name: "YOU", title: "TASK FORCE COMMANDER", color: "#ffffff", icon: "🎖️", rank: "CPT" },
    },
  },

  // ─── ACT VII-X TRANSITIONS ──────────────────────────────────────
  "a6_revelation→a7_frozen": {
    type: "transition",
    title: "FROZEN FRONT — ACT VII",
    subtitle: "THE ARCTIC AWAITS. FIRST LIGHT'S DEEPEST SECRETS LIE IN THE ICE.",
    duration: 3000,
  },

  "a7_heart→a8_city": {
    type: "transition",
    title: "SHADOW SYNDICATE — ACT VIII",
    subtitle: "THE CITY OF SPIRES. THE SYNDICATE'S THRONE.",
    duration: 3000,
  },

  "a8_power_core→a9_burn": {
    type: "transition",
    title: "HELLFIRE — ACT IX",
    subtitle: "THE VOLCANIC FORGE. WHERE FIRST LIGHT FORGES ITS WEAPONS.",
    duration: 3000,
  },

  "a9_escape→a10_hell": {
    type: "transition",
    title: "FINAL STAND — ACT X",
    subtitle: "THE SPEAR OF HEAVEN. THE ORBITAL WEAPON THAT COULD END HUMANITY.",
    duration: 4000,
  },

  // ─── ENDING TRANSITIONS ─────────────────────────────────────────
  "a10_orbital→a10_ending_survival": {
    type: "briefing",
    title: "THE SPEAR IS SILENT",
    subtitle: "ENDING: SURVIVAL",
    dialogue: [
      { speaker: "narrator", text: "The orbital module goes dark. The kinetic rods will not fall today. Ghost puts a hand on your shoulder. 'We did it.' Below, the Earth turns — wounded, bleeding, but alive. The war isn't over, but today, you chose survival. And sometimes, that's enough." },
      { speaker: "player", text: "Get me a line to command. Tell them the Spear is secure. Tell them... we're coming home." },
      { speaker: "narrator", text: "The helicopter lifts off from the mountain summit. Below, the world stretches out — fragile, broken, but surviving. The battle for humanity's future is far from over. But you've bought it time. And that is a victory worth dying for." },
    ],
  },

  "a10_orbital→a10_ending_pyrrhic": {
    type: "briefing",
    title: "THE SPEAR FALLS",
    subtitle: "ENDING: SCORCHED SKY",
    dialogue: [
      { speaker: "narrator", text: "The rods fire. The atmosphere ignites. Ghost is gone. Doc is gone. You stand alone at the edge of the module, watching the world burn below. The Spear of Heaven has fallen — and it has taken everything with it. But First Light is broken. The organization that has pulled the strings for centuries is finally, irrevocably, shattered." },
      { speaker: "player", text: "Was it worth it? The cost of victory?" },
      { speaker: "narrator", text: "There is no answer. Only the smoking ruins of a world that will never be the same. The price of freedom has never been higher. And no one will ever know what you sacrificed to pay it." },
    ],
  },

  "a10_orbital→a10_ending_death": {
    type: "transition",
    title: "THE FINAL SACRIFICE",
    subtitle: "ENDING: DEATH — ONE SOLDIER AGAINST THE TIDE",
    duration: 5000,
  },

  // ─── GENERIC LOADING SCREENS ─────────────────────────────────────
  "loading_act1": {
    type: "loading",
    title: "ASHES OF THE OLD WORLD",
    subtitle: "ACT I — THE CAPITAL BURNS",
    progress: 0,
    tips: [
      "The mole is closer than you think. Trust no one.",
      "Metro tunnels are dark and tight. Watch your corners.",
      "Your squad is your greatest weapon. Keep them alive.",
    ],
  },
  "loading_act2": {
    type: "loading",
    title: "SERPENT'S NEST",
    subtitle: "ACT II — THE REFINERY",
    progress: 0,
    tips: [
      "Industrial environments have lots of cover. Use it.",
      "Watch for patrol patterns. They cycle every 20 minutes.",
      "Fuel trucks make excellent distractions.",
    ],
  },
  "loading_act3": {
    type: "loading",
    title: "DEATH OR SURVIVAL",
    subtitle: "ACT III — SHADOW RIDGE",
    progress: 0,
    tips: [
      "Bradleys are tough. Use AT4s or C4 to take them down.",
      "The bunkers have interlocking fields of fire. Flank them.",
      "The uplink codes are your primary objective. Everything else is secondary.",
    ],
  },
  "loading_act4": {
    type: "loading",
    title: "GHOST PROTOCOL",
    subtitle: "ACT IV — VERENTIA",
    progress: 0,
    tips: [
      "Urban combat is fast and lethal. Move from cover to cover.",
      "The Syndicate uses encrypted comms. Jam them if you can.",
      "Oracle holds the key to everything. Protect her at all costs.",
    ],
  },
  "loading_act5": {
    type: "loading",
    title: "CRIMSON DAWN",
    subtitle: "ACT V — FORT CASTELLUM",
    progress: 0,
    tips: [
      "Desert warfare favors the defender. Use smoke to cross open ground.",
      "Anti-air batteries must be destroyed before air support can move in.",
      "General Korr is the Dawn's commander. Take him alive if possible.",
    ],
  },
  "loading_act6": {
    type: "loading",
    title: "THE WOLVES DEN",
    subtitle: "ACT VI — VERDE BASIN",
    progress: 0,
    tips: [
      "Jungle terrain limits visibility. Use thermal optics.",
      "First Light mercenaries are elite. Do not underestimate them.",
      "The research facility holds secrets that could change everything.",
    ],
  },
  "loading_act7": {
    type: "loading",
    title: "FROZEN FRONT",
    subtitle: "ACT VII — THE ARCTIC",
    progress: 0,
  },
  "loading_act8": {
    type: "loading",
    title: "SHADOW SYNDICATE",
    subtitle: "ACT VIII — THE CITY OF SPIRES",
    progress: 0,
  },
  "loading_act9": {
    type: "loading",
    title: "HELLFIRE",
    subtitle: "ACT IX — THE VOLCANIC FORGE",
    progress: 0,
  },
  "loading_act10": {
    type: "loading",
    title: "FINAL STAND",
    subtitle: "ACT X — THE SPEAR OF HEAVEN",
    progress: 0,
  },
};

/**
 * Get a cutscene scene definition for a given campaign transition.
 * @param {string} fromNode - Source node ID
 * @param {string} toNode - Destination node ID
 * @returns {object|null} Scene definition or null if no cutscene exists
 */
export function getCutsceneForTransition(fromNode, toNode) {
  if (!fromNode || !toNode) return null;

  // Try exact match first
  const key = `${fromNode}→${toNode}`;
  if (CAMPAIGN_CUTSCENES[key]) {
    return CAMPAIGN_CUTSCENES[key];
  }

  // Try loading screen for the destination node's act
  if (toNode.startsWith("a1_")) return CAMPAIGN_CUTSCENES["loading_act1"];
  if (toNode.startsWith("a2_")) return CAMPAIGN_CUTSCENES["loading_act2"];
  if (toNode.startsWith("a3_")) return CAMPAIGN_CUTSCENES["loading_act3"];
  if (toNode.startsWith("a4_")) return CAMPAIGN_CUTSCENES["loading_act4"];
  if (toNode.startsWith("a5_")) return CAMPAIGN_CUTSCENES["loading_act5"];
  if (toNode.startsWith("a6_")) return CAMPAIGN_CUTSCENES["loading_act6"];
  if (toNode.startsWith("a7_")) return CAMPAIGN_CUTSCENES["loading_act7"];
  if (toNode.startsWith("a8_")) return CAMPAIGN_CUTSCENES["loading_act8"];
  if (toNode.startsWith("a9_")) return CAMPAIGN_CUTSCENES["loading_act9"];
  if (toNode.startsWith("a10_")) return CAMPAIGN_CUTSCENES["loading_act10"];

  return null;
}
