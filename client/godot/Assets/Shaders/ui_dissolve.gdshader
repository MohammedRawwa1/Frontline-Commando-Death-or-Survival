shader_type canvas_item;
render_mode blend_mix;

uniform sampler2D noise_texture;
uniform float progress : hint_range(0.0, 1.0) = 0.0;
uniform float edge_width : hint_range(0.0, 0.2) = 0.05;
uniform vec4 edge_color : source_color = vec4(1.0, 0.85, 0.1, 1.0);
uniform float noise_scale = 5.0;
uniform float speed = 1.0;

void fragment() {
    vec4 tex = texture(TEXTURE, UV);
    float noise = texture(noise_texture, UV * noise_scale + vec2(TIME * speed * 0.1, 0.0)).r;
    float threshold = progress + (noise - 0.5) * edge_width;
    
    float alpha = step(threshold, 1.0);
    
    vec3 color = tex.rgb;
    if (progress > 0.0 && progress < 1.0) {
        float edge = smoothstep(0.0, edge_width, abs(1.0 - progress - noise));
        color = mix(color, edge_color.rgb, edge * edge_color.a);
    }
    
    COLOR = vec4(color, tex.a * alpha);
}