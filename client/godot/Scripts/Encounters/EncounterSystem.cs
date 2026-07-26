using System;
using System.Collections.Generic;
using System.Linq;
using Godot;

namespace FrontlineCommando.Encounters
{
    public enum EnemyType
    {
        Grunt,
        Heavy,
        Sniper,
        Commander,
        Vehicle,
        Drone,
        Sentry,
        Elite
    }

    public enum EnemyBehavior
    {
        Aggressive,
        Defensive,
        Flanking,
        Suppression,
        Patrol,
        Guard,
        Hunt,
        Retreat
    }

    public enum EncounterPhase
    {
        Sighting,
        Alarm,
        Combat,
        Resolved
    }

    public partial class EnemyData : Resource
    {
        [Export] public string EnemyId { get; set; }
        [Export] public string DisplayName { get; set; }
        [Export] public EnemyType Type { get; set; }
        [Export] public PackedScene Model { get; set; }

        [ExportGroup("Stats")]
        [Export] public int Health { get; set; } = 100;
        [Export] public int Armor { get; set; } = 0;
        [Export] public float MoveSpeed { get; set; } = 3f;
        [Export] public float RunSpeed { get; set; } = 6f;
        [Export] public float TurnSpeed { get; set; } = 5f;

        [ExportGroup("Combat")]
        [Export] public string WeaponId { get; set; }
        [Export] public float Accuracy { get; set; } = 0.7f;
        [Export] public float ReactionTime { get; set; } = 0.5f;
        [Export] public float EngagementRange { get; set; } = 30f;
        [Export] public float PreferredRange { get; set; } = 15f;
        [Export] public float BurstDuration { get; set; } = 2f;
        [Export] public float BurstCooldown { get; set; } = 3f;

        [ExportGroup("AI")]
        [Export] public EnemyBehavior DefaultBehavior { get; set; } = EnemyBehavior.Aggressive;
        [Export] public float DetectionRange { get; set; } = 25f;
        [Export] public float HearingRange { get; set; } = 15f;
        [Export] public float FOV { get; set; } = 120f;
        [Export] public bool CanFlank { get; set; } = true;
        [Export] public bool CanSuppress { get; set; } = true;
        [Export] public bool CanUseCover { get; set; } = true;
        [Export] public float GrenadeChance { get; set; } = 0.1f;
        [Export] public float GrenadeCooldown { get; set; } = 15f;

        [ExportGroup("Rewards")]
        [Export] public int XpReward { get; set; } = 50;
        [Export] public int CoinReward { get; set; } = 10;
        [Export] public string[] LootTable { get; set; } = Array.Empty<string>();
    }

    public partial class EncounterPreset : Resource
    {
        [Export] public string PresetId { get; set; }
        [Export] public string DisplayName { get; set; }
        [Export] public string Description { get; set; }
        [Export] public EnemySpawn[] Spawns { get; set; } = Array.Empty<EnemySpawn>();
        [Export] public WaveData[] Waves { get; set; } = Array.Empty<WaveData>();
        public Dictionary<string, float> DifficultyModifiers { get; set; } = new();
        [Export] public Vector3[] SpawnPoints { get; set; } = Array.Empty<Vector3>();
        [Export] public Vector3[] PatrolPoints { get; set; } = Array.Empty<Vector3>();
        [Export] public Vector3[] CoverPositions { get; set; } = Array.Empty<Vector3>();

        public Dictionary<EncounterPhase, string> PhaseDialogue { get; set; } = new();
    }

    public partial class EnemySpawn : Resource
    {
        [Export] public string EnemyId { get; set; }
        [Export] public int Count { get; set; } = 1;
        [Export] public EnemyBehavior Behavior { get; set; } = EnemyBehavior.Aggressive;
        [Export] public Vector3 Position { get; set; }
        [Export] public float SpawnDelay { get; set; } = 0f;
        [Export] public int WaveIndex { get; set; } = 0;
        [Export] public bool IsBoss { get; set; } = false;
    }

