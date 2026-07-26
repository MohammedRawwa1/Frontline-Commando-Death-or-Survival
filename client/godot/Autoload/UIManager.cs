using System;
using System.Collections.Generic;
using Godot;

namespace FrontlineCommando
{
    public partial class UIManager : Node
    {
        private CanvasLayer _uiLayer;
        private Dictionary<string, PackedScene> _uiScenes = new();
        private Dictionary<string, Control> _activePanels = new();

        public override void _Ready()
        {
            _uiLayer = new CanvasLayer { Layer = 100, Name = "UILayer" };
            AddChild(_uiLayer);
            
            PreloadUIScenes();
        }

        private void PreloadUIScenes()
        {
            var paths = new Dictionary<string, string>
            {
                ["main_menu"] = "res://UI/MainMenu.tscn",
                ["hud"] = "res://UI/HUD.tscn",
                ["campaign_map"] = "res://UI/CampaignMap.tscn",
                ["mission_briefing"] = "res://UI/MissionBriefing.tscn",
                ["choice_dialog"] = "res://UI/ChoiceDialog.tscn",
                ["intel_notification"] = "res://UI/IntelNotification.tscn",
                ["xp_notification"] = "res://UI/XPNotification.tscn",
                ["kill_feed"] = "res://UI/KillFeed.tscn",
                ["pause_menu"] = "res://UI/PauseMenu.tscn",
                ["settings"] = "res://UI/Settings.tscn",
                ["gunsmith"] = "res://UI/Gunsmith.tscn",
                ["shop"] = "res://UI/Shop.tscn",
                ["loadout"] = "res://UI/Loadout.tscn",
                ["multiplayer_lobby"] = "res://UI/MultiplayerLobby.tscn",
                ["leaderboard"] = "res://UI/Leaderboard.tscn",
                ["error_dialog"] = "res://UI/ErrorDialog.tscn",
                ["campaign_ending"] = "res://UI/CampaignEnding.tscn",
                ["weapon_inspect"] = "res://UI/WeaponInspect.tscn",
                ["attachment_select"] = "res://UI/AttachmentSelect.tscn",
                ["prestige_menu"] = "res://UI/PrestigeMenu.tscn",
                ["battle_pass"] = "res://UI/BattlePass.tscn",
                ["clan_menu"] = "res://UI/ClanMenu.tscn",
                ["friends_list"] = "res://UI/FriendsList.tscn",
                ["profile"] = "res://UI/Profile.tscn",
                ["crate_opening"] = "res://UI/CrateOpening.tscn",
                ["after_action_report"] = "res://UI/AfterActionReport.tscn"
            };

            foreach (var (key, path) in paths)
            {
                try
                {
                    _uiScenes[key] = GD.Load<PackedScene>(path);
                }
                catch
                {
                    GD.PushWarning($"[UIManager] Failed to preload: {path}");
                }
            }
        }

        public T? Show<T>(string panelName, Action<T>? onCreated = null) where T : Control
        {
            if (_activePanels.TryGetValue(panelName, out var existing))
                return existing as T;

            if (!_uiScenes.TryGetValue(panelName, out var scene))
            {
                GD.PushError($"[UIManager] Panel not found: {panelName}");
                return null;
            }

            var instance = scene.Instantiate<T>();
            _uiLayer.AddChild(instance);
            _activePanels[panelName] = instance;
            
            onCreated?.Invoke(instance);
            return instance;
        }

        public void Hide(string panelName)
        {
            if (_activePanels.TryGetValue(panelName, out var panel))
            {
                panel.QueueFree();
                _activePanels.Remove(panelName);
            }
        }

        public void HideAll()
        {
            foreach (var panel in _activePanels.Values)
                panel.QueueFree();
            _activePanels.Clear();
        }

        public T Get<T>(string panelName) where T : Control
        {
            return _activePanels.TryGetValue(panelName, out var panel) ? panel as T : null;
        }

        // Campaign UI
        public void UpdateCampaignHUD(Network.Node node)
        {
            var hud = Get<Control>("hud");
            if (hud != null)
            {
                var title = hud.GetNode<Label>("%MissionTitle");
                var desc = hud.GetNode<Label>("%MissionDescription");
                var timer = hud.GetNode<ProgressBar>("%TimerBar");
                
                if (title != null) title.Text = node.Title;
                if (desc != null) desc.Text = node.Briefing;
                if (timer != null && node.TimedMs > 0)
                {
                    timer.MaxValue = node.TimedMs / 1000f;
                    timer.Value = timer.MaxValue;
                }
            }
        }

