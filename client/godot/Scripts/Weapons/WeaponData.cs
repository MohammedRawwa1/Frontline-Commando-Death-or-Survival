using System;
using System.Collections.Generic;
using Godot;

namespace FrontlineCommando.Weapons
{
    public enum WeaponCategory
    {
        Pistol,
        SMG,
        AssaultRifle,
        Shotgun,
        Sniper,
        DMR,
        LMG,
        Launcher,
        Special,
        Melee,
        Grenade,
        Deployable
    }

    public enum FireMode
    {
        Semi,
        Auto,
        Burst,
        BoltAction,
        PumpAction,
        Charge
    }

    public enum AmmoType
    {
        _9mm,
        _45acp,
        _556,
        _762,
        _338,
        _50bmG,
        _12gauge,
        _40mm,
        Rocket,
        Energy,
        Special
    }

    [GlobalClass]
    public partial class WeaponData : Resource
    {
        [Export] public string WeaponId { get; set; }
        [Export] public string DisplayName { get; set; }
        [Export] public WeaponCategory Category { get; set; }
        [Export] public string Description { get; set; }

        [ExportGroup("Stats")]
        [Export] public int Damage { get; set; } = 25;
        [Export] public int HeadshotMultiplier { get; set; } = 2;
        [Export] public float FireRate { get; set; } = 600f; // RPM
        [Export] public float Range { get; set; } = 100f;
        [Export] public int MagazineSize { get; set; } = 30;
        [Export] public float ReloadTime { get; set; } = 2.5f;
        [Export] public float ReloadTimeEmpty { get; set; } = 3.2f;
        [Export] public AmmoType AmmoType { get; set; } = AmmoType._556;
        [Export] public int MaxReserveAmmo { get; set; } = 120;
        [Export] public FireMode FireMode { get; set; } = FireMode.Auto;
        [Export] public int BurstCount { get; set; } = 3;
        [Export] public float BurstDelay { get; set; } = 0.06f;

        [ExportGroup("Recoil")]
        [Export] public float RecoilVertical { get; set; } = 0.5f;
        [Export] public float RecoilHorizontal { get; set; } = 0.2f;
        [Export] public float RecoilRecovery { get; set; } = 8f;
        [Export] public float RecoilKick { get; set; } = 0.3f;

        [ExportGroup("Spread")]
        [Export] public float HipSpread { get; set; } = 2f;
        [Export] public float AdsSpread { get; set; } = 0.2f;
        [Export] public float SpreadIncrease { get; set; } = 0.5f;
        [Export] public float SpreadDecrease { get; set; } = 4f;
        [Export] public float MaxSpread { get; set; } = 10f;

        [ExportGroup("Movement")]
        [Export] public float AdsSpeedMultiplier { get; set; } = 0.4f;
        [Export] public float SprintToFireTime { get; set; } = 0.2f;
        [Export] public float EquipTime { get; set; } = 0.5f;

        [ExportGroup("Visuals")]
        [Export] public PackedScene WeaponModel { get; set; }
        [Export] public PackedScene ViewModel { get; set; }
        [Export] public Vector3 ViewModelOffset { get; set; } = new(0.2f, -0.15f, 0.3f);
        [Export] public Vector3 AdsOffset { get; set; } = new(0, -0.02f, -0.1f);
        [Export] public string MuzzleFlashEffect { get; set; } = "res://Assets/Effects/MuzzleFlash/Default.tscn";
        [Export] public string ShellEjectEffect { get; set; } = "res://Assets/Effects/ShellEject/Default.tscn";
        [Export] public string FireSound { get; set; } = "gun_shot";
        [Export] public string DryFireSound { get; set; } = "gun_empty";
        [Export] public string ReloadSound { get; set; } = "gun_reload";