    public partial class WaveData : Resource
    {
        [Export] public int WaveNumber { get; set; }
        [Export] public EnemySpawn[] Spawns { get; set; } = Array.Empty<EnemySpawn>();
        [Export] public float DelayBeforeWave { get; set; } = 5f;
        [Export] public string WaveAnnouncement { get; set; }
        [Export] public bool IsBossWave { get; set; } = false;
    }

    public class EnemyInstance
    {
        public string InstanceId { get; set; }
        public EnemyData Data { get; set; }
        public CharacterBody3D Node { get; set; }
        public NavigationAgent3D NavAgent { get; set; }
        public AnimationPlayer AnimPlayer { get; set; }
        public Node3D WeaponNode { get; set; }
        public RayCast3D VisionRaycast { get; set; }

        public int CurrentHealth { get; set; }
        public int CurrentArmor { get; set; }
        public Vector3 TargetPosition { get; set; }
        public CharacterBody3D CurrentTarget { get; set; }
        public EnemyBehavior CurrentBehavior { get; set; }
        public EncounterPhase Phase { get; set; } = EncounterPhase.Sighting;

        public float LastSeenTargetTime { get; set; }
        public Vector3 LastKnownTargetPos { get; set; }
        public float BurstTimer { get; set; }
        public float BurstCooldownTimer { get; set; }
        public float GrenadeTimer { get; set; }
        public bool IsAlerted { get; set; }
        public bool IsSuppressed { get; set; }
        public float SuppressionTimer { get; set; }
        public Vector3 CoverPosition { get; set; }
        public bool IsInCover { get; set; }
        public bool IsFlanking { get; set; }
        public Vector3 FlankTarget { get; set; }
        public float SpawnDelay { get; set; }
        public string EnemyId { get; set; }
        public Vector3 Position { get; set; }
        public EnemyBehavior Behavior { get; set; }

        public float DistanceToTarget => CurrentTarget != null ? 
            GlobalPosition.DistanceTo(CurrentTarget.GlobalPosition) : float.MaxValue;

        public Vector3 GlobalPosition => Node?.GlobalPosition ?? Vector3.Zero;
        public bool IsAlive => CurrentHealth > 0;
    }

    public partial class EncounterManager : Node
    {
        private EncounterPreset _currentPreset;
        private List<EnemyInstance> _activeEnemies = new();
        private List<EnemyInstance> _pendingSpawns = new();
        private int _currentWave = -1;
        private float _waveTimer = 0f;
        private bool _encounterActive = false;
        private EncounterPhase _currentPhase = EncounterPhase.Sighting;

        // Events
        public event Action<EncounterPreset> OnEncounterStarted;
        public event Action<EncounterPhase> OnPhaseChanged;
        public event Action<EnemyInstance> OnEnemySpawned;
        public event Action<EnemyInstance> OnEnemyDied;
        public event Action<int> OnWaveStarted;
        public event Action OnEncounterCompleted;
        public event Action<string> OnDialogueTriggered;

        public EncounterPhase CurrentPhase => _currentPhase;
        public int CurrentWave => _currentWave;
        public int EnemiesRemaining => _activeEnemies.Count(e => e.IsAlive);
        public int TotalEnemies => _activeEnemies.Count + _pendingSpawns.Count;
        public IReadOnlyList<EnemyInstance> ActiveEnemies => _activeEnemies;

        public void StartEncounter(EncounterPreset preset)
        {
            _currentPreset = preset;
            _currentWave = -1;
            _activeEnemies.Clear();
            _pendingSpawns.Clear();
            _encounterActive = true;
            _currentPhase = EncounterPhase.Sighting;

            // Queue initial spawns (wave 0 or first wave)
            if (preset.Waves.Length > 0)
            {
                QueueWave(0);
            }
            else
            {
                foreach (var spawn in preset.Spawns)
                {
                    if (spawn.WaveIndex <= 0)
                        _pendingSpawns.Add(new EnemyInstance { /* will be filled in SpawnEnemy */ });
                }
            }

            OnEncounterStarted?.Invoke(preset);
            OnPhaseChanged?.Invoke(_currentPhase);
            
            // Trigger sighting dialogue
            if (preset.PhaseDialogue.TryGetValue(EncounterPhase.Sighting, out var dialogue))
                OnDialogueTriggered?.Invoke(dialogue);
        }

