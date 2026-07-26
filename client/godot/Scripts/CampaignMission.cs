using System;
using System.Collections.Generic;
using System.Threading.Tasks;
using Godot;
using FrontlineCommando.Network;
using FrontlineCommando.Weapons;
using EncEncounterPreset = FrontlineCommando.Encounters.EncounterPreset;
using FrontlineCommando.Encounters;
using FrontlineCommando.Player;

namespace FrontlineCommando
{
    public partial class CampaignMission : Node3D
    {
        private string _nodeId;
        private CampaignManager _campaignManager;
        private PlayerData _playerData;
        private NetworkManager _networkManager;
        private UIManager _uiManager;
        private AudioManager _audioManager;
        private CutsceneManager _cutsceneManager;
        private EncounterManager _encounterManager;
        private PlayerController _player;
        private WeaponController _weaponController;
        private EncEncounterPreset _currentEncounterPreset;
        private bool _missionStarted = false;
        private bool _encounterActive = false;

        public override void _Ready()
        {
            _campaignManager = GetNode<CampaignManager>("/root/CampaignManager");
            _playerData = GetNode<PlayerData>("/root/PlayerData");
            _networkManager = GetNode<NetworkManager>("/root/NetworkManager");
            _uiManager = GetNode<UIManager>("/root/UIManager");
            _audioManager = GetNode<AudioManager>("/root/AudioManager");
            _cutsceneManager = GetNode<CutsceneManager>("/root/CutsceneManager");
            _encounterManager = GetNode<EncounterManager>("EncounterManager");
            _player = GetNode<PlayerController>("Player");
            _weaponController = GetNode<WeaponController>("Player/CameraPivot/WeaponController");

            // Connect events
            _campaignManager.OnEncounterStarted += OnEncounterStarted;
            _campaignManager.OnStoryAdvanced += OnStoryAdvanced;
            _encounterManager.OnEnemyDied += OnEnemyDied;
            _encounterManager.OnEncounterCompleted += OnEncounterCompleted;
            _encounterManager.OnDialogueTriggered += OnDialogueTriggered;
            _player.OnFire += OnPlayerFire;
            _weaponController.OnShoot += OnWeaponShoot;
            _weaponController.OnReloadStart += () => _uiManager.ShowNotification("RELOADING...", 2f);
            _weaponController.OnReloadComplete += () => _uiManager.ShowNotification("RELOAD COMPLETE", 1f);

            // Setup HUD
            _uiManager.Show<Control>("hud");
            _playerData.OnStatsChanged += () => _uiManager.UpdatePlayerHUD(_playerData.Stats, _playerData.Loadout);
        }

        public void Initialize(string nodeId)
        {
            _nodeId = nodeId;
            var node = _campaignManager.GetNode(nodeId);
            
            if (node != null)
            {
                // Show mission briefing first
                _uiManager.ShowMissionBriefing(node, async () =>
                {
                    await StartMission();
                });
            }
            else
            {
                StartMission();
            }
        }

        private async Task StartMission()
        {
            _missionStarted = true;
            
            // Equip player loadout
            EquipLoadout();

            // Load mission scene
            await LoadMissionScene();

            // Check for cutscene
            var cutsceneId = GetCutsceneForNode(_nodeId);
            if (!string.IsNullOrEmpty(cutsceneId))
            {
                await _cutsceneManager.PlayCutscene(cutsceneId);
            }

            // Start encounter if this node has one
            if (_campaignManager.CurrentNode != null && !string.IsNullOrEmpty(_campaignManager.CurrentNode.EncounterPreset))
            {
                // Will be triggered via campaign manager event
            }
            else
            {
                // No encounter - just play the mission
                _uiManager.ShowNotification("Mission started. Complete objectives.", 3f);
            }
        }

        private void EquipLoadout()
        {
            if (_playerData.Loadout.Primary != null)
            {
                var primaryWeapon = CreateWeaponInstance(_playerData.Loadout.Primary, _playerData.Loadout.PrimaryAttachments);
                _weaponController.EquipPrimary(primaryWeapon);
            }

            if (_playerData.Loadout.Secondary != null)
            {
                var secondaryWeapon = CreateWeaponInstance(_playerData.Loadout.Secondary, _playerData.Loadout.SecondaryAttachments);
                _weaponController.EquipSecondary(secondaryWeapon);
            }
        }

