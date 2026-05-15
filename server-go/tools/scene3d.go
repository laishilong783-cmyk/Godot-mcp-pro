package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterScene3DTools registers 3D scene tools.
func RegisterScene3DTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "add_mesh_instance",
		"Add a MeshInstance3D with a primitive mesh or load a 3D model file",
		map[string]any{
			"parent_path":     optStrProp("Parent node path (default: root)"),
			"name":            optStrProp("Node name (default: MeshInstance3D)"),
			"mesh_type":       optStrProp("Primitive mesh type: BoxMesh, SphereMesh, CylinderMesh, CapsuleMesh, PlaneMesh, PrismMesh, TorusMesh, QuadMesh"),
			"mesh_file":       optStrProp("Path to a 3D model file (.glb, .gltf, .obj) - use instead of mesh_type"),
			"mesh_properties": recordProp("Properties to set on the mesh (e.g. {size: Vector3(1,1,1)})"),
			"position":        anyProp("Position as Vector3 string 'Vector3(x,y,z)', object {x,y,z}, or array [x,y,z]"),
			"rotation":        anyProp("Rotation in degrees as Vector3 string, object {x,y,z}, or array [x,y,z]"),
			"scale":           anyProp("Scale as Vector3 string, object {x,y,z}, or array [x,y,z]"),
		}, []string{})

	registerSimple(server, godotConn, "setup_camera_3d",
		"Add or configure a Camera3D node",
		map[string]any{
			"parent_path":      optStrProp("Parent node path for new camera (default: root)"),
			"node_path":        optStrProp("Path to existing Camera3D to configure"),
			"name":             optStrProp("Node name for new camera (default: Camera3D)"),
			"position":         anyProp("Position as Vector3 (default: (0, 1, 3) for new cameras)"),
			"rotation":         anyProp("Rotation in degrees as Vector3"),
			"look_at":          anyProp("Target position to look at as Vector3 (overrides rotation)"),
			"fov":              optNumProp("Field of view in degrees"),
			"near":             optNumProp("Near clip plane"),
			"far":              optNumProp("Far clip plane"),
			"projection":       optStrProp("Projection type: perspective or orthogonal"),
			"current":          boolProp("Make current camera (default: false)"),
			"size":             optNumProp("Orthographic size"),
			"cull_mask":        optNumProp("Cull mask as integer"),
			"environment_path": optStrProp("Path to WorldEnvironment node"),
		}, []string{})

	registerSimple(server, godotConn, "setup_lighting",
		"Add a light node (DirectionalLight3D, OmniLight3D, SpotLight3D)",
		map[string]any{
			"parent_path":           optStrProp("Parent node path (default: root)"),
			"name":                  optStrProp("Node name"),
			"light_type":            optStrProp("Light type: DirectionalLight3D, OmniLight3D, SpotLight3D"),
			"preset":                optStrProp("Preset configuration: sun, indoor, dramatic"),
			"position":              anyProp("Position as Vector3 (default: (0, 1, 3) for new cameras)"),
			"rotation":              anyProp("Rotation in degrees as Vector3 string, object {x,y,z}, or array [x,y,z]"),
			"color":                 anyProp("Light color as Color string or hex (default: white)"),
			"energy":                optNumProp("Light energy multiplier"),
			"shadows":               boolProp("Enable shadows (default: false)"),
			"range":                 optNumProp("Light range (Omni/Spot only)"),
			"attenuation":           optNumProp("Light attenuation (Omni/Spot only)"),
			"spot_angle":            optNumProp("Spot angle in degrees (SpotLight3D only)"),
			"spot_angle_attenuation": optNumProp("Spot angle attenuation (SpotLight3D only)"),
		}, []string{})

	registerSimple(server, godotConn, "setup_environment",
		"Add or configure a WorldEnvironment node with sky, ambient light, fog, glow, SSAO, SSR, SDFGI",
		map[string]any{
			"parent_path":            optStrProp("Parent node path (default: root)"),
			"node_path":              optStrProp("Path to existing WorldEnvironment to configure"),
			"name":                   optStrProp("Node name for new WorldEnvironment (default: WorldEnvironment)"),
			"background_mode":        optStrProp("Background mode: sky, color, canvas, clear_color, keep"),
			"background_color":       anyProp("Background color when mode is 'color'"),
			"sky":                    objectProp("ProceduralSkyMaterial settings", map[string]any{"sky_top_color": anyProp("Sky top color"), "sky_horizon_color": anyProp("Sky horizon color"), "ground_bottom_color": anyProp("Ground bottom color"), "ground_horizon_color": anyProp("Ground horizon color"), "sun_angle_max": numProp("Maximum sun angle in degrees"), "sky_curve": numProp("Sky color curve (0.0-1.0)")}, nil),
			"ambient_light_source":   optStrProp("Ambient light source: background, disabled, color, sky"),
			"ambient_light_color":    anyProp("Ambient light color"),
			"ambient_light_energy":   optNumProp("Ambient light energy"),
			"tonemap_mode":           optStrProp("Tonemap mode: linear, reinhardt, filmic, aces, agx"),
			"tonemap_exposure":       optNumProp("Tonemap exposure"),
			"tonemap_white":          optNumProp("Tonemap white point"),
			"fog_enabled":            boolProp("Enable fog (default: false)"),
			"fog_light_color":        anyProp("Fog light color"),
			"fog_density":            optNumProp("Fog density"),
			"fog_light_energy":       optNumProp("Fog light energy"),
			"glow_enabled":           boolProp("Enable glow (default: false)"),
			"glow_intensity":         optNumProp("Glow intensity"),
			"glow_strength":          optNumProp("Glow strength"),
			"glow_bloom":             optNumProp("Glow bloom amount"),
			"ssao_enabled":           boolProp("Enable SSAO (default: false)"),
			"ssao_radius":            optNumProp("SSAO radius"),
			"ssao_intensity":         optNumProp("SSAO intensity"),
			"ssr_enabled":            boolProp("Enable SSR (default: false)"),
			"ssr_max_steps":          optNumProp("SSR max steps"),
			"ssr_fade_in":            optNumProp("SSR fade in"),
			"ssr_fade_out":           optNumProp("SSR fade out"),
			"sdfgi_enabled":          boolProp("Enable SDFGI (default: false)"),
		}, []string{})

	registerSimple(server, godotConn, "add_gridmap",
		"Add or configure a GridMap node with a MeshLibrary",
		map[string]any{
			"parent_path":       optStrProp("Parent node path (default: root)"),
			"name":              optStrProp("Node name (default: GridMap)"),
			"node_path":         optStrProp("Path to existing GridMap to configure"),
			"mesh_library_path": optStrProp("MeshLibrary resource path"),
			"position":          anyProp("GridMap position as Vector3"),
			"cells":             arrayProp("Array of cells to set with grid positions and item IDs", objectProp("Cell definition", map[string]any{"x": numProp("Cell X coordinate"), "y": numProp("Cell Y coordinate"), "z": numProp("Cell Z coordinate"), "item": numProp("MeshLibrary item index (default: 0)"), "orientation": numProp("Cell orientation index (default: 0)")}, []string{"x", "y", "z"})),
			"cell_size":         anyProp("Cell size as Vector3 (default: (2, 2, 2))"),
		}, []string{})

	registerSimple(server, godotConn, "set_material_3d",
		"Set StandardMaterial3D properties on a mesh",
		map[string]any{
			"node_path":          strProp("Path to the MeshInstance3D node"),
			"surface_index":      optNumProp("Surface index to apply material to (default: 0)"),
			"albedo_color":       anyProp("Albedo color as Color string 'Color(r,g,b,a)', hex '#ff0000', or object {r,g,b,a}"),
			"albedo_texture":     optStrProp("Albedo texture path"),
			"metallic":           optNumProp("Metallic 0.0-1.0"),
			"metallic_texture":   optStrProp("Metallic texture path"),
			"roughness":          optNumProp("Roughness 0.0-1.0"),
			"roughness_texture":  optStrProp("Roughness texture path"),
			"emission":           anyProp("Emission color (auto-enables emission). Color string or hex"),
			"emission_color":     anyProp("Alias for emission"),
			"emission_energy":    optNumProp("Emission energy multiplier"),
			"emission_texture":   optStrProp("Emission texture path"),
			"normal_texture":     optStrProp("Normal map texture path"),
			"transparency":       optStrProp("Transparency mode: disabled, alpha, alpha_scissor, alpha_hash, alpha_depth_pre_pass"),
			"cull_mode":          optStrProp("Cull mode: back, front, disabled"),
		}, []string{"node_path"})
}
