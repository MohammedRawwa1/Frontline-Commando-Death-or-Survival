// Client-side validation mirroring the server's authoritative rules.
// The server always re-validates; this only gives players fast feedback.

export const FACTIONS = ["iron_wolves", "shadow_syndicate", "crimson_dawn", "unaligned"];
export const EVENT_TYPES = ["mission_complete", "loot_drop", "craft"];

const USERNAME_RE = /^[A-Za-z0-9_]{3,32}$/;

export function validUsername(username) {
  return typeof username === "string" && USERNAME_RE.test(username);
}

export function validPassword(password) {
  return typeof password === "string" && password.length >= 12 && password.length <= 128;
}

export function validFaction(faction) {
  return FACTIONS.includes(faction);
}

export function validProgression(eventType, xpClaimed) {
  return (
    EVENT_TYPES.includes(eventType) &&
    Number.isInteger(xpClaimed) &&
    xpClaimed >= 0 &&
    xpClaimed <= 10000
  );
}
