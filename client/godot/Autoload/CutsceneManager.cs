using System;
using System.Collections.Generic;
using System.Threading.Tasks;
using Godot;

namespace FrontlineCommando
{
    public partial class CutsceneManager : Node
    {
        private Control _cutsceneRoot;
        private VideoStreamPlayer _videoPlayer;
        private TextureRect _backgroundImage;
        private Label _dialogueLabel;
        private Label _characterName;
        private TextureRect _characterPortrait;
        private Control _choiceContainer;
        private AnimationPlayer _animPlayer;
        private bool _isPlaying;
        private bool _skippable = true;
        private Action _onComplete;
        private List<CutsceneStep> _steps;
        private int _currentStep;

        public bool IsPlaying => _isPlaying;

        public override void _Ready()
        {
            BuildCutsceneUI();
            HideCutscene();
        }

        private void BuildCutsceneUI()
        {
            _cutsceneRoot = new Control
            {
                Name = "CutsceneRoot",
                AnchorsPreset = (int)Control.LayoutPreset.FullRect,
                Visible = false
            };

            // Black background
            var bg = new ColorRect
            {
                Color = Colors.Black,
                AnchorsPreset = (int)Control.LayoutPreset.FullRect
            };
            _cutsceneRoot.AddChild(bg);

            // Video player (for pre-rendered cutscenes)
            _videoPlayer = new VideoStreamPlayer
            {
                AnchorsPreset = (int)Control.LayoutPreset.FullRect,
                Autoplay = false,
                Visible = false
            };
            _cutsceneRoot.AddChild(_videoPlayer);

            // Image background (for illustrated cutscenes)
            _backgroundImage = new TextureRect
            {
                AnchorsPreset = (int)Control.LayoutPreset.FullRect,
                Visible = false
            };
            _cutsceneRoot.AddChild(_backgroundImage);

            // Character portrait (left side)
            _characterPortrait = new TextureRect
            {
                AnchorLeft = 0.05f,
                AnchorRight = 0.35f,
                AnchorTop = 0.2f,
                AnchorBottom = 0.9f,
                OffsetLeft = 20,
                OffsetRight = -20,
                OffsetTop = 20,
                OffsetBottom = -20,
                // Stretch mode removed for Godot 4.3 compatibility
                Visible = false
            };
            _cutsceneRoot.AddChild(_characterPortrait);

            // Dialogue area (bottom)
            var dialogueBg = new Panel
            {
                AnchorLeft = 0.1f,
                AnchorRight = 0.9f,
                AnchorTop = 0.7f,
                AnchorBottom = 0.95f,
                OffsetLeft = 0,
                OffsetRight = 0,
                OffsetTop = 0,
                OffsetBottom = 0
            };
            dialogueBg.AddThemeStyleboxOverride("panel", new StyleBoxFlat
            {
                BgColor = new Color(0, 0, 0, 0.8f),
                CornerRadiusTopLeft = 10,
                CornerRadiusTopRight = 10,
                CornerRadiusBottomLeft = 10,
                CornerRadiusBottomRight = 10
            });
            _cutsceneRoot.AddChild(dialogueBg);

            _characterName = new Label
            {
                AnchorLeft = 0.12f,
                AnchorRight = 0.88f,
                AnchorTop = 0.72f,
                AnchorBottom = 0.8f,
                HorizontalAlignment = HorizontalAlignment.Left,
                VerticalAlignment = VerticalAlignment.Center
            };
            _characterName.AddThemeFontSizeOverride("font_size", 24);
            _characterName.AddThemeColorOverride("font_color", Colors.Gold);
            dialogueBg.AddChild(_characterName);

            _dialogueLabel = new Label
            {
                AnchorLeft = 0.12f,
                AnchorRight = 0.88f,
                AnchorTop = 0.8f,
                AnchorBottom = 0.93f,
                HorizontalAlignment = HorizontalAlignment.Left,
                VerticalAlignment = VerticalAlignment.Center,
                AutowrapMode = TextServer.AutowrapMode.WordSmart
            };
            _dialogueLabel.AddThemeFontSizeOverride("font_size", 20);
            _dialogueLabel.AddThemeColorOverride("font_color", Colors.White);
            dialogueBg.AddChild(_dialogueLabel);

            // Skip prompt
            var skipLabel = new Label
            {
                Text = "[Press SPACE to skip]",
                AnchorLeft = 0.5f,
                AnchorRight = 0.5f,
                AnchorTop = 0.96f,
                AnchorBottom = 0.96f,
                HorizontalAlignment = HorizontalAlignment.Center,
                OffsetLeft = -100,
                OffsetRight = 100,
                OffsetTop = -15,
                OffsetBottom = 15
            };
            skipLabel.AddThemeFontSizeOverride("font_size", 16);
            skipLabel.AddThemeColorOverride("font_color", new Color(1, 1, 1, 0.6f));
            _cutsceneRoot.AddChild(skipLabel);

            // Choice container (for interactive cutscenes)
            _choiceContainer = new VBoxContainer
            {
                AnchorLeft = 0.3f,
                AnchorRight = 0.7f,
                AnchorTop = 0.4f,
                AnchorBottom = 0.6f,
                Visible = false
            };
            _cutsceneRoot.AddChild(_choiceContainer);

            // Animation player for transitions
            _animPlayer = new AnimationPlayer();
            _cutsceneRoot.AddChild(_animPlayer);

            CreateAnimations();

            AddChild(_cutsceneRoot);
        }

