using System;
using System.Collections.Generic;
using Godot;
using PlayerCtrl = FrontlineCommando.Player.PlayerController;

namespace FrontlineCommando.Weapons
{
    public partial class WeaponController : Node3D
    {
        [Export] public Node3D WeaponHolder;
        [Export] public Camera3D Camera;

        private WeaponInstance _currentWeapon;
        private WeaponInstance _secondaryWeapon;
        private bool _isFiring = false;
        private bool _isReloading = false;
        private bool _isAiming = false;
        private float _fireTimer = 0f;
        private float _reloadTimer = 0f;
        private float _spread = 0f;
        private float _recoilPitch = 0f;
        private float _recoilYaw = 0f;
        private int _burstShotsFired = 0;
        private bool _burstActive = false;

        // Events
        public event Action<Vector3, Vector3, float, string> OnShoot; // origin, direction, damage, weaponId
        public event Action OnReloadStart;
        public event Action OnReloadComplete;
        public event Action<int, int> OnAmmoChanged; // current, reserve
        public event Action<WeaponInstance> OnWeaponSwitched;
        public event Action<bool> OnAimChanged;

        private PlayerCtrl _player;

        public override void _Ready()
        {
            _player = GetParent() as PlayerCtrl ?? GetNode<PlayerCtrl>("..");
            if (_player != null)
            {
                _player.OnFire += HandleFire;
                _player.OnReload += HandleReload;
                _player.OnAimChanged += HandleAimChange;
            }
        }

        public void EquipPrimary(WeaponInstance weapon)
        {
            _currentWeapon = weapon;
            _currentWeapon.CurrentAmmo = _currentWeapon.Data.MagazineSize;
            _currentWeapon.ReserveAmmo = _currentWeapon.Data.MaxReserveAmmo;
            SpawnWeaponModel();
            OnWeaponSwitched?.Invoke(_currentWeapon);
            OnAmmoChanged?.Invoke(_currentWeapon.CurrentAmmo, _currentWeapon.ReserveAmmo);
        }

        public void EquipSecondary(WeaponInstance weapon)
        {
            _secondaryWeapon = weapon;
        }

        public void SwitchWeapon()
        {
            if (_secondaryWeapon == null) return;

            var temp = _currentWeapon;
            _currentWeapon = _secondaryWeapon;
            _secondaryWeapon = temp;

            SpawnWeaponModel();
            OnWeaponSwitched?.Invoke(_currentWeapon);
            OnAmmoChanged?.Invoke(_currentWeapon.CurrentAmmo, _currentWeapon.ReserveAmmo);
        }

        private void SpawnWeaponModel()
        {
            // Clear existing model
            foreach (var child in WeaponHolder.GetChildren())
                child.QueueFree();

            if (_currentWeapon?.Data?.ViewModel != null)
            {
                var model = _currentWeapon.Data.ViewModel.Instantiate<Node3D>();
                WeaponHolder.AddChild(model);
                model.Position = _currentWeapon.Data.ViewModelOffset;
            }
        }

        public override void _Process(double delta)
        {
            float dt = (float)delta;

            UpdateTimers(dt);
            UpdateSpread(dt);
            UpdateRecoil(dt);
            UpdateADS(dt);
        }

        private void UpdateTimers(float dt)
        {
            if (_fireTimer > 0) _fireTimer -= dt;
            if (_reloadTimer > 0) _reloadTimer -= dt;
        }

        private void UpdateSpread(float dt)
        {
            if (_currentWeapon == null) return;

            var stats = _currentWeapon.GetFinalStats();
            float targetSpread = _isAiming ? stats.GetValueOrDefault("ads_spread", 0.2f) : stats.GetValueOrDefault("hip_spread", 2f);
            float decreaseRate = stats.GetValueOrDefault("spread_decrease", 4f);

            if (_isFiring)
            {
                float increaseRate = stats.GetValueOrDefault("spread_increase", 0.5f);
                _spread = Mathf.Min(_spread + increaseRate * dt, stats.GetValueOrDefault("max_spread", 10f));
            }
            else
            {
                _spread = Mathf.Max(_spread - decreaseRate * dt, 0f);
            }
        }

