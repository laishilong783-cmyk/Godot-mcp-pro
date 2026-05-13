package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterScriptTools registers script-related tools.
func RegisterScriptTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "read_script",
		"Read script content",
		map[string]any{
			"path": strProp("Script path (e.g. res://player.gd)"),
		}, []string{"path"})

	registerSimple(server, godotConn, "create_script",
		"Create a new script file with template",
		map[string]any{
			"path":      strProp("Script path"),
			"content":   strProp("Script content"),
			"base_type": optStrProp("Base class (default: Node)"),
		}, []string{"path", "content"})

	registerSimple(server, godotConn, "edit_script",
		"Edit an existing script (full replace or line range)",
		map[string]any{
			"path":       strProp("Script path"),
			"content":    strProp("New content"),
			"start_line": intProp("Start line for partial edit"),
			"end_line":   intProp("End line for partial edit"),
		}, []string{"path", "content"})

	registerSimple(server, godotConn, "attach_script",
		"Attach a script to a node",
		map[string]any{
			"node_path":   strProp("Node path"),
			"script_path": strProp("Script path"),
		}, []string{"node_path", "script_path"})

	registerSimple(server, godotConn, "validate_script",
		"Validate GDScript syntax",
		map[string]any{
			"path": strProp("Script path to validate"),
		}, []string{"path"})

	if !minimal {
		registerSimple(server, godotConn, "list_scripts",
			"List all scripts in the project",
			map[string]any{}, nil)

		registerSimple(server, godotConn, "get_open_scripts",
			"List scripts open in editor",
			map[string]any{}, nil)
	}
}
