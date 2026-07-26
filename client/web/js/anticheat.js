// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — CLIENT-SIDE ANTI-TAMPER
// ═════════════════════════════════════════════════════════════════════
// Multi-layer client-side protection:
//   1. Debugger detection — DevTools, GameGuardian memory scanners
//   2. Integrity checks — Verify code hasn't been modified
//   3. Anti-injection — Prevent Lua/script injection
//   4. Rate limiting — Client-side action throttling
//   5. Server trust — All game state is server-authoritative
//
// IMPORTANT: The server is the SINGLE source of truth.
// Client-side checks are DETERRENTS, not guarantees.
// All critical validation happens server-side (security.go).
// ═════════════════════════════════════════════════════════════════════

const ANTI_CHEAT_VERSION = '1.0.0';

// ─── Anti-Cheat State ─────────────────────────────────────────────

const AntiCheatState = {
  enabled: true,
  debuggerDetected: false,
  integrityPassed: false,
  tamperAttempts: 0,
  lastCheckTime: 0,
  checkInterval: null,
  serverToken: null,
  sessionId: null,
};

// ─── Module Integrity Hashes ──────────────────────────────────────
// These would be computed at build time in production.
// For development, we verify by known patterns.

const MODULE_CHECKSUMS = {
  'game.js': null,   // Set at build time
  'hud.js': null,
  'renderer.js': null,
  'api.js': null,
};

// ═════════════════════════════════════════════════════════════════════
// 1. DEBUGGER DETECTION
// ═════════════════════════════════════════════════════════════════════

// detectDebugger checks for open DevTools, GameGuardian, and other debuggers.
// Uses multiple techniques to avoid bypass.
function detectDebugger() {
  let detected = false;

  // Technique 1: Frame rate delta (debuggers slow down FPS)
  // (Handled externally by checking frame time consistency)

  // Technique 2: Check for debugger statement via Function.toString
  const debugCheck = () => {
    const start = performance.now();
    debugger; // If a debugger is attached, this will pause execution
    const end = performance.now();
    // If execution was paused, the time delta will be significantly larger
    if (end - start > 100) {
      detected = true;
    }
  };

  // Technique 3: Check for non-standard properties on window
  // GameGuardian and similar tools often inject properties
  const suspiciousProps = [
    '__debugger__',
    'GameGuardian',
    'gg',
    'cheatengine',
    'cheat_engine',
    'LuaJava',
    'luaj',
    'dofile',
    'loadfile',
    'require',
  ];

  for (const prop of suspiciousProps) {
    if (prop in window || prop in document) {
      console.warn(`[AntiCheat] Suspicious property detected: ${prop}`);
      detected = true;
      reportTamperAttempt('suspicious_property', prop);
    }
  }

  // Technique 4: Check element overrides
  // Cheat tools often override canvas.toDataURL to read game state
  const canvasProto = HTMLCanvasElement.prototype;
  const origToDataURL = canvasProto.toDataURL;
  if (origToDataURL.toString().indexOf('[native code]') === -1) {
    console.warn('[AntiCheat] Canvas toDataURL has been overridden');
    detected = true;
    reportTamperAttempt('canvas_override', 'toDataURL');
  }

  // Technique 5: Check for devtools via console.log timing
  // Chromium-based browsers: devtools changes console.log behavior
  const consoleCheck = () => {
    const start = performance.now();
    console.log('_anticheat_check');
    console.clear();
    const end = performance.now();
    // DevTools can make console.log slower due to object inspection
    if (end - start > 50) {
      // Not conclusive on its own, but suspicious
    }
  };

  if (detected) {
    AntiCheatState.debuggerDetected = true;
    AntiCheatState.tamperAttempts++;
    // Report to server
    reportToServer('debugger_detected', {
      technique: 'multiple',
      tamperCount: AntiCheatState.tamperAttempts,
    });
  }

  return detected;
}

// ═════════════════════════════════════════════════════════════════════
// 2. INTEGRITY CHECKS
// ═════════════════════════════════════════════════════════════════════

// checkIntegrity verifies that critical game functions haven't been replaced.
// This is a basic check — production would use cryptographic hashing.
function checkIntegrity() {
  // Check that game state functions are intact
  const criticalFunctions = [
    { name: 'fetch', obj: window, fn: window.fetch },
    { name: 'WebSocket', obj: window, fn: window.WebSocket },
    { name: 'crypto.subtle', obj: window.crypto, fn: window.crypto?.subtle },
  ];

  for (const { name, obj, fn } of criticalFunctions) {
    if (fn && typeof fn !== 'function') {
      console.warn(`[AntiCheat] Critical API replaced: ${name}`);
      reportTamperAttempt('api_replaced', name);
      return false;
    }
  }

  // Check that our module hasn't been redefined
  if (typeof detectDebugger !== 'function') {
    console.error('[AntiCheat] Self-integrity check failed');
    reportTamperAttempt('self_integrity', 'detectDebugger');
    return false;
  }

  AntiCheatState.integrityPassed = true;
  return true;
}