        public void ShowMissionBriefing(Network.Node node, Action onContinue)
        {
            Show<Control>("mission_briefing", p =>
            {
                var title = p.GetNode<Label>("%Title");
                var desc = p.GetNode<RichTextLabel>("%Description");
                var btn = p.GetNode<Button>("%ContinueButton");
                var timerLabel = p.GetNode<Label>("%TimerLabel");
                
                if (title != null) title.Text = node.Title;
                if (desc != null) desc.Text = node.Briefing;
                if (btn != null) btn.Pressed += () => { Hide("mission_briefing"); onContinue?.Invoke(); };
                if (timerLabel != null && node.TimedMs > 0)
                    timerLabel.Text = $"DECISION TIME: {node.TimedMs / 1000}s";
            });
        }

        public void ShowChoiceDialog(Network.Node node, List<Network.Choice> choices, Action<string> onChoice)
        {
            Show<Control>("choice_dialog", p =>
            {
                var container = p.GetNode<VBoxContainer>("%ChoicesContainer");
                var title = p.GetNode<Label>("%Title");
                var timer = p.GetNode<Timer>("%Timer");
                
                if (title != null) title.Text = node.Title;
                if (container != null)
                {
                    foreach (var child in container.GetChildren())
                        child.QueueFree();
                    
                    foreach (var choice in choices)
                    {
                        var btn = new Button { Text = choice.Label };
                        btn.AddThemeFontSizeOverride("font_size", 20);
                        btn.CustomMinimumSize = new Vector2(0, 50);
                        var choiceId = choice.Id;
                        btn.Pressed += () => { Hide("choice_dialog"); onChoice?.Invoke(choiceId); };
                        container.AddChild(btn);
                    }
                }
                
                if (timer != null && node.TimedMs > 0)
                {
                    timer.WaitTime = node.TimedMs / 1000f;
                    timer.Start();
                    timer.Timeout += () => { Hide("choice_dialog"); onChoice?.Invoke("timeout"); };
                }
            });
        }

        public void ShowIntelNotification(string intelId, string intelName)
        {
            Show<Control>("intel_notification", p =>
            {
                var label = p.GetNode<Label>("%IntelName");
                if (label != null) label.Text = $"INTEL SECURED: {intelName}";
                
                var tween = GetTree().CreateTween();
                tween.TweenProperty(p, "modulate:a", 0f, 1f).SetDelay(3f);
                tween.TweenCallback(Callable.From(() => Hide("intel_notification")));
            });
        }

        public void ShowXPNotification(int xp, string source)
        {
            Show<Control>("xp_notification", p =>
            {
                var xpLabel = p.GetNode<Label>("%XPAmount");
                var sourceLabel = p.GetNode<Label>("%XPSource");
                
                if (xpLabel != null) xpLabel.Text = $"+{xp} XP";
                if (sourceLabel != null) sourceLabel.Text = source;
                
                var tween = GetTree().CreateTween();
                tween.TweenProperty(p, "modulate:a", 0f, 1f).SetDelay(2f);
                tween.TweenCallback(Callable.From(() => Hide("xp_notification")));
            });
        }

        public void AddKillFeedEntry(string killer, string victim, string weapon, bool isHeadshot = false, int team = 0)
        {
            var panel = Get<Control>("kill_feed");
            if (panel == null)
                panel = Show<Control>("kill_feed");

            if (panel != null)
            {
                var container = panel.GetNode<VBoxContainer>("%FeedContainer");
                if (container != null)
                {
                    var entry = new HBoxContainer();
                    
                    var killerLabel = new Label { Text = killer, HorizontalAlignment = HorizontalAlignment.Right };
                    killerLabel.AddThemeColorOverride("font_color", team == 0 ? Colors.White : Colors.Cyan);
                    
                    var icon = new TextureRect 
                    { 
                        Texture = GD.Load<Texture2D>("res://Assets/UI/kill_icon.png"),
                        CustomMinimumSize = new Vector2(24, 24)
                    };
                    
                    var victimLabel = new Label { Text = victim };
                    victimLabel.AddThemeColorOverride("font_color", team == 0 ? Colors.White : Colors.Red);
                    
                    var weaponLabel = new Label { Text = $"[{weapon}]" };
                    weaponLabel.AddThemeColorOverride("font_color", Colors.Gray);
                    
                    if (isHeadshot)
                    {
                        var hs = new Label { Text = "HEADSHOT" };
                        hs.AddThemeColorOverride("font_color", Colors.Gold);
                        hs.AddThemeFontSizeOverride("font_size", 14);
                        entry.AddChild(hs);
                    }
                    
                    entry.AddChild(killerLabel);
                    entry.AddChild(icon);
                    entry.AddChild(victimLabel);
                    entry.AddChild(weaponLabel);
                    container.AddChild(entry);

                    // Limit to 5 entries
                    while (container.GetChildCount() > 5)
                        container.GetChild(0).QueueFree();
                }
            }
        }

