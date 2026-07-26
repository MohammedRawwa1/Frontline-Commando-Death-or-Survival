using System;
using System.Collections.Generic;
using Godot;

namespace FrontlineCommando.UI
{
    public partial class CampaignMap : Control
    {
        private CampaignManager _campaignManager;
        private PlayerData _playerData;
        private VBoxContainer _actList;
        private Panel _missionDetails;
        private Label _missionTitle;
        private Label _missionDescription;
        private Label _missionDifficulty;
        private ProgressBar _missionTimer;
        private Button _startMissionButton;
        private Button _loadoutButton;
        private Button _intelButton;
        private TextureRect _actBackground;
        private HBoxContainer _intelProgress;

        public override void _Ready()
        {
            _campaignManager = GetNode<CampaignManager>("/root/CampaignManager");
            _playerData = GetNode<PlayerData>("/root/PlayerData");

            _actList = GetNode<VBoxContainer>("%ActList");
            _missionDetails = GetNode<Panel>("%MissionDetails");
            _missionTitle = GetNode<Label>("%MissionTitle");
            _missionDescription = GetNode<Label>("%MissionDescription");
            _missionDifficulty = GetNode<Label>("%MissionDifficulty");
            _missionTimer = GetNode<ProgressBar>("%MissionTimer");
            _startMissionButton = GetNode<Button>("%StartMissionButton");
            _loadoutButton = GetNode<Button>("%LoadoutButton");
            _intelButton = GetNode<Button>("%IntelButton");
            _actBackground = GetNode<TextureRect>("%ActBackground");
            _intelProgress = GetNode<HBoxContainer>("%IntelProgress");

            _startMissionButton.Pressed += OnStartMission;
            _loadoutButton.Pressed += OnLoadout;
            _intelButton.Pressed += OnIntel;

            _campaignManager.OnNodeChanged += UpdateMissionDetails;
            _playerData.OnStatsChanged += UpdatePlayerInfo;

            BuildActList();
            UpdatePlayerInfo();
        }

        private void BuildActList()
        {
            foreach (var child in _actList.GetChildren())
                child.QueueFree();

            foreach (var actName in _campaignManager.Acts)
            {
                var actPanel = new PanelContainer();
                actPanel.AddThemeConstantOverride("margin_left", 10);
                actPanel.AddThemeConstantOverride("margin_right", 10);
                actPanel.AddThemeConstantOverride("margin_top", 5);
                actPanel.AddThemeConstantOverride("margin_bottom", 5);

                var hbox = new HBoxContainer();
                actPanel.AddChild(hbox);

                var actButton = new Button { Text = actName };
                actButton.SizeFlagsHorizontal = SizeFlags.ExpandFill;
                actButton.Alignment = HorizontalAlignment.Left;
                actButton.AddThemeFontSizeOverride("font_size", 18);
                actButton.FocusMode = Control.FocusModeEnum.None;
                actButton.Pressed += () => OnActSelected(actName);
                hbox.AddChild(actButton);

                var progress = _campaignManager.GetActProgress(actName);
                var progressLabel = new Label { Text = progress.ToString() };
                progressLabel.AddThemeFontSizeOverride("font_size", 16);
                progressLabel.AddThemeColorOverride("font_color", Colors.Gold);
                progressLabel.SizeFlagsHorizontal = SizeFlags.ShrinkEnd;
                hbox.AddChild(progressLabel);

                _actList.AddChild(actPanel);
            }
        }

        private void OnActSelected(string actName)
        {
            var nodes = _campaignManager.GetActNodes(actName);
            if (nodes.Count == 0) return;

            // Show first incomplete mission or current mission
            var currentNode = _campaignManager.CurrentNode;
            var targetNode = currentNode?.Act == actName ? currentNode : nodes[0];

            UpdateMissionDetails(targetNode);
        }

        private void UpdateMissionDetails(Network.Node node)
        {
            if (node == null) return;

            _missionDetails.Visible = true;
            _missionTitle.Text = node.Title;
            _missionDescription.Text = node.Briefing;
            _missionDifficulty.Text = $"Difficulty: {_campaignManager.GetDifficulty().ToUpper()}";

            if (node.TimedMs > 0)
            {
                _missionTimer.Visible = true;
                _missionTimer.MaxValue = node.TimedMs / 1000f;
                _missionTimer.Value = _missionTimer.MaxValue;
            }
            else
            {
                _missionTimer.Visible = false;
            }

            // Check if mission is available
            bool canPlay = _campaignManager.CurrentNode?.Id == node.Id || 
                          _campaignManager.GetNode(node.Id) != null;

            _startMissionButton.Disabled = !canPlay;
            _startMissionButton.Text = canPlay ? "START MISSION" : "LOCKED";
        }

        private void UpdatePlayerInfo()
        {
            // Update intel progress
            var intel = _campaignManager.GetIntelProgress();
            foreach (var child in _intelProgress.GetChildren())
                child.QueueFree();

            for (int i = 0; i < intel["total"]; i++)
            {
                var icon = new TextureRect();
                icon.CustomMinimumSize = new Vector2(20, 20);
                icon.StretchMode = TextureRect.StretchModeEnum.KeepAspect;
                
                if (i < intel["collected"])
                {
                    icon.Texture = GD.Load<Texture2D>("res://Assets/UI/intel_collected.png");
                    icon.Modulate = Colors.Gold;
                }
                else
                {
                    icon.Texture = GD.Load<Texture2D>("res://Assets/UI/intel_empty.png");
                    icon.Modulate = Colors.Gray;
                }
                _intelProgress.AddChild(icon);
            }
        }

        private void OnStartMission()
        {
            var node = _campaignManager.CurrentNode;
            if (node == null) return;

            GetNode<GameManager>("/root/GameManager").StartCampaignMission(node.Id);
        }

        private void OnLoadout()
        {
            GetNode<UIManager>("/root/UIManager").Show<Control>("loadout");
        }

        private void OnIntel()
        {
            // Show intel collection screen
            GetNode<UIManager>("/root/UIManager").Show<Control>("intel_collection");
        }

        public override void _Input(InputEvent @event)
        {
            if (@event.IsActionPressed("ui_cancel"))
            {
                GetNode<GameManager>("/root/GameManager").ReturnToMainMenu();
            }
        }
    }
}