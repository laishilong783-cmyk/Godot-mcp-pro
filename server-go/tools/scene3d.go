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
			"position":        optStrProp("Position Vector3"),
			"rotation":        optStrProp("Rotation Vector3"),
			"scale":           optStrProp("Scale Vector3 (default: Vector3(1,1,1))"),
		}, []string{})

	registerSimple(server, godotConn, "setup_camera_3d",
		"Add or configure a Camera3D node",
		map[string]any{
			"parent_path":      optStrProp("Parent node path for new camera (default: root)"),
			"node_path":        optStrProp("Path to existing Camera3D to configure"),
			"name":             optStrProp("Node name for new camera (default: Camera3D)"),
			"position":         optStrProp("Position Vector3"),
			"rotation":         optStrProp("Rotation Vector3"),
			"look_at":          optStrProp("Look-at target Vector3"),
			"fov":              optStrProp("Field of view in degrees"),
			"near":             optStrProp("Near clip plane"),
			"far":              optStrProp("Far clip plane"),
			"projection":       optStrProp("Projection type: perspective or orthogonal"),
			"current":          boolProp("Make current camera (default: false)"),
			"size":             optStrProp("Orthographic size"),
			"cull_mask":        optStrProp("Cull mask as integer"),
			"environment_path": optStrProp("Path to WorldEnvironment node"),
		}, []string{})

	registerSimple(server, godotConn, "setup_lighting",
		"Add a light node (DirectionalLight3D, OmniLight3D, SpotLight3D)",
		map[string]any{
			"parent_path":           optStrProp("Parent node path (default: root)"),
			"name":                  optStrProp("Node name"),
			"light_type":            optStrProp("Light type: DirectionalLight3D, OmniLight3D, SpotLight3D"),
			"preset":                optStrProp("Preset configuration: sun, indoor, dramatic"),
			"position":              optStrProp("Position Vector3"),
			"rotation":              optStrProp("Rotation Vector3"),
			"color":                 optStrProp("Light color"),
			"energy":                optStrProp("Light energy multiplier"),
			"shadows":               boolProp("Enable shadows (default: false)"),
			"range":                 optStrProp("Light range (Omni/Spot only)"),
			"attenuation":           optStrProp("Light attenuation (Omni/Spot only)"),
			"spot_angle":            optStrProp("Spot angle in degrees (SpotLight3D only)"),
			"spot_angle_attenuation": optStrProp("Spot angle attenuation (SpotLight3D only)"),
		}, []string{})

	registerSimple(server, godotConn, "setup_environment",
		"Add or configure a WorldEnvironment node with sky, ambient light, fog, glow, SSAO, SSR, SDFGI",
		map[string]any{
			"parent_path":            optStrProp("Parent node path (default: root)"),
			"node_path":              optStrProp("Path to existing WorldEnvironment to configure"),
			"name":                   optStrProp("Node name for new WorldEnvironment (default: WorldEnvironment)"),
			"background_mode":        optStrProp("Background mode: sky, color, canvas, clear_color, keep"),
			"background_color":       optStrProp("Background color (when background_mode is color)"),
			"sky":                    recordProp("Sky configuration: {sky_top_color, sky_horizon_color, ground_bottom_color, ground_horizon_color, sun_angle_max, sky_curve}"),
			"ambient_light_source":   optStrProp("Ambient light source: background, disabled, color, sky"),
			"ambient_light_color":    optStrProp("Ambient light color"),
			"ambient_light_energy":   optStrProp("Ambient light energy"),
			"tonemap_mode":           optStrProp("Tonemap mode: linear, reinhardt, filmic, aces, agx"),
			"tonemap_exposure":       optStrProp("Tonemap exposure"),
			"tonemap_white":          optStrProp("Tonemap white point"),
			"fog_enabled":            boolProp("Enable fog (default: false)"),
			"fog_light_color":        optStrProp("Fog light color"),
			"fog_density":            optStrProp("Fog density"),
			"fog_light_energy":       optStrProp("Fog light energy"),
			"glow_enabled":           boolProp("Enable glow (default: false)"),
			"glow_intensity":         optStrProp("Glow intensity"),
			"glow_strength":          optStrProp("Glow strength"),
			"glow_bloom":             optStrProp("Glow bloom"),
			"ssao_enabled":           boolProp("Enable SSAO (default: false)"),
			"ssao_radius":            optStrProp("SSAO radius"),
			"ssao_intensity":         optStrProp("SSAO intensity"),
			"ssr_enabled":            boolProp("Enable SSR (default: false)"),
			"ssr_max_steps":          optStrProp("SSR max steps"),
			"ssr_fade_in":            optStrProp("SSR fade in"),
			"ssr_fade_out":           optStrProp("SSR fade out"),
			"sdfgi_enabled":          boolProp("Enable SDFGI (default: false)"),
		}, []string{})

	registerSimple(server, godotConn, "add_gridmap",
		"Add or configure a GridMap node with a MeshLibrary",
		map[string]any{
			"parent_path":       optStrProp("Parent node path (default: root)"),
			"name":              optStrProp("Node name (default: GridMap)"),
			"node_path":         optStrProp("Path to existing GridMap to configure"),
			"mesh_library_path": optStrProp("MeshLibrary resource path"),
			"position":          optStrProp("Position Vector3i"),
			"cells":             arrayProp("Array of cell definitions {x, y, z, item}", recordProp("Cell definition")),
		}, []string{})

	registerSimple(server, godotConn, "set_material_3d",
		"Set StandardMaterial3D properties on a mesh",
		map[string]any{
			"node_path":          strProp("Path to the MeshInstance3D node"),
			"surface_index":      optStrProp("Surface index to apply material to (default: 0)"),
			"albedo_color":       optStrProp("Albedo color"),
			"albedo_texture":     optStrProp("Albedo texture path"),
			"metallic":           optStrProp("Metallic 0.0-1.0"),
			"metallic_texture":   optStrProp("Metallic texture path"),
			"roughness":          optStrProp("Roughness 0.0-1.0"),
			"roughness_texture":  optStrProp("Roughness texture path"),
			"emission":           optStrProp("Emission color"),
			"emission_color":     optStrProp("Emission color (alias for emission)"),
			"emission_energy":    optStrProp("Emission energy multiplier"),
			"emission_texture":   optStrProp("Emission texture path"),
			"normal_texture":     optStrProp("Normal map texture path"),
			"transparency":       optStrProp("Transparency mode: disabled, alpha, alpha_scissor, alpha_hash, alpha_depth_pre_pass"),
			"cull_mode":          optStrProp("Cull mode: back, front, disabled"),
		}, []string{"node_path"})
}
