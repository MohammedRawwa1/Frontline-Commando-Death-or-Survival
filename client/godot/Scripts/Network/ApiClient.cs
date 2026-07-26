using SysHttp = System.Net.Http;
using System;
using System.Collections.Generic;
using System.Net.Http;
using System.Text.Json;
using System.Threading.Tasks;
using Godot;

namespace FrontlineCommando.Network
{
    // DTOs as regular classes for better Godot C# compatibility
    public class AuthRequest
    {
        public string Username { get; set; }
        public string Email { get; set; }
        public string Password { get; set; }
        public AuthRequest() { }
        public AuthRequest(string username, string email, string password)
        {
            Username = username;
            Email = email;
            Password = password;
        }
    }

    public class AuthResponse
    {
        public string Token { get; set; }
        public PlayerProfile Profile { get; set; }
    }

    public class PlayerProfile
    {
        public long Id { get; set; }
        public string Username { get; set; }
        public int Level { get; set; }
        public int Prestige { get; set; }
        public long Xp { get; set; }
        public int Reputation { get; set; }
        public Wallet Wallet { get; set; }
    }

    public class Wallet
    {
        public long Coins { get; set; }
        public long Diamonds { get; set; }
    }

    public class StoryState
    {
        public string NodeId { get; set; }
        public int Reputation { get; set; }
        public string[] Alive { get; set; }
        public string[] Intel { get; set; }
        public string Difficulty { get; set; }
        public bool Ended { get; set; }
        public string Ending { get; set; }
    }

    public class StoryChoiceRequest
    {
        public string ChoiceId { get; set; }
    }

    public class StoryAdvanceResponse
    {
        public StoryState State { get; set; }
        public string[] Events { get; set; }
        public int XpAwarded { get; set; }
        public bool TimedOut { get; set; }
        public string EncounterPreset { get; set; }
        public Dictionary<string, string> PhaseDialogue { get; set; }
    }

    public class Weapon
    {
        public string Id { get; set; }
        public string Name { get; set; }
        public string Category { get; set; }
        public int Damage { get; set; }
        public float FireRate { get; set; }
        public float Range { get; set; }
        public int Magazine { get; set; }
        public float ReloadTime { get; set; }
        public Dictionary<string, object> Stats { get; set; }
    }

    public class Attachment
    {
        public string Id { get; set; }
        public string Name { get; set; }
        public string Slot { get; set; }
        public string WeaponCategory { get; set; }
        public Dictionary<string, float> Modifiers { get; set; }
    }

    public class ShopItem
    {
        public string Id { get; set; }
        public string Name { get; set; }
        public string Category { get; set; }
        public long CoinPrice { get; set; }
        public long DiamondPrice { get; set; }
        public string WeaponId { get; set; }
        public string AttachmentId { get; set; }
        public int Stock { get; set; }
    }

    public class InventoryItem
    {
        public string Id { get; set; }
        public string Type { get; set; }
        public string RefId { get; set; }
        public int Level { get; set; }
        public int Xp { get; set; }
        public string[] Attachments { get; set; }
    }

    public class EncounterPreset
    {
        public string Id { get; set; }
        public string Name { get; set; }
        public List<EnemySpawn> Spawns { get; set; }
        public Dictionary<string, float> DifficultyModifiers { get; set; }
    }

    public class EnemySpawn
    {
        public string EnemyType { get; set; }
        public int Count { get; set; }
        public string Behavior { get; set; }
        public Vector3 Position { get; set; }
        public float SpawnDelay { get; set; }
    }

    public class Mission
    {
        public string Id { get; set; }
        public string Title { get; set; }
        public string Description { get; set; }
        public string Type { get; set; }
        public Dictionary<string, object> Objectives { get; set; }
        public int XpReward { get; set; }
        public long CoinReward { get; set; }
        public long DiamondReward { get; set; }
    }

    public class BattlePassStatus
    {
        public int Tier { get; set; }
        public int Xp { get; set; }
        public bool Premium { get; set; }
        public Dictionary<int, bool> ClaimedFree { get; set; }
        public Dictionary<int, bool> ClaimedPremium { get; set; }
    }

    public class RankedStatus
    {
        public int Sr { get; set; }
        public string Tier { get; set; }
        public int Division { get; set; }
        public int Wins { get; set; }
        public int Losses { get; set; }
        public int PlacementMatches { get; set; }
    }

    public class LeaderboardEntry
    {
        public int Rank { get; set; }
        public string Username { get; set; }
        public int Sr { get; set; }
        public int Level { get; set; }
        public string AvatarUrl { get; set; }
    }

