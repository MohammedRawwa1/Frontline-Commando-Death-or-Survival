using System;
using System.Collections.Generic;
using System.Threading.Tasks;
using Godot;

namespace FrontlineCommando
{
    public enum GameState
    {
        MainMenu,
        Loading,
        CampaignMap,
        CampaignMission,
        CampaignCutscene,
        MultiplayerLobby,
        MultiplayerMatch,
        SurvivalMode,
        Gunsmith,
        Shop,
        Settings,
        Paused
    }

    public partial class GameManager : Node
    {
        private GameState _currentState = GameState.MainMenu;
        private GameState _previousState = GameState.MainMenu;
        private bool _isInitialized = false;

        public GameState CurrentState => _currentState;
        public GameState PreviousState => _previousState;

        public event Action<GameState, GameState> OnStateChanged;
        public event Action OnInitialized;

        public override void _Ready()
        {
            InitializeGame();
        }

        private async void InitializeGame()
        {
            GD.Print("[GameManager] Initializing...");

            // Wait for all autoloads to be ready
            await ToSignal(GetTree(), SceneTree.SignalName.ProcessFrame);

            // Initialize managers
            var networkManager = GetNode<NetworkManager>("/root/NetworkManager");
            var campaignManager = GetNode<CampaignManager>("/root/CampaignManager");
            var playerData = GetNode<PlayerData>("/root/PlayerData");
            var uiManager = GetNode<UIManager>("/root/UIManager");
            var audioManager = GetNode<AudioManager>("/root/AudioManager");
            var cutsceneManager = GetNode<CutsceneManager>("/root/CutsceneManager");

            // Set up event listeners
            networkManager.Api.OnAuthenticated += async () =>
            {
                await campaignManager.InitializeCampaign();
                GD.Print("[GameManager] Player authenticated - data ready");
            };

            networkManager.OnError += err =>
            {
                uiManager.ShowError("Network Error", err);
            };

            campaignManager.OnNodeChanged += node =>
            {
                if (node != null)
                {
                    uiManager.UpdateCampaignHUD(node);
                }
            };

            campaignManager.OnEncounterStarted += presetId =>
            {
                GD.Print($"[GameManager] Encounter started: {presetId}");
                ChangeState(GameState.CampaignMission);
            };

            campaignManager.OnCampaignEnded += () =>
            {
                GD.Print("[GameManager] Campaign ended!");
                uiManager.ShowCampaignEnding("Unknown", "The campaign has ended.", 0, 0, Array.Empty<string>());
            };

            _isInitialized = true;
            OnInitialized?.Invoke();
            
            // Start at main menu
            ChangeState(GameState.MainMenu);
            GD.Print("[GameManager] Initialization complete");
        }

        public void ChangeState(GameState newState)
        {
            if (_currentState == newState) return;

            _previousState = _currentState;
            _currentState = newState;

            GD.Print($"[GameManager] State: {_previousState} -> {_currentState}");
            
            OnStateChanged?.Invoke(_previousState, _currentState);

            // Handle state-specific logic
            switch (newState)
            {
                case GameState.CampaignMission:
                    GetNode<AudioManager>("/root/AudioManager").PlayMusic("combat");
                    break;
                case GameState.CampaignMap:
                case GameState.MainMenu:
                    GetNode<AudioManager>("/root/AudioManager").PlayMusic("menu");
                    break;
                case GameState.CampaignCutscene:
                    GetNode<AudioManager>("/root/AudioManager").PlayMusic("cinematic");
                    break;
            }
        }

        public void ReturnToPreviousState()
        {
            ChangeState(_previousState);
        }

        public async Task StartCampaignMission(string? nodeId = null)
        {
            ChangeState(GameState.Loading);
            
            // Load mission scene
            var missionScene = GD.Load<PackedScene>("res://Scenes/CampaignMission.tscn");
            var mission = missionScene.Instantiate<Node3D>();
            
            if (mission is CampaignMission missionNode)
            {
                if (!string.IsNullOrEmpty(nodeId))
                {
                    missionNode.Initialize(nodeId);
                }
                
                GetTree().Root.AddChild(mission);
                GetTree().CurrentScene = mission;
            }

            ChangeState(GameState.CampaignMission);
        }

        public void StartMultiplayerLobby()
        {
            ChangeState(GameState.MultiplayerLobby);
            
            var lobbyScene = GD.Load<PackedScene>("res://Scenes/MultiplayerLobby.tscn");
            var lobby = lobbyScene.Instantiate<Control>();
            GetTree().Root.AddChild(lobby);
            GetTree().CurrentScene = lobby;
        }

        public void ReturnToMainMenu()
        {
            ChangeState(GameState.MainMenu);
            
            var menuScene = GD.Load<PackedScene>("res://Scenes/MainMenu.tscn");
            var menu = menuScene.Instantiate<Control>();
            GetTree().Root.AddChild(menu);
            GetTree().CurrentScene = menu;
        }

        public void QuitGame()
        {
            GetTree().Quit();
        }
    }
}