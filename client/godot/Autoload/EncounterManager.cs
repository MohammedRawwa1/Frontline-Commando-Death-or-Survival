using System;
using System.Collections.Generic;
using System.Linq;
using Godot;
using FrontlineCommando.Encounters;

namespace FrontlineCommando
{
    public partial class EncounterManager : Node
    {
        private EncounterPreset _currentPreset;
        private List<EnemyInstance> _activeEnemies = new();
        private int _currentWave = -1;
        private float _waveTimer = 0f;
        private bool _encounterActive = false;

        public event Action<EncounterPreset> OnEncounterStarted;
        public event Action<EncounterPhase> OnPhaseChanged;
        public event Action<EnemyInstance> OnEnemySpawned;
        public event Action<EnemyInstance> OnEnemyDied;
        public event Action<int> OnWaveStarted;
        public event Action OnEncounterCompleted;
        public event Action<string> OnDialogueTriggered;

        public EncounterPhase CurrentPhase { get; private set; } = EncounterPhase.Sighting;
        public int CurrentWave => _currentWave;
        public int EnemiesRemaining => _activeEnemies.Count(e => e.IsAlive);
        public int TotalEnemies => _activeEnemies.Count;
        public IReadOnlyList<EnemyInstance> ActiveEnemies => _activeEnemies;

        public void StartEncounter(EncounterPreset preset)
        {
            _currentPreset = preset;
            _currentWave = -1;
            _activeEnemies.Clear();
            _encounterActive = true;
            CurrentPhase = EncounterPhase.Sighting;

            OnEncounterStarted?.Invoke(preset);
            OnPhaseChanged?.Invoke(CurrentPhase);

            if (preset.PhaseDialogue.TryGetValue(EncounterPhase.Sighting, out var dialogue))
                OnDialogueTriggered?.Invoke(dialogue);

            // Start first wave
            if (preset.Waves.Length > 0)
            {
                QueueWave(0);
            }
            else
            {
                // Spawn initial enemies from spawns array
                foreach (var spawn in preset.Spawns)
                {
                    if (spawn.WaveIndex <= 0)
                        SpawnEnemy(spawn);
                }
            }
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

            // Update enemy AI
            foreach (var enemy in _activeEnemies)
            {
                if (!enemy.IsAlive) continue;
                UpdateEnemyAI(enemy, dt);
            }

            // Check phase transitions
            CheckPhaseTransitions();

            // Check completion
            if (EnemiesRemaining == 0 && _waveTimer <= 0 && _currentWave >= _currentPreset.Waves.Length - 1)
            {
                CompleteEncounter();
            }
        }

        private void QueueWave(int waveIndex)
        {
            if (waveIndex >= _currentPreset.Waves.Length) return;

            var wave = _currentPreset.Waves[waveIndex];
            _waveTimer = wave.DelayBeforeWave;
            _currentWave = waveIndex;

            OnWaveStarted?.Invoke(waveIndex);

            if (!string.IsNullOrEmpty(wave.WaveAnnouncement))
                OnDialogueTriggered?.Invoke(wave.WaveAnnouncement);
        }

        private void SpawnNextWave()
        {
            if (_currentPreset == null) return;

            var wave = _currentPreset.Waves[_currentWave];
            foreach (var spawn in wave.Spawns)
            {
                SpawnEnemy(spawn);
            }

            // Check if there's a next wave
            if (_currentWave + 1 < _currentPreset.Waves.Length)
            {
                QueueWave(_currentWave + 1);
            }
        }

        private void SpawnEnemy(EnemySpawn spawnData)
        {
            var enemyData = GetEnemyData(spawnData.EnemyId);
            if (enemyData == null) return;

            var instance = new EnemyInstance
            {
                InstanceId = Guid.NewGuid().ToString(),
                Data = enemyData,
                CurrentHealth = enemyData.Health,
                CurrentArmor = enemyData.Armor,
                CurrentBehavior = spawnData.Behavior,
                Phase = CurrentPhase,
            };

            // In a real implementation, this would instantiate the scene
            // var node = enemyData.Model.Instantiate<CharacterBody3D>();
            // instance.Node = node;
            // GetTree().Root.AddChild(node);
            // node.GlobalPosition = spawnData.Position;

            _activeEnemies.Add(instance);
            OnEnemySpawned?.Invoke(instance);
        }