        public void ShowError(string title, string message)
        {
            Show<Control>("error_dialog", p =>
            {
                var titleLabel = p.GetNode<Label>("%Title");
                var messageLabel = p.GetNode<Label>("%Message");
                var okBtn = p.GetNode<Button>("%OKButton");
                
                if (titleLabel != null) titleLabel.Text = title;
                if (messageLabel != null) messageLabel.Text = message;
                if (okBtn != null) okBtn.Pressed += () => Hide("error_dialog");
            });
        }

        public void ShowCampaignEnding(string ending, string briefing, int finalXp, int intelFound, string[] squadSurvived)
        {
            Show<Control>("campaign_ending", p =>
            {
                var endingLabel = p.GetNode<Label>("%EndingTitle");
                var briefingLabel = p.GetNode<Label>("%EndingBriefing");
                var xpLabel = p.GetNode<Label>("%FinalXP");
                var intelLabel = p.GetNode<Label>("%IntelFound");
                var squadLabel = p.GetNode<Label>("%SquadStatus");
                var continueBtn = p.GetNode<Button>("%ContinueButton");
                
                if (endingLabel != null) endingLabel.Text = ending.ToUpper() + " ENDING";
                if (briefingLabel != null) briefingLabel.Text = briefing;
                if (xpLabel != null) xpLabel.Text = $"FINAL XP: +{finalXp}";
                if (intelLabel != null) intelLabel.Text = $"INTEL: {intelFound}/42";
                if (squadLabel != null) squadLabel.Text = $"SQUAD SURVIVED: {string.Join(", ", squadSurvived)}";
if (continueBtn != null) continueBtn.Pressed += () => 
                { 
                    Hide("campaign_ending");
                    GetNode<GameManager>("/root/GameManager").ChangeState(GameState.MainMenu);
                };
            });
        }

        public void ShowNotification(string message, float duration = 3f, string type = "info")
        {
            var colors = new Dictionary<string, Color>
            {
                ["info"] = Colors.White,
                ["warning"] = Colors.Yellow,
                ["error"] = Colors.Red,
                ["success"] = Colors.Green
            };

            var label = new Label();
            label.Text = message;
            label.HorizontalAlignment = HorizontalAlignment.Center;
            label.VerticalAlignment = VerticalAlignment.Center;
            label.AddThemeColorOverride("font_color", colors.GetValueOrDefault(type, Colors.White));
            label.SizeFlagsHorizontal = Godot.Control.SizeFlags.ExpandFill;
            label.AddThemeConstantOverride("outline_size", 2);
            label.AddThemeColorOverride("font_outline_color", Colors.Black);

            _uiLayer.AddChild(label);
            label.AnchorLeft = 0.5f;
            label.AnchorRight = 0.5f;
            label.AnchorTop = 0.9f;
            label.AnchorBottom = 0.9f;
            label.OffsetLeft = -200;
            label.OffsetRight = 200;
            label.OffsetTop = -30;
            label.OffsetBottom = 30;

            var tween = GetTree().CreateTween();
            tween.TweenProperty(label, "modulate:a", 0f, 0.5f).SetDelay(duration - 0.5f);
            tween.TweenCallback(Callable.From(() => label.QueueFree()));
        }

        public void UpdatePlayerHUD(PlayerData.PlayerStats stats, PlayerData.WeaponLoadout loadout)
        {
            var hud = Get<Control>("hud");
            if (hud == null) return;

            var level = hud.GetNode<Label>("%Level");
            var xpBar = hud.GetNode<ProgressBar>("%XPBar");
            var coins = hud.GetNode<Label>("%Coins");
            var diamonds = hud.GetNode<Label>("%Diamonds");
            var primary = hud.GetNode<Label>("%PrimaryWeapon");
            var secondary = hud.GetNode<Label>("%SecondaryWeapon");
            var lethal = hud.GetNode<Label>("%Lethal");
            var tactical = hud.GetNode<Label>("%Tactical");
            
            if (level != null) level.Text = stats.Level.ToString();
            if (xpBar != null) 
            {
                xpBar.MaxValue = stats.XpToNextLevel;
                xpBar.Value = stats.Xp;
            }
            if (coins != null) coins.Text = stats.Coins.ToString("N0");
            if (diamonds != null) diamonds.Text = stats.Diamonds.ToString("N0");
            if (primary != null) primary.Text = loadout.Primary?.ToUpper() ?? "--";
            if (secondary != null) secondary.Text = loadout.Secondary?.ToUpper() ?? "--";
            if (lethal != null) lethal.Text = loadout.Lethal?.ToUpper() ?? "--";
            if (tactical != null) tactical.Text = loadout.Tactical?.ToUpper() ?? "--";
        }
    }
}