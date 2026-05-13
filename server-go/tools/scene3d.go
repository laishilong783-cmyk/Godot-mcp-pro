package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterScene3DTools registers 3D scene tools.
func RegisterScene3DTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "add_mesh_instance",
		"Add a MeshInstance3D with a primitive mesh",
		map[string]any{
			"parent_path":  strProp("Parent node path"),
			"name":         optStrProp("Node name"),
			"primitive":    optStrProp("Primitive type: box, sphere, cylinder, capsule, plane, prism, quad"),
			"size":         optStrProp("Size Vector3"),
			"position":     optStrProp("Position Vector3"),
			"rotation":     optStrProp("Rotation Vector3"),
			"material":     optStrProp("Material path or properties"),
		}, []string{"parent_path"})

	registerSimple(server, godotConn, "setup_camera_3d",
		"Configure a Camera3D node",
		map[string]any{
			"node_path":       strProp("Path to the Camera3D node"),
			"position":        optStrProp("Position Vector3"),
			"rotation":        optStrProp("Rotation Vector3"),
			"look_at":         optStrProp("Look-at target Vector3"),
			"fov":             optStrProp("Field of view"),
			"near":            optStrProp("Near clip plane"),
			"far":             optStrProp("Far clip plane"),
			"projection":      optStrProp("Projection type: perspective or orthogonal"),
			"current":         boolProp("Make current camera"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "setup_lighting",
		"Add or configure light nodes",
		map[string]any{
			"parent_path":  strProp("Parent node path"),
			"name":         optStrProp("Node name"),
			"light_type":   strProp("Light type: DirectionalLight3D, OmniLight3D, SpotLight3D"),
			"position":     optStrProp("Position Vector3"),
			"rotation":     optStrProp("Rotation Vector3"),
			"color":        optStrProp("Light color"),
			"energy":       optStrProp("Light energy"),
			"shadows":      boolProp("Enable shadows"),
		}, []string{"parent_path", "light_type"})

	registerSimple(server, godotConn, "setup_environment",
		"Configure a WorldEnvironment node",
		map[string]any{
			"node_path":         strProp("Path to the WorldEnvironment node"),
			"background_mode":   optStrProp("Background mode: clear_color, color, sky, canvas, keep"),
			"background_color":  optStrProp("Background color"),
			"ambient_light":     optStrProp("Ambient light source: disabled, color, sky"),
			"ambient_color":     optStrProp("Ambient color"),
			"ambient_energy":    optStrProp("Ambient energy"),
			"ssao_enabled":      boolProp("Enable SSAO"),
			"glow_enabled":      boolProp("Enable glow"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "add_gridmap",
		"Set up a GridMap node",
		map[string]any{
			"parent_path":   strProp("Parent node path"),
			"name":          optStrProp("Node name"),
			"mesh_library":  optStrProp("MeshLibrary resource path"),
			"cell_size":     optStrProp("Cell size Vector3"),
		}, []string{"parent_path"})

	registerSimple(server, godotConn, "set_material_3d",
		"Set StandardMaterial3D properties on a mesh",
		map[string]any{
			"node_path":         strProp("Path to the mesh or material"),
			"albedo_color":      optStrProp("Albedo color"),
			"metallic":          optStrProp("Metallic 0.0-1.0"),
			"roughness":         optStrProp("Roughness 0.0-1.0"),
			"emission":          optStrProp("Emission color"),
			"emission_energy":   optStrProp("Emission energy"),
			"normal_texture":    optStrProp("Normal map path"),
			"albedo_texture":    optStrProp("Albedo texture path"),
		}, []string{"node_path"})
}
