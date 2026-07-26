using System;
using Godot;

namespace FrontlineCommando.Player
{
    public partial class PlayerController : CharacterBody3D
    {
        [ExportGroup("Movement")]
        [Export] public float WalkSpeed = 5.5f;
        [Export] public float SprintSpeed = 9f;
        [Export] public float CrouchSpeed = 2.5f;
        [Export] public float Acceleration = 20f;
        [Export] public float AirAcceleration = 10f;
        [Export] public float Friction = 15f;
        [Export] public float JumpVelocity = 7f;
        [Export] public float Gravity = 25f;
        [Export] public float TerminalVelocity = 50f;

        [ExportGroup("Camera")]
        [Export] public float MouseSensitivity = 0.002f;
        [Export] public float CameraSmoothing = 15f;
        [Export] public Vector2 PitchClamp = new(-Mathf.Pi / 2.2f, Mathf.Pi / 2.2f);
        [Export] public float BobFrequency = 8f;
        [Export] public float BobAmplitude = 0.03f;
        [Export] public float SprintBobMultiplier = 1.5f;
        [Export] public float CrouchBobMultiplier = 0.3f;

        [ExportGroup("Stance")]
        [Export] public float StandHeight = 1.8f;
        [Export] public float CrouchHeight = 1.1f;
        [Export] public float ProneHeight = 0.5f;
        [Export] public float StanceTransitionSpeed = 10f;

        [ExportGroup("Lean")]
        [Export] public float LeanAngle = 15f;
        [Export] public float LeanSpeed = 10f;
        [Export] public float LeanOffset = 0.3f;

        [ExportGroup("Components")]
        [Export] public Camera3D Camera;
        [Export] public Node3D CameraPivot;
        [Export] public CollisionShape3D CollisionShape;
        [Export] public AnimationPlayer AnimationPlayer;
        [Export] public Node3D WeaponHolder;
        [Export] public RayCast3D GroundRaycast;

        // State
        public enum Stance { Stand, Crouch, Prone }
        public Stance CurrentStance = Stance.Stand;
        public bool IsSprinting = false;
        public bool IsGrounded = false;
        public bool IsAiming = false;
        public bool IsFiring = false;
        public bool IsReloading = false;
        public float Lean = 0f;
        public float TargetLean = 0f;

        // Camera bob
        private float _bobTimer = 0f;
        private Vector3 _cameraBobOffset = Vector3.Zero;
        private Vector3 _weaponBobOffset = Vector3.Zero;

        // Velocity smoothing
        private Vector3 _velocity = Vector3.Zero;
        private Vector3 _wishDir = Vector3.Zero;

        // Input
        private Vector2 _inputDir = Vector2.Zero;
        private Vector2 _lookInput = Vector2.Zero;
        private bool _jumpPressed = false;
        private bool _crouchPressed = false;
        private bool _pronePressed = false;
        private bool _sprintHeld = false;
        private bool _aimHeld = false;
        private bool _fireHeld = false;
        private bool _reloadPressed = false;
        private bool _leanLeft = false;
        private bool _leanRight = false;

        // Events
        public event Action<Vector3, Vector3> OnPositionUpdate; // position, velocity
        public event Action OnJump;
        public event Action OnLand;
        public event Action<Stance> OnStanceChanged;
        public event Action<bool> OnSprintChanged;
        public event Action<bool> OnAimChanged;
        public event Action OnFire;
        public event Action OnReload;

        public override void _Ready()
        {
            // Hide mouse cursor and capture
            Input.MouseMode = Input.MouseModeEnum.Captured;
            
            // Setup camera
            if (Camera == null)
                Camera = GetNode<Camera3D>("CameraPivot/Camera");
            if (CameraPivot == null)
                CameraPivot = GetNode<Node3D>("CameraPivot");
            if (CollisionShape == null)
                CollisionShape = GetNode<CollisionShape3D>("CollisionShape3D");
            if (AnimationPlayer == null)
                AnimationPlayer = GetNode<AnimationPlayer>("AnimationPlayer");
            if (WeaponHolder == null)
                WeaponHolder = GetNode<Node3D>("CameraPivot/WeaponHolder");
            if (GroundRaycast == null)
                GroundRaycast = GetNode<RayCast3D>("GroundRaycast");

            // Initialize collision shape
            UpdateCollisionShape();
        }