        [ExportGroup("Attachments")]
        [Export] public string[] CompatibleOptics { get; set; } = Array.Empty<string>();
        [Export] public string[] CompatibleBarrels { get; set; } = Array.Empty<string>();
        [Export] public string[] CompatibleUnderbarrels { get; set; } = Array.Empty<string>();
        [Export] public string[] CompatibleMagazines { get; set; } = Array.Empty<string>();
        [Export] public string[] CompatiblePerks { get; set; } = Array.Empty<string>();
        [Export] public string[] CompatibleAmmunition { get; set; } = Array.Empty<string>();

        public Dictionary<string, float> GetBaseStats()
        {
            return new Dictionary<string, float>
            {
                ["damage"] = Damage,
                ["headshot_multiplier"] = HeadshotMultiplier,
                ["fire_rate"] = FireRate,
                ["range"] = Range,
                ["magazine_size"] = MagazineSize,
                ["reload_time"] = ReloadTime,
                ["reload_time_empty"] = ReloadTimeEmpty,
                ["recoil_vertical"] = RecoilVertical,
                ["recoil_horizontal"] = RecoilHorizontal,
                ["recoil_recovery"] = RecoilRecovery,
                ["hip_spread"] = HipSpread,
                ["ads_spread"] = AdsSpread,
                ["spread_increase"] = SpreadIncrease,
                ["spread_decrease"] = SpreadDecrease,
                ["max_spread"] = MaxSpread,
                ["ads_speed_multiplier"] = AdsSpeedMultiplier,
                ["sprint_to_fire_time"] = SprintToFireTime,
                ["equip_time"] = EquipTime
            };
        }
    }

    [GlobalClass]
    public partial class AttachmentData : Resource
    {
        public enum Slot
        {
            Optic,
            Barrel,
            Underbarrel,
            Magazine,
            Perk,
            Ammunition
        }

        [Export] public string AttachmentId { get; set; }
        [Export] public string DisplayName { get; set; }
        [Export] public Slot AttachmentSlot { get; set; }
        public WeaponCategory[] CompatibleCategories { get; set; } = Array.Empty<WeaponCategory>();
        [Export] public string Description { get; set; }
        [Export] public Texture2D Icon { get; set; }
        [Export] public PackedScene Model { get; set; }

        [ExportGroup("Stat Modifiers (multiplicative)")]
        [Export] public float DamageMult { get; set; } = 1f;
        [Export] public float FireRateMult { get; set; } = 1f;
        [Export] public float RangeMult { get; set; } = 1f;
        [Export] public float MagazineMult { get; set; } = 1f;
        [Export] public float ReloadTimeMult { get; set; } = 1f;
        [Export] public float RecoilVerticalMult { get; set; } = 1f;
        [Export] public float RecoilHorizontalMult { get; set; } = 1f;
        [Export] public float HipSpreadMult { get; set; } = 1f;
        [Export] public float AdsSpreadMult { get; set; } = 1f;
        [Export] public float AdsSpeedMult { get; set; } = 1f;
        [Export] public float SprintToFireMult { get; set; } = 1f;
        [Export] public float EquipTimeMult { get; set; } = 1f;
        [Export] public float MovementSpeedMult { get; set; } = 1f;
        [Export] public float AdsMovementSpeedMult { get; set; } = 1f;

        [ExportGroup("Special Effects")]
        [Export] public bool Suppressor { get; set; } = false;
        [Export] public bool NoMuzzleFlash { get; set; } = false;
        [Export] public bool ThermalSight { get; set; } = false;
        [Export] public bool NightVision { get; set; } = false;
        [Export] public bool LaserPointer { get; set; } = false;
        [Export] public bool Bipod { get; set; } = false;
        [Export] public string SpecialEffect { get; set; } = "";