        public void Update(double delta)
        {
            if (!_encounterActive) return;

            float dt = (float)delta;

            // Update wave timer
            if (_waveTimer > 0)
            {
                _waveTimer -= dt;
                if (_waveTimer <= 0)
                {
                    SpawnNextWave();
                }
            }

            // Spawn pending enemies
            for (int i = _pendingSpawns.Count - 1; i >= 0; i--)
            {
                var spawn = _pendingSpawns[i];
                if (spawn.SpawnDelay <= 0)
                {
                    SpawnEnemy(spawn);
                    _pendingSpawns.RemoveAt(i);
                }
                else
                {
                    spawn.SpawnDelay -= dt;
                }
            }

            // Update active enemies
            foreach (var enemy in _activeEnemies)
            {
                if (!enemy.IsAlive) continue;
                UpdateEnemyAI(enemy, dt);
            }

            // Check phase transitions
            CheckPhaseTransitions();

            // Check encounter completion
            if (EnemiesRemaining == 0 && _pendingSpawns.Count == 0 && _currentWave >= _currentPreset.Waves.Length - 1)
            {
                CompleteEncounter();
            }
        }

        private void CheckPhaseTransitions()
        {
            int aliveCount = EnemiesRemaining;
            int totalCount = TotalEnemies;

            EncounterPhase newPhase = _currentPhase;

            if (aliveCount == 0)
                newPhase = EncounterPhase.Resolved;
            else if (aliveCount < totalCount * 0.3f && _currentPhase != EncounterPhase.Alarm)
                newPhase = EncounterPhase.Combat;
            else if (aliveCount < totalCount && _currentPhase == EncounterPhase.Sighting)
                newPhase = EncounterPhase.Alarm;

            if (newPhase != _currentPhase)
            {
                _currentPhase = newPhase;
                OnPhaseChanged?.Invoke(_currentPhase);

                if (_currentPreset.PhaseDialogue.TryGetValue(_currentPhase, out var dialogue))
                    OnDialogueTriggered?.Invoke(dialogue);
            }
        }

        private void QueueWave(int waveIndex)
        {
            if (waveIndex >= _currentPreset.Waves.Length) return;

            var wave = _currentPreset.Waves[waveIndex];
            _waveTimer = wave.DelayBeforeWave;
            _currentWave = waveIndex;

            foreach (var spawn in wave.Spawns)
            {
                var instance = new EnemyInstance
                {
                    // Data will be set in SpawnEnemy
                };
                instance.SpawnDelay = spawn.SpawnDelay;
                _pendingSpawns.Add(instance);
            }

            OnWaveStarted?.Invoke(waveIndex);

            if (!string.IsNullOrEmpty(wave.WaveAnnouncement))
                OnDialogueTriggered?.Invoke(wave.WaveAnnouncement);
        }

        private void SpawnNextWave()
        {
            QueueWave(_currentWave + 1);
        }