    public class CrateInfo
    {
        public string Id { get; set; }
        public string Name { get; set; }
        public string Tier { get; set; }
        public long CoinPrice { get; set; }
        public long DiamondPrice { get; set; }
        public CrateReward[] Rewards { get; set; }
    }

    public class CrateReward
    {
        public string Type { get; set; }
        public string RefId { get; set; }
        public float Weight { get; set; }
        public int MinQuantity { get; set; }
        public int MaxQuantity { get; set; }
    }

    public class CrateOpenResult
    {
        public string RewardType { get; set; }
        public string RewardId { get; set; }
        public int Quantity { get; set; }
        public bool IsNew { get; set; }
    }

    public class PrestigeStatus
    {
        public int CurrentLevel { get; set; }
        public int MaxLevel { get; set; }
        public long XpToNext { get; set; }
        public string[] UnlockedRewards { get; set; }
    }

    public class LobbyCreateRequest
    {
        public string Name { get; set; }
        public int MaxPlayers { get; set; }
        public string GameMode { get; set; }
        public string MapId { get; set; }
        public bool IsRanked { get; set; }
    }

    public class LobbyInfo
    {
        public string Id { get; set; }
        public string Name { get; set; }
        public int CurrentPlayers { get; set; }
        public int MaxPlayers { get; set; }
        public string GameMode { get; set; }
        public string MapId { get; set; }
        public bool IsRanked { get; set; }
        public string HostId { get; set; }
        public LobbyPlayer[] Players { get; set; }
    }

    public class LobbyPlayer
    {
        public string PlayerId { get; set; }
        public string Username { get; set; }
        public int Team { get; set; }
        public bool Ready { get; set; }
        public int Level { get; set; }
    }

    public class WebSocketInfo
    {
        public string Url { get; set; }
        public string Token { get; set; }
    }

    public class Node
    {
        public string Id { get; set; }
        public string Act { get; set; }
        public string Title { get; set; }
        public string Briefing { get; set; }
        public int TimedMs { get; set; }
        public string TimeoutNext { get; set; }
        public string TimeoutKills { get; set; }
        public string Ending { get; set; }
        public List<Choice> Choices { get; set; }
        public string EncounterPreset { get; set; }
        public Dictionary<string, string> PhaseDialogue { get; set; }
        public string RequiredWeapon { get; set; }
        public List<string> RecommendedWeapons { get; set; }
        public int MinLevelOverride { get; set; }
    }

    public class Choice
    {
        public string Id { get; set; }
        public string Label { get; set; }
        public string Next { get; set; }
        public int MinLevel { get; set; }
        public int RequiresAliveCount { get; set; }
        public int Xp { get; set; }
        public int Reputation { get; set; }
        public string Kills { get; set; }
        public string IntelId { get; set; }
    }

    public partial class ApiClient : Godot.Node
    {
        private SysHttp.HttpClient _httpClient;
        private string _baseUrl;
        private string _authToken;
        private JsonSerializerOptions _jsonOptions;

        public event Action<string> OnError;
        public event Action OnAuthenticated;
        public event Action OnLoggedOut;

        public string AuthToken => _authToken;
        public bool IsAuthenticated => !string.IsNullOrEmpty(_authToken);

        public override void _Ready()
        {
            _baseUrl = ProjectSettings.GetSetting("network/api_url").AsString();
            if (string.IsNullOrEmpty(_baseUrl))
                _baseUrl = "http://localhost:8080";

            _httpClient = new SysHttp.HttpClient { BaseAddress = new Uri(_baseUrl) };
            _httpClient.DefaultRequestHeaders.Add("Accept", "application/json");

            _jsonOptions = new JsonSerializerOptions
            {
                PropertyNameCaseInsensitive = true,
                PropertyNamingPolicy = JsonNamingPolicy.SnakeCaseLower
            };
        }

        public void SetAuthToken(string token)
        {
            _authToken = token;
            if (!string.IsNullOrEmpty(token))
            {
                _httpClient.DefaultRequestHeaders.Authorization = 
                    new SysHttp.Headers.AuthenticationHeaderValue("Bearer", token);
            }
            else
            {
                _httpClient.DefaultRequestHeaders.Authorization = null;
            }
        }

