[gd_resource type="Shader" load_steps=1 format=3 uid://uid_shader_damage_flash]

[resource]
shader_type = spatial
render_mode = unshaded, cull_disabled

uniform sampler2D albedo_texture : hint_albedo;
uniform float flash_duration : hint_range(0, 2) = 0.15;
uniform vec4 flash_color : hint_color = vec4(1.0, 0.2, 0.1, 1.0);

void fragment() {
    vec4 albedo = texture(albedo_texture, UV);
    
    // Get flash intensity from a uniform that's animated externally
    float flash = get_instance_uniform_float("flash_intensity");
    
    if (flash > 0.0) {
        ALBEDO = mix(albedo.rgb, flash_color.rgb, flash);
        ALPHA = albedo.a;
    } else {
        ALBEDO = albedo.rgb;
        ALPHA = albedo.a;
    }
}