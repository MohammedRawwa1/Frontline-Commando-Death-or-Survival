/**
 * ════════════════════════════════════════════════════════════════════════
 * FRONTLINE COMMANDO — 4D IMMERSIVE UI ENGINE
 * ════════════════════════════════════════════════════════════════════════
 * Parallax depth layering, holographic overlay effects, tactical context
 * wheel (PUBG-style radial menu), fluid screen transitions, and dynamic
 * HUD element positioning.
 *
 * Usage:
 *   import { FourDEngine } from "./4d-engine.js";
 *   const d4 = new FourDEngine();
 *   d4.init();           // Start parallax tracking
 *   d4.showContextWheel(items);  // Show radial menu
 *
 * All depth layers use transform: translateZ() with will-change for GPU
 * acceleration, matching the .parallax-* CSS classes.
 * ════════════════════════════════════════════════════════════════════════
 */

export class FourDEngine {
  constructor() {
    this._initialized = false;
    this._mouseX = 0;
    this._mouseY = 0;
    this._centerX = 0;
    this._centerY = 0;
    this._layers = [];
    this._animFrame = null;
    this._contextWheelActive = false;
    this._contextWheelResolve = null;
    this._onContextWheel = null;

    // Bind methods
    this._onMouseMove = this._onMouseMove.bind(this);
    this._onResize = this._onResize.bind(this);
    this._tick = this._tick.bind(this);
  }

  // ─── Initialization ───────────────────────────────────────────────

  /**
   * Start the 4D engine. Call once after DOM is ready.
   * @param {Object} [opts]
   * @param {boolean} [opts.enableParallax=true] - Enable mouse-following depth layers
   * @param {boolean} [opts.enableHoloNoise=true] - Enable ambient HUD noise overlay
   * @param {Function} [opts.onContextWheel] - Called when context wheel item selected
   */
  init(opts = {}) {
    if (this._initialized) return;
    this._initialized = true;

    const {
      enableParallax = true,
      enableHoloNoise = true,
      onContextWheel = null,
    } = opts;

    this._onContextWheel = onContextWheel;

    this._centerX = window.innerWidth / 2;
    this._centerY = window.innerHeight / 2;

    window.addEventListener('mousemove', this._onMouseMove);
    window.addEventListener('resize', this._onResize);
    if (enableParallax) {
      this._startParallaxLoop();
    }

    if (enableHoloNoise) {
      this._addHoloNoiseOverlay();
    }
  }

  // ─── Parallax Depth Engine ────────────────────────────────────────

  /**
   * Register a DOM element as a parallax layer at a given depth.
   * @param {HTMLElement} el - Element to move
   * @param {number} depth - Depth factor (0=no parallax, 1=moderate, 2=strong)
   * @param {Object} [opts]
   * @param {number} [opts.rotationFactor=0] - Optional rotation effect (degrees)
   * @param {boolean} [opts.invertX=false] - Invert horizontal direction
   * @param {boolean} [opts.invertY=false] - Invert vertical direction
   */
  addLayer(el, depth, opts = {}) {
    if (!el) return;
    const { rotationFactor = 0, invertX = false, invertY = false } = opts;
    this._layers.push({
      el,
      depth: Math.max(0, Math.min(5, depth)),
      rotationFactor,
      invertX: invertX ? -1 : 1,
      invertY: invertY ? -1 : 1,
      x: 0,
      y: 0,
      rotX: 0,
      rotY: 0,
    });
    el.classList.add('parallax-layer');
  }

  /**
   * Remove a layer from parallax tracking.
   */
  removeLayer(el) {
    this._layers = this._layers.filter(l => l.el !== el);
    el?.classList.remove('parallax-layer');
  }

  _onMouseMove(e) {
    this._mouseX = e.clientX;
    this._mouseY = e.clientY;
  }

  _onResize() {
    this._centerX = window.innerWidth / 2;
    this._centerY = window.innerHeight / 2;
  }

  _startParallaxLoop() {
    const tick = () => {
      this._tick();
      this._animFrame = requestAnimationFrame(tick);
    };
    tick();
  }

