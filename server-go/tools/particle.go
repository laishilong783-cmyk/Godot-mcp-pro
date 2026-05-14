package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterParticleTools registers particle system tools.
func RegisterParticleTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "create_particles",
		"Add a GPUParticles2D or GPUParticles3D node",
		map[string]any{
			"parent_path": strProp("Parent node path"),
			"name":        optStrProp("Node name (default: Particles)"),
			"is_3d":       boolProp("Create GPUParticles3D instead of GPUParticles2D (default: false)"),
			"amount":      intProp("Number of particles (default: 16)"),
			"lifetime":    optStrProp("Particle lifetime in seconds (default: 1.0)"),
			"one_shot":    boolProp("One shot (default: false)"),
			"explosiveness": optStrProp("Explosiveness 0.0-1.0 (default: 0.0)"),
			"randomness":    optStrProp("Randomness 0.0-1.0 (default: 0.0)"),
			"emitting":      boolProp("Start emitting immediately (default: true)"),
		}, []string{"parent_path"})

	registerSimple(server, godotConn, "set_particle_material",
		"Configure ParticleProcessMaterial properties",
		map[string]any{
			"node_path":                      strProp("Path to the particles node"),
			"direction":                      optStrProp("Emission direction Vector3 (default: Vector3(0,-1,0))"),
			"spread":                         optStrProp("Spread angle in degrees (default: 45)"),
			"initial_velocity_min":           optStrProp("Initial velocity min (default: 0)"),
			"initial_velocity_max":           optStrProp("Initial velocity max (default: 0)"),
			"angular_velocity_min":           optStrProp("Angular velocity min (default: 0)"),
			"angular_velocity_max":           optStrProp("Angular velocity max (default: 0)"),
			"orbit_velocity_min":             optStrProp("Orbit velocity min (default: 0)"),
			"orbit_velocity_max":             optStrProp("Orbit velocity max (default: 0)"),
			"gravity":                        optStrProp("Gravity Vector3 (default: Vector3(0,0,0))"),
			"scale_min":                      optStrProp("Scale min (default: 1.0)"),
			"scale_max":                      optStrProp("Scale max (default: 1.0)"),
			"color":                          optStrProp("Base color"),
			"emission_shape":                 optStrProp("Emission shape: point, sphere, sphere_surface, box, ring"),
			"emission_sphere_radius":         optStrProp("Emission sphere radius"),
			"emission_box_extents":           optStrProp("Emission box extents Vector3"),
			"emission_ring_radius":           optStrProp("Emission ring radius"),
			"emission_ring_inner_radius":     optStrProp("Emission ring inner radius"),
			"emission_ring_height":           optStrProp("Emission ring height"),
			"damping_min":                    optStrProp("Damping min (default: 0)"),
			"damping_max":                    optStrProp("Damping max (default: 0)"),
			"attractor_interaction_enabled":  boolProp("Attractor interaction enabled (default: true)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "set_particle_color_gradient",
		"Set a color gradient for particles",
		map[string]any{
			"node_path": strProp("Path to the particles node"),
			"stops":     arrayProp("Array of color stops {offset (0-1), color}", recordProp("Color stop")),
		}, []string{"node_path", "stops"})

	registerSimple(server, godotConn, "apply_particle_preset",
		"Apply a preset (fire, smoke, sparks, rain, snow, explosion, magic, dust, bubbles, trail)",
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
