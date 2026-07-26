import { test } from "node:test";
import assert from "node:assert/strict";
import { ApiClient, ApiError } from "../js/api.js";

function fakeFetch(routes) {
  const calls = [];
  const impl = async (url, options) => {
    calls.push({ url, options });
    const route = routes[url] || { status: 404, body: { detail: "not found" } };
    return {
      ok: route.status < 400,
      status: route.status,
      json: async () => route.body,
    };
  };
  impl.calls = calls;
  return impl;
}

test("login stores token and sends it on later requests", async () => {
  const fetchImpl = fakeFetch({
    "https://api.test/auth/token": { status: 200, body: { access_token: "tok123" } },
    "https://api.test/players/me": {
      status: 200,
      body: { username: "wolf_leader", faction: "iron_wolves", level: 1, xp: 0 },
    },
  });
  const api = new ApiClient("https://api.test", fetchImpl);

  await api.login("wolf_leader", "a-very-strong-passphrase");
  assert.equal(api.token, "tok123");

  const me = await api.me();
  assert.equal(me.username, "wolf_leader");
  const lastCall = fetchImpl.calls.at(-1);
  assert.equal(lastCall.options.headers["Authorization"], "Bearer tok123");
});

test("login uses form encoding, not JSON", async () => {
  const fetchImpl = fakeFetch({
    "https://api.test/auth/token": { status: 200, body: { access_token: "t" } },
  });
  const api = new ApiClient("https://api.test", fetchImpl);
  await api.login("user_one", "a-very-strong-passphrase");
  const call = fetchImpl.calls[0];
  assert.equal(call.options.headers["Content-Type"], "application/x-www-form-urlencoded");
});

test("api errors surface status and detail", async () => {
  const fetchImpl = fakeFetch({
    "https://api.test/auth/token": { status: 401, body: { detail: "invalid credentials" } },
  });
  const api = new ApiClient("https://api.test", fetchImpl);
  await assert.rejects(
    () => api.login("ghost", "a-very-strong-passphrase"),
    (err) => err instanceof ApiError && err.status === 401 && err.message === "invalid credentials",
  );
});

test("logout drops the token", async () => {
  const fetchImpl = fakeFetch({
    "https://api.test/auth/token": { status: 200, body: { access_token: "t" } },
  });
  const api = new ApiClient("https://api.test", fetchImpl);
  await api.login("user_one", "a-very-strong-passphrase");
  api.logout();
  assert.equal(api.token, null);
});
