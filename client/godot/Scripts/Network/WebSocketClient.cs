using System;
using System.Collections.Generic;
using System.Text.Json;
using System.Threading.Tasks;
using Godot;

namespace FrontlineCommando.Network
{
    // WebSocket message types matching Go backend
    public abstract class WsMessage
    {
        public string Type { get; }
        protected WsMessage(string type) => Type = type;
    }
    
    public class WsAuth : WsMessage { public string Token { get; } public WsAuth(string token) : base("auth") { Token = token; } }
    public class WsJoinSession : WsMessage { public string SessionId { get; } public WsJoinSession(string sessionId) : base("join_session") { SessionId = sessionId; } }
    public class WsPlayerInput : WsMessage { public PlayerInputData Input { get; } public ulong Tick { get; } public WsPlayerInput(PlayerInputData input, ulong tick) : base("input") { Input = input; Tick = tick; } }
    public class WsPlayerState : WsMessage { public PlayerStateData State { get; } public WsPlayerState(PlayerStateData state) : base("player_state") { State = state; } }
    public class WsGameState : WsMessage { public GameStateData State { get; } public WsGameState(GameStateData state) : base("game_state") { State = state; } }
    public class WsEncounterUpdate : WsMessage { public EncounterData Encounter { get; } public WsEncounterUpdate(EncounterData encounter) : base("encounter_update") { Encounter = encounter; } }
    public class WsEncounterPhase : WsMessage { public string Phase { get; } public string Dialogue { get; } public WsEncounterPhase(string phase, string dialogue) : base("encounter_phase") { Phase = phase; Dialogue = dialogue; } }
    public class WsDamageEvent : WsMessage { public DamageData Damage { get; } public WsDamageEvent(DamageData damage) : base("damage") { Damage = damage; } }
    public class WsKillEvent : WsMessage { public KillData Kill { get; } public WsKillEvent(KillData kill) : base("kill") { Kill = kill; } }
    public class WsSessionEnd : WsMessage { public SessionEndData End { get; } public WsSessionEnd(SessionEndData end) : base("session_end") { End = end; } }
    public class WsChatMessage : WsMessage { public string Channel { get; } public string Sender { get; } public string Message { get; } public WsChatMessage(string channel, string sender, string message) : base("chat") { Channel = channel; Sender = sender; Message = message; } }
    public class WsError : WsMessage { public string Code { get; } public string Message { get; } public WsError(string code, string message) : base("error") { Code = code; Message = message; } }
    public class WsPing : WsMessage { public long Timestamp { get; } public WsPing(long timestamp) : base("ping") { Timestamp = timestamp; } }
    public class WsPong : WsMessage { public long Timestamp { get; } public WsPong(long timestamp) : base("pong") { Timestamp = timestamp; } }

    public record PlayerInputData(
        Vector3 MoveDirection,
        Vector3 LookDirection,
        bool Fire,
        bool Aim,
        bool Reload,
        bool Jump,
        bool Crouch,
        bool Sprint,
        int WeaponIndex,
        float DeltaTime
    );

    public record PlayerStateData(
        string PlayerId,
        Vector3 Position,
        Vector3 Rotation,
        Vector3 Velocity,
        int Health,
        int MaxHealth,
        int Armor,
        int CurrentWeapon,
        int[] Ammo,
        bool IsAlive,
        string AnimationState
    );

    public record GameStateData(
        string SessionId,
        string GameMode,
        string MapId,
        ulong ServerTick,
        float TimeRemaining,
        Dictionary<string, PlayerStateData> Players,
        Dictionary<string, TeamData> Teams,
        ObjectiveData[] Objectives
    );

    public record TeamData(string TeamId, string Name, int Score, string[] Members);
    public record ObjectiveData(string Id, string Type, Vector3 Position, string OwnerTeam, float Progress);

    public record EncounterData(
        string PresetId,
        string Phase,
        EnemyState[] Enemies,
        Vector3[] SpawnPoints,
        Dictionary<string, float> Modifiers
    );

    public record EnemyState(
        string EnemyId,
        string EnemyType,
        Vector3 Position,
        Vector3 Rotation,
        int Health,
        int MaxHealth,
        string Behavior,
        string CurrentTarget,
        float AggroRange
    );

    public record DamageData(string AttackerId, string VictimId, int Amount, string WeaponId, Vector3 HitPosition, bool IsHeadshot);
    public record KillData(string KillerId, string VictimId, string WeaponId, bool IsHeadshot, int Distance);
    public record SessionEndData(string WinnerTeam, Dictionary<string, PlayerStats> Stats, int XpAwarded, long CoinsAwarded);