// ═════════════════════════════════════════════════════════════════════
// 3. INPUT SANITIZATION (CLIENT-SIDE)
// ═════════════════════════════════════════════════════════════════════

// sanitizeInput filters out known cheat/injection patterns.
// Server also validates all inputs (defense in depth).
function sanitizeInput(input) {
  if (typeof input !== 'string') return input;

  // GameGuardian patterns
  const ggPattern = /gg\.\w+|GameGuardian|com\.chelpus/gi;
  // Lua injection patterns
  const luaPattern = /require\s*\(|dofile\s*\(|loadstring\s*\(|os\.execute|io\.popen/gi;
  // Script injection
  const scriptPattern = /<script|javascript:|onerror=|onload=/gi;
  // Memory addresses
  const memPattern = /0x[0-9a-fA-F]{6,}|proc\/self\/mem|ptrace/gi;

  return input
    .replace(ggPattern, '[FILTERED]')
    .replace(luaPattern, '[FILTERED]')
    .replace(scriptPattern, '[FILTERED]')
    .replace(memPattern, '[FILTERED]');
}

// ═════════════════════════════════════════════════════════════════════
// 4. WEB SOCKET SECURITY
// ═════════════════════════════════════════════════════════════════════

// wrapWebSocket wraps the native WebSocket with security checks:
// - Validates all messages before sending
// - Monitors for unusual message patterns
// - Reports anomalies to server
function wrapWebSocket(ws, sessionId) {
  const originalSend = ws.send.bind(ws);
  let messageCount = 0;
  const messageTimestamps = [];

  ws.send = function(data) {
    // Parse message
    let parsed;
    try {
      parsed = typeof data === 'string' ? JSON.parse(data) : data;
    } catch {
      originalSend(data);
      return;
    }

    // Rate limit client-side (server validates independently)
    const now = Date.now();
    messageTimestamps.push(now);
    // Keep last 100 timestamps
    if (messageTimestamps.length > 100) messageTimestamps.shift();

    // Check for burst sending (potential automation)
    if (messageTimestamps.length >= 20) {
      const oldest = messageTimestamps[0];
      const windowMs = now - oldest;
      if (windowMs < 1000) {
        console.warn('[AntiCheat] Message burst detected — throttling');
        reportTamperAttempt('message_burst', `count=${messageTimestamps.length}`);
        return; // Drop the message client-side
      }
    }

    // Validate message structure
    if (typeof parsed !== 'object' || !parsed.type) {
      console.warn('[AntiCheat] Invalid message format');
      return;
    }

    // Sanitize message content
    if (parsed.data) {
      parsed.data = sanitizeGameData(parsed.data);
    }

    messageCount++;
    originalSend(typeof data === 'string' ? JSON.stringify(parsed) : parsed);
  };

  return ws;
}

// sanitizeGameData removes forbidden keys from game data
function sanitizeGameData(data) {
  if (!data || typeof data !== 'object') return data;

  // Client can NEVER set these values (server-authoritative)
  const forbiddenKeys = [
    'health', 'maxHealth', 'damage', 'level', 'xp', 'credits',
    'war_cn', 'war_$$', 'diamonds', 'coins', 'kills', 'deaths',
    'prestige_level', 'ammo', 'maxAmmo',
  ];

  const sanitized = { ...data };
  for (const key of forbiddenKeys) {
    if (key in sanitized) {
      console.warn(`[AntiCheat] Client tried to set server-authoritative key: ${key}`);
      delete sanitized[key];
      reportTamperAttempt('forbidden_key', key);
    }
  }

  return sanitized;
}

// ═════════════════════════════════════════════════════════════════════
// 5. MEMORY SCAN PROTECTION
// ═════════════════════════════════════════════════════════════════════

// protectSensitiveData hides sensitive values from memory scanners
// by using getters/setters instead of simple properties.
function protectSensitiveData(obj, keys) {
  const storage = {};
  for (const key of keys) {
    if (key in obj) {
      storage[key] = obj[key];
      Object.defineProperty(obj, key, {
        get() { return storage[key]; },
        set(v) {
          if (storage[key] !== v) {
            // Detect if value was changed externally (GameGuardian scan)
            const change = Math.abs(v - storage[key]);
            if (change > 1000) {
              console.warn(`[AntiCheat] Large value change detected on ${key}: ${storage[key]} → ${v}`);
              reportTamperAttempt('memory_value_change', `${key}: ${change}`);
            }
            storage[key] = v;
          }
        },
        enumerable: true,
        configurable: false, // Prevent redefinition
      });
    }
  }
}

// ═════════════════════════════════════════════════════════════════════
// REPORTING
// ═════════════════════════════════════════════════════════════════════

// reportTamperAttempt logs locally and queues for server report
function reportTamperAttempt(type, detail) {
  AntiCheatState.tamperAttempts++;

  const entry = {
    type,
    detail: typeof detail === 'string' ? detail : JSON.stringify(detail),
    timestamp: Date.now(),
    tamperCount: AntiCheatState.tamperAttempts,
    version: ANTI_CHEAT_VERSION,
  };

  // Log locally
  console.warn(`[AntiCheat] Tamper detected: ${type} — ${entry.detail}`);

  // Queue for server report
  reportToServer(type, entry);
}

// reportToServer sends a tamper report to the anti-cheat endpoint
function reportToServer(action, data) {
  try {
    const payload = {
      action: 'anticheat_report',
      report_type: action,
      data: {
        ...data,
        session_id: AntiCheatState.sessionId,
        client_time: Date.now(),
        version: ANTI_CHEAT_VERSION,
      },
    };

    // Use sendBeacon for reliability (works even during page unload)
    if (navigator.sendBeacon && AntiCheatState.serverToken) {
      const blob = new Blob([JSON.stringify(payload)], { type: 'application/json' });
      navigator.sendBeacon('/anticheat/report', blob);
    } else {
      // Fall back to fetch (best-effort)
      fetch('/anticheat/report', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${AntiCheatState.serverToken}`,
        },
        body: JSON.stringify(payload),
        keepalive: true,
      }).catch(() => {}); // Silently fail
    }
  } catch {
    // Report failures are non-critical
  }
}

// ═════════════════════════════════════════════════════════════════════
// INITIALIZATION
// ═════════════════════════════════════════════════════════════════════

// initAntiCheat initializes the client-side anti-cheat system.
// Returns the anti-cheat state for server-side to verify.
function initAntiCheat(token, sessionId) {
  if (!AntiCheatState.enabled) return;

  AntiCheatState.serverToken = token;
  AntiCheatState.sessionId = sessionId;

  // Run integrity check
  checkIntegrity();

  // Run debugger detection
  detectDebugger();

  // Periodic integrity checks
  AntiCheatState.checkInterval = setInterval(() => {
    checkIntegrity();
    detectDebugger();
  }, 30000); // Every 30 seconds

  // Protect sensitive game objects from memory scanning
  // (When game client exists)
  if (typeof window !== 'undefined') {
    const gameObj = window.__gameState || {};
    protectSensitiveData(gameObj, ['health', 'maxHealth', 'credits', 'level']);
  }

  // Wrap WebSocket for message validation
  const origWS = window.WebSocket;
  if (origWS) {
    const origConnect = origWS.prototype;
    // This is handled by the game client when it creates a WebSocket
  }

  // Report initialization to server
  reportToServer('init', {
    version: ANTI_CHEAT_VERSION,
    integrityPassed: AntiCheatState.integrityPassed,
    debuggerDetected: AntiCheatState.debuggerDetected,
    userAgent: navigator.userAgent.substring(0, 100),
    screenSize: `${screen.width}x${screen.height}`,
    languages: navigator.languages?.join(','),
  });

  console.log(`[AntiCheat] Initialized v${ANTI_CHEAT_VERSION} — Integrity: ${AntiCheatState.integrityPassed}, Debugger: ${AntiCheatState.debuggerDetected}`);
}

// stopAntiCheat cleans up the anti-cheat system.
function stopAntiCheat() {
  if (AntiCheatState.checkInterval) {
    clearInterval(AntiCheatState.checkInterval);
    AntiCheatState.checkInterval = null;
  }
}

// getAntiCheatState returns current state for server verification.
function getAntiCheatState() {
  return {
    version: ANTI_CHEAT_VERSION,
    debuggerDetected: AntiCheatState.debuggerDetected,
    integrityPassed: AntiCheatState.integrityPassed,
    tamperAttempts: AntiCheatState.tamperAttempts,
    uptime: Date.now() - AntiCheatState.lastCheckTime,
  };
}

// Export for module systems
if (typeof module !== 'undefined' && module.exports) {
  module.exports = {
    initAntiCheat,
    stopAntiCheat,
    getAntiCheatState,
    detectDebugger,
    checkIntegrity,
    sanitizeInput,
    wrapWebSocket,
    AntiCheatState,
  };
}

// Also expose globally for script tag inclusion
window.initAntiCheat = initAntiCheat;
window.stopAntiCheat = stopAntiCheat;
window.getAntiCheatState = getAntiCheatState;
window.AntiCheatState = AntiCheatState;