        public override void _Input(InputEvent @event)
        {
            if (@event is InputEventMouseMotion mouseMotion)
            {
                _lookInput += mouseMotion.Relative;
            }
            else if (@event is InputEventKey key)
            {
                HandleKeyInput(key);
            }
            else if (@event is InputEventMouseButton mouseButton)
            {
                HandleMouseButton(mouseButton);
            }
        }

        private void HandleKeyInput(InputEventKey key)
        {
            bool pressed = key.Pressed;
            
            switch (key.Keycode)
            {
                case Key.W: _inputDir.Y = pressed ? -1 : (_inputDir.Y == -1 ? 0 : _inputDir.Y); break;
                case Key.S: _inputDir.Y = pressed ? 1 : (_inputDir.Y == 1 ? 0 : _inputDir.Y); break;
                case Key.A: _inputDir.X = pressed ? -1 : (_inputDir.X == -1 ? 0 : _inputDir.X); break;
                case Key.D: _inputDir.X = pressed ? 1 : (_inputDir.X == 1 ? 0 : _inputDir.X); break;
                case Key.Space: _jumpPressed = pressed; break;
                case Key.Ctrl: _crouchPressed = pressed; HandleStanceChange(); break;
                case Key.Shift: _sprintHeld = pressed; break;
                case Key.Z: _pronePressed = pressed; HandleStanceChange(); break;
                case Key.Q: _leanLeft = pressed; UpdateLeanTarget(); break;
                case Key.E: _leanRight = pressed; UpdateLeanTarget(); break;
                case Key.R: _reloadPressed = pressed; break;
            }
        }

        private void HandleMouseButton(InputEventMouseButton mouseButton)
        {
            if (mouseButton.ButtonIndex == MouseButton.Right)
                _aimHeld = mouseButton.Pressed;
            else if (mouseButton.ButtonIndex == MouseButton.Left)
                _fireHeld = mouseButton.Pressed;
        }

        private void UpdateLeanTarget()
        {
            if (_leanLeft && !_leanRight) TargetLean = -LeanAngle;
            else if (_leanRight && !_leanLeft) TargetLean = LeanAngle;
            else TargetLean = 0f;
        }

        private void HandleStanceChange()
        {
            if (_pronePressed && CurrentStance != Stance.Prone && IsGrounded)
            {
                SetStance(Stance.Prone);
            }
            else if (_crouchPressed && CurrentStance == Stance.Stand)
            {
                SetStance(Stance.Crouch);
            }
            else if (!_crouchPressed && CurrentStance == Stance.Crouch)
            {
                // Check if we can stand up
                if (CanStandUp())
                    SetStance(Stance.Stand);
            }
            else if (!_crouchPressed && CurrentStance == Stance.Prone)
            {
                SetStance(Stance.Crouch);
            }
        }

        private bool CanStandUp()
        {
            var spaceState = GetWorld3D().DirectSpaceState;
            var query = PhysicsRayQueryParameters3D.Create(GlobalPosition, GlobalPosition + Vector3.Up * StandHeight);
            query.Exclude = new Godot.Collections.Array<Rid> { GetRid() };
            var result = spaceState.IntersectRay(query);
            return result.Count == 0;
        }

        private void SetStance(Stance newStance)
        {
            var oldStance = CurrentStance;
            CurrentStance = newStance;
            UpdateCollisionShape();
            OnStanceChanged?.Invoke(newStance);
            
            // Play stance change animation
            if (AnimationPlayer != null)
            {
                var animName = newStance switch
                {
                    Stance.Stand => "stand",
                    Stance.Crouch => "crouch",
                    Stance.Prone => "prone",
                    _ => ""
                };
                if (AnimationPlayer.HasAnimation(animName))
                    AnimationPlayer.Play(animName);
            }
        }

        private void UpdateCollisionShape()
        {
            if (CollisionShape?.Shape is CapsuleShape3D capsule)
            {
                float height = CurrentStance switch
                {
                    Stance.Stand => StandHeight,
                    Stance.Crouch => CrouchHeight,
                    Stance.Prone => ProneHeight,
                    _ => StandHeight
                };
                capsule.Height = height;
                capsule.Radius = 0.35f;
            }
        }