    public record PlayerStats(string PlayerId, int Kills, int Deaths, int Assists, int DamageDealt, int Score, int XpEarned);

    public class WsRawMessage : WsMessage
    {
        public byte[] RawData { get; set; }
        public WsRawMessage() : base("raw") { }
    }

    public partial class WebSocketClient : Godot.Node
    {
        private WebSocketPeer _peer;
        private string _wsUrl;
        private bool _isConnected;
        private bool _authenticated;
        private ulong _lastPingTime;
        private readonly Dictionary<string, Action<WsMessage>> _handlers = new();
        private readonly Queue<WsMessage> _sendQueue = new();
        private readonly Queue<byte[]> _rawSendQueue = new();
        private JsonSerializerOptions _jsonOptions;

        public event Action OnConnected;
        public event Action OnDisconnected;
        public event Action<string> OnError;
        public event Action<WsGameState> OnGameState;
        public event Action<WsEncounterUpdate> OnEncounterUpdate;
        public event Action<WsEncounterPhase> OnEncounterPhase;
        public event Action<WsDamageEvent> OnDamage;
        public event Action<WsKillEvent> OnKill;
        public event Action<WsSessionEnd> OnSessionEnd;
        public event Action<WsChatMessage> OnChatMessage;
        public event Action<WsPlayerState> OnPlayerStateUpdate;

        public new bool IsConnected => _isConnected;
        public bool IsAuthenticated => _authenticated;

        public override void _Ready()
        {
            _wsUrl = ProjectSettings.GetSetting("network/ws_url").AsString();
            if (string.IsNullOrEmpty(_wsUrl))
                _wsUrl = "ws://localhost:8080/ws";

            _jsonOptions = new JsonSerializerOptions
            {
                PropertyNameCaseInsensitive = true,
                PropertyNamingPolicy = JsonNamingPolicy.SnakeCaseLower
            };

            RegisterHandler("game_state", HandleGameState);
            RegisterHandler("encounter_update", HandleEncounterUpdate);
            RegisterHandler("encounter_phase", HandleEncounterPhase);
            RegisterHandler("damage", HandleDamage);
            RegisterHandler("kill", HandleKill);
            RegisterHandler("session_end", HandleSessionEnd);
            RegisterHandler("chat", HandleChat);
            RegisterHandler("player_state", HandlePlayerState);
            RegisterHandler("error", HandleError);
            RegisterHandler("pong", HandlePong);
        }

        public async Task ConnectAsync(string authToken, string sessionId = null)
        {
            if (_isConnected) return;

            // Pass token as query parameter (token as query parameter for server auth
            var wsUrl = _wsUrl;
            if (!string.IsNullOrEmpty(authToken))
            {
                wsUrl += $"?token={Uri.EscapeDataString(authToken)}";
            }

            _peer = new WebSocketPeer();
            var error = _peer.ConnectToUrl(wsUrl);
            if (error != Error.Ok)
            {
                OnError?.Invoke($"WebSocket connection failed: {error}");
                return;
            }

            var timeout = Time.GetTicksMsec() + 5000;
            while (Time.GetTicksMsec() < timeout)
            {
                _peer.Poll();
                var state = _peer.GetReadyState();
                if (state == WebSocketPeer.State.Open)
                {
                    _isConnected = true;
                    _authenticated = true;
                    OnConnected?.Invoke();
                    
                    // Send join_session as first message if sessionId provided
                    if (!string.IsNullOrEmpty(sessionId))
                    {
                        Send(new WsJoinSession(sessionId));
                    }
                    return;
                }
                else if (state == WebSocketPeer.State.Closed)
                {
                    OnError?.Invoke("WebSocket connection closed");
                    return;
                }
                await Task.Delay(16);
            }
            OnError?.Invoke("WebSocket connection timeout");
        }

        public void Disconnect()
        {
            if (_peer != null && _isConnected)
            {
                _peer.Close();
                _isConnected = false;
                _authenticated = false;
                OnDisconnected?.Invoke();
            }
        }

        public override void _Process(double delta)
        {
            if (!_isConnected || _peer == null) return;

            _peer.Poll();

            while (_peer.GetAvailablePacketCount() > 0)
            {
                var packet = _peer.GetPacket();
                var json = packet.GetStringFromUtf8();
                ProcessMessage(json);
            }

            while (_sendQueue.Count > 0)
            {
                var msg = _sendQueue.Dequeue();
                SendInternal(msg);
            }

            while (_rawSendQueue.Count > 0)
            {
                var data = _rawSendQueue.Dequeue();
                _peer.Send(data);
            }

            if (Time.GetTicksMsec() - _lastPingTime > 20000)
            {
                Send(new WsPing((long)Time.GetTicksMsec()));
                _lastPingTime = Time.GetTicksMsec();
            }
        }

