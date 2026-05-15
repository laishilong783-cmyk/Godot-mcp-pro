package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterScriptTools registers script-related tools.
func RegisterScriptTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "read_script",
		"Read the full content of a GDScript file",
		map[string]any{
			"path": strProp("Script path (e.g. res://player.gd)"),
		}, []string{"path"})

	registerSimple(server, godotConn, "create_script",
		"Create a new GDScript file with optional content or auto-generated template",
		map[string]any{
			"path":       strProp("Script path"),
			"content":    strProp("Script content"),
			"class_name": optStrProp("class_name declaration"),
			"extends":    optStrProp("Extends class (alias for base_type)"),
		}, []string{"path"})

	registerSimple(server, godotConn, "edit_script",
		"Edit a script using search-and-replace, full content replacement, or line insertion",
		map[string]any{
			"path":          strProp("Script path"),
			"content":       optStrProp("New full content (if replacing)"),
			"text":          optStrProp("Text to insert (for line insertion)"),
			"insert_at_line": optNumProp("Line number to insert at"),
			"replacements":  arrayProp("Array of search-and-replace operations", map[string]any{"type": "object", "properties": map[string]any{"search": strProp("Text to find"), "replace": strProp("Replacement text"), "regex": boolProp("Use regex for search (default: false)")}, "required": []string{"search", "replace"}}),
		}, []string{"path"})

	registerSimple(server, godotConn, "attach_script",
		"Attach a GDScript to a node in the current scene",
		map[string]any{
			"node_path":   strProp("Node path"),
			"script_path": strProp("Script path"),
		}, []string{"node_path", "script_path"})

	registerSimple(server, godotConn, "validate_script",
		"Validate a GDScript file by attempting to compile it",
		map[string]any{
			"path": strProp("Script path to validate"),
		}, []string{"path"})

	if !minimal {
		registerSimple(server, godotConn, "list_scripts",
			"List all GDScript/C#/shader files in the project with class info",
			map[string]any{
				"path":      optStrProp("Directory to list (default: res://)"),
				"recursive": boolProp("Recursive search (default: true)"),
			}, nil)

		registerSimple(server, godotConn, "get_open_scripts",
			"Get a list of scripts currently open in the Godot script editor",
			map[string]any{}, nil)
	}
}
