// Typed API client for the Frontline Commando game API.
// fetchImpl is injectable for testing; tokens stay in memory only
// (never localStorage - reduces XSS token-theft blast radius).

export class ApiError extends Error {
  constructor(status, detail) {
    super(detail);
    this.status = status;
  }
}

export class ApiClient {
  constructor(baseUrl, fetchImpl = globalThis.fetch) {
    this.baseUrl = baseUrl.replace(/\/$/, "");
    // Bind fetch to globalThis so Firefox doesn't throw
    // "'fetch' called on an object that does not implement interface Window"
    this.fetch = fetchImpl.bind(globalThis);
    this.token = null;
  }

  async register(username, password, faction = "unaligned") {
    return this.request("POST", "/auth/register", {
      json: { username, password, faction },
    });
  }

  async login(username, password) {
    const body = new URLSearchParams({ username, password });
    const data = await this.request("POST", "/auth/token", {
      body,
      contentType: "application/x-www-form-urlencoded",
    });
    this.token = data.access_token;
    return data;
  }

  logout() {
    this.token = null;
  }

  async me() {
    return this.request("GET", "/players/me");
  }

  async submitProgression(eventType, xpClaimed) {
    return this.request("POST", "/progression/events", {
      json: { event_type: eventType, xp_claimed: xpClaimed },
    });
  }

  async joinMatchmaking() {
    return this.request("POST", "/matchmaking/queue", { json: {} });
  }

  async matchmakingStatus() {
    return this.request("GET", "/matchmaking/status");
  }

  async storyState() {
    return this.request("GET", "/story/state");
  }

  async storyChoose(choiceId) {
    return this.request("POST", "/story/choice", { json: { choice_id: choiceId } });
  }

  async storyRestart(difficulty = "regular") {
    return this.request("POST", "/story/restart", { json: { difficulty } });
  }

  async storyNodes() {
    return this.request("GET", "/story/nodes");
  }

  async storyProgress() {
    return this.request("GET", "/story/progress");
  }

  async survivalState() {
    return this.request("GET", "/survival/state");
  }

  async survivalStart(loadout) {
    return this.request("POST", "/survival/start", { json: { loadout } });
  }

  async survivalWave() {
    return this.request("POST", "/survival/wave", { json: {} });
  }

  async encounterState(sessionId) {
    return this.request("GET", `/encounters/state?session_id=${sessionId}`);
  }

  // ─── Game Sessions ─────────────────────────────────────────

  async createSession(sessionType, mapId) {
    return this.request("POST", "/sessions/create", {
      json: { session_type: sessionType, map_id: mapId },
    });
  }

  async joinSession(sessionId) {
    return this.request("POST", "/sessions/join", {
      json: { session_id: sessionId },
    });
  }

  // ─── WebSocket URL Provider ────────────────────────────────

  getWsUrl() {
    const wsBase = this.baseUrl.replace(/^http/, "ws");
    return `${wsBase}/ws?token=${encodeURIComponent(this.token || "")}`;
  }

  // ─── Ranked Seasons ────────────────────────────────────────

  async rankedStatus() {
    return this.request("GET", "/ranked/status");
  }

  async rankedLeaderboard(limit = 100, aroundMe = false) {
    let path = `/ranked/leaderboard?limit=${limit}`;
    if (aroundMe) path += "&around_me=true";
    return this.request("GET", path);
  }

  async rankedHistory(limit = 20) {
    return this.request("GET", `/ranked/history?limit=${limit}`);
  }

  async rankedRewards() {
    return this.request("GET", "/ranked/rewards");
  }

  async rankedSeasons() {
    return this.request("GET", "/ranked/seasons");
  }

  async rankedMatch(result, kills, deaths, assists, opponentSr = 1500) {
    return this.request("POST", "/ranked/match", {
      json: { result, kills, deaths, assists, opponent_sr: opponentSr },
    });
  }

  // ─── Inventory & Shop ──────────────────────────────────────

  async getInventory() {
    return this.request("GET", "/inventory");
  }

  async getShopItems() {
    return this.request("GET", "/shop/items");
  }

  async buyItem(shopItemId, currencyType = "war-cn") {
    return this.request("POST", "/shop/buy", {
      json: { shop_item_id: shopItemId, currency_type: currencyType },
    });
  }

  async claimMission(missionId) {
    return this.request("POST", "/missions/claim", {
      json: { mission_id: missionId },
    });
  }

  async exchangeCurrency(from, amount) {
    return this.request("POST", "/economy/exchange", {
      json: { from, amount },
    });
  }