        private void SpawnEnemy(EnemyInstance spawnData)
        {
            // Get enemy data from database
            var enemyData = GetEnemyData(spawnData.EnemyId);
            if (enemyData == null) return;

            var instance = enemyData.Model.Instantiate<CharacterBody3D>();
            GetTree().Root.AddChild(instance);
            instance.GlobalPosition = spawnData.Position;

            var enemy = new EnemyInstance
            {
                InstanceId = Guid.NewGuid().ToString(),
                Data = enemyData,
                Node = instance,
                CurrentHealth = enemyData.Health,
                CurrentArmor = enemyData.Armor,
                CurrentBehavior = spawnData.Behavior,
                Phase = _currentPhase
            };

            // Setup components
            enemy.NavAgent = instance.GetNode<NavigationAgent3D>("NavigationAgent3D");
            enemy.AnimPlayer = instance.GetNode<AnimationPlayer>("AnimationPlayer");
            enemy.WeaponNode = instance.GetNodeOrNull<Node3D>("WeaponHolder");
            enemy.VisionRaycast = instance.GetNodeOrNull<RayCast3D>("VisionRaycast");

            _activeEnemies.Add(enemy);
            OnEnemySpawned?.Invoke(enemy);
        }

        private void UpdateEnemyAI(EnemyInstance enemy, float dt)
        {
            if (enemy.CurrentTarget == null)
            {
                FindTarget(enemy);
            }

            if (enemy.CurrentTarget != null)
            {
                UpdateCombatBehavior(enemy, dt);
            }
            else
            {
                UpdatePatrolBehavior(enemy, dt);
            }

            // Update timers
            enemy.BurstTimer = Math.Max(0, enemy.BurstTimer - dt);
            enemy.BurstCooldownTimer = Math.Max(0, enemy.BurstCooldownTimer - dt);
            enemy.GrenadeTimer = Math.Max(0, enemy.GrenadeTimer - dt);
            enemy.SuppressionTimer = Math.Max(0, enemy.SuppressionTimer - dt);
            
            if (enemy.SuppressionTimer <= 0)
                enemy.IsSuppressed = false;

            // Animation
            UpdateAnimations(enemy);
        }

        private void FindTarget(EnemyInstance enemy)
        {
            // Find closest player in detection range
            var players = GetTree().GetNodesInGroup("players");
            float closestDist = enemy.Data.DetectionRange;
            CharacterBody3D closest = null;

            foreach (var player in players)
            {
                if (player is CharacterBody3D body)
                {
                    float dist = enemy.GlobalPosition.DistanceTo(body.GlobalPosition);
                    if (dist < closestDist && HasLineOfSight(enemy, body))
                    {
                        closestDist = dist;
                        closest = body;
                    }
                }
            }

            if (closest != null)
            {
                enemy.CurrentTarget = closest;
                enemy.LastKnownTargetPos = closest.GlobalPosition;
                enemy.LastSeenTargetTime = Time.GetTicksMsec() / 1000f;
                enemy.IsAlerted = true;
                
                // Alert nearby enemies
                AlertNearbyEnemies(enemy);
            }
        }

        private void UpdateCombatBehavior(EnemyInstance enemy, float dt)
        {
            float dist = enemy.DistanceToTarget;
            var data = enemy.Data;

            // Behavior state machine
            switch (enemy.CurrentBehavior)
            {
                case EnemyBehavior.Aggressive:
                    if (dist > data.PreferredRange)
                        MoveToTarget(enemy, enemy.CurrentTarget.GlobalPosition);
                    else
                        StrafeAndShoot(enemy, dt);
                    break;

                case EnemyBehavior.Defensive:
                    if (!enemy.IsInCover)
                        FindCover(enemy);
                    else
                        PeekAndShoot(enemy, dt);
                    break;

                case EnemyBehavior.Flanking:
                    if (!enemy.IsFlanking)
                        CalculateFlank(enemy);
                    else
                        MoveToTarget(enemy, enemy.FlankTarget);
                    break;

                case EnemyBehavior.Suppression:
                    SuppressiveFire(enemy, dt);
                    break;
            }

            // Common combat logic
            if (CanShoot(enemy))
                Shoot(enemy);

            // Grenade logic
            if (enemy.GrenadeTimer <= 0 && GD.Randf() < data.GrenadeChance && dist < 15f)
                ThrowGrenade(enemy);
        }

