package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterParticleTools registers particle system tools.
func RegisterParticleTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "create_particles",
		"Create a GPUParticles2D or GPUParticles3D node",
		map[string]any{
			"parent_path":     strProp("Parent node path"),
			"name":            optStrProp("Node name"),
			"type":            optStrProp("Particle type: GPUParticles2D or GPUParticles3D (default: GPUParticles2D)"),
			"amount":          intProp("Number of particles (default: 32)"),
			"explosiveness":   optStrProp("Explosiveness 0.0-1.0"),
			"lifetime":        optStrProp("Particle lifetime in seconds"),
			"one_shot":        boolProp("One shot (default: false)"),
			"preprocess":      optStrProp("Preprocess time"),
			"speed_scale":     optStrProp("Speed scale"),
			"emitting":        boolProp("Start emitting immediately (default: true)"),
		}, []string{"parent_path"})

	registerSimple(server, godotConn, "set_particle_material",
		"Configure a ParticleProcessMaterial",
		map[string]any{
			"node_path":  strProp("Path to the particles node"),
			"properties": recordProp("Material properties"),
		}, []string{"node_path", "properties"})

	registerSimple(server, godotConn, "set_particle_color_gradient",
		"Set a color gradient for particles",
		map[string]any{
			"node_path": strProp("Path to the particles node"),
			"gradient":  strProp("Gradient colors as array of {offset, color}"),
		}, []string{"node_path", "gradient"})

	registerSimple(server, godotConn, "apply_particle_preset",
		"Apply a preset (fire, smoke, sparks, rain, snow, explosion, magic, etc.)",
		map[string]any{
			"node_path": strProp("Path to the particles node"),
			"preset":    strProp("Preset name: fire, smoke, sparks, rain, snow, explosion, magic, dust, bubbles, trail"),
		}, []string{"node_path", "preset"})

	registerSimple(server, godotConn, "get_particle_info",
		"Get particle system details",
		map[string]any{
			"node_path": strProp("Path to the particles node"),
		}, []string{"node_path"})
}