        public override void _PhysicsProcess(double delta)
        {
            float dt = (float)delta;
            
            // Ground check
            CheckGrounded();
            
            // Handle movement
            HandleMovement(dt);
            
            // Handle camera
            HandleCamera(dt);
            
            // Handle camera bob
            HandleCameraBob(dt);
            
            // Handle lean
            HandleLean(dt);
            
            // Handle weapon sway
            HandleWeaponSway(dt);
            
            // Apply velocity
            Velocity = _velocity;
            MoveAndSlide();
            
            // Fire events
            OnPositionUpdate?.Invoke(GlobalPosition, _velocity);
            
            // Reset input
            _jumpPressed = false;
            _reloadPressed = false;
        }

        private void CheckGrounded()
        {
            bool wasGrounded = IsGrounded;
            IsGrounded = IsOnFloor() || (GroundRaycast != null && GroundRaycast.IsColliding());
            
            if (!wasGrounded && IsGrounded)
                OnLand?.Invoke();
        }

        private void HandleMovement(float dt)
        {
            // Calculate wish direction
            _wishDir = Vector3.Zero;
            if (_inputDir != Vector2.Zero)
            {
                _wishDir = (Transform.Basis * new Vector3(_inputDir.X, 0, _inputDir.Y)).Normalized();
            }

            // Determine target speed based on stance and sprint
            float targetSpeed = GetCurrentMaxSpeed();
            bool wantsToSprint = _sprintHeld && _inputDir.Y < 0 && CurrentStance == Stance.Stand && IsGrounded;
            
            if (wantsToSprint != IsSprinting)
            {
                IsSprinting = wantsToSprint;
                OnSprintChanged?.Invoke(IsSprinting);
            }

            // Acceleration
            float accel = IsGrounded ? Acceleration : AirAcceleration;
            float currentFriction = IsGrounded ? Friction : 0f;

            // Horizontal velocity
            Vector3 horizontalVel = new Vector3(_velocity.X, 0, _velocity.Z);
            Vector3 wishVel = _wishDir * targetSpeed;

            // Accelerate towards wish velocity
            Vector3 accelDir = (wishVel - horizontalVel).Normalized();
            float accelAmount = accel * dt;
            
            if (horizontalVel.Length() > 0)
            {
                // Apply friction
                float frictionAmount = currentFriction * dt;
                horizontalVel = horizontalVel.MoveToward(Vector3.Zero, frictionAmount);
            }

            horizontalVel += accelDir * accelAmount;
            
            // Clamp to max speed
            if (horizontalVel.Length() > targetSpeed)
                horizontalVel = horizontalVel.Normalized() * targetSpeed;

            _velocity.X = horizontalVel.X;
            _velocity.Z = horizontalVel.Z;

            // Jump
            if (_jumpPressed && IsGrounded && CurrentStance != Stance.Prone)
            {
                _velocity.Y = JumpVelocity;
                IsGrounded = false;
                OnJump?.Invoke();
                
                if (AnimationPlayer != null && AnimationPlayer.HasAnimation("jump"))
                    AnimationPlayer.Play("jump");
            }

            // Gravity
            if (!IsGrounded)
            {
                _velocity.Y -= Gravity * dt;
                _velocity.Y = Math.Max(_velocity.Y, -TerminalVelocity);
            }
            else if (_velocity.Y < 0)
            {
                _velocity.Y = 0;
            }
        }

        private float GetCurrentMaxSpeed()
        {
            return CurrentStance switch
            {
                Stance.Stand => IsSprinting ? SprintSpeed : WalkSpeed,
                Stance.Crouch => CrouchSpeed,
                Stance.Prone => CrouchSpeed * 0.5f,
                _ => WalkSpeed
            };
        }

        private void HandleCamera(float dt)
        {
            // Apply mouse look
            Vector3 pivotRot = CameraPivot.Rotation;
            pivotRot.Y -= _lookInput.X * MouseSensitivity;
            pivotRot.X -= _lookInput.Y * MouseSensitivity;
            pivotRot.X = Mathf.Clamp(pivotRot.X, PitchClamp.X, PitchClamp.Y);
            CameraPivot.Rotation = pivotRot;

            // Rotate body yaw only
            Rotation = new Vector3(0, pivotRot.Y, 0);
            
            _lookInput = Vector2.Zero;
        }

