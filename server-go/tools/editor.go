package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterEditorTools registers editor-related tools.
func RegisterEditorTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "get_editor_errors",
		"Get current editor errors and warnings",
		map[string]any{
			"max_lines": intProp("Max lines to return (default: 50)"),
		}, nil)

	registerSimple(server, godotConn, "get_output_log",
		"Get editor output log content",
		map[string]any{
			"max_lines": intProp("Number of lines (default: 100)"),
			"filter":    optStrProp("Filter text"),
		}, nil)

	registerSimple(server, godotConn, "get_game_screenshot",
		"Capture a screenshot of the running game",
		map[string]any{
			"save_path": optStrProp("Optional path to save screenshot"),
		}, nil)

	registerSimple(server, godotConn, "execute_editor_script",
		"Run arbitrary GDScript in the editor context",
		map[string]any{
			"code": strProp("GDScript code to execute. Use _mcp_print(value) to return output."),
		}, []string{"code"})

	registerSimple(server, godotConn, "reload_project",
		"Rescan filesystem and reload changed scripts",
		map[string]any{}, nil)

	if !minimal {
		registerSimple(server, godotConn, "get_editor_screenshot",
			"Capture a screenshot of the editor viewport",
			map[string]any{
				"save_path": optStrProp("Optional path to save screenshot"),
			}, nil)

		registerSimple(server, godotConn, "clear_output",
			"Clear output panel",
			map[string]any{}, nil)

		registerSimple(server, godotConn, "reload_plugin",
			"Reload the MCP plugin (auto-reconnect)",
			map[string]any{}, nil)

		registerSimple(server, godotConn, "get_signals",
			"Get all signals of a node with connections",
			map[string]any{
				"node_path": strProp("Node path"),
			}, []string{"node_path"})

		registerSimple(server, godotConn, "compare_screenshots",
			"Compare two screenshots and return diff metrics",
			map[string]any{
				"image_a":   strProp("First image: file path or base64 PNG"),
				"image_b":   strProp("Second image: file path or base64 PNG"),
				"threshold": intProp("Color diff threshold (default: 10)"),
			}, []string{"image_a", "image_b"})

		registerSimple(server, godotConn, "set_auto_dismiss",
			"Enable/disable auto-dismiss of editor dialogs",
			map[string]any{
				"enabled": boolProp("Enable auto-dismiss (default: true)"),
			}, nil)

		registerSimple(server, godotConn, "get_editor_camera",
			"Get the 3D editor camera position and rotation",
			map[string]any{}, nil)

		registerSimple(server, godotConn, "set_editor_camera",
			"Set the 3D editor camera position/rotation/FOV",
			map[string]any{
				"position":         optStrProp("Position as dict {x,y,z}"),
				"rotation_degrees": optStrProp("Rotation as dict {x,y,z}"),
				"look_at":          optStrProp("Look-at target as dict {x,y,z}"),
				"fov":              optStrProp("Field of view"),
			}, nil)
	}
}