  async getAttachments() {
    return this.request("GET", "/attachments");
  }

  async getWeaponAttachments(weaponInvId) {
    return this.request("GET", `/attachments/weapon?weapon_inventory_id=${weaponInvId}`);
  }

  async attachAttachment(weaponInventoryId, attachmentId) {
    return this.request("POST", "/attachments/attach", {
      json: { weapon_inventory_id: weaponInventoryId, attachment_id: attachmentId },
    });
  }

  async detachAttachment(weaponInventoryId, slot) {
    return this.request("POST", "/attachments/detach", {
      json: { weapon_inventory_id: weaponInventoryId, slot },
    });
  }

  // ─── Crates / Lootboxes ───────────────────────────────────

  async getCrates() {
    return this.request("GET", "/crates");
  }

  async buyCrate(crateId) {
    return this.request("POST", "/crates/buy", { json: { crate_id: crateId } });
  }

  async openCrate(crateId) {
    return this.request("POST", "/crates/open", { json: { crate_id: crateId } });
  }

  async getCrateHistory() {
    return this.request("GET", "/crates/history");
  }

  // ─── Vehicle Upgrades ─────────────────────────────────────

  async getVehicleUpgrades() {
    return this.request("GET", "/vehicles/upgrades");
  }

  // ─── Weapon Camos / Skins ────────────────────────────────────

  async getCamos() {
    return this.request("GET", "/camos");
  }

  async getCamoProgress() {
    return this.request("GET", "/camos/progress");
  }

  async equipCamo(camoId, weaponId) {
    return this.request("POST", "/camos/equip", {
      json: { camo_id: camoId, weapon_id: weaponId },
    });
  }

  async buyVehicleUpgrade(vehicleId, upgradeType) {
    return this.request("POST", "/vehicles/upgrade/buy", {
      json: { vehicle_id: vehicleId, upgrade_type: upgradeType },
    });
  }

  // ─── Achievements ────────────────────────────────────────

  async getAchievements() {
    return this.request("GET", "/achievements");
  }

  async getAchievementsMine() {
    return this.request("GET", "/achievements/mine");
  }

  // ─── Daily Login Calendar ────────────────────────────────

  async getDailyStatus() {
    return this.request("GET", "/daily/status");
  }

  async claimDailyReward() {
    return this.request("POST", "/daily/claim", { json: {} });
  }

  async getDailyStreak() {
    return this.request("GET", "/daily/streak");
  }

  // ─── Clan Wars V2 ────────────────────────────────────────

  async getClanWarOpponent() {
    return this.request("GET", "/clan-wars/opponent");
  }

  async declareClanWar(opponentClanId) {
    return this.request("POST", "/clan-wars/declare", { json: { opponent_clan_id: opponentClanId } });
  }

  async acceptClanWar(warId) {
    return this.request("POST", "/clan-wars/accept", { json: { war_id: warId } });
  }

  async getClanWarStatus() {
    return this.request("GET", "/clan-wars/status");
  }

  async completeClanWar(warId) {
    return this.request("POST", "/clan-wars/complete", { json: { war_id: warId } });
  }

  async getClanWarHistory(limit = 20) {
    return this.request("GET", `/clan-wars/history?limit=${limit}`);
  }

  async getClanWarLeaderboard(limit = 100) {
    return this.request("GET", `/clan-wars/leaderboard?limit=${limit}`);
  }

  // ─── Zombie Survival ───────────────────────────────────────────────

  async getZombieState() {
    return this.request("GET", "/zombie/state");
  }

  async startZombieRun(loadout = "assault") {
    return this.request("POST", "/zombie/start", { json: { loadout } });
  }

  async resolveZombieWave() {
    return this.request("POST", "/zombie/wave", { json: {} });
  }

  async getZombieStats() {
    return this.request("GET", "/zombie/stats");
  }

  async getZombiePresets() {
    return this.request("GET", "/zombie/presets");
  }

  async request(method, path, { json, body, contentType } = {}) {
    const headers = {};
    if (this.token) headers["Authorization"] = `Bearer ${this.token}`;
    let payload = body;
    if (json !== undefined) {
      headers["Content-Type"] = "application/json";
      payload = JSON.stringify(json);
    } else if (contentType) {
      headers["Content-Type"] = contentType;
    }
    const resp = await this.fetch(this.baseUrl + path, {
      method,
      headers,
      body: payload,
    });
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) {
      throw new ApiError(resp.status, data.detail || "request failed");
    }
    return data;
  }
}
