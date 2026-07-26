// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — ADAPTIVE UI LAYOUT SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Fully customizable HUD layout editor:
//   — Drag HUD elements to any position
//   — Resize elements with handles
//   — Adjust opacity per element (0-100%)
//   — Toggle visibility per element
//   — Per-mode layouts (TPP vs FPP)
//   — Save/load from localStorage
//   — Reset to defaults
// ═════════════════════════════════════════════════════════════════════

export class UILayoutEditor {
  constructor(game) {
    this.game = game;
    this.active = false;       // edit mode toggle
    this.selectedElement = null;

    // ─── HUD Elements Registry ─────────────────────────────────
    // Each element can be repositioned, resized, opacity-adjusted
    this.elements = {
      minimap: {
        id: 'minimap', label: 'Minimap', defaultPosition: { x: -1, y: 1 }, // -1 = right, 1 = top
        defaultSize: 160, defaultOpacity: 1.0, visible: true, locked: false,
        type: 'minimap', dragAnchor: { x: 0, y: 0 },
      },
      healthBar: {
        id: 'healthBar', label: 'Health Bar', defaultPosition: { x: 1, y: -1 }, // 1 = left, -1 = bottom
        defaultSize: 220, defaultOpacity: 1.0, visible: true, locked: false,
        type: 'bar', dragAnchor: { x: 0, y: 0 },
      },
      weaponHUD: {
        id: 'weaponHUD', label: 'Weapon Info', defaultPosition: { x: 1, y: -1 },
        defaultSize: 280, defaultOpacity: 1.0, visible: true, locked: false,
        type: 'bar', dragAnchor: { x: 0, y: 0 },
      },
      killFeed: {
        id: 'killFeed', label: 'Kill Feed', defaultPosition: { x: -1, y: 0 }, // right side, middle
        defaultSize: 280, defaultOpacity: 0.9, visible: true, locked: false,
        type: 'feed', dragAnchor: { x: 0, y: 0 },
      },
      crosshair: {
        id: 'crosshair', label: 'Crosshair', defaultPosition: { x: 0, y: 0 }, // center
        defaultSize: 24, defaultOpacity: 1.0, visible: true, locked: true, // crosshair always center
        type: 'crosshair', dragAnchor: { x: 0, y: 0 },
      },
      scoreboard: {
        id: 'scoreboard', label: 'Scoreboard', defaultPosition: { x: 0, y: 0 },
        defaultSize: 520, defaultOpacity: 0.88, visible: true, locked: true,
        type: 'overlay', dragAnchor: { x: 0, y: 0 },
      },
      compass: {
        id: 'compass', label: 'Compass', defaultPosition: { x: 0, y: 1 }, // top center
        defaultSize: 320, defaultOpacity: 0.8, visible: true, locked: false,
        type: 'bar', dragAnchor: { x: 0, y: 0 },
      },
      killstreakHUD: {
        id: 'killstreakHUD', label: 'Killstreaks', defaultPosition: { x: 0, y: -1 }, // bottom center
        defaultSize: 200, defaultOpacity: 0.8, visible: true, locked: false,
        type: 'bar', dragAnchor: { x: 0, y: 0 },
      },
      encounterWarning: {
        id: 'encounterWarning', label: 'Boss Warning', defaultPosition: { x: 0, y: 0 }, // center
        defaultSize: 300, defaultOpacity: 1.0, visible: true, locked: false,
        type: 'overlay', dragAnchor: { x: 0, y: 0 },
      },
      damageFlash: {
        id: 'damageFlash', label: 'Damage Flash', defaultPosition: { x: 0, y: 0 },
        defaultSize: 100, defaultOpacity: 0.5, visible: true, locked: false,
        type: 'overlay', dragAnchor: { x: 0, y: 0 },
      },
      equipmentHUD: {
        id: 'equipmentHUD', label: 'Equipment', defaultPosition: { x: 1, y: 1 }, // left top
        defaultSize: 160, defaultOpacity: 0.8, visible: true, locked: false,
        type: 'bar', dragAnchor: { x: 0, y: 0 },
      },
      movementState: {
        id: 'movementState', label: 'Movement State', defaultPosition: { x: 1, y: -1 },
        defaultSize: 180, defaultOpacity: 0.6, visible: false, locked: false,
        type: 'text', dragAnchor: { x: 0, y: 0 },
      },
    };

    // ─── Current Positions (computed from anchors + canvas size) ──
    this.positions = {};
    this.sizes = {};
    this.opacities = {};
    this.visibility = {};

    // ─── Edit Mode State ──────────────────────────────────────
    this.dragging = null;
    this.dragOffset = { x: 0, y: 0 };
    this.resizing = null;
    this.resizeDir = null;
    this.editPanelOpen = false;
    this._bindKeys();

    // ─── Load saved layout ────────────────────────────────────
    this._loadFromStorage();
  }

