using System;
using Godot;

namespace FrontlineCommando.UI
{
    public partial class MainMenu : Control
    {
        private Button _campaignButton;
        private Button _multiplayerButton;
        private Button _survivalButton;
        private Button _gunsmithButton;
        private Button _shopButton;
        private Button _settingsButton;
        private Button _quitButton;
        private Panel _profilePanel;
        private Label _usernameLabel;
        private Label _levelLabel;
        private Label _prestigeLabel;
        private ProgressBar _xpBar;
        private Label _coinsLabel;
        private Label _diamondsLabel;

        public override void _Ready()
        {
            _campaignButton = GetNode<Button>("%CampaignButton");
            _multiplayerButton = GetNode<Button>("%MultiplayerButton");
            _survivalButton = GetNode<Button>("%SurvivalButton");
            _gunsmithButton = GetNode<Button>("%GunsmithButton");
            _shopButton = GetNode<Button>("%ShopButton");
            _settingsButton = GetNode<Button>("%SettingsButton");
            _quitButton = GetNode<Button>("%QuitButton");
            _profilePanel = GetNode<Panel>("%ProfilePanel");
            _usernameLabel = GetNode<Label>("%UsernameLabel");
            _levelLabel = GetNode<Label>("%LevelLabel");
            _prestigeLabel = GetNode<Label>("%PrestigeLabel");
            _xpBar = GetNode<ProgressBar>("%XPBar");
            _coinsLabel = GetNode<Label>("%CoinsLabel");
            _diamondsLabel = GetNode<Label>("%DiamondsLabel");

            _campaignButton.Pressed += () => GetNode<GameManager>("/root/GameManager").ChangeState(GameState.CampaignMap);
            _multiplayerButton.Pressed += () => GetNode<GameManager>("/root/GameManager").StartMultiplayerLobby();
            _survivalButton.Pressed += () => GetNode<GameManager>("/root/GameManager").ChangeState(GameState.SurvivalMode);
            _gunsmithButton.Pressed += () => GetNode<UIManager>("/root/UIManager").Show<Control>("gunsmith");
            _shopButton.Pressed += () => GetNode<UIManager>("/root/UIManager").Show<Control>("shop");
            _settingsButton.Pressed += () => GetNode<UIManager>("/root/UIManager").Show<Control>("settings");
            _quitButton.Pressed += () => GetNode<GameManager>("/root/GameManager").QuitGame();

            _usernameLabel = GetNode<Label>("%UsernameLabel");
            _levelLabel = GetNode<Label>("%LevelLabel");
            _prestigeLabel = GetNode<Label>("%PrestigeLabel");
            _xpBar = GetNode<ProgressBar>("%XPBar");
            _coinsLabel = GetNode<Label>("%CoinsLabel");
            _diamondsLabel = GetNode<Label>("%DiamondsLabel");

            var playerData = GetNode<PlayerData>("/root/PlayerData");
            playerData.OnStatsChanged += UpdateProfile;

            UpdateProfile();

            // Play menu music
            GetNode<AudioManager>("/root/AudioManager").PlayMusic("menu");
        }

        private void UpdateProfile()
        {
            var stats = GetNode<PlayerData>("/root/PlayerData").Stats;
            
            _usernameLabel.Text = stats.Username;
            _levelLabel.Text = $"LEVEL {stats.Level}";
            _prestigeLabel.Text = stats.Prestige > 0 ? $"PRESTIGE {stats.Prestige}" : "";
            _xpBar.MaxValue = stats.XpToNextLevel;
            _xpBar.Value = stats.Xp;
            _coinsLabel.Text = stats.Coins.ToString("N0");
            _diamondsLabel.Text = stats.Diamonds.ToString("N0");
        }
    }
}