        private void UpdateRecoil(float dt)
        {
            var stats = _currentWeapon?.GetFinalStats();
            if (stats == null) return;

            float recovery = stats.GetValueOrDefault("recoil_recovery", 8f);
            _recoilPitch = Mathf.Lerp(_recoilPitch, 0f, dt * recovery);
            _recoilYaw = Mathf.Lerp(_recoilYaw, 0f, dt * recovery);
        }

        private void UpdateADS(float dt)
        {
            if (_currentWeapon == null) return;

            var stats = _currentWeapon.GetFinalStats();
            float targetFov = _isAiming ? 90f * stats.GetValueOrDefault("ads_speed_multiplier", 0.4f) : 90f;
            
            if (Camera != null)
            {
                Camera.Fov = Mathf.Lerp(Camera.Fov, targetFov, dt * 15f);
            }

            // Weapon position offset
            if (WeaponHolder != null && _currentWeapon.Data != null)
            {
                var targetPos = _isAiming ? _currentWeapon.Data.AdsOffset : _currentWeapon.Data.ViewModelOffset;
                WeaponHolder.Position = WeaponHolder.Position.Lerp(targetPos, dt * 10f);
            }
        }

        private void HandleFire()
        {
            if (_currentWeapon == null) return;
            if (_isReloading) return;
            if (_fireTimer > 0) return;
            if (_currentWeapon.CurrentAmmo <= 0)
            {
                PlayDryFireSound();
                return;
            }

            _isFiring = true;
            FireWeapon();
        }

        private void FireWeapon()
        {
            var stats = _currentWeapon.GetFinalStats();
            float fireRate = stats.GetValueOrDefault("fire_rate", 600f);
            _fireTimer = 60f / fireRate;

            // Apply recoil
            float vertRecoil = stats.GetValueOrDefault("recoil_vertical", 0.5f);
            float horRecoil = stats.GetValueOrDefault("recoil_horizontal", 0.2f);
            
            _recoilPitch -= vertRecoil * (1f + _spread * 0.1f);
            _recoilYaw += (float)GD.RandRange(-horRecoil, horRecoil);

            // Apply to player camera
            if (_player != null)
            {
                var camRot = _player.CameraPivot.Rotation;
                camRot.X += Mathf.DegToRad(vertRecoil * 0.5f);
                camRot.Y += Mathf.DegToRad((float)GD.RandRange(-horRecoil, horRecoil) * 0.5f);
                _player.CameraPivot.Rotation = camRot;
            }

            // Calculate spread direction
            Vector3 direction = -_player.Camera.GlobalTransform.Basis.Z;
            if (_spread > 0)
            {
                float spreadRad = Mathf.DegToRad(_spread);
                Vector3 right = _player.Camera.GlobalTransform.Basis.X;
                Vector3 up = _player.Camera.GlobalTransform.Basis.Y;
                direction = direction.Rotated(right, (float)GD.RandRange(-spreadRad, spreadRad))
                                .Rotated(up, (float)GD.RandRange(-spreadRad, spreadRad));
            }

            // Muzzle position
            Vector3 origin = _player.Camera.GlobalPosition + direction * 0.5f;

            // Damage
            float damage = stats.GetValueOrDefault("damage", 25f);
            float headshotMult = stats.GetValueOrDefault("headshot_multiplier", 2f);

            // Ammo
            _currentWeapon.CurrentAmmo--;
            OnAmmoChanged?.Invoke(_currentWeapon.CurrentAmmo, _currentWeapon.ReserveAmmo);

            // Effects
            SpawnMuzzleFlash();
            SpawnShellEject();
            PlayFireSound();

            // Raycast / projectile
            OnShoot?.Invoke(origin, direction, damage, _currentWeapon.Data.WeaponId);

            // Handle burst fire
            if (_currentWeapon.Data.FireMode == FireMode.Burst)
            {
                _burstShotsFired++;
                if (_burstShotsFired >= _currentWeapon.Data.BurstCount)
                {
                    _burstShotsFired = 0;
                    _fireTimer = _currentWeapon.Data.BurstDelay;
                }
            }
        }

