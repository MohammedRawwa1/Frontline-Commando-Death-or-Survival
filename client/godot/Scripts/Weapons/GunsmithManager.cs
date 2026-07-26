using System;
using System.Collections.Generic;
using Godot;

namespace FrontlineCommando.Weapons
{
    public partial class GunsmithManager : Node
    {
        private WeaponInstance _currentWeapon;
        private Dictionary<AttachmentData.Slot, AttachmentData> _selectedAttachments = new();
        private Dictionary<AttachmentData.Slot, List<AttachmentData>> _availableAttachments = new();

        public event Action<WeaponInstance> OnWeaponSelected;
        public event Action<AttachmentData.Slot, AttachmentData?> OnAttachmentChanged;
        public event Action OnStatsUpdated;

        public override void _Ready()
        {
            InitializeAvailableAttachments();
        }

        private void InitializeAvailableAttachments()
        {
            foreach (AttachmentData.Slot slot in Enum.GetValues(typeof(AttachmentData.Slot)))
            {
                _availableAttachments[slot] = new List<AttachmentData>();
            }

            // In production, load from database/server
            // For now, create some example attachments
            CreateExampleAttachments();
        }

        private void CreateExampleAttachments()
        {
            // Optics
            AddAttachment(new AttachmentData
            {
                AttachmentId = "optic_reddot",
                DisplayName = "Red Dot Sight",
                AttachmentSlot = AttachmentData.Slot.Optic,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.SMG, WeaponCategory.DMR },
                Description = "Reflex sight for fast target acquisition",
                AdsSpeedMult = 0.9f,
                HipSpreadMult = 0.95f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "optic_holo",
                DisplayName = "Holographic Sight",
                AttachmentSlot = AttachmentData.Slot.Optic,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.SMG },
                Description = "Holographic reticle with 1x magnification",
                AdsSpeedMult = 0.85f,
                AdsSpreadMult = 0.9f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "optic_acog",
                DisplayName = "ACOG 4x",
                AttachmentSlot = AttachmentData.Slot.Optic,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.DMR, WeaponCategory.Sniper },
                Description = "4x magnification for medium range",
                AdsSpeedMult = 1.3f,
                AdsSpreadMult = 0.7f,
                RangeMult = 1.2f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "optic_sniper",
                DisplayName = "Sniper Scope 8-16x",
                AttachmentSlot = AttachmentData.Slot.Optic,
                CompatibleCategories = new[] { WeaponCategory.Sniper },
                Description = "Variable zoom for long range engagement",
                AdsSpeedMult = 1.5f,
                AdsSpreadMult = 0.5f,
                RangeMult = 1.5f
            });

            // Barrels
            AddAttachment(new AttachmentData
            {
                AttachmentId = "barrel_suppressor",
                DisplayName = "Suppressor",
                AttachmentSlot = AttachmentData.Slot.Barrel,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.SMG, WeaponCategory.Sniper, WeaponCategory.DMR },
                Description = "Reduces muzzle flash and sound signature",
                Suppressor = true,
                NoMuzzleFlash = true,
                DamageMult = 0.9f,
                RangeMult = 0.9f,
                RecoilVerticalMult = 0.9f,
                AdsSpeedMult = 1.1f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "barrel_compensator",
                DisplayName = "Compensator",
                AttachmentSlot = AttachmentData.Slot.Barrel,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.LMG, WeaponCategory.DMR },
                Description = "Reduces vertical recoil",
                RecoilVerticalMult = 0.7f,
                RecoilHorizontalMult = 1.1f,
                HipSpreadMult = 1.1f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "barrel_long",
                DisplayName = "Long Barrel",
                AttachmentSlot = AttachmentData.Slot.Barrel,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.DMR, WeaponCategory.Sniper },
                Description = "Increases range and velocity",
                RangeMult = 1.15f,
                DamageMult = 1.05f,
                AdsSpeedMult = 1.1f,
                HipSpreadMult = 1.05f
            });

            // Underbarrels
            AddAttachment(new AttachmentData
            {
                AttachmentId = "underbarrel_grip",
                DisplayName = "Vertical Grip",
                AttachmentSlot = AttachmentData.Slot.Underbarrel,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.LMG, WeaponCategory.SMG },
                Description = "Improves recoil control",
                RecoilVerticalMult = 0.85f,
                RecoilHorizontalMult = 0.9f,
                AdsSpeedMult = 1.05f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "underbarrel_angled",
                DisplayName = "Angled Grip",
                AttachmentSlot = AttachmentData.Slot.Underbarrel,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.SMG },
                Description = "Faster aim down sights",
                AdsSpeedMult = 0.85f,
                SprintToFireMult = 0.9f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "underbarrel_bipod",
                DisplayName = "Bipod",
                AttachmentSlot = AttachmentData.Slot.Underbarrel,
                CompatibleCategories = new[] { WeaponCategory.LMG, WeaponCategory.Sniper, WeaponCategory.DMR },
                Description = "Stabilizes weapon when deployed",
                Bipod = true,
                AdsSpreadMult = 0.5f,
                RecoilVerticalMult = 0.7f,
                MovementSpeedMult = 0.9f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "underbarrel_laser",
                DisplayName = "Laser Pointer",
                AttachmentSlot = AttachmentData.Slot.Underbarrel,
                CompatibleCategories = new[] { WeaponCategory.Pistol, WeaponCategory.SMG, WeaponCategory.Shotgun },
                Description = "Improves hip fire accuracy",
                LaserPointer = true,
                HipSpreadMult = 0.7f,
                AdsSpeedMult = 1.05f
            });

            // Magazines
            AddAttachment(new AttachmentData
            {
                AttachmentId = "mag_extended",
                DisplayName = "Extended Mag",
                AttachmentSlot = AttachmentData.Slot.Magazine,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.SMG, WeaponCategory.LMG, WeaponCategory.Pistol },
                Description = "Increased magazine capacity",
                MagazineMult = 1.4f,
                ReloadTimeMult = 1.15f,
                MovementSpeedMult = 0.98f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "mag_fast",
                DisplayName = "Fast Mag",
                AttachmentSlot = AttachmentData.Slot.Magazine,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.SMG, WeaponCategory.Pistol },
                Description = "Faster reload speed",
                ReloadTimeMult = 0.8f,
                MagazineMult = 0.9f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "mag_drum",
                DisplayName = "Drum Magazine",
                AttachmentSlot = AttachmentData.Slot.Magazine,
                CompatibleCategories = new[] { WeaponCategory.LMG, WeaponCategory.SMG },
                Description = "Massive capacity, heavy",
                MagazineMult = 2.0f,
                ReloadTimeMult = 1.5f,
                MovementSpeedMult = 0.9f,
                AdsSpeedMult = 1.2f
            });

            // Perks
            AddAttachment(new AttachmentData
            {
                AttachmentId = "perk_quickdraw",
                DisplayName = "Quickdraw",
                AttachmentSlot = AttachmentData.Slot.Perk,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.SMG, WeaponCategory.Sniper, WeaponCategory.Pistol },
                Description = "Faster weapon swap and aim",
                AdsSpeedMult = 0.85f,
                EquipTimeMult = 0.75f,
                SprintToFireMult = 0.85f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "perk_stock",
                DisplayName = "Tactical Stock",
                AttachmentSlot = AttachmentData.Slot.Perk,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.SMG },
                Description = "Improves movement and stability",
                MovementSpeedMult = 1.05f,
                AdsMovementSpeedMult = 1.1f,
                HipSpreadMult = 0.9f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "perk_steady",
                DisplayName = "Steady Aim",
                AttachmentSlot = AttachmentData.Slot.Perk,
                CompatibleCategories = new[] { WeaponCategory.Sniper, WeaponCategory.DMR },
                Description = "Reduces sway and flinch",
                AdsSpreadMult = 0.8f,
                AdsMovementSpeedMult = 1.15f
            });

            // Ammunition
            AddAttachment(new AttachmentData
            {
                AttachmentId = "ammo_hollow",
                DisplayName = "Hollow Point",
                AttachmentSlot = AttachmentData.Slot.Ammunition,
                CompatibleCategories = new[] { WeaponCategory.Pistol, WeaponCategory.Shotgun, WeaponCategory.SMG },
                Description = "Increased damage, reduced range",
                DamageMult = 1.15f,
                RangeMult = 0.8f,
                RecoilVerticalMult = 1.05f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "ammo_ap",
                DisplayName = "Armor Piercing",
                AttachmentSlot = AttachmentData.Slot.Ammunition,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.Sniper, WeaponCategory.DMR, WeaponCategory.LMG },
                Description = "Increased penetration and damage to armor",
                DamageMult = 1.1f,
                RangeMult = 1.05f,
                RecoilVerticalMult = 1.1f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "ammo_incendiary",
                DisplayName = "Incendiary",
                AttachmentSlot = AttachmentData.Slot.Ammunition,
                CompatibleCategories = new[] { WeaponCategory.Sniper, WeaponCategory.LMG, WeaponCategory.Launcher },
                Description = "Burns targets over time",
                SpecialEffect = "burn",
                DamageMult = 0.9f
            });

            AddAttachment(new AttachmentData
            {
                AttachmentId = "ammo_subsonic",
                DisplayName = "Subsonic",
                AttachmentSlot = AttachmentData.Slot.Ammunition,
                CompatibleCategories = new[] { WeaponCategory.AssaultRifle, WeaponCategory.SMG, WeaponCategory.Sniper },
                Description = "Optimized for suppressors",
                Suppressor = true,
                RangeMult = 0.85f,
                DamageMult = 0.95f,
                RecoilVerticalMult = 0.9f
            });
        }

        private void AddAttachment(AttachmentData attachment)
        {
            if (!_availableAttachments.ContainsKey(attachment.AttachmentSlot))
                _availableAttachments[attachment.AttachmentSlot] = new List<AttachmentData>();

            _availableAttachments[attachment.AttachmentSlot].Add(attachment);
        }

        public void SelectWeapon(WeaponInstance weapon)
        {
            _currentWeapon = weapon;
            _selectedAttachments.Clear();

            // Load current attachments
            foreach (var (slot, attachment) in weapon.Attachments)
            {
                _selectedAttachments[slot] = attachment;
            }

            OnWeaponSelected?.Invoke(weapon);
            OnStatsUpdated?.Invoke();
        }

        public List<AttachmentData> GetAvailableAttachments(AttachmentData.Slot slot, WeaponCategory category)
        {
            if (!_availableAttachments.TryGetValue(slot, out var all))
                return new List<AttachmentData>();

            return all.FindAll(a => a.IsCompatible(category));
        }

        public AttachmentData GetEquippedAttachment(AttachmentData.Slot slot)
        {
            _selectedAttachments.TryGetValue(slot, out var attachment);
            return attachment;
        }

        public bool EquipAttachment(AttachmentData attachment)
        {
            if (_currentWeapon == null) return false;
            if (!_currentWeapon.CanAttach(attachment)) return false;

            var slot = attachment.AttachmentSlot;
            _selectedAttachments[slot] = attachment;
            _currentWeapon.Attach(attachment);

            OnAttachmentChanged?.Invoke(slot, attachment);
            OnStatsUpdated?.Invoke();
            return true;
        }

        public void RemoveAttachment(AttachmentData.Slot slot)
        {
            if (_currentWeapon == null) return;

            _selectedAttachments.Remove(slot);
            _currentWeapon.Detach(slot);

            OnAttachmentChanged?.Invoke(slot, null);
            OnStatsUpdated?.Invoke();
        }

        public Dictionary<string, float> GetCurrentStats()
        {
            if (_currentWeapon == null) return new Dictionary<string, float>();
            return _currentWeapon.GetFinalStats();
        }

        public Dictionary<string, float> GetBaseStats()
        {
            if (_currentWeapon == null) return new Dictionary<string, float>();
            return _currentWeapon.Data.GetBaseStats();
        }

        public WeaponInstance GetCurrentWeapon() => _currentWeapon;
    }
}