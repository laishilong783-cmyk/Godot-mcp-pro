package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterProjectTools registers project-related tools.
func RegisterProjectTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "get_project_info",
		"Get project metadata, version, viewport, autoloads",
		map[string]any{}, nil)

	registerSimple(server, godotConn, "get_filesystem_tree",
		"Recursive file tree with filtering",
		map[string]any{
			"path":      optStrProp("Root path (default: res://)"),
			"filter":    optStrProp("Glob filter (e.g. '*.gd', '*.tscn')"),
			"max_depth": numProp("Max depth to scan (default: 10)"),
		}, nil)

	registerSimple(server, godotConn, "search_files",
		"Fuzzy/glob file search",
		map[string]any{
			"query":       strProp("Search query (fuzzy match or glob)"),
			"path":        optStrProp("Directory to search in (default: res://)"),
			"file_type":   optStrProp("Filter by extension (e.g. 'gd', 'tscn')"),
			"max_results": numProp("Max results (default: 50)"),
		}, []string{"query"})

	registerSimple(server, godotConn, "get_project_settings",
		"Read project.godot settings",
		map[string]any{
			"section": optStrProp("Settings category filter prefix"),
			"key":     optStrProp("Specific setting key to retrieve"),
		}, nil)

	registerSimple(server, godotConn, "set_project_setting",
		"Set project settings via editor API",
		map[string]any{
			"key":   strProp("Setting path (e.g. display/window/size/viewport_width)"),
			"value": unionProp("Value to set. Strings are auto-parsed for Vector2, bool, int, float.", strProp("String value"), numProp("Number value"), boolProp("Boolean value")),
		}, []string{"key", "value"})

	registerSimple(server, godotConn, "uid_to_project_path",
		"UID to res:// conversion",
		map[string]any{
			"uid": strProp("UID string (e.g. uid://abcd1234)"),
		}, []string{"uid"})

	registerSimple(server, godotConn, "project_path_to_uid",
		"res:// to UID conversion",
		map[string]any{
			"path": strProp("Project path (e.g. res://icon.svg)"),
		}, []string{"path"})

	registerSimple(server, godotConn, "search_in_files",
		"Search content in project files",
		map[string]any{
			"query":       strProp("Text/regex pattern to search for"),
			"path":        optStrProp("Directory to search in (default: res://)"),
			"max_results": numProp("Max results (default: 50)"),
			"regex":       boolProp("Use regex matching (default: false)"),
			"file_type":   optStrProp("File extension filter (e.g. 'gd', 'tscn')"),
		}, []string{"query"})

	if !minimal {
		registerSimple(server, godotConn, "add_autoload",
			"Register autoload singleton",
			map[string]any{
				"name": strProp("Autoload name"),
				"path": strProp("Script path (e.g. res://globals/game_manager.gd)"),
			}, []string{"name", "path"})

		registerSimple(server, godotConn, "remove_autoload",
			"Remove autoload singleton",
			map[string]any{
				"name": strProp("Autoload name"),
			}, []string{"name"})
	}
}