        private void SpawnMuzzleFlash()
        {
            if (_currentWeapon?.Data?.MuzzleFlashEffect == null) return;
            
            var effect = GD.Load<PackedScene>(_currentWeapon.Data.MuzzleFlashEffect).Instantiate<GpuParticles3D>();
            WeaponHolder.AddChild(effect);
            effect.GlobalPosition = WeaponHolder.GetNodeOrNull<Node3D>("MuzzlePoint")?.GlobalPosition ?? WeaponHolder.GlobalPosition;
            effect.Emitting = true;
            effect.Finished += () => effect.QueueFree();
        }

        private void SpawnShellEject()
        {
            if (_currentWeapon?.Data?.ShellEjectEffect == null) return;

            var effect = GD.Load<PackedScene>(_currentWeapon.Data.ShellEjectEffect).Instantiate<RigidBody3D>();
            GetTree().Root.AddChild(effect);
            effect.GlobalPosition = WeaponHolder.GetNodeOrNull<Node3D>("EjectPoint")?.GlobalPosition ?? WeaponHolder.GlobalPosition;
            effect.GlobalRotation = WeaponHolder.GlobalRotation;
            effect.ApplyImpulse(Vector3.Right * 2f + Vector3.Up * 3f);
            effect.ApplyTorqueImpulse(new Vector3((float)GD.RandRange(-10, 10), (float)GD.RandRange(-10, 10), (float)GD.RandRange(-10, 10)));
        }

        private void PlayFireSound()
        {
            if (_currentWeapon?.Data?.FireSound != null)
            {
                GetNode<AudioManager>("/root/AudioManager")?.PlaySFX2D(_currentWeapon.Data.FireSound);
            }
        }

        private void PlayDryFireSound()
        {
            if (_currentWeapon?.Data?.DryFireSound != null)
            {
                GetNode<AudioManager>("/root/AudioManager")?.PlaySFX2D(_currentWeapon.Data.DryFireSound);
            }
        }

        private void HandleReload()
        {
            if (_currentWeapon == null) return;
            if (_isReloading) return;
            if (_currentWeapon.CurrentAmmo >= _currentWeapon.Data.MagazineSize) return;
            if (_currentWeapon.ReserveAmmo <= 0) return;

            _isReloading = true;
            _isFiring = false;

            var stats = _currentWeapon.GetFinalStats();
            bool emptyReload = _currentWeapon.CurrentAmmo == 0;
            _reloadTimer = emptyReload ? stats.GetValueOrDefault("reload_time_empty", 3.2f) : stats.GetValueOrDefault("reload_time", 2.5f);

            OnReloadStart?.Invoke();

            if (_currentWeapon.Data.ReloadSound != null)
            {
                GetNode<AudioManager>("/root/AudioManager")?.PlaySFX2D(_currentWeapon.Data.ReloadSound);
            }
        }

        private void HandleAimChange(bool aiming)
        {
            _isAiming = aiming;
            OnAimChanged?.Invoke(aiming);
        }

        private void CheckReloadComplete()
        {
            if (!_isReloading) return;
            if (_reloadTimer > 0) return;

            int needed = _currentWeapon.Data.MagazineSize - _currentWeapon.CurrentAmmo;
            int available = Math.Min(needed, _currentWeapon.ReserveAmmo);
            
            _currentWeapon.CurrentAmmo += available;
            _currentWeapon.ReserveAmmo -= available;

            _isReloading = false;
            OnReloadComplete?.Invoke();
            OnAmmoChanged?.Invoke(_currentWeapon.CurrentAmmo, _currentWeapon.ReserveAmmo);
        }

        public WeaponInstance GetCurrentWeapon() => _currentWeapon;
        public bool IsReloading => _isReloading;
        public bool IsAiming => _isAiming;
        public float GetSpread() => _spread;
        public Vector2 GetRecoil() => new Vector2(_recoilPitch, _recoilYaw);
    }
}