  _tick() {
    if (this._layers.length === 0) return;

    const dx = this._mouseX - this._centerX;
    const dy = this._mouseY - this._centerY;
    const maxDist = Math.max(this._centerX, this._centerY);
    const normX = dx / maxDist;
    const normY = dy / maxDist;

    for (const layer of this._layers) {
      if (!layer.el) continue;

      // Compute target positions
      const strength = layer.depth * 6;
      const targetX = normX * strength * layer.invertX;
      const targetY = normY * strength * layer.invertY;

      // Smooth interpolation for fluid feel
      layer.x += (targetX - layer.x) * 0.08;
      layer.y += (targetY - layer.y) * 0.08;

      // Rotation
      const rotStrength = layer.rotationFactor * 0.3;
      const targetRotX = -normY * rotStrength;
      const targetRotY = normX * rotStrength;
      layer.rotX += (targetRotX - layer.rotX) * 0.08;
      layer.rotY += (targetRotY - layer.rotY) * 0.08;

      // Apply transform with perspective
      const perspective = 800 + layer.depth * 200;
      layer.el.style.transform = `
        perspective(${perspective}px)
        translateX(${layer.x}px)
        translateY(${layer.y}px)
        rotateX(${layer.rotX}deg)
        rotateY(${layer.rotY}deg)
      `;
    }
  }

  // ─── Holographic Noise Overlay ────────────────────────────────────

  _addHoloNoiseOverlay() {
    if (document.querySelector('.hud-noise-overlay')) return;
    const div = document.createElement('div');
    div.className = 'hud-noise-overlay';
    document.body.appendChild(div);
  }

  // ─── Context Wheel (PUBG-style Radial Menu) ───────────────────────

  /**
   * Show the tactical context wheel with the given items.
   * Returns a Promise that resolves with the selected item key.
   *
   * @param {Array<{key: string, label: string, icon: string}>} items
   * @returns {Promise<string|null>}
   *
   * Example:
   *   const sel = await d4.showContextWheel([
   *     { key: 'heal', label: 'HEAL', icon: '💊' },
   *     { key: 'reload', label: 'RELOAD', icon: '🔄' },
   *   ]);
   */
  showContextWheel(items) {
    if (this._contextWheelActive) return Promise.resolve(null);

    return new Promise((resolve) => {
      this._contextWheelActive = true;
      this._contextWheelResolve = resolve;

      // Create or get overlay
      let overlay = document.getElementById('context-wheel-overlay');
      if (!overlay) {
        overlay = document.createElement('div');
        overlay.id = 'context-wheel-overlay';
        overlay.className = 'context-wheel-overlay';
        document.body.appendChild(overlay);
      }

      // Build wheel content
      const wheel = document.createElement('div');
      wheel.className = 'context-wheel';

      // Ring
      const ring = document.createElement('div');
      ring.className = 'wheel-ring';
      wheel.appendChild(ring);

      // Center
      const center = document.createElement('div');
      center.className = 'wheel-center';
      wheel.appendChild(center);

      // Segments
      const numItems = items.length;
      const angleStep = (2 * Math.PI) / numItems;
      const radius = 110;

      items.forEach((item, i) => {
        const angle = angleStep * i - Math.PI / 2; // start from top
        const seg = document.createElement('div');
        seg.className = 'wheel-segment';
        seg.dataset.key = item.key;

      const segX = radius * Math.cos(angle);
      const segY = radius * Math.sin(angle);
      const halfSeg = seg.offsetWidth / 2 || 32;

      seg.style.left = `calc(50% + ${segX}px - ${halfSeg}px)`;
      seg.style.top = `calc(50% + ${segY}px - ${halfSeg}px)`;

        seg.innerHTML = `
          <span class="seg-icon">${item.icon || '●'}</span>
          <span>${item.label || item.key}</span>
        `;

        seg.addEventListener('click', () => this._dismissContextWheel(item.key));
        seg.addEventListener('mouseenter', () => {
          seg.style.background = 'rgba(74,158,255,0.2)';
          seg.style.borderColor = 'rgba(74,158,255,0.4)';
          seg.style.transform = 'scale(1.15)';
        });
        seg.addEventListener('mouseleave', () => {
          seg.style.background = '';
          seg.style.borderColor = '';
          seg.style.transform = '';
        });

        wheel.appendChild(seg);
      });

      overlay.innerHTML = '';
      overlay.appendChild(wheel);
      overlay.classList.add('active');

      // Dismiss on click outside
      overlay.addEventListener('click', (e) => {
        if (e.target === overlay) {
          this._dismissContextWheel(null);
        }
      });

      // Dismiss on Esc
      this._contextWheelEscHandler = (e) => {
        if (e.key === 'Escape') {
          this._dismissContextWheel(null);
        }
      };
      window.addEventListener('keydown', this._contextWheelEscHandler);
    });
  }

