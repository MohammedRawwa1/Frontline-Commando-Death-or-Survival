using System;
using System.Collections.Generic;
using Godot;

namespace FrontlineCommando
{
    public partial class AudioManager : Node
    {
        private AudioStreamPlayer _musicPlayer;
        private AudioStreamPlayer _musicCrossfade;
        private AudioStreamPlayer3D _sfxPlayer;
        private AudioStreamPlayer _uiPlayer;
        private Dictionary<string, AudioStream> _musicTracks = new();
        private Dictionary<string, AudioStream> _sfxClips = new();
        private Dictionary<string, AudioStream> _uiSounds = new();
        private string _currentMusic = "";
        private float _musicVolume = 0.7f;
        private float _sfxVolume = 1.0f;
        private float _uiVolume = 0.8f;
        private float _masterVolume = 1.0f;

        public override void _Ready()
        {
            // Create audio players
            _musicPlayer = new AudioStreamPlayer { Bus = "Music" };
            _musicCrossfade = new AudioStreamPlayer { Bus = "Music" };
            _sfxPlayer = new AudioStreamPlayer3D { Bus = "SFX" };
            _uiPlayer = new AudioStreamPlayer { Bus = "UI" };

            AddChild(_musicPlayer);
            AddChild(_musicCrossfade);
            AddChild(_sfxPlayer);
            AddChild(_uiPlayer);

            // Load audio settings
            LoadSettings();

            // Preload common sounds
            PreloadAudio();
        }

        private void PreloadAudio()
        {
            // Music tracks
            var musicPaths = new Dictionary<string, string>
            {
                ["menu"] = "res://Assets/Audio/Music/main_menu.ogg",
                ["campaign"] = "res://Assets/Audio/Music/campaign_ambient.ogg",
                ["combat"] = "res://Assets/Audio/Music/combat_intense.ogg",
                ["cinematic"] = "res://Assets/Audio/Music/cinematic.ogg",
                ["victory"] = "res://Assets/Audio/Music/victory.ogg",
                ["defeat"] = "res://Assets/Audio/Music/defeat.ogg",
                ["lobby"] = "res://Assets/Audio/Music/lobby.ogg"
            };

            foreach (var (key, path) in musicPaths)
            {
                try { _musicTracks[key] = GD.Load<AudioStream>(path); } catch { }
            }

            // SFX
            var sfxPaths = new Dictionary<string, string>
            {
                ["gun_shot"] = "res://Assets/Audio/SFX/Weapons/gun_shot.wav",
                ["gun_reload"] = "res://Assets/Audio/SFX/Weapons/reload.wav",
                ["gun_empty"] = "res://Assets/Audio/SFX/Weapons/empty.wav",
                ["footstep_concrete"] = "res://Assets/Audio/SFX/Footsteps/concrete.wav",
                ["footstep_dirt"] = "res://Assets/Audio/SFX/Footsteps/dirt.wav",
                ["footstep_metal"] = "res://Assets/Audio/SFX/Footsteps/metal.wav",
                ["footstep_water"] = "res://Assets/Audio/SFX/Footsteps/water.wav",
                ["jump"] = "res://Assets/Audio/SFX/Movement/jump.wav",
                ["land"] = "res://Assets/Audio/SFX/Movement/land.wav",
                ["crouch"] = "res://Assets/Audio/SFX/Movement/crouch.wav",
                ["hit_marker"] = "res://Assets/Audio/SFX/UI/hit_marker.wav",
                ["kill_sound"] = "res://Assets/Audio/SFX/UI/kill_sound.wav",
                ["headshot"] = "res://Assets/Audio/SFX/UI/headshot.wav",
                ["grenade_explosion"] = "res://Assets/Audio/SFX/Explosions/grenade.wav",
                ["explosion_large"] = "res://Assets/Audio/SFX/Explosions/large.wav",
                ["bullet_impact_concrete"] = "res://Assets/Audio/SFX/Impacts/concrete.wav",
                ["bullet_impact_metal"] = "res://Assets/Audio/SFX/Impacts/metal.wav",
                ["bullet_impact_flesh"] = "res://Assets/Audio/SFX/Impacts/flesh.wav",
                ["bullet_impact_wood"] = "res://Assets/Audio/SFX/Impacts/wood.wav",
                ["intel_collect"] = "res://Assets/Audio/SFX/UI/intel_collect.wav",
                ["xp_gain"] = "res://Assets/Audio/SFX/UI/xp_gain.wav",
                ["level_up"] = "res://Assets/Audio/SFX/UI/level_up.wav",
                ["objective_complete"] = "res://Assets/Audio/SFX/UI/objective_complete.wav",
                ["objective_update"] = "res://Assets/Audio/SFX/UI/objective_update.wav",
                ["low_health"] = "res://Assets/Audio/SFX/UI/low_health.wav",
                ["armor_break"] = "res://Assets/Audio/SFX/UI/armor_break.wav"
            };

            foreach (var (key, path) in sfxPaths)
            {
                try { _sfxClips[key] = GD.Load<AudioStream>(path); } catch { }
            }

            // UI sounds
            var uiPaths = new Dictionary<string, string>
            {
                ["button_hover"] = "res://Assets/Audio/SFX/UI/button_hover.wav",
                ["button_click"] = "res://Assets/Audio/SFX/UI/button_click.wav",
                ["menu_open"] = "res://Assets/Audio/SFX/UI/menu_open.wav",
                ["menu_close"] = "res://Assets/Audio/SFX/UI/menu_close.wav",
                ["tab_switch"] = "res://Assets/Audio/SFX/UI/tab_switch.wav",
                ["slider_change"] = "res://Assets/Audio/SFX/UI/slider_change.wav",
                ["error"] = "res://Assets/Audio/SFX/UI/error.wav",
                ["success"] = "res://Assets/Audio/SFX/UI/success.wav",
                ["notification"] = "res://Assets/Audio/SFX/UI/notification.wav"
            };

            foreach (var (key, path) in uiPaths)
            {
                try { _uiSounds[key] = GD.Load<AudioStream>(path); } catch { }
            }
        }