        private void CreateAnimations()
        {
            var library = new AnimationLibrary();
            
            // Fade in
            var fadeIn = new Animation { Length = 0.5f };
            fadeIn.TrackInsertKey(0, 0f, 0f);
            fadeIn.TrackInsertKey(0, 0.5f, 1f);
            library.AddAnimation("fade_in", fadeIn);

            // Fade out
            var fadeOut = new Animation { Length = 0.5f };
            fadeOut.TrackInsertKey(0, 0f, 1f);
            fadeOut.TrackInsertKey(0, 0.5f, 0f);
            library.AddAnimation("fade_out", fadeOut);

            // Text typewriter
            var typewriter = new Animation { Length = 1f, LoopMode = Animation.LoopModeEnum.None };
            library.AddAnimation("typewriter", typewriter);
            
            _animPlayer.AddAnimationLibrary("default", library);
        }

        public async Task PlayCutscene(string cutsceneId)
        {
            var cutscene = GetCutscene(cutsceneId);
            if (cutscene == null)
            {
                GD.PushError($"[CutsceneManager] Cutscene not found: {cutsceneId}");
                return;
            }

            await PlayCutscene(cutscene);
        }

        public async Task PlayCutscene(CutsceneData cutscene)
        {
            _steps = cutscene.Steps;
            _currentStep = 0;
            _isPlaying = true;
            _onComplete = cutscene.OnComplete;

            ShowCutscene();

            if (cutscene.MusicTrack != null)
            {
                GetNode<AudioManager>("/root/AudioManager").PlayMusic(cutscene.MusicTrack);
            }

            while (_currentStep < _steps.Count && _isPlaying)
            {
                var step = _steps[_currentStep];
                await ExecuteStep(step);
                _currentStep++;
            }

            await HideCutscene();
            _onComplete?.Invoke();
            _isPlaying = false;
        }

        private async Task ExecuteStep(CutsceneStep step)
        {
            switch (step.Type)
            {
                case CutsceneStepType.Video:
                    await PlayVideo(step.VideoPath, step.Skippable);
                    break;
                case CutsceneStepType.Image:
                    await ShowImage(step.ImagePath, step.Duration);
                    break;
                case CutsceneStepType.Dialogue:
                    await ShowDialogue(step.CharacterName, step.CharacterPortrait, step.Text, step.Duration, step.AutoAdvance);
                    break;
                case CutsceneStepType.Choice:
                    await ShowChoices(step.Choices);
                    break;
                case CutsceneStepType.Wait:
                    await ToSignal(GetTree().CreateTimer(step.Duration), SceneTreeTimer.SignalName.Timeout);
                    break;
                case CutsceneStepType.Animation:
                    _animPlayer.Play(step.AnimationName);
                    await ToSignal(_animPlayer, AnimationPlayer.SignalName.AnimationFinished);
                    break;
                case CutsceneStepType.Audio:
                    GetNode<AudioManager>("/root/AudioManager").PlaySFX2D(step.AudioName);
                    break;
                case CutsceneStepType.SetBackground:
                    await SetBackground(step.ImagePath);
                    break;
                case CutsceneStepType.ShowPortrait:
                    ShowPortrait(step.CharacterPortrait);
                    break;
                case CutsceneStepType.HidePortrait:
                    HidePortrait();
                    break;
            }
        }

        private async Task PlayVideo(string path, bool skippable)
        {
            _skippable = skippable;
            _videoPlayer.Stream = GD.Load<VideoStream>(path);
            _videoPlayer.Visible = true;
            _videoPlayer.Play();

            await ToSignal(_videoPlayer, VideoStreamPlayer.SignalName.Finished);
            _videoPlayer.Visible = false;
        }

        private async Task ShowImage(string path, float duration)
        {
            _backgroundImage.Texture = GD.Load<Texture2D>(path);
            _backgroundImage.Visible = true;
            
            _animPlayer.Play("fade_in");
            await ToSignal(_animPlayer, AnimationPlayer.SignalName.AnimationFinished);

            if (duration > 0)
                await ToSignal(GetTree().CreateTimer(duration), SceneTreeTimer.SignalName.Timeout);
        }