  _dismissContextWheel(selectedKey) {
    if (!this._contextWheelActive) return;

    const overlay = document.getElementById('context-wheel-overlay');
    if (overlay) {
      overlay.classList.remove('active');
      overlay.innerHTML = '';
    }

    if (this._contextWheelEscHandler) {
      window.removeEventListener('keydown', this._contextWheelEscHandler);
      this._contextWheelEscHandler = null;
    }

    this._contextWheelActive = false;

    if (this._contextWheelResolve) {
      this._contextWheelResolve(selectedKey);
      this._contextWheelResolve = null;
    }

    if (this._onContextWheel && selectedKey) {
      this._onContextWheel(selectedKey);
    }
  }

  // ─── Fluid Transitions ────────────────────────────────────────────

  /**
   * Apply a tactical fade transition to an element.
   * @param {HTMLElement} el
   * @param {'in'|'out'} direction
   * @param {number} [duration=350]
   * @returns {Promise} Resolves when animation completes
   */
  tacticalTransition(el, direction, duration = 350) {
    return new Promise((resolve) => {
      if (!el) { resolve(); return; }

      const cls = direction === 'in' ? 'tactical-transition-in' : 'tactical-transition-out';
      el.classList.remove('tactical-transition-in', 'tactical-transition-out');
      el.classList.add(cls);

      const handler = () => {
        el.removeEventListener('animationend', handler);
        el.classList.remove(cls);
        resolve();
      };
      el.addEventListener('animationend', handler);

      // Fallback timeout
      setTimeout(() => {
        el.removeEventListener('animationend', handler);
        el.classList.remove(cls);
        resolve();
      }, duration + 50);
    });
  }

  // ─── Dynamic HUD Positioning ──────────────────────────────────────

  /**
   * Smart position a HUD element to avoid overlap with other elements.
   * Uses a simple repulsion algorithm.
   *
   * @param {HTMLElement} el
   * @param {{x: number, y: number}} desired - Desired position (0-1 normalized)
   * @param {Array<{x: number, y: number, w: number, h: number}>} obstacles
   */
  positionHUD(el, desired, obstacles = []) {
    if (!el) return;

    let x = desired.x * window.innerWidth;
    let y = desired.y * window.innerHeight;
    const w = el.offsetWidth || 100;
    const h = el.offsetHeight || 30;

    // Simple repulsion from obstacles
    for (const obs of obstacles) {
      const ox = obs.x * window.innerWidth;
      const oy = obs.y * window.innerHeight;
      const ow = obs.w;
      const oh = obs.h;

      // Check overlap
      if (x < ox + ow && x + w > ox && y < oy + oh && y + h > oy) {
        // Push right or down
        if (ox + ow < window.innerWidth - x - w) {
          x = ox + ow + 8;
        } else {
          y = oy + oh + 8;
        }
      }
    }

    el.style.left = `${Math.max(0, Math.min(window.innerWidth - w, x))}px`;
    el.style.top = `${Math.max(0, Math.min(window.innerHeight - h, y))}px`;
  }

  // ─── Cleanup ──────────────────────────────────────────────────────

  destroy() {
    this._initialized = false;
    window.removeEventListener('mousemove', this._onMouseMove);
    window.removeEventListener('resize', this._onResize);

    if (this._animFrame) {
      cancelAnimationFrame(this._animFrame);
      this._animFrame = null;
    }

    this._layers = [];

    const noise = document.querySelector('.hud-noise-overlay');
    if (noise) noise.remove();

    const wheel = document.getElementById('context-wheel-overlay');
    if (wheel) wheel.remove();
  }
}
