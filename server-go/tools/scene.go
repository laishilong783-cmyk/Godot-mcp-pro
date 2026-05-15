package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterSceneTools registers scene-related tools.
func RegisterSceneTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "get_scene_tree",
		"Get the live scene tree of the currently edited scene",
		map[string]any{
			"max_depth": numProp("Max tree depth to return (-1 for unlimited)"),
		}, nil)

	registerSimple(server, godotConn, "get_scene_file_content",
		"Read the raw .tscn file content of a scene",
		map[string]any{
			"path": strProp("Path to the scene file (e.g. 'res://scenes/main.tscn')"),
		}, []string{"path"})

	registerSimple(server, godotConn, "create_scene",
		"Create a new scene file with a specified root node type",
		map[string]any{
			"path":      strProp("Path for the new scene (e.g. 'res://scenes/enemy.tscn')"),
			"root_type": optStrProp("Root node type (default: Node2D)"),
			"root_name": optStrProp("Root node name (defaults to filename)"),
		}, []string{"path"})

	registerSimple(server, godotConn, "open_scene",
		"Open a scene file in the Godot editor",
		map[string]any{
			"path": strProp("Path to the scene file"),
		}, []string{"path"})

	registerSimple(server, godotConn, "play_scene",
		"Run a scene in the Godot editor (main scene, current scene, or specific path)",
		map[string]any{
			"mode": optStrProp("'main' (default), 'current', or a scene file path"),
		}, nil)

	registerSimple(server, godotConn, "stop_scene",
		"Stop the currently playing scene",
		map[string]any{}, nil)

	registerSimple(server, godotConn, "save_scene",
		"Save the currently edited scene to disk",
		map[string]any{
			"path": optStrProp("Optional path to save to (defaults to current scene path)"),
		}, nil)

	if !minimal {
		registerSimple(server, godotConn, "delete_scene",
			"Delete a scene file from the project",
			map[string]any{
				"path": strProp("Path to the scene file to delete"),
			}, []string{"path"})

		registerSimple(server, godotConn, "add_scene_instance",
			"Add an existing scene as a child node (instancing) in the current scene",
			map[string]any{
				"scene_path":   strProp("Path to the scene to instance"),
				"parent_path":  optStrProp("Parent node path (default: root '.')"),
				"name":         optStrProp("Custom name for the instance"),
			}, []string{"scene_path"})

		registerSimple(server, godotConn, "get_scene_exports",
			"Get all @export variables from all scripted nodes in a scene file",
			map[string]any{
				"path": strProp("Path to the scene file"),
			}, []string{"path"})
	}
}
