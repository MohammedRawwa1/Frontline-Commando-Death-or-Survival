shader_type spatial;
render_mode unshaded, cull_disabled;

uniform vec4 base_color : source_color = vec4(0.1, 0.1, 0.12, 1.0);
uniform float roughness : hint_range(0.0, 1.0) = 0.4;
uniform float metallic : hint_range(0.0, 1.0) = 0.8;
uniform vec4 fresnel_color : source_color = vec4(0.2, 0.7, 1.0, 1.0);
uniform float fresnel_power : hint_range(1.0, 10.0) = 5.0;
uniform float fresnel_intensity : hint_range(0.0, 1.0) = 0.5;
uniform sampler2D normal_map;

void fragment() {
    vec3 N = normalize(NORMALMAP);
    vec3 V = normalize(VIEW);
    
    // Fresnel effect
    float fresnel = pow(1.0 - dot(N, V), fresnel_power) * fresnel_intensity;
    vec3 fresnel_rgb = fresnel_color.rgb * fresnel;
    
    // Metallic/roughness
    float F0 = mix(0.04, metallic, metallic);
    vec3 F = F0 + (1.0 - F0) * pow(1.0 - dot(V, N), 5.0);
    
    // Base color with fresnel
    vec3 albedo = base_color.rgb * (1.0 - metallic) + F * fresnel_rgb;
    
    ALBEDO = albedo;
    ROUGHNESS = roughness;
    METALLIC = metallic;
    EMISSION = fresnel_rgb * 0.3;
}

void light() {
    // Standard PBR handled by Godot
}