        private WeaponInstance CreateWeaponInstance(string weaponId, Dictionary<string, string> attachments)
        {
            var weaponDef = _playerData.GetWeaponDefinition(weaponId);
            if (weaponDef == null) return null;

            var instance = new WeaponInstance
            {
                InstanceId = Guid.NewGuid().ToString(),
                Data = new WeaponData
                {
                    WeaponId = weaponDef.Id,
                    DisplayName = weaponDef.Name,
                    Category = WeaponCategory.AssaultRifle,
                    Damage = weaponDef.Damage,
                    MagazineSize = weaponDef.Magazine,
                    MaxReserveAmmo = weaponDef.Magazine * 4,
                    FireRate = weaponDef.FireRate
                },
                CurrentAmmo = weaponDef.Magazine,
                ReserveAmmo = weaponDef.Magazine * 4
            };

            foreach (var (slotName, attachmentId) in attachments)
            {
                if (Enum.TryParse<AttachmentData.Slot>(slotName, true, out var slot))
                {
                    if (attachmentId != null)
                    {
                        var attachment = new AttachmentData
                        {
                            AttachmentId = attachmentId,
                            DisplayName = attachmentId,
                            AttachmentSlot = slot
                        };
                        instance.Attach(attachment);
                    }
                }
            }

            return instance;
        }

        private async Task LoadMissionScene()
        {
            // In production, load specific scene for this node
            // For now, use procedural generation based on node type
            var node = _campaignManager.CurrentNode;
            
            if (node?.EncounterPreset != null)
            {
                // Load encounter scene
            }
        }

        private void OnEncounterStarted(string presetId)
        {
            _encounterActive = true;
            _currentEncounterPreset = LoadEncounterPreset(presetId);
            
            if (_currentEncounterPreset != null)
            {
                _encounterManager.StartEncounter(_currentEncounterPreset);
                _audioManager.PlayMusic("combat");
            }
        }

        private void OnStoryAdvanced(Network.StoryAdvanceResponse result)
        {
            if (!string.IsNullOrEmpty(result.EncounterPreset))
            {
                _encounterActive = true;
            }
            else if (_encounterActive)
            {
                _encounterActive = false;
                _audioManager.PlayMusic("campaign");
            }
        }

        private void OnEnemyDied(EnemyInstance enemy)
        {
            _playerData.AddXp(enemy.Data.XpReward);
            _uiManager.AddKillFeedEntry("You", enemy.Data.DisplayName, "WEAPON", false);
            _uiManager.ShowXPNotification(enemy.Data.XpReward, "ENEMY ELIMINATED");
        }

        private void OnEncounterCompleted()
        {
            _encounterActive = false;
            _uiManager.ShowNotification("ENCOUNTER CLEARED", 3f, "success");
            _audioManager.PlaySFX2D("objective_complete");
            _audioManager.PlayMusic("campaign");
        }

        private void OnDialogueTriggered(string dialogue)
        {
            // Show as subtitle or in cutscene
            _uiManager.ShowNotification(dialogue, 5f, "info");
        }

        private void OnPlayerFire()
        {
            // Trigger weapon fire
        }

        private void OnWeaponShoot(Vector3 origin, Vector3 direction, float damage, string weaponId)
        {
            // Send to server for multiplayer
            if (_networkManager.WsConnected)
            {
                _networkManager.SendGameAction("shoot", new
                {
                    origin = new { origin.X, origin.Y, origin.Z },
                    direction = new { direction.X, direction.Y, direction.Z },
                    damage,
                    weapon_id = weaponId
                });
            }
        }

        public override void _Process(double delta)
        {
            if (!_missionStarted) return;

            // Update encounter
            if (_encounterActive)
            {
                _encounterManager.Update(delta);
            }

            // Check for mission completion conditions
            CheckMissionProgress();
        }

        private void CheckMissionProgress()
        {
            // Check if all objectives complete
            // In production, this would be driven by server state
        }

        private EncEncounterPreset LoadEncounterPreset(string presetId)
        {
            // Load from resources
            var path = $"res://Resources/Encounters/{presetId}.tres";
            return GD.Load<EncEncounterPreset>(path);
        }

        private string GetCutsceneForNode(string nodeId)
        {
            // Map node IDs to cutscene IDs
            if (nodeId.StartsWith("a1_") && nodeId != "a1_wake") return "act1_intro";
            if (nodeId == "a2_betrayal") return "act2_betrayal";
            if (nodeId.StartsWith("a3_") && nodeId.Contains("ending")) return "act3_ending";
            
            return null;
        }

        public override void _ExitTree()
        {
            _uiManager.Hide("hud");
            _encounterManager.EndEncounter();
        }

        public override void _Input(InputEvent @event)
        {
            if (@event.IsActionPressed("ui_cancel"))
            {
                GetNode<GameManager>("/root/GameManager").ChangeState(GameState.Paused);
            }
        }
    }
}