  // ─── Initialize Positions ────────────────────────────────────────

  init(canvasWidth, canvasHeight) {
    const w = canvasWidth || window.innerWidth;
    const h = canvasHeight || window.innerHeight;

    for (const [id, el] of Object.entries(this.elements)) {
      // Load saved or use defaults
      const savedPos = this.positions[id];
      const savedSize = this.sizes[id];
      const savedOpacity = this.opacities[id];
      const savedVisible = this.visibility[id];

      if (savedPos) {
        // Convert anchor-based position to pixel position
        this.positions[id] = this._anchorToPixels(savedPos, el.defaultSize || el.defaultPosition?.[2] || 160, w, h);
      } else {
        this.positions[id] = this._anchorToPixels(el.defaultPosition, el.defaultSize || 160, w, h);
      }

      this.sizes[id] = savedSize || el.defaultSize || 160;
      this.opacities[id] = savedOpacity !== undefined ? savedOpacity : el.defaultOpacity;
      this.visibility[id] = savedVisible !== undefined ? savedVisible : el.visible;
    }
  }

  // ─── Anchor System ───────────────────────────────────────────────
  // Position is defined as { x: -1|0|1, y: -1|0|1 }
  //   x: -1 = right, 0 = center, 1 = left
  //   y: -1 = bottom, 0 = middle, 1 = top

  _anchorToPixels(anchor, size, w, h) {
    let x, y;
    switch (anchor?.x) {
      case -1: x = w - size - 12; break;
      case 0:  x = w / 2 - size / 2; break;
      case 1:  x = 12; break;
      default: x = w - size - 12;
    }
    switch (anchor?.y) {
      case -1: y = h - size - 12; break;
      case 0:  y = h / 2 - size / 2; break;
      case 1:  y = 12; break;
      default: y = 12;
    }
    return { x, y };
  }

  // ─── Toggle Edit Mode ────────────────────────────────────────────

  toggleEditMode() {
    this.active = !this.active;
    if (!this.active) {
      this.selectedElement = null;
      this.dragging = null;
      this.resizing = null;
      this._saveToStorage();
    }
  }

  // ─── Key Bindings ────────────────────────────────────────────────

  _bindKeys() {
    // Bound dynamically when edit mode is active
    this._onKey = (e) => {
      if (e.key === 'u' && e.ctrlKey) {
        this.toggleEditMode();
      }
    };
  }

  handleKeyDown(e) {
    if (e.ctrlKey && e.key === 'u') {
      e.preventDefault();
      this.toggleEditMode();
    }
    if (!this.active) return;

    // Arrow keys for nudging selected element
    if (this.selectedElement && this.positions[this.selectedElement]) {
      const step = e.shiftKey ? 10 : 1;
      switch (e.key) {
        case 'ArrowUp':    this.positions[this.selectedElement].y -= step; e.preventDefault(); break;
        case 'ArrowDown':  this.positions[this.selectedElement].y += step; e.preventDefault(); break;
        case 'ArrowLeft':  this.positions[this.selectedElement].x -= step; e.preventDefault(); break;
        case 'ArrowRight': this.positions[this.selectedElement].x += step; e.preventDefault(); break;
        case 'Delete':
        case 'Backspace':
          this.visibility[this.selectedElement] = !this.visibility[this.selectedElement];
          e.preventDefault();
          break;
      }
    }
  }

  handleMouseDown(e, canvasX, canvasY) {
    if (!this.active) return;

    // Check if clicking on an element
    for (const [id, pos] of Object.entries(this.positions)) {
      const size = this.sizes[id] || 160;
      if (canvasX >= pos.x && canvasX <= pos.x + size &&
          canvasY >= pos.y && canvasY <= pos.y + 30) {
        this.selectedElement = id;
        this.dragging = id;
        this.dragOffset = { x: canvasX - pos.x, y: canvasY - pos.y };
        return;
      }
    }
    this.selectedElement = null;
  }

  handleMouseMove(canvasX, canvasY) {
    if (!this.active || !this.dragging) return;
    const pos = this.positions[this.dragging];
    if (pos) {
      pos.x = canvasX - this.dragOffset.x;
      pos.y = canvasY - this.dragOffset.y;
    }
  }

  handleMouseUp() {
    this.dragging = null;
    this.resizing = null;
    if (this.active) this._saveToStorage();
  }

  // ─── Get Element Render Props ────────────────────────────────────

