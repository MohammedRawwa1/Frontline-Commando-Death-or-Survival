using System;
using System.Collections.Generic;
using System.Linq;
using Godot;

namespace FrontlineCommando
{
    public partial class PlayerData : Node
    {
        public class PlayerStats
        {
            public long Id { get; set; }
            public string Username { get; set; }
            public int Level { get; set; } = 1;
            public long Xp { get; set; }
            public long XpToNextLevel { get; set; } = 1000;
            public int Prestige { get; set; }
            public int Reputation { get; set; }
            public long Coins { get; set; }
            public long Diamonds { get; set; }
            public string[] SquadAlive { get; set; } = new[] { "ghost", "viper", "doc" };
            public string[] IntelCollected { get; set; } = Array.Empty<string>();
        }

        public class WeaponLoadout
        {
            public string Primary { get; set; }
            public string Secondary { get; set; }
            public string Lethal { get; set; }
            public string Tactical { get; set; }
            public string Melee { get; set; }
            public Dictionary<string, string> PrimaryAttachments { get; set; } = new();
            public Dictionary<string, string> SecondaryAttachments { get; set; } = new();
            public int[] Perks { get; set; } = new int[3];
            public int FieldUpgrade { get; set; }
            public int Killstreak1 { get; set; }
            public int Killstreak2 { get; set; }
            public int Killstreak3 { get; set; }
        }

        public PlayerStats Stats { get; private set; } = new();
        public WeaponLoadout Loadout { get; private set; } = new();
        public Dictionary<string, long> WeaponXp { get; } = new();
        public Dictionary<string, int> WeaponLevel { get; } = new();
        public Dictionary<string, Network.Weapon> WeaponDefinitions { get; } = new();
        public Dictionary<string, Network.Attachment> AttachmentDefinitions { get; } = new();

        public event Action<int> OnLevelUp;
        public event Action OnStatsChanged;
        public event Action OnLoadoutChanged;

        public override void _Ready()
        {
            // Initialize default loadout
            Loadout.Primary = "ar_m4";
            Loadout.Secondary = "pist_glock";
            Loadout.Lethal = "grenade_frag";
            Loadout.Tactical = "grenade_flash";
            Loadout.Melee = "melee_combat";
        }

        public void UpdateFromProfile(Network.PlayerProfile profile)
        {
            Stats.Id = profile.Id;
            Stats.Username = profile.Username;
            Stats.Level = profile.Level;
            Stats.Prestige = profile.Prestige;
            Stats.Xp = profile.Xp;
            Stats.Reputation = profile.Reputation;
            Stats.Coins = profile.Wallet.Coins;
            Stats.Diamonds = profile.Wallet.Diamonds;
            OnStatsChanged?.Invoke();
        }

        public void UpdateFromStoryState(Network.StoryState state)
        {
            Stats.SquadAlive = state.Alive;
            Stats.IntelCollected = state.Intel;
            Stats.Reputation = state.Reputation;
            OnStatsChanged?.Invoke();
        }

        public void AddXp(long amount)
        {
            Stats.Xp += amount;
            while (Stats.Xp >= Stats.XpToNextLevel)
            {
                LevelUp();
            }
            OnStatsChanged?.Invoke();
        }

        private void LevelUp()
        {
            Stats.Xp -= Stats.XpToNextLevel;
            Stats.Level++;
            Stats.XpToNextLevel = (long)(Stats.XpToNextLevel * 1.15f);
            OnLevelUp?.Invoke(Stats.Level);
            GD.Print($"[PlayerData] Level up! Now level {Stats.Level}");
        }

        public void AddWeaponXp(string weaponId, int amount)
        {
            if (!WeaponXp.ContainsKey(weaponId))
                WeaponXp[weaponId] = 0;
            
            WeaponXp[weaponId] += amount;
            
            var currentLevel = WeaponLevel.GetValueOrDefault(weaponId, 1);
            var xpForNext = currentLevel * 1000;
            
            if (WeaponXp[weaponId] >= xpForNext)
            {
                WeaponLevel[weaponId] = currentLevel + 1;
                WeaponXp[weaponId] -= xpForNext;
                GD.Print($"[PlayerData] Weapon {weaponId} leveled up to {WeaponLevel[weaponId]}");
            }
        }

        public bool CanAfford(long coins, long diamonds = 0)
        {
            return Stats.Coins >= coins && Stats.Diamonds >= diamonds;
        }

        public void SpendCurrency(long coins, long diamonds = 0)
        {
            Stats.Coins -= coins;
            Stats.Diamonds -= diamonds;
            OnStatsChanged?.Invoke();
        }

        public void EarnCurrency(long coins, long diamonds = 0)
        {
            Stats.Coins += coins;
            Stats.Diamonds += diamonds;
            OnStatsChanged?.Invoke();
        }

        public void SetLoadout(WeaponLoadout loadout)
        {
            Loadout = loadout;
            OnLoadoutChanged?.Invoke();
        }

        public Network.Weapon GetWeaponDefinition(string id)
        {
            WeaponDefinitions.TryGetValue(id, out var weapon);
            return weapon;
        }

        public Network.Attachment GetAttachmentDefinition(string id)
        {
            AttachmentDefinitions.TryGetValue(id, out var attachment);
            return attachment;
        }

        public Dictionary<string, float> CalculateWeaponStats(string weaponId, Dictionary<string, string> attachments)
        {
            var baseWeapon = GetWeaponDefinition(weaponId);
            if (baseWeapon == null) return new();

            var stats = new Dictionary<string, float>();
            foreach (var kvp in baseWeapon.Stats)
            {
                stats[kvp.Key] = Convert.ToSingle(kvp.Value);
            }

            foreach (var (slot, attachmentId) in attachments)
            {
                var attachment = GetAttachmentDefinition(attachmentId);
                if (attachment != null)
                {
                    foreach (var (stat, modifier) in attachment.Modifiers)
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
            }

            return stats;
        }
    }
}