        private void HandleCameraBob(float dt)
        {
            float speed = new Vector2(_velocity.X, _velocity.Z).Length();
            bool isMoving = speed > 0.1f && IsGrounded;

            if (isMoving)
            {
                float bobFreq = BobFrequency * (IsSprinting ? SprintBobMultiplier : 1f) * (CurrentStance == Stance.Crouch ? CrouchBobMultiplier : 1f);
                float bobAmp = BobAmplitude * (IsSprinting ? SprintBobMultiplier : 1f) * (CurrentStance == Stance.Crouch ? CrouchBobMultiplier : 1f);
                
                _bobTimer += dt * bobFreq * (speed / WalkSpeed);
                
                float verticalBob = Mathf.Sin(_bobTimer * 2) * bobAmp;
                float horizontalBob = Mathf.Sin(_bobTimer) * bobAmp * 0.5f;
                
                _cameraBobOffset = new Vector3(horizontalBob, verticalBob, 0);
                _weaponBobOffset = _cameraBobOffset * 2f;
            }
            else
            {
                _bobTimer = 0;
                _cameraBobOffset = _cameraBobOffset.Lerp(Vector3.Zero, dt * 10f);
                _weaponBobOffset = _weaponBobOffset.Lerp(Vector3.Zero, dt * 10f);
            }

            // Apply camera bob
            if (Camera != null)
            {
                Camera.Position = _cameraBobOffset;
            }
        }

        private void HandleLean(float dt)
        {
            Lean = Mathf.Lerp(Lean, TargetLean, dt * LeanSpeed);
            
            if (CameraPivot != null)
            {
                var rot = CameraPivot.Rotation;
                rot.Z = Mathf.DegToRad(Lean);
                CameraPivot.Rotation = rot;
                
                // Offset camera position for lean
                var pos = CameraPivot.Position;
                pos.X = Mathf.Lerp(pos.X, Mathf.DegToRad(Lean) * LeanOffset, dt * LeanSpeed);
                CameraPivot.Position = pos;
            }
        }

        private void HandleWeaponSway(float dt)
        {
            if (WeaponHolder == null) return;
            
            // Smooth weapon follow
            Vector3 targetPos = _weaponBobOffset;
            
            // Add aim sway
            if (IsAiming)
            {
                targetPos += new Vector3(
                    Mathf.Sin(Time.GetTicksMsec() * 0.001f) * 0.005f,
                    Mathf.Cos(Time.GetTicksMsec() * 0.0013f) * 0.003f,
                    0
                );
            }
            
            WeaponHolder.Position = WeaponHolder.Position.Lerp(targetPos, dt * 15f);
            
            // Weapon rotation sway
            Vector3 targetRot = new Vector3(
                -_lookInput.Y * 0.5f,
                -_lookInput.X * 0.5f,
                Lean * 0.5f
            );
            WeaponHolder.Rotation = WeaponHolder.Rotation.Lerp(targetRot, dt * 10f);
        }

        // Public API for weapons
        public Vector3 GetCameraForward() => -CameraPivot.GlobalTransform.Basis.Z;
        public Vector3 GetCameraRight() => CameraPivot.GlobalTransform.Basis.X;
        public Vector3 GetCameraUp() => CameraPivot.GlobalTransform.Basis.Y;
        public Vector3 GetMuzzlePosition() => Camera.GlobalPosition + GetCameraForward() * 0.5f;

        public void SetAiming(bool aiming)
        {
            if (IsAiming != aiming)
            {
                IsAiming = aiming;
                OnAimChanged?.Invoke(aiming);
            }
        }

        public void TriggerFire()
        {
            OnFire?.Invoke();
        }

        public void TriggerReload()
        {
            OnReload?.Invoke();
        }

        public void TakeDamage(float damage, Vector3 hitDirection)
        {
            // Camera shake on damage
            if (AnimationPlayer != null && AnimationPlayer.HasAnimation("hit_reaction"))
                AnimationPlayer.Play("hit_reaction");
        }

        public override void _UnhandledInput(InputEvent @event)
        {
            if (@event.IsActionPressed("ui_cancel"))
            {
                Input.MouseMode = Input.MouseMode == Input.MouseModeEnum.Captured 
                    ? Input.MouseModeEnum.Visible 
                    : Input.MouseModeEnum.Captured;
            }
        }
    }
}