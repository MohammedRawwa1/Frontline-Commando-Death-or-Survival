/**
 * FRONTLINE COMMANDO — ENHANCED PARTICLE BACKGROUND
 *
 * Three-layer animated background:
 *   1. Starfield — distant, slow-moving background stars
 *   2. War Particles — tactical data fragments that float across the screen
 *   3. Terminal Rain — subtle matrix-style code rain on the left/right edges
 *
 * All layers are pure canvas, zero DOM overhead.
 */

(function () {
  "use strict";

  const canvas = document.getElementById("bg-canvas");
  if (!canvas) return;

  const ctx = canvas.getContext("2d");
  let W, H;

  function resize() {
    W = canvas.width = window.innerWidth;
    H = canvas.height = window.innerHeight;
  }
  window.addEventListener("resize", resize);
  resize();

  // ─── Layer 1: Starfield ──────────────────────────────────────────

  const STAR_COUNT = 300;
  const stars = Array.from({ length: STAR_COUNT }, () => ({
    x: Math.random() * W,
    y: Math.random() * H,
    r: Math.random() * 1.5 + 0.3,
    speed: Math.random() * 0.3 + 0.05,
    alpha: Math.random() * 0.6 + 0.2,
    twinkleSpeed: Math.random() * 0.02 + 0.005,
    twinkleOffset: Math.random() * Math.PI * 2,
  }));

  // ─── Layer 2: War Particles (tactical data fragments) ─────────────

  const WAR_PARTICLE_COUNT = 60;
  const warParticles = Array.from({ length: WAR_PARTICLE_COUNT }, () => ({
    x: Math.random() * W,
    y: Math.random() * H,
    vx: (Math.random() - 0.5) * 0.4,
    vy: (Math.random() - 0.5) * 0.4 - 0.2, // slight upward drift
    size: Math.random() * 2 + 1,
    alpha: Math.random() * 0.3 + 0.1,
    life: Math.random() * 300 + 100,
    maxLife: Math.random() * 300 + 100,
    shape: Math.random() > 0.5 ? "dot" : "line",
  }));

  // ─── Layer 3: Terminal Rain ──────────────────────────────────────

  const RAIN_COUNT = 40;
  const rainDrops = Array.from({ length: RAIN_COUNT }, () => ({
    x: Math.random() < 0.5
      ? Math.random() * 80 // left edge
      : W - Math.random() * 80, // right edge
    y: Math.random() * H,
    speed: Math.random() * 2 + 1.5,
    length: Math.random() * 12 + 6,
    alpha: Math.random() * 0.12 + 0.04,
    char: String.fromCharCode(0x30a0 + Math.floor(Math.random() * 96)),
  }));

  // ─── Draw Frame ─────────────────────────────────────────────────

  let frame = 0;

  function draw() {
    frame++;
    ctx.clearRect(0, 0, W, H);

    // --- Layer 1: Stars ---
    for (const s of stars) {
      s.y += s.speed;
      if (s.y > H) { s.y = 0; s.x = Math.random() * W; }

      const twinkle =
        s.alpha *
        (0.6 + 0.4 * Math.sin(frame * s.twinkleSpeed + s.twinkleOffset));

      ctx.beginPath();
      ctx.arc(s.x, s.y, s.r, 0, Math.PI * 2);
      ctx.fillStyle = `rgba(200, 220, 255, ${twinkle})`;
      ctx.fill();
    }

    // --- Layer 2: War Particles ---
    for (const p of warParticles) {
      p.x += p.vx;
      p.y += p.vy;
      p.life--;

      // Wrap around
      if (p.x < -20) p.x = W + 20;
      if (p.x > W + 20) p.x = -20;
      if (p.y < -20) p.y = H + 20;
      if (p.y > H + 20) p.y = -20;

      if (p.life <= 0) {
        p.x = Math.random() * W;
        p.y = H + 10;
        p.life = p.maxLife;
      }

      const fadeAlpha =
        p.alpha * Math.min(1, p.life / 50);

      if (p.shape === "dot") {
        ctx.beginPath();
        ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
        ctx.fillStyle = `rgba(74, 158, 255, ${fadeAlpha * 0.6})`;
        ctx.fill();
      } else {
        // Tiny line fragment (like a data packet)
        ctx.beginPath();
        ctx.moveTo(p.x, p.y);
        ctx.lineTo(p.x + p.vx * 8, p.y + p.vy * 8);
        ctx.strokeStyle = `rgba(224, 86, 58, ${fadeAlpha * 0.5})`;
        ctx.lineWidth = 0.8;
        ctx.stroke();
      }
    }

    // --- Layer 3: Terminal Rain ---
    for (const r of rainDrops) {
      r.y += r.speed;
      if (r.y > H) { r.y = 0; r.char = String.fromCharCode(0x30a0 + Math.floor(Math.random() * 96)); }

      // Use a small luminance shift per character
      ctx.font = `${r.length}px "Share Tech Mono", monospace`;
      ctx.fillStyle = `rgba(74, 158, 255, ${r.alpha})`;
      ctx.fillText(r.char, r.x, r.y);
    }

    requestAnimationFrame(draw);
  }

  // Handle visibility change — pause/resume
  let running = true;

  document.addEventListener("visibilitychange", () => {
    if (document.hidden) {
      running = false;
    } else if (!running) {
      running = true;
      draw();
    }
  });

  draw();
})();