        private void UpdateEnemyAI(EnemyInstance enemy, float dt)
        {
            // Update timers
            enemy.BurstTimer = Math.Max(0, enemy.BurstTimer - dt);
            enemy.BurstCooldownTimer = Math.Max(0, enemy.BurstCooldownTimer - dt);
            enemy.GrenadeTimer = Math.Max(0, enemy.GrenadeTimer - dt);
            enemy.SuppressionTimer = Math.Max(0, enemy.SuppressionTimer - dt);

            if (enemy.SuppressionTimer <= 0)
                enemy.IsSuppressed = false;

            // Behavior state machine
            switch (enemy.CurrentBehavior)
            {
                case EnemyBehavior.Aggressive:
                    UpdateAggressiveBehavior(enemy, dt);
                    break;
                case EnemyBehavior.Defensive:
                    UpdateDefensiveBehavior(enemy, dt);
                    break;
                case EnemyBehavior.Flanking:
                    UpdateFlankingBehavior(enemy, dt);
                    break;
                case EnemyBehavior.Suppression:
                    UpdateSuppressionBehavior(enemy, dt);
                    break;
                case EnemyBehavior.Hunt:
                    UpdateHuntBehavior(enemy, dt);
                    break;
            }

            // Common combat logic
            if (enemy.CurrentTarget != null)
            {
                UpdateCombat(enemy, dt);
            }
            else
            {
                FindTarget(enemy);
            }
        }

        private void UpdateAggressiveBehavior(EnemyInstance enemy, float dt)
        {
            if (enemy.CurrentTarget == null) return;

            float dist = enemy.DistanceToTarget;
            var data = enemy.Data;

            if (dist > data.PreferredRange)
            {
                // Move closer
                MoveTowardsTarget(enemy);
            }
            else
            {
                // Strafe and shoot
                StrafeAndShoot(enemy, dt);
            }
        }

        private void UpdateDefensiveBehavior(EnemyInstance enemy, float dt)
        {
            if (!enemy.IsInCover)
            {
                FindCover(enemy);
            }
            else
            {
                PeekAndShoot(enemy, dt);
            }
        }

        private void UpdateFlankingBehavior(EnemyInstance enemy, float dt)
        {
            if (!enemy.IsFlanking)
            {
                CalculateFlank(enemy);
            }
            else
            {
                MoveToFlankPosition(enemy);
            }
        }

        private void UpdateSuppressionBehavior(EnemyInstance enemy, float dt)
        {
            if (enemy.BurstTimer <= 0)
            {
                enemy.BurstTimer = enemy.Data.BurstDuration;
                enemy.BurstCooldownTimer = enemy.Data.BurstCooldown;
            }

            if (enemy.BurstTimer > 0)
            {
                SuppressiveFire(enemy);
            }
        }

        private void UpdateHuntBehavior(EnemyInstance enemy, float dt)
        {
            if (enemy.LastKnownTargetPos != Vector3.Zero)
            {
                MoveToPosition(enemy, enemy.LastKnownTargetPos);
            }
            else
            {
                Patrol(enemy, dt);
            }
        }

        private void UpdateCombat(EnemyInstance enemy, float dt)
        {
            if (enemy.IsSuppressed) return;

            float dist = enemy.DistanceToTarget;
            var data = enemy.Data;

            if (dist > data.EngagementRange) return;

            if (CanShoot(enemy))
            {
                Shoot(enemy);
            }
        }

        private bool CanShoot(EnemyInstance enemy)
        {
            if (enemy.BurstCooldownTimer > 0) return false;
            if (!HasLineOfSight(enemy)) return false;
            return true;
        }

        private void Shoot(EnemyInstance enemy)
        {
            // Fire weapon - would integrate with weapon system
            enemy.BurstTimer = enemy.Data.BurstDuration;
            enemy.BurstCooldownTimer = enemy.Data.BurstCooldown;

            // Grenade logic
            if (enemy.GrenadeTimer <= 0 && GD.Randf() < enemy.Data.GrenadeChance && enemy.DistanceToTarget < 15f)
            {
                ThrowGrenade(enemy);
            }
        }