        private async Task<T> RequestAsync<T>(HttpMethod method, string endpoint, object? body = null)
        {
            try
            {
                var request = new SysHttp.HttpRequestMessage(method, endpoint);
                if (body != null)
                {
                    request.Content = SysHttp.Json.JsonContent.Create(body, options: _jsonOptions);
                }

                var response = await _httpClient.SendAsync(request);
                var content = await response.Content.ReadAsStringAsync();

                if (!response.IsSuccessStatusCode)
                {
                    var error = JsonSerializer.Deserialize<ApiError>(content, _jsonOptions);
                    OnError?.Invoke(error?.Message ?? $"HTTP {response.StatusCode}");
                    return default!;
                }

                return JsonSerializer.Deserialize<T>(content, _jsonOptions);
            }
            catch (Exception ex)
            {
                OnError?.Invoke($"Network error: {ex.Message}");
                return default!;
            }
        }

        public async Task<AuthResponse> RegisterAsync(string username, string email, string password)
        {
            var formData = new Dictionary<string, string>
            {
                ["grant_type"] = "password",
                ["username"] = username,
                ["password"] = password
            };
            var response = await RequestAsync<TokenResponse>(HttpMethod.Post, "/auth/token", 
                new SysHttp.FormUrlEncodedContent(formData));
            if (response != null && !string.IsNullOrEmpty(response.AccessToken))
            {
                var authResponse = new AuthResponse
                {
                    Token = response.AccessToken,
                    Profile = await GetProfileAsync()
                };
                SetAuthToken(response.AccessToken);
                OnAuthenticated?.Invoke();
            }
            return response != null ? new AuthResponse { Token = response.AccessToken, Profile = await GetProfileAsync() } : null!;
        }

        public async Task<AuthResponse> LoginAsync(string username, string password)
        {
            var formData = new Dictionary<string, string>
            {
                ["grant_type"] = "password",
                ["username"] = username,
                ["password"] = password
            };
            var response = await RequestAsync<TokenResponse>(HttpMethod.Post, "/auth/token", 
                new SysHttp.FormUrlEncodedContent(formData));
            if (response != null && !string.IsNullOrEmpty(response.AccessToken))
            {
                var authResponse = new AuthResponse
                {
                    Token = response.AccessToken,
                    Profile = await GetProfileAsync()
                };
                SetAuthToken(response.AccessToken);
                OnAuthenticated?.Invoke();
            }
            return response != null ? new AuthResponse { Token = response.AccessToken, Profile = await GetProfileAsync() } : null!;
        }

        public class TokenResponse
        {
            public string AccessToken { get; set; }
            public string TokenType { get; set; }
            public int ExpiresIn { get; set; }
            public string RefreshToken { get; set; }
        }

        public async Task<PlayerProfile> GetProfileAsync() => 
            await RequestAsync<PlayerProfile>(HttpMethod.Get, "/profile");

        public async Task<StoryState> GetStoryStateAsync() => 
            await RequestAsync<StoryState>(HttpMethod.Get, "/story/state");

        public async Task<StoryAdvanceResponse> AdvanceStoryAsync(string choiceId) => 
            await RequestAsync<StoryAdvanceResponse>(HttpMethod.Post, "/story/choice", 
                new StoryChoiceRequest { ChoiceId = choiceId });

        public async Task<string[]> GetStoryNodesAsync() 
        {
            var wrapper = await RequestAsync<NodesWrapper>(HttpMethod.Get, "/story/nodes");
            return wrapper?.Nodes ?? Array.Empty<string>();
        }

        public async Task RestartCampaignAsync(string difficulty = "regular") => 
            await RequestAsync<object>(HttpMethod.Post, "/story/restart", new { difficulty });

        public class NodesWrapper
        {
            public string[] Nodes { get; set; }
        }

        // Weapons endpoints removed - server doesn't have /weapons endpoints
        // Use GetAttachmentsAsync for gunsmith data instead

        public async Task<Attachment[]> GetAttachmentsAsync(string? weaponCategory = null) => 
            await RequestAsync<Attachment[]>(HttpMethod.Get, 
                string.IsNullOrEmpty(weaponCategory) ? "/attachments" : $"/attachments?category={weaponCategory}");

        public async Task<bool> AttachAttachmentAsync(string weaponId, string attachmentId) => 
            await RequestAsync<bool>(HttpMethod.Post, "/attachments/attach", 
                new { weapon_id = weaponId, attachment_id = attachmentId });

        public async Task<bool> DetachAttachmentAsync(string weaponId, string slot) => 
            await RequestAsync<bool>(HttpMethod.Post, "/attachments/detach", 
                new { weapon_id = weaponId, slot });

        public async Task<ShopItem[]> GetShopItemsAsync(string? category = null) => 
            await RequestAsync<ShopItem[]>(HttpMethod.Get, 
                string.IsNullOrEmpty(category) ? "/shop/items" : $"/shop/items?category={category}");