        private void MoveToTarget(EnemyInstance enemy, Vector3 target)
        {
            if (enemy.NavAgent != null)
            {
                enemy.NavAgent.TargetPosition = target;
                var nextPos = enemy.NavAgent.GetNextPathPosition();
                enemy.Node.Velocity = (nextPos - enemy.GlobalPosition).Normalized() * enemy.Data.MoveSpeed;
                enemy.Node.MoveAndSlide();
            }
        }

        private void StrafeAndShoot(EnemyInstance enemy, float dt)
        {
            // Strafe left/right while shooting
            float strafeDir = Math.Sign((float)GD.RandRange(-1, 1));
            Vector3 strafe = enemy.Node.GlobalTransform.Basis.X * strafeDir * enemy.Data.MoveSpeed * 0.5f;
            enemy.Node.Velocity = strafe;
            enemy.Node.MoveAndSlide();
        }

        private void FindCover(EnemyInstance enemy)
        {
            if (_currentPreset.CoverPositions.Length == 0) return;

            Vector3 bestCover = Vector3.Zero;
            float bestScore = -1;

            foreach (var cover in _currentPreset.CoverPositions)
            {
                float distToCover = enemy.GlobalPosition.DistanceTo(cover);
                float distToTarget = enemy.CurrentTarget.GlobalPosition.DistanceTo(cover);
                
                // Prefer cover between enemy and target
                if (distToCover < 10f && distToTarget > distToCover)
                {
                    float score = 10f - distToCover + distToTarget * 0.5f;
                    if (score > bestScore)
                    {
                        bestScore = score;
                        bestCover = cover;
                    }
                }
            }

            if (bestCover != Vector3.Zero)
            {
                enemy.CoverPosition = bestCover;
                enemy.IsInCover = true;
            }
        }

        private void PeekAndShoot(EnemyInstance enemy, float dt)
        {
            // Pop out of cover, shoot, go back
            // Simplified: just shoot from cover position
            if (CanShoot(enemy))
                Shoot(enemy);
        }

        private void CalculateFlank(EnemyInstance enemy)
        {
            if (enemy.CurrentTarget == null) return;

            Vector3 toTarget = (enemy.CurrentTarget.GlobalPosition - enemy.GlobalPosition).Normalized();
            Vector3 flankDir = new Vector3(-toTarget.Z, 0, toTarget.X) * (GD.Randf() > 0.5f ? 1 : -1);
            enemy.FlankTarget = enemy.CurrentTarget.GlobalPosition + flankDir * 10f;
            enemy.IsFlanking = true;
        }

        private void SuppressiveFire(EnemyInstance enemy, float dt)
        {
            // Fire continuously to pin down target
            if (enemy.BurstTimer <= 0)
            {
                enemy.BurstTimer = enemy.Data.BurstDuration;
                enemy.BurstCooldownTimer = enemy.Data.BurstCooldown;
            }

            if (enemy.BurstTimer > 0)
            {
                Shoot(enemy);
            }
        }

        private bool CanShoot(EnemyInstance enemy)
        {
            if (enemy.CurrentTarget == null) return false;
            if (enemy.IsSuppressed) return false;
            if (enemy.BurstCooldownTimer > 0) return false;
            
            float dist = enemy.DistanceToTarget;
            if (dist > enemy.Data.EngagementRange) return false;

            return HasLineOfSight(enemy, enemy.CurrentTarget);
        }

        private void Shoot(EnemyInstance enemy)
        {
            if (enemy.WeaponNode == null) return;

            // Get weapon data and fire
            // This would integrate with the weapon system
            enemy.BurstTimer = enemy.Data.BurstDuration;
            enemy.BurstCooldownTimer = enemy.Data.BurstCooldown;
        }

        private void ThrowGrenade(EnemyInstance enemy)
        {
            enemy.GrenadeTimer = enemy.Data.GrenadeCooldown;
            // Spawn grenade projectile
        }