        private void FindTarget(EnemyInstance enemy)
        {
            // Find closest player in detection range
            // Simplified - in real game would check all players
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

        private bool HasLineOfSight(EnemyInstance enemy, CharacterBody3D? target = null)
        {
            target ??= enemy.CurrentTarget;
            if (target == null) return false;

            // Raycast from enemy to target
            var spaceState = GetViewport().GetWorld3D().DirectSpaceState;
            var query = PhysicsRayQueryParameters3D.Create(enemy.GlobalPosition, target.GlobalPosition);
            query.Exclude = new Godot.Collections.Array<Rid> { enemy.Node?.GetRid() ?? new Rid() };
            query.CollisionMask = 1 | 2 | 4;

            var result = spaceState.IntersectRay(query);
            return result.Count == 0 || (result.ContainsKey("collider") && result["collider"].AsGodotObject() == target);
        }

        private void MoveTowardsTarget(EnemyInstance enemy)
        {
            if (enemy.NavAgent == null) return;
            enemy.NavAgent.TargetPosition = enemy.CurrentTarget.GlobalPosition;
            var nextPos = enemy.NavAgent.GetNextPathPosition();
            enemy.Node.Velocity = (nextPos - enemy.GlobalPosition).Normalized() * enemy.Data.MoveSpeed;
            enemy.Node.MoveAndSlide();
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
                float distToTarget = enemy.CurrentTarget?.GlobalPosition.DistanceTo(cover) ?? 0;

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
            if (enemy.BurstTimer <= 0)
            {
                enemy.BurstTimer = enemy.Data.BurstDuration;
                enemy.BurstCooldownTimer = enemy.Data.BurstCooldown;
                Shoot(enemy);
            }
        }

        private void CalculateFlank(EnemyInstance enemy)
        {
            if (enemy.CurrentTarget == null) return;

            Vector3 toTarget = (enemy.CurrentTarget.GlobalPosition - enemy.GlobalPosition).Normalized();
            Vector3 flankDir = new Vector3(-toTarget.Z, 0, toTarget.X) * (GD.Randf() > 0.5f ? 1 : -1);
            enemy.FlankTarget = enemy.CurrentTarget.GlobalPosition + flankDir * 10f;
            enemy.IsFlanking = true;
        }

        private void MoveToFlankPosition(EnemyInstance enemy)
        {
            float dist = enemy.GlobalPosition.DistanceTo(enemy.FlankTarget);
            if (dist < 2f)
            {
                enemy.IsFlanking = false;
                enemy.CurrentBehavior = EnemyBehavior.Aggressive;
            }
            else
            {
                MoveToPosition(enemy, enemy.FlankTarget);
            }
        }

        private void SuppressiveFire(EnemyInstance enemy)
        {
            // Fire continuously to pin down target
            Shoot(enemy);
        }

        private void ThrowGrenade(EnemyInstance enemy)
        {
            enemy.GrenadeTimer = enemy.Data.GrenadeCooldown;
            // Spawn grenade projectile
        }

        private void MoveToPosition(EnemyInstance enemy, Vector3 target)
        {
            if (enemy.NavAgent == null) return;
            enemy.NavAgent.TargetPosition = target;
            var nextPos = enemy.NavAgent.GetNextPathPosition();
            enemy.Node.Velocity = (nextPos - enemy.GlobalPosition).Normalized() * enemy.Data.MoveSpeed;
            enemy.Node.MoveAndSlide();
        }

        private void Patrol(EnemyInstance enemy, float dt)
        {
            // Simple patrol between patrol points
            if (_currentPreset.PatrolPoints.Length > 0)
            {
                // Implementation would cycle through patrol points
            }
        }

        private void CheckPhaseTransitions()
        {
            int aliveCount = EnemiesRemaining;
            int totalCount = TotalEnemies;

            EncounterPhase newPhase = CurrentPhase;

            if (aliveCount == 0)
                newPhase = EncounterPhase.Resolved;
            else if (aliveCount < totalCount * 0.3f && CurrentPhase != EncounterPhase.Alarm)
                newPhase = EncounterPhase.Combat;
            else if (aliveCount < totalCount && CurrentPhase == EncounterPhase.Sighting)
                newPhase = EncounterPhase.Alarm;

            if (newPhase != CurrentPhase)
            {
                CurrentPhase = newPhase;
                OnPhaseChanged?.Invoke(CurrentPhase);

                foreach (var enemy in _activeEnemies)
                {
                    enemy.Phase = CurrentPhase;
                }

                if (_currentPreset.PhaseDialogue.TryGetValue(CurrentPhase, out var dialogue))
                    OnDialogueTriggered?.Invoke(dialogue);
            }
        }

        private void CompleteEncounter()
        {
            _encounterActive = false;
            CurrentPhase = EncounterPhase.Resolved;
            OnPhaseChanged?.Invoke(CurrentPhase);

            if (_currentPreset.PhaseDialogue.TryGetValue(EncounterPhase.Resolved, out var dialogue))
                OnDialogueTriggered?.Invoke(dialogue);

            OnEncounterCompleted?.Invoke();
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
            enemy.Node?.SetCollisionLayerValue(1, false);
            enemy.Node?.SetCollisionMaskValue(1, false);

            // Play death animation
            // enemy.AnimPlayer?.Play("death");

            OnEnemyDied?.Invoke(enemy);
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
        }

        private EnemyData GetEnemyData(string enemyId)
        {
            // In production, load from resource database
            // For now, return default data
            return new EnemyData
            {
                EnemyId = enemyId,
                DisplayName = enemyId,
                Health = 100,
                Armor = 0,
                MoveSpeed = 3f,
                RunSpeed = 6f,
                TurnSpeed = 5f,
                WeaponId = "ar_m4",
                Accuracy = 0.7f,
                ReactionTime = 0.5f,
                EngagementRange = 30f,
                PreferredRange = 15f,
                BurstDuration = 2f,
                BurstCooldown = 3f,
                DefaultBehavior = EnemyBehavior.Aggressive,
                DetectionRange = 25f,
                HearingRange = 15f,
                FOV = 120f,
                CanFlank = true,
                CanSuppress = true,
                CanUseCover = true,
                GrenadeChance = 0.1f,
                GrenadeCooldown = 15f,
                XpReward = 50,
                CoinReward = 10
            };
        }
    }
}