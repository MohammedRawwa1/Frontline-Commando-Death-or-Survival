[gd_resource type="Shader" load_steps=1 format=3 uid://uid_shader_scope]

[resource]
shader_type = canvas_item
render_mode = blend_mix

uniform sampler2D scope_texture : hint_default_white;
uniform float zoom : hint_range(1, 20) = 4.0;
uniform vec2 scope_center = vec2(0.5, 0.5);
uniform float vignette_size = 0.6;
uniform float vignette_feather = 0.15;
uniform vec4 reticle_color : hint_color = vec4(1.0, 0.1, 0.1, 0.9);
uniform float reticle_size = 0.008;
uniform float reticle_gap = 0.015;
uniform float reticle_thickness = 0.003;
uniform bool show_rangefinder = true;
uniform bool show_compass = true;

void fragment() {
    vec2 uv = UV;
    vec2 centered = (uv - scope_center) * 2.0;
    float dist = length(centered);
    
    // Circular vignette mask
    float mask = smoothstep(vignette_size + vignette_feather, vignette_size - vignette_feather, dist);
    
    // Scope lens effect
    vec4 scope = texture(scope_texture, UV);
    vec3 color = scope.rgb * mask;
    
    // Reticle (crosshair)
    float reticle = 0.0;
    float h = abs(centered.x);
    float v = abs(centered.y);
    
    // Horizontal line with gap
    reticle += smoothstep(reticle_gap + reticle_thickness, reticle_gap, h) * step(v, reticle_thickness);
    // Vertical line with gap
    reticle += smoothstep(reticle_gap + reticle_thickness, reticle_gap, v) * step(h, reticle_thickness);
    // Center dot
    reticle += smoothstep(reticle_size + reticle_thickness, reticle_size, dist);
    
    color = mix(color, reticle_color.rgb, reticle * reticle_color.a * mask);
    
    // Rangefinder marks
    if (show_rangefinder) {
        for (int i = 1; i <= 5; i++) {
            float mark_y = 0.15 * i;
            float mark = smoothstep(reticle_thickness + 0.001, reticle_thickness, abs(v - mark_y)) * step(h, 0.02);
            color = mix(color, reticle_color.rgb, mark * reticle_color.a * mask * 0.5);
        }
    }
    
    // Compass
    if (show_compass) {
        float compass_y = -0.45;
        float compass = smoothstep(0.001, 0.002, abs(v - compass_y)) * step(h, 0.3);
        color = mix(color, reticle_color.rgb, compass * reticle_color.a * mask * 0.7);
        
        // N/S/E/W markers
        for (int i = 0; i < 4; i++) {
            float marker_x = -0.3 + 0.2 * float(i);
            float marker = smoothstep(0.001, 0.002, abs(h - marker_x * 0.5)) * step(abs(v - compass_y), 0.005);
            color = mix(color, reticle_color.rgb, marker * reticle_color.a * mask);
        }
    }
    
    COLOR = vec4(color, mask);
}