        private void AlertNearbyEnemies(EnemyInstance spotter)
        {
            foreach (var enemy in _activeEnemies)
            {
                if (enemy == spotter || enemy.IsAlerted) continue;
                
                float dist = spotter.GlobalPosition.DistanceTo(enemy.GlobalPosition);
                if (dist < spotter.Data.HearingRange)
                {
                    enemy.IsAlerted = true;
                    enemy.LastKnownTargetPos = spotter.LastKnownTargetPos;
                }
            }
        }

        private void UpdatePatrolBehavior(EnemyInstance enemy, float dt)
        {
            // Patrol between patrol points
            if (_currentPreset.PatrolPoints.Length > 0)
            {
                // Simple patrol logic
            }
        }

        private void UpdateAnimations(EnemyInstance enemy)
        {
            if (enemy.AnimPlayer == null) return;

            string anim = "idle";
            if (enemy.Node.Velocity.Length() > 0.5f)
                anim = "walk";
            if (enemy.CurrentTarget != null && enemy.IsAlerted)
                anim = "combat_idle";
            if (enemy.IsSuppressed)
                anim = "suppressed";

            if (enemy.AnimPlayer.CurrentAnimation != anim)
                enemy.AnimPlayer.Play(anim);
        }

        private bool HasLineOfSight(EnemyInstance enemy, CharacterBody3D target)
        {
            if (enemy.VisionRaycast == null) return true;

            enemy.VisionRaycast.TargetPosition = target.GlobalPosition - enemy.GlobalPosition;
            enemy.VisionRaycast.ForceRaycastUpdate();
            return enemy.VisionRaycast.IsColliding() && enemy.VisionRaycast.GetCollider() == target;
        }

        public void OnEnemyDamaged(EnemyInstance enemy, int damage, Vector3 hitDirection, bool isHeadshot)
        {
            if (!enemy.IsAlive) return;

            // Apply damage to armor first
            int armorDamage = Math.Min(enemy.CurrentArmor, damage);
            enemy.CurrentArmor -= armorDamage;
            damage -= armorDamage;

            enemy.CurrentHealth -= damage;

            // Suppression effect
            enemy.IsSuppressed = true;
            enemy.SuppressionTimer = 2f;

            // Alert if not already
            if (!enemy.IsAlerted)
            {
                enemy.IsAlerted = true;
                AlertNearbyEnemies(enemy);
            }

            // Check death
            if (enemy.CurrentHealth <= 0)
            {
                KillEnemy(enemy);
            }
        }

        private void KillEnemy(EnemyInstance enemy)
        {
            enemy.CurrentHealth = 0;
            enemy.Node.SetCollisionLayerValue(1, false);
            enemy.Node.SetCollisionMaskValue(1, false);
            
            if (enemy.AnimPlayer != null)
                enemy.AnimPlayer.Play("death");

            OnEnemyDied?.Invoke(enemy);

            // Award XP
            var playerData = GetNode<PlayerData>("/root/PlayerData");
            playerData?.AddXp(enemy.Data.XpReward);
        }

        private void CompleteEncounter()
        {
            _encounterActive = false;
            _currentPhase = EncounterPhase.Resolved;
            OnPhaseChanged?.Invoke(_currentPhase);
            OnEncounterCompleted?.Invoke();

            if (_currentPreset.PhaseDialogue.TryGetValue(EncounterPhase.Resolved, out var dialogue))
                OnDialogueTriggered?.Invoke(dialogue);
        }

        public void EndEncounter()
        {
            _encounterActive = false;
            
            // Clean up enemies
            foreach (var enemy in _activeEnemies)
            {
                enemy.Node?.QueueFree();
            }
            _activeEnemies.Clear();
            _pendingSpawns.Clear();
        }

        private EnemyData GetEnemyData(string enemyId)
        {
            // In production, load from resource database
            // For now, create default data
            return new EnemyData
            {
                EnemyId = enemyId,
                DisplayName = enemyId,
                Health = 100,
                MoveSpeed = 3f,
                WeaponId = "ar_m4"
            };
        }
    }
}