        private void ProcessMessage(string json)
        {
            try
            {
                using var doc = JsonDocument.Parse(json);
                var root = doc.RootElement;
                
                if (!root.TryGetProperty("type", out var typeProp)) return;
                var type = typeProp.GetString();

                if (_handlers.TryGetValue(type, out var handler))
                {
                    var message = DeserializeMessage(type, root);
                    if (message != null)
                        handler(message);
                }
            }
            catch (Exception ex)
            {
                GD.PrintErr($"WebSocket message parse error: {ex.Message}");
            }
        }

        private WsMessage DeserializeMessage(string type, JsonElement element)
        {
            return type switch
            {
                "game_state" => JsonSerializer.Deserialize<WsGameState>(element.GetRawText(), _jsonOptions),
                "encounter_update" => JsonSerializer.Deserialize<WsEncounterUpdate>(element.GetRawText(), _jsonOptions),
                "encounter_phase" => JsonSerializer.Deserialize<WsEncounterPhase>(element.GetRawText(), _jsonOptions),
                "damage" => JsonSerializer.Deserialize<WsDamageEvent>(element.GetRawText(), _jsonOptions),
                "kill" => JsonSerializer.Deserialize<WsKillEvent>(element.GetRawText(), _jsonOptions),
                "session_end" => JsonSerializer.Deserialize<WsSessionEnd>(element.GetRawText(), _jsonOptions),
                "chat" => JsonSerializer.Deserialize<WsChatMessage>(element.GetRawText(), _jsonOptions),
                "player_state" => JsonSerializer.Deserialize<WsPlayerState>(element.GetRawText(), _jsonOptions),
                "error" => JsonSerializer.Deserialize<WsError>(element.GetRawText(), _jsonOptions),
                "pong" => JsonSerializer.Deserialize<WsPong>(element.GetRawText(), _jsonOptions),
                "auth_ok" => new WsAuth(""),
                _ => null
            };
        }

        private void HandleGameState(WsMessage msg) => OnGameState?.Invoke(msg as WsGameState);
        private void HandleEncounterUpdate(WsMessage msg) => OnEncounterUpdate?.Invoke(msg as WsEncounterUpdate);
        private void HandleEncounterPhase(WsMessage msg) => OnEncounterPhase?.Invoke(msg as WsEncounterPhase);
        private void HandleDamage(WsMessage msg) => OnDamage?.Invoke(msg as WsDamageEvent);
        private void HandleKill(WsMessage msg) => OnKill?.Invoke(msg as WsKillEvent);
        private void HandleSessionEnd(WsMessage msg) => OnSessionEnd?.Invoke(msg as WsSessionEnd);
        private void HandleChat(WsMessage msg) => OnChatMessage?.Invoke(msg as WsChatMessage);
        private void HandlePlayerState(WsMessage msg) => OnPlayerStateUpdate?.Invoke(msg as WsPlayerState);
        private void HandleError(WsMessage msg) 
        {
            var error = msg as WsError;
            OnError?.Invoke($"{error.Code}: {error.Message}");
        }
        private void HandlePong(WsMessage msg) { }

        public void RegisterHandler(string type, Action<WsMessage> handler)
        {
            _handlers[type] = handler;
        }

        public void Send(WsMessage message)
        {
            _sendQueue.Enqueue(message);
        }

        /// <summary>
        /// Queues raw bytes to send through the WebSocket, bypassing WsMessage JSON wrapping.
        /// This avoids double-serialization when sending arbitrary game messages.
        /// Messages are sent in order alongside typed WsMessages during _Process.
        /// </summary>
        public void SendRaw(byte[] data)
        {
            _rawSendQueue.Enqueue(data);
        }

        private void SendInternal(WsMessage message)
        {
            if (!_isConnected || _peer == null) return;

            try
            {
                var json = JsonSerializer.Serialize(message, _jsonOptions);
                var buffer = System.Text.Encoding.UTF8.GetBytes(json);
                _peer.Send(buffer);
            }
            catch (Exception ex)
            {
                GD.PrintErr($"WebSocket send error: {ex.Message}");
            }
        }

        public void SendInput(PlayerInputData input, ulong tick)
            => Send(new WsPlayerInput(input, tick));

        public void JoinSession(string sessionId)
            => Send(new WsJoinSession(sessionId));

        public void SendChat(string channel, string message)
            => Send(new WsChatMessage(channel, "", message));
    }
}