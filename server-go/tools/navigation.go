package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterNavigationTools registers navigation-related tools.
func RegisterNavigationTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "setup_navigation_region",
		"Configure a NavigationRegion2D or NavigationRegion3D",
		map[string]any{
			"node_path":         strProp("Path to the navigation region node"),
			"navigation_mesh":   optStrProp("Navigation mesh resource path or data"),
			"enter_cost":        optStrProp("Enter cost multiplier"),
			"travel_cost":       optStrProp("Travel cost multiplier"),
			"navigation_layers": optStrProp("Navigation layers bitmask"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "setup_navigation_agent",
		"Configure a NavigationAgent2D or NavigationAgent3D",
		map[string]any{
			"node_path":           strProp("Path to the navigation agent node"),
			"target_path":         optStrProp("Path to target node or position"),
			"path_desired_distance": optStrProp("Path desired distance"),
			"target_desired_distance": optStrProp("Target desired distance"),
			"navigation_layers":   optStrProp("Navigation layers bitmask"),
			"avoidance_enabled":   boolProp("Enable avoidance (default: true)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "bake_navigation_mesh",
		"Bake navigation mesh for a region",
		map[string]any{
			"node_path": strProp("Path to the NavigationRegion node"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "set_navigation_layers",
		"Set navigation layers for a node",
		map[string]any{
			"node_path": strProp("Path to the node"),
			"layers":    strProp("Navigation layers bitmask or array"),
		}, []string{"node_path", "layers"})

	registerSimple(server, godotConn, "get_navigation_info",
		"Get navigation setup info for a region or agent",
		map[string]any{
			"node_path": strProp("Path to the navigation node"),
		}, []string{"node_path"})
}