        private async Task SetBackground(string path)
        {
            var tween = GetTree().CreateTween();
            tween.TweenProperty(_backgroundImage, "modulate:a", 0f, 0.3f);
            await ToSignal(tween, Tween.SignalName.Finished);
            
            _backgroundImage.Texture = GD.Load<Texture2D>(path);
            
            tween = GetTree().CreateTween();
            tween.TweenProperty(_backgroundImage, "modulate:a", 1f, 0.3f);
            await ToSignal(tween, Tween.SignalName.Finished);
        }

        private async Task ShowDialogue(string character, Texture2D portrait, string text, float duration, bool autoAdvance)
        {
            if (portrait != null)
            {
                ShowPortrait(portrait);
            }

            _characterName.Text = character;
            _characterName.Visible = !string.IsNullOrEmpty(character);

            // Typewriter effect
            _dialogueLabel.Text = "";
            _dialogueLabel.Visible = true;

            var chars = text.ToCharArray();
            float charDelay = duration / chars.Length;
            charDelay = Mathf.Max(charDelay, 0.02f);

            foreach (var c in chars)
            {
                if (!_isPlaying) break;
                _dialogueLabel.Text += c;
                await ToSignal(GetTree().CreateTimer(charDelay), SceneTreeTimer.SignalName.Timeout);
            }

            if (!autoAdvance || duration <= 0)
            {
                // Wait for player input
                await WaitForInput();
            }
            else if (duration > 0)
            {
                await ToSignal(GetTree().CreateTimer(duration), SceneTreeTimer.SignalName.Timeout);
            }
        }

        private void ShowPortrait(Texture2D portrait)
        {
            _characterPortrait.Texture = portrait;
            _characterPortrait.Visible = true;
            _characterPortrait.Modulate = new Color(1, 1, 1, 0);
            
            var tween = GetTree().CreateTween();
            tween.TweenProperty(_characterPortrait, "modulate:a", 1f, 0.3f);
        }

        private void HidePortrait()
        {
            var tween = GetTree().CreateTween();
            tween.TweenProperty(_characterPortrait, "modulate:a", 0f, 0.3f);
            tween.TweenCallback(Callable.From(() => _characterPortrait.Visible = false));
        }

        private async Task ShowChoices(CutsceneChoice[] choices)
        {
            _choiceContainer.Visible = true;
            foreach (var child in _choiceContainer.GetChildren())
                child.QueueFree();

            var selected = new TaskCompletionSource<int>();

            for (int i = 0; i < choices.Length; i++)
            {
                var choice = choices[i];
                var btn = new Button
                {
                    Text = choice.Text,
                    CustomMinimumSize = new Vector2(0, 60)
                };
                btn.AddThemeFontSizeOverride("font_size", 20);
                int index = i;
                btn.Pressed += () => selected.TrySetResult(index);
                _choiceContainer.AddChild(btn);
            }

            var result = await selected.Task;
            _choiceContainer.Visible = false;

            if (choices[result].OnSelect != null)
                choices[result].OnSelect();
        }

        private async Task WaitForInput()
        {
            var tcs = new TaskCompletionSource<bool>();
            
            await ToSignal(GetTree().CreateTimer(0.1f), SceneTreeTimer.SignalName.Timeout);
            while (_isPlaying && _skippable)
            {
                // Check for skip input each frame
                if (Input.IsActionJustPressed("skip_cutscene"))
                {
                    tcs.TrySetResult(true);
                    break;
                }
                await ToSignal(GetTree(), SceneTree.SignalName.ProcessFrame);
            }
            await tcs.Task;
        }

        private async Task HideCutscene()
        {
            _animPlayer.Play("fade_out");
            await ToSignal(_animPlayer, AnimationPlayer.SignalName.AnimationFinished);
            _cutsceneRoot.Visible = false;
            _videoPlayer.Visible = false;
            _backgroundImage.Visible = false;
            _characterPortrait.Visible = false;
            _dialogueLabel.Visible = false;
            _characterName.Visible = false;
            _choiceContainer.Visible = false;
        }

        private void ShowCutscene()
        {
            _cutsceneRoot.Visible = true;
            _cutsceneRoot.Modulate = new Color(1, 1, 1, 0);
            _animPlayer.Play("fade_in");
        }

        public void Skip()
        {
            if (!_skippable || !_isPlaying) return;
            _isPlaying = false;
        }

        public CutsceneData GetCutscene(string id)
        {
            // Load from resource or generate programmatically
            return CutsceneDatabase.Get(id);
        }

