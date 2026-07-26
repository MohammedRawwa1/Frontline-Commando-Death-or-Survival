import { test } from "node:test";
import assert from "node:assert/strict";
import {
  validFaction,
  validPassword,
  validProgression,
  validUsername,
} from "../js/validation.js";

test("username rules mirror the server", () => {
  assert.ok(validUsername("wolf_leader"));
  assert.ok(!validUsername("ab"));                 // too short
  assert.ok(!validUsername("a".repeat(33)));       // too long
  assert.ok(!validUsername("bad name!"));          // illegal chars
  assert.ok(!validUsername("drop';--"));           // injection attempt
});

test("password rules mirror the server", () => {
  assert.ok(validPassword("a-very-strong-passphrase"));
  assert.ok(!validPassword("short"));
  assert.ok(!validPassword("x".repeat(129)));
});

test("faction whitelist", () => {
  assert.ok(validFaction("iron_wolves"));
  assert.ok(!validFaction("fifth_column"));
});

test("progression bounds mirror the server schema", () => {
  assert.ok(validProgression("mission_complete", 400));
  assert.ok(!validProgression("mission_complete", -1));
  assert.ok(!validProgression("mission_complete", 999999));
  assert.ok(!validProgression("mission_complete", 4.5));  // non-integer
  assert.ok(!validProgression("exfiltrate_db", 10));      // unknown event
});
