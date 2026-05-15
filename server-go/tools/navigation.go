package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterNavigationTools registers navigation-related tools.
func RegisterNavigationTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "setup_navigation_region",
		"Add a NavigationRegion2D/3D child to a node with auto-created NavigationPolygon or NavigationMesh",
		map[string]any{
			"node_path":           strProp("Path to the parent node"),
			"mode":                optStrProp("Dimension mode: 2d or 3d (auto-detected from parent)"),
			"name":                optStrProp("Node name (default: NavigationRegion)"),
			"agent_radius":        optNumProp("Bake agent radius (default: 0.5)"),
			"agent_height":        optNumProp("Bake agent height (default: 2.0)"),
			"agent_max_climb":     optNumProp("Bake max climb height (default: 0.25)"),
			"agent_max_slope":     optNumProp("Bake max slope angle in degrees (default: 45)"),
			"cell_size":           optNumProp("Bake cell size (default: 0.25)"),
			"cell_height":         optNumProp("Bake cell height (3D only, default: 0.25)"),
			"source_geometry_mode": optStrProp("Source geometry mode: root_children, groups, static_colliders (default: root_children)"),
			"navigation_layers":    optNumProp("Navigation layers bitmask"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "setup_navigation_agent",
		"Add a NavigationAgent2D/3D child to a node and configure pathfinding",
		map[string]any{
			"node_path":          strProp("Path to the parent node"),
			"mode":               optStrProp("Dimension mode: 2d or 3d (auto-detected from parent)"),
			"name":               optStrProp("Node name (default: NavigationAgent)"),
			"radius":             optNumProp("Agent radius (default: 0.5)"),
			"max_speed":          optNumProp("Max speed (default: 10.0)"),
			"max_neighbors":      optNumProp("Max neighbors for avoidance (default: 10)"),
			"neighbor_distance":      optNumProp("Neighbor distance for avoidance (default: 5.0)"),
			"avoidance_enabled":      boolProp("Enable avoidance (default: true)"),
			"navigation_layers":      optNumProp("Navigation layers bitmask"),
			"path_desired_distance":  optNumProp("Path desired distance (default: 1.0)"),
			"target_desired_distance": optNumProp("Target desired distance (default: 1.0)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "bake_navigation_mesh",
		"Bake navigation mesh for a region",
		map[string]any{
			"node_path": strProp("Path to the NavigationRegion node"),
			"outline":   arrayProp("2D only: Array of outline vertices as [x,y] pairs or {x,y} objects. At least 3 vertices required.", map[string]any{"anyOf": []any{map[string]any{"type": "array", "items": numProp(""), "description": "[x, y] coordinate pair"}, objectProp("", map[string]any{"x": numProp(""), "y": numProp("")}, []string{"x", "y"})}}),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "set_navigation_layers",
		"Set navigation layers for a node",
		map[string]any{
			"node_path":    strProp("Path to the node"),
			"layers":       optNumProp("Navigation layers as a bitmask value (e.g. 5 = layers 1 and 3)"),
			"layer_bits":   arrayProp("Array of 1-based layer numbers to enable (e.g. [1, 3] = bitmask 5)", numProp("")),
			"layer_names":  arrayProp("Array of named layer names from ProjectSettings (layer_names/2d_navigation/layer_N or 3d)", strProp("")),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "get_navigation_info",
		"Get navigation setup info for a region or agent",
		map[string]any{
			"node_path": strProp("Path to the navigation node"),
		}, []string{"node_path"})
}