        public Dictionary<string, float> GetModifiers()
        {
            var mods = new Dictionary<string, float>();
            if (DamageMult != 1f) mods["damage"] = DamageMult - 1f;
            if (FireRateMult != 1f) mods["fire_rate"] = FireRateMult - 1f;
            if (RangeMult != 1f) mods["range"] = RangeMult - 1f;
            if (MagazineMult != 1f) mods["magazine_size"] = MagazineMult - 1f;
            if (ReloadTimeMult != 1f) mods["reload_time"] = ReloadTimeMult - 1f;
            if (RecoilVerticalMult != 1f) mods["recoil_vertical"] = RecoilVerticalMult - 1f;
            if (RecoilHorizontalMult != 1f) mods["recoil_horizontal"] = RecoilHorizontalMult - 1f;
            if (HipSpreadMult != 1f) mods["hip_spread"] = HipSpreadMult - 1f;
            if (AdsSpreadMult != 1f) mods["ads_spread"] = AdsSpreadMult - 1f;
            if (AdsSpeedMult != 1f) mods["ads_speed_multiplier"] = AdsSpeedMult - 1f;
            if (SprintToFireMult != 1f) mods["sprint_to_fire_time"] = SprintToFireMult - 1f;
            if (EquipTimeMult != 1f) mods["equip_time"] = EquipTimeMult - 1f;
            if (MovementSpeedMult != 1f) mods["movement_speed"] = MovementSpeedMult - 1f;
            if (AdsMovementSpeedMult != 1f) mods["ads_movement_speed"] = AdsMovementSpeedMult - 1f;
            return mods;
        }

        public bool IsCompatible(WeaponCategory category)
        {
            return CompatibleCategories.Length == 0 || Array.Exists(CompatibleCategories, c => c == category);
        }
    }

    public class WeaponInstance
    {
        public string InstanceId { get; set; }
        public WeaponData Data { get; set; }
        public Dictionary<AttachmentData.Slot, AttachmentData> Attachments { get; } = new();
        public int CurrentAmmo { get; set; }
        public int ReserveAmmo { get; set; }
        public int Level { get; set; } = 1;
        public long Xp { get; set; } = 0;
        public Dictionary<string, object> CustomStats { get; } = new();

        public Dictionary<string, float> GetFinalStats()
        {
            var stats = Data.GetBaseStats();
            
            foreach (var attachment in Attachments.Values)
            {
                var mods = attachment.GetModifiers();
                foreach (var (stat, modifier) in mods)
                {
                    if (stats.ContainsKey(stat))
                    {
                        stats[stat] *= (1f + modifier);
                    }
                    else
                    {
                        stats[stat] = modifier;
                    }
                }
            }

            // Apply weapon level bonuses
            float levelBonus = 1f + (Level - 1) * 0.02f; // 2% per level
            if (stats.ContainsKey("damage")) stats["damage"] *= levelBonus;
            if (stats.ContainsKey("recoil_vertical")) stats["recoil_vertical"] /= levelBonus;
            if (stats.ContainsKey("hip_spread")) stats["hip_spread"] /= levelBonus;
            if (stats.ContainsKey("ads_spread")) stats["ads_spread"] /= levelBonus;

            return stats;
        }

        public bool CanAttach(AttachmentData attachment)
        {
            if (!attachment.IsCompatible(Data.Category)) return false;
            
            var slot = attachment.AttachmentSlot;
            var compatList = slot switch
            {
                AttachmentData.Slot.Optic => Data.CompatibleOptics,
                AttachmentData.Slot.Barrel => Data.CompatibleBarrels,
                AttachmentData.Slot.Underbarrel => Data.CompatibleUnderbarrels,
                AttachmentData.Slot.Magazine => Data.CompatibleMagazines,
                AttachmentData.Slot.Perk => Data.CompatiblePerks,
                AttachmentData.Slot.Ammunition => Data.CompatibleAmmunition,
                _ => Array.Empty<string>()
            };

            return compatList.Length == 0 || Array.Exists(compatList, id => id == attachment.AttachmentId);
        }

        public void Attach(AttachmentData attachment)
        {
            if (CanAttach(attachment))
            {
                Attachments[attachment.AttachmentSlot] = attachment;
            }
        }

        public void Detach(AttachmentData.Slot slot)
        {
            Attachments.Remove(slot);
        }
    }
}