        public void PlayMusic(string trackName, float fadeTime = 1f)
        {
            if (!_musicTracks.TryGetValue(trackName, out var stream) || stream == null)
            {
                GD.PushWarning($"[AudioManager] Music track not found: {trackName}");
                return;
            }

            if (_currentMusic == trackName && _musicPlayer.Playing) return;

            _currentMusic = trackName;

            if (_musicPlayer.Playing)
            {
                // Crossfade
                _musicCrossfade.Stream = stream;
                _musicCrossfade.VolumeDb = 0;
                _musicCrossfade.Play();

                var tween = GetTree().CreateTween();
                tween.TweenProperty(_musicPlayer, "volume_db", -80f, fadeTime);
                tween.TweenProperty(_musicCrossfade, "volume_db", 0f, fadeTime);
                tween.TweenCallback(Callable.From(() =>
                {
                    _musicPlayer.Stream = stream;
                    _musicPlayer.VolumeDb = 0;
                    _musicPlayer.Play();
                    _musicCrossfade.Stop();
                    _musicCrossfade.Stream = null;
                }));
            }
            else
            {
                _musicPlayer.Stream = stream;
                _musicPlayer.VolumeDb = Mathf.LinearToDb(_musicVolume * _masterVolume);
                _musicPlayer.Play();
            }
        }

        public void StopMusic(float fadeTime = 1f)
        {
            if (!_musicPlayer.Playing) return;

            var tween = GetTree().CreateTween();
            tween.TweenProperty(_musicPlayer, "volume_db", -80f, fadeTime);
            tween.TweenCallback(Callable.From(() => _musicPlayer.Stop()));
            _currentMusic = "";
        }

        public void PlaySFX(string name, Vector3 position = default, float volume = 1f, float pitchVariance = 0.1f)
        {
            if (!_sfxClips.TryGetValue(name, out var stream) || stream == null) return;

            _sfxPlayer.GlobalPosition = position;
            _sfxPlayer.Stream = stream;
            _sfxPlayer.VolumeDb = Mathf.LinearToDb(_sfxVolume * _masterVolume * volume);
            _sfxPlayer.PitchScale = 1f + (float)GD.RandRange(-pitchVariance, pitchVariance);
            _sfxPlayer.Play();
        }

        public void PlaySFX2D(string name, float volume = 1f)
        {
            if (!_sfxClips.TryGetValue(name, out var stream) || stream == null) return;

            var player = new AudioStreamPlayer { Bus = "SFX", Stream = stream };
            player.VolumeDb = Mathf.LinearToDb(_sfxVolume * _masterVolume * volume);
            AddChild(player);
            player.Play();
            player.Finished += () => player.QueueFree();
        }

        public void PlayUISound(string name, float volume = 1f)
        {
            if (!_uiSounds.TryGetValue(name, out var stream) || stream == null) return;

            _uiPlayer.Stream = stream;
            _uiPlayer.VolumeDb = Mathf.LinearToDb(_uiVolume * _masterVolume * volume);
            _uiPlayer.Play();
        }

        public void SetMasterVolume(float volume)
        {
            _masterVolume = Mathf.Clamp(volume, 0f, 1f);
            UpdateAllVolumes();
            SaveSettings();
        }

        public void SetMusicVolume(float volume)
        {
            _musicVolume = Mathf.Clamp(volume, 0f, 1f);
            UpdateAllVolumes();
            SaveSettings();
        }

        public void SetSFXVolume(float volume)
        {
            _sfxVolume = Mathf.Clamp(volume, 0f, 1f);
            UpdateAllVolumes();
            SaveSettings();
        }

        public void SetUIVolume(float volume)
        {
            _uiVolume = Mathf.Clamp(volume, 0f, 1f);
            UpdateAllVolumes();
            SaveSettings();
        }

        private void UpdateAllVolumes()
        {
            _musicPlayer.VolumeDb = Mathf.LinearToDb(_musicVolume * _masterVolume);
            _musicCrossfade.VolumeDb = Mathf.LinearToDb(_musicVolume * _masterVolume);
            // SFX and UI volumes applied per-play
        }

        private void LoadSettings()
        {
            var config = new ConfigFile();
            if (config.Load("user://audio_settings.cfg") == Error.Ok)
            {
                _masterVolume = (float)config.GetValue("audio", "master_volume", 1.0);
                _musicVolume = (float)config.GetValue("audio", "music_volume", 0.7);
                _sfxVolume = (float)config.GetValue("audio", "sfx_volume", 1.0);
                _uiVolume = (float)config.GetValue("audio", "ui_volume", 0.8);
            }
        }

        private void SaveSettings()
        {
            var config = new ConfigFile();
            config.SetValue("audio", "master_volume", _masterVolume);
            config.SetValue("audio", "music_volume", _musicVolume);
            config.SetValue("audio", "sfx_volume", _sfxVolume);
            config.SetValue("audio", "ui_volume", _uiVolume);
            config.Save("user://audio_settings.cfg");
        }

        public float MasterVolume => _masterVolume;
        public float MusicVolume => _musicVolume;
        public float SFXVolume => _sfxVolume;
        public float UIVolume => _uiVolume;
    }
}