  getRenderProps(id) {
    const pos = this.positions[id];
    const size = this.sizes[id] || 160;
    const opacity = this.opacities[id] !== undefined ? this.opacities[id] : 1.0;
    const visible = this.visibility[id] !== undefined ? this.visibility[id] : true;
    const selected = this.selectedElement === id;

    return {
      x: pos?.x || 0,
      y: pos?.y || 0,
      width: size,
      opacity,
      visible,
      selected,
      isEditing: this.active,
    };
  }

  // ─── Per-Element Opacity / Size Setters ──────────────────────────

  setOpacity(id, opacity) {
    this.opacities[id] = Math.max(0.1, Math.min(1.0, opacity));
    this._saveToStorage();
  }

  setSize(id, size) {
    this.sizes[id] = Math.max(40, Math.min(600, size));
    this._saveToStorage();
  }

  toggleVisibility(id) {
    this.visibility[id] = !(this.visibility[id] !== false);
    this._saveToStorage();
  }

  // ─── Render Edit Mode UI ─────────────────────────────────────────

  renderEditUI(ctx, w, h) {
    if (!this.active) return;

    // Dark overlay
    ctx.fillStyle = 'rgba(0,0,0,0.3)';
    ctx.fillRect(0, 0, w, h);

    // Edit mode banner
    ctx.fillStyle = 'rgba(224,86,58,0.9)';
    ctx.font = 'bold 12px Orbitron, monospace';
    ctx.textAlign = 'center';
    ctx.fillText('🔧 UI LAYOUT EDITOR [Ctrl+U]', w / 2, 16);

    ctx.fillStyle = 'rgba(200,212,227,0.5)';
    ctx.font = '10px Share Tech Mono, monospace';
    ctx.fillText('Drag elements to reposition • Arrow keys to nudge • Delete to toggle visibility', w / 2, 30);

    // Draw element boundaries
    for (const [id, el] of Object.entries(this.elements)) {
      const props = this.getRenderProps(id);
      if (!props.visible) continue;

      const isSelected = this.selectedElement === id;

      // Bounding box
      ctx.strokeStyle = isSelected ? 'rgba(224,86,58,0.8)' : 'rgba(74,158,255,0.3)';
      ctx.lineWidth = isSelected ? 2 : 1;
      ctx.setLineDash(isSelected ? [] : [4, 4]);
      ctx.strokeRect(props.x - 2, props.y - 2, props.width + 4, 24);
      ctx.setLineDash([]);

      // Header bar
      ctx.fillStyle = isSelected ? 'rgba(224,86,58,0.15)' : 'rgba(74,158,255,0.08)';
      ctx.fillRect(props.x, props.y, props.width, 20);

      // Label
      ctx.fillStyle = isSelected ? '#ff8866' : 'rgba(200,212,227,0.6)';
      ctx.font = '8px Share Tech Mono, monospace';
      ctx.textAlign = 'left';
      ctx.fillText(`${el.label} [${Math.round(props.opacity * 100)}%]`, props.x + 4, props.y + 13);

      // Opacity slider (if selected)
      if (isSelected) {
        const sliderX = props.x + props.width - 100;
        const sliderY = props.y + 6;
        ctx.fillStyle = 'rgba(0,0,0,0.5)';
        ctx.fillRect(sliderX, sliderY, 90, 8);
        ctx.fillStyle = 'rgba(74,158,255,0.6)';
        ctx.fillRect(sliderX, sliderY, 90 * props.opacity, 8);
      }
    }

    // Instruction hint
    ctx.fillStyle = 'rgba(200,212,227,0.3)';
    ctx.font = '9px Share Tech Mono, monospace';
    ctx.textAlign = 'right';
    ctx.fillText('Ctrl+U to close editor', w - 12, h - 8);
  }

  // ─── Persistence ─────────────────────────────────────────────────

  _saveToStorage() {
    try {
      const data = {
        positions: this.positions,
        sizes: this.sizes,
        opacities: this.opacities,
        visibility: this.visibility,
      };
      localStorage.setItem('fc_ui_layout', JSON.stringify(data));
    } catch (e) { /* ignore */ }
  }

  _loadFromStorage() {
    try {
      const raw = localStorage.getItem('fc_ui_layout');
      if (raw) {
        const data = JSON.parse(raw);
        if (data.positions) this.positions = data.positions;
        if (data.sizes) this.sizes = data.sizes;
        if (data.opacities) this.opacities = data.opacities;
        if (data.visibility) this.visibility = data.visibility;
      }
    } catch (e) { /* ignore */ }
  }

  resetDefaults() {
    this.positions = {};
    this.sizes = {};
    this.opacities = {};
    this.visibility = {};
    localStorage.removeItem('fc_ui_layout');
    this.init(window.innerWidth, window.innerHeight);
  }
}
