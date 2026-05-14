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
			"agent_radius":        optStrProp("Bake agent radius (default: 0.5)"),
			"agent_height":        optStrProp("Bake agent height (default: 2.0)"),
			"agent_max_climb":     optStrProp("Bake max climb height (default: 0.25)"),
			"agent_max_slope":     optStrProp("Bake max slope angle in degrees (default: 45)"),
			"cell_size":           optStrProp("Bake cell size (default: 0.25)"),
			"cell_height":         optStrProp("Bake cell height (3D only, default: 0.25)"),
			"source_geometry_mode": optStrProp("Source geometry mode: root_children, groups, static_colliders (default: root_children)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "setup_navigation_agent",
		"Add a NavigationAgent2D/3D child to a node and configure pathfinding",
		map[string]any{
			"node_path":          strProp("Path to the parent node"),
			"mode":               optStrProp("Dimension mode: 2d or 3d (auto-detected from parent)"),
			"name":               optStrProp("Node name (default: NavigationAgent)"),
			"radius":             optStrProp("Agent radius (default: 0.5)"),
			"max_speed":          optStrProp("Max speed (default: 10.0)"),
			"max_neighbors":      optStrProp("Max neighbors for avoidance (default: 10)"),
			"neighbor_distance":  optStrProp("Neighbor distance for avoidance (default: 5.0)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "bake_navigation_mesh",
		"Bake navigation mesh for a region",
		map[string]any{
			"node_path": strProp("Path to the NavigationRegion node"),
			"outline":   optStrProp("Outline vertices array for 2D polygon (2D only)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "set_navigation_layers",
		"Set navigation layers for a node",
		map[string]any{
			"node_path":    strProp("Path to the node"),
			"layers":       optStrProp("Navigation layers bitmask or array of layer numbers"),
			"layer_bits":   optStrProp("Navigation layers bitmask (alias for layers)"),
			"layer_names":  optStrProp("Navigation layer names array"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "get_navigation_info",
		"Get navigation setup info for a region or agent",
		map[string]any{
			"node_path": strProp("Path to the navigation node"),
		}, []string{"node_path"})
}
