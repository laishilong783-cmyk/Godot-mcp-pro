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
			"amount":      numProp("Number of particles (default: 16)"),
			"lifetime":    optNumProp("Particle lifetime in seconds (default: 1.0)"),
			"one_shot":    boolProp("One shot (default: false)"),
			"explosiveness": optNumProp("Explosiveness 0.0-1.0 (default: 0.0)"),
			"randomness":    optNumProp("Randomness 0.0-1.0 (default: 0.0)"),
			"emitting":      boolProp("Start emitting immediately (default: true)"),
		}, []string{"parent_path"})

	registerSimple(server, godotConn, "set_particle_material",
		"Configure ParticleProcessMaterial properties",
		map[string]any{
			"node_path":                      strProp("Path to the particles node"),
			"direction":                      objectProp("Emission direction vector", map[string]any{"x": numProp(""), "y": numProp(""), "z": numProp("")}, []string{"x", "y", "z"}),
			"spread":                         optNumProp("Spread angle in degrees (0-180)"),
			"initial_velocity_min":           optNumProp("Minimum initial velocity"),
			"initial_velocity_max":           optNumProp("Maximum initial velocity"),
			"angular_velocity_min":           optNumProp("Minimum angular velocity (degrees/sec)"),
			"angular_velocity_max":           optNumProp("Maximum angular velocity (degrees/sec)"),
			"orbit_velocity_min":             optNumProp("Minimum orbit velocity"),
			"orbit_velocity_max":             optNumProp("Maximum orbit velocity"),
			"gravity":                        objectProp("Gravity vector", map[string]any{"x": numProp(""), "y": numProp(""), "z": numProp("")}, []string{"x", "y", "z"}),
			"scale_min":                      optNumProp("Minimum particle scale"),
			"scale_max":                      optNumProp("Maximum particle scale"),
			"color":                          optStrProp("Base color"),
			"emission_shape":                 optStrProp("Emission shape: point, sphere, sphere_surface, box, ring"),
			"emission_sphere_radius":         optNumProp("Sphere emission radius"),
			"emission_box_extents":           objectProp("Box emission extents", map[string]any{"x": numProp(""), "y": numProp(""), "z": numProp("")}, []string{"x", "y", "z"}),
			"emission_ring_radius":           optNumProp("Ring outer radius"),
			"emission_ring_inner_radius":     optNumProp("Ring inner radius"),
			"emission_ring_height":           optNumProp("Ring height"),
			"damping_min":                    optNumProp("Minimum damping"),
			"damping_max":                    optNumProp("Maximum damping"),
			"attractor_interaction_enabled":  boolProp("Attractor interaction enabled (default: true)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "set_particle_color_gradient",
		"Set a color gradient for particles",
		map[string]any{
			"node_path": strProp("Path to the particles node"),
			"stops":     arrayProp("Array of gradient color stops", objectProp("Color stop", map[string]any{"offset": numProp("Gradient position (0.0 to 1.0)"), "color": strProp("Color at this stop (hex '#RRGGBB' or named color)")}, []string{"offset", "color"})),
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
