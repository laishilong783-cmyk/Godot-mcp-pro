package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterAnalysisTools registers analysis and search tools.
func RegisterAnalysisTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "analyze_scene_complexity",
		"Analyze scene performance complexity",
		map[string]any{
			"path": optStrProp("Scene path to analyze (default: current scene)"),
		}, nil)

	registerSimple(server, godotConn, "analyze_signal_flow",
		"Map signal connections across the scene",
		map[string]any{}, nil)

	registerSimple(server, godotConn, "find_unused_resources",
		"Find unreferenced resources in the project",
		map[string]any{
			"path":           optStrProp("Root directory (default: res://)"),
			"include_addons": boolProp("Include addons directory (default: false)"),
		}, nil)

	registerSimple(server, godotConn, "find_script_references",
		"Find all places where a script path, class_name, or resource path is referenced",
		map[string]any{
			"query":          strProp("Script path, class_name, or resource path to search for"),
			"path":           optStrProp("Root path to search (default: res://)"),
			"include_addons": boolProp("Include addons directory (default: false)"),
		}, []string{"query"})

	registerSimple(server, godotConn, "detect_circular_dependencies",
		"Check for circular scene dependencies",
		map[string]any{
			"path":           optStrProp("Root path to scan (default: res://)"),
			"include_addons": boolProp("Include addons directory (default: false)"),
		}, nil)

	registerSimple(server, godotConn, "get_project_statistics",
		"Get project-wide statistics",
		map[string]any{
			"path":           optStrProp("Root path to scan (default: res://)"),
			"include_addons": boolProp("Include addons directory (default: false)"),
		}, nil)
}
