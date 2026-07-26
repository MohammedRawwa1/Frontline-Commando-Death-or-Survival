using System;
using System.Collections.Generic;
using System.Threading.Tasks;
using Godot;
using FrontlineCommando.Network;
using NetNode = FrontlineCommando.Network.Node;

namespace FrontlineCommando
{
    public partial class NetworkManager : Godot.Node
    {
        private ApiClient _apiClient;
        private WebSocketClient _wsClient;
        private string _wsUrl;
        private bool _wsConnected;

        public ApiClient Api => _apiClient;
        public bool WsConnected => _wsConnected;

        public event Action OnConnected;
        public event Action<string> OnDisconnected;
        public event Action<string> OnError;
        public event Action<NetworkMessage> OnMessage;

        public override void _Ready()
        {
            _apiClient = new ApiClient();
            _apiClient.Name = "ApiClient";
            AddChild(_apiClient);

            _apiClient.OnError += err => OnError?.Invoke(err);
            _apiClient.OnAuthenticated += () => GD.Print("[Network] Authenticated");
            _apiClient.OnLoggedOut += () => GD.Print("[Network] Logged out");

            _wsUrl = ProjectSettings.GetSetting("network/ws_url").AsString();
            if (string.IsNullOrEmpty(_wsUrl))
                _wsUrl = "ws://localhost:8080/ws";

            ConnectWebSocket();
        }

        private async void ConnectWebSocket()
        {
            _wsClient = new WebSocketClient();
            await _wsClient.ConnectAsync(_apiClient.AuthToken);

            _wsConnected = _wsClient.IsConnected;
            if (_wsConnected)
            {
                OnConnected?.Invoke();
                GD.Print("[Network] WebSocket connected");
            }
        }

        public void Send(object message)
        {
            if (!_wsConnected || _wsClient == null) return;
            
            var json = System.Text.Json.JsonSerializer.Serialize(message);
            var bytes = System.Text.Encoding.UTF8.GetBytes(json);
            _wsClient.SendRaw(bytes);
        }

        public void SendGameAction(string actionType, object payload)
        {
            Send(new NetworkMessage
            {
                Type = "game_action",
                Action = actionType,
                Payload = payload,
                Timestamp = (long)Time.GetUnixTimeFromSystem()
            });
        }

        public async Task<AuthResponse> LoginAsync(string username, string password)
        {
            return await _apiClient.LoginAsync(username, password);
        }

        public async Task<AuthResponse> RegisterAsync(string username, string email, string password)
        {
            return await _apiClient.RegisterAsync(username, email, password);
        }

        public override void _ExitTree()
        {
            _wsConnected = false;
            _wsClient?.Disconnect();
        }
    }

    public class NetworkMessage
    {
        public string Type { get; set; }
        public string Action { get; set; }
        public object Payload { get; set; }
        public long Timestamp { get; set; }
        public string SessionId { get; set; }
        public string PlayerId { get; set; }
    }

    // Server-to-client message types
    public class GameStateMessage : NetworkMessage
    {
        public new GameStatePayload Payload { get; set; }
    }

    public class GameStatePayload
    {
        public string SessionId { get; set; }
        public int Tick { get; set; }
        public PlayerState[] Players { get; set; }
        public EntityState[] Entities { get; set; }
        public ProjectileState[] Projectiles { get; set; }
        public EventState[] Events { get; set; }
    }

    public class PlayerState
    {
        public string Id { get; set; }
        public string Username { get; set; }
        public int Team { get; set; }
        public Vector3 Position { get; set; }
        public Vector3 Rotation { get; set; }
        public float Health { get; set; }
        public float MaxHealth { get; set; }
        public int Ammo { get; set; }
        public int ReserveAmmo { get; set; }
        public string CurrentWeapon { get; set; }
        public bool IsAlive { get; set; }
        public int Score { get; set; }
        public int Kills { get; set; }
        public int Deaths { get; set; }
    }

    public class EntityState
    {
        public string Id { get; set; }
        public string Type { get; set; }
        public Vector3 Position { get; set; }
        public Vector3 Rotation { get; set; }
        public Dictionary<string, object> Data { get; set; }
    }

    public class ProjectileState
    {
        public string Id { get; set; }
        public string OwnerId { get; set; }
        public Vector3 Position { get; set; }
        public Vector3 Velocity { get; set; }
        public string WeaponId { get; set; }
        public float Damage { get; set; }
    }

    public class EventState
    {
        public string Type { get; set; }
        public Vector3 Position { get; set; }
        public Dictionary<string, object> Data { get; set; }
    }
}