        public async Task<Wallet> GetWalletAsync() => 
            await RequestAsync<Wallet>(HttpMethod.Get, "/economy/wallet");

        public async Task<bool> BuyItemAsync(string itemId, int quantity = 1, string currency = "coins") => 
            await RequestAsync<bool>(HttpMethod.Post, "/shop/buy", 
                new { shop_item_id = itemId, quantity, currency_type = currency });

        public async Task<bool> ExchangeCurrencyAsync(long coins, string toCurrency = "diamonds") => 
            await RequestAsync<bool>(HttpMethod.Post, "/economy/exchange", 
                new { from = "coins", amount = coins });

        public async Task<InventoryItem[]> GetInventoryAsync() => 
            await RequestAsync<InventoryItem[]>(HttpMethod.Get, "/inventory");

        public async Task<bool> EquipWeaponAsync(string weaponId) => 
            await RequestAsync<bool>(HttpMethod.Post, "/inventory/equip", 
                new { weapon_id = weaponId });

        public async Task<Mission[]> GetMissionsAsync() => 
            await RequestAsync<Mission[]>(HttpMethod.Get, "/missions");

        public async Task<bool> ClaimMissionAsync(string missionId) => 
            await RequestAsync<bool>(HttpMethod.Post, "/missions/claim", 
                new { mission_id = missionId });

        public async Task<BattlePassStatus> GetBattlePassAsync() => 
            await RequestAsync<BattlePassStatus>(HttpMethod.Get, "/battle-pass/status");

        public async Task<bool> ClaimBattlePassAsync(int tier, bool premium) => 
            await RequestAsync<bool>(HttpMethod.Post, "/battle-pass/claim", 
                new { tier, premium });

        public async Task<RankedStatus> GetRankedStatusAsync() => 
            await RequestAsync<RankedStatus>(HttpMethod.Get, "/ranked/status");

        public async Task<LeaderboardEntry[]> GetLeaderboardAsync(int limit = 100, string mode = "around_me") => 
            await RequestAsync<LeaderboardEntry[]>(HttpMethod.Get, "/leaderboard");

        public async Task<CrateInfo[]> GetCratesAsync() => 
            await RequestAsync<CratesWrapper>(HttpMethod.Get, "/crates").ContinueWith(t => t.Result?.Crates ?? Array.Empty<CrateInfo>());

        public class CratesWrapper
        {
            public CrateInfo[] Crates { get; set; }
        }

        public async Task<CrateOpenResult> OpenCrateAsync(string crateId) => 
            await RequestAsync<CrateOpenResult>(HttpMethod.Post, "/crates/open", 
                new { crate_id = crateId });

        public async Task<PrestigeStatus> GetPrestigeAsync() => 
            await RequestAsync<PrestigeStatus>(HttpMethod.Get, "/prestige");

        public async Task<bool> ActivatePrestigeAsync() => 
            await RequestAsync<bool>(HttpMethod.Post, "/prestige/activate");

        public async Task<LobbyInfo> CreateLobbyAsync(LobbyCreateRequest request) => 
            await RequestAsync<LobbyInfo>(HttpMethod.Post, "/lobby/create", request);

        public async Task<LobbyInfo[]> ListLobbiesAsync() => 
            await RequestAsync<LobbyInfo[]>(HttpMethod.Get, "/lobby/list");

        public async Task<LobbyInfo> JoinLobbyAsync(string lobbyId) => 
            await RequestAsync<LobbyInfo>(HttpMethod.Post, "/lobby/join", 
                new { lobby_id = lobbyId });

        public async Task<bool> LeaveLobbyAsync(string lobbyId) => 
            await RequestAsync<bool>(HttpMethod.Post, "/lobby/leave", 
                new { lobby_id = lobbyId });

    public class ApiError
    {
        public string Message { get; set; }
        public string Code { get; set; }
    }

    public class Difficulty
    {
        public int TimerPct { get; set; }
        public int XPPct { get; set; }
        public Difficulty() { }
        public Difficulty(int timerPct, int xpPct)
        {
            TimerPct = timerPct;
            XPPct = xpPct;
        }
    }

    public static class Difficulties
    {
        public static readonly Dictionary<string, Difficulty> All = new()
        {
            ["recruit"] = new Difficulty(150, 75),
            ["regular"] = new Difficulty(100, 100),
            ["hardened"] = new Difficulty(75, 125),
            ["veteran"] = new Difficulty(50, 150),
        };
    }
}