        public override void _Input(InputEvent @event)
        {
            if (_isPlaying && _skippable && @event.IsActionPressed("skip_cutscene"))
            {
                Skip();
            }
        }
    }

    // Data structures
    public enum CutsceneStepType
    {
        Video,
        Image,
        Dialogue,
        Choice,
        Wait,
        Animation,
        Audio,
        SetBackground,
        ShowPortrait,
        HidePortrait
    }

    public class CutsceneStep
    {
        public CutsceneStepType Type { get; set; }
        public string? VideoPath { get; set; }
        public string? ImagePath { get; set; }
        public string? CharacterName { get; set; }
        public Texture2D? CharacterPortrait { get; set; }
        public string? Text { get; set; }
        public float Duration { get; set; }
        public bool AutoAdvance { get; set; }
        public bool Skippable { get; set; }
        public CutsceneChoice[] Choices { get; set; }
        public string? AnimationName { get; set; }
        public string? AudioName { get; set; }
    }

    public class CutsceneChoice
    {
        public string Text { get; set; }
        public Action? OnSelect { get; set; }
    }

    public class CutsceneData
    {
        public string? Id { get; set; }
        public string? MusicTrack { get; set; }
        public List<CutsceneStep> Steps { get; set; } = new();
        public Action? OnComplete { get; set; }
    }

    // Static database - in production, load from JSON resources
    public static class CutsceneDatabase
    {
        private static Dictionary<string, CutsceneData> _cutscenes = new();

        static CutsceneDatabase()
        {
            // Act I opening
            _cutscenes["act1_intro"] = new CutsceneData
            {
                Id = "act1_intro",
                MusicTrack = "cinematic",
                Steps = new List<CutsceneStep>
                {
                    new() { Type = CutsceneStepType.SetBackground, ImagePath = "res://Assets/Cutscenes/act1_burning_capital.png" },
                    new() { Type = CutsceneStepType.Wait, Duration = 1f },
                    new() { Type = CutsceneStepType.Dialogue, CharacterName = "NARRATOR", Text = "0400 hours. The capital burns orange against a black sky.", Duration = 4f, AutoAdvance = true },
                    new() { Type = CutsceneStepType.Dialogue, CharacterName = "NARRATOR", Text = "Crimson Dawn hit the arsenal with something experimental.", Duration = 3f, AutoAdvance = true },
                    new() { Type = CutsceneStepType.Dialogue, CharacterName = "NARRATOR", Text = "The shockwave rolled through the bunker like a heartbeat.", Duration = 3f, AutoAdvance = true },
                    new() { Type = CutsceneStepType.Dialogue, CharacterName = "GHOST", CharacterPortrait = null, Text = "Command is silent. The war for what's left starts now.", Duration = 3f, AutoAdvance = true },
                },
                OnComplete = () => { GD.Print("[CutsceneDatabase] Act I intro complete"); }
            };

            // Betrayal cutscene (Act II)
            _cutscenes["act2_betrayal"] = new CutsceneData
            {
                Id = "act2_betrayal",
                MusicTrack = "cinematic",
                Steps = new List<CutsceneStep>
                {
                    new() { Type = CutsceneStepType.SetBackground, ImagePath = "res://Assets/Cutscenes/act2_refinery_intel.png" },
                    new() { Type = CutsceneStepType.Wait, Duration = 1f },
                    new() { Type = CutsceneStepType.Dialogue, CharacterName = "GHOST", Text = "Viper... you're the mole.", Duration = 3f, AutoAdvance = true },
                    new() { Type = CutsceneStepType.Dialogue, CharacterName = "VIPER", CharacterPortrait = null, Text = "You don't understand what you're fighting. The Dawn is nothing. First Light is everything.", Duration = 4f, AutoAdvance = true },
                    new() { Type = CutsceneStepType.Dialogue, CharacterName = "VIPER", Text = "I did what I had to do to survive.", Duration = 3f, AutoAdvance = true },
                    new() { Type = CutsceneStepType.Choice, Choices = new[]
                    {
                        new CutsceneChoice { Text = "Spare her - she knows too much", OnSelect = () => GD.Print("[CutsceneDatabase] Choice: Spare Viper") },
                        new CutsceneChoice { Text = "Arrest her - let Wolf Command decide", OnSelect = () => GD.Print("[CutsceneDatabase] Choice: Arrest Viper") },
                        new CutsceneChoice { Text = "Execute her - justice for the fallen", OnSelect = () => GD.Print("[CutsceneDatabase] Choice: Execute Viper") }
                    }}
                }
            };
        }

        public static CutsceneData Get(string id)
        {
            _cutscenes.TryGetValue(id, out var cutscene);
            return cutscene;
        }
    }
}