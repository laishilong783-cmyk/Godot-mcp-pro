package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterEditorTools registers editor-related tools.
func RegisterEditorTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "get_editor_errors",
		"Get recent errors and stack traces from the Godot editor log",
		map[string]any{
			"max_lines": intProp("Max lines to return (default: 50)"),
		}, nil)

	registerSimple(server, godotConn, "get_output_log",
		"Read the full Godot editor Output panel content",
		map[string]any{
			"max_lines": intProp("Number of lines (default: 100)"),
			"filter":    optStrProp("Filter text"),
		}, nil)

	registerSimple(server, godotConn, "get_game_screenshot",
		"Capture a single screenshot of the running game",
		map[string]any{
			"save_path": optStrProp("Optional path to save screenshot"),
		}, nil)

	registerSimple(server, godotConn, "execute_editor_script",
		"Execute arbitrary GDScript code inside the Godot editor",
		map[string]any{
			"code": strProp("GDScript code to execute. Use _mcp_print(value) to return output."),
		}, []string{"code"})

	registerSimple(server, godotConn, "reload_project",
		"Rescan the Godot project filesystem and reload changed scripts",
		map[string]any{}, nil)

	if !minimal {
		registerSimple(server, godotConn, "get_editor_screenshot",
			"Capture a screenshot of the Godot editor's 2D/3D viewport",
			map[string]any{
				"save_path": optStrProp("Optional path to save screenshot"),
			}, nil)

		registerSimple(server, godotConn, "clear_output",
			"Clear the Godot editor output panel",
			map[string]any{}, nil)

		registerSimple(server, godotConn, "reload_plugin",
			"Reload the Godot MCP Pro plugin (disable/re-enable)",
			map[string]any{}, nil)

		registerSimple(server, godotConn, "get_signals",
			"Get all signals of a node, including current connections",
			map[string]any{
				"node_path": strProp("Node path"),
			}, []string{"node_path"})

		registerSimple(server, godotConn, "compare_screenshots",
			"Compare two screenshots pixel-by-pixel and return a diff analysis",
			map[string]any{
				"image_a":   strProp("First image: file path or base64 PNG"),
				"image_b":   strProp("Second image: file path or base64 PNG"),
				"threshold": intProp("Color diff threshold (default: 10)"),
			}, []string{"image_a", "image_b"})

		registerSimple(server, godotConn, "set_auto_dismiss",
			"Enable or disable automatic dismissal of blocking editor dialogs",
			map[string]any{
				"enabled": boolProp("Enable auto-dismiss (default: true)"),
			}, nil)

		registerSimple(server, godotConn, "get_editor_camera",
			"Get the current 3D editor viewport camera position, rotation, and FOV",
			map[string]any{}, nil)

		registerSimple(server, godotConn, "set_editor_camera",
			"Move the 3D editor viewport camera to a specific position and orientation",
			map[string]any{
				"position":          optStrProp("Position as Vector3(x,y,z) or {x,y,z} dictionary"),
				"rotation_degrees":  optStrProp("Rotation as Vector3(x,y,z) or {x,y,z} dictionary"),
				"look_at":           optStrProp("Look-at target as Vector3(x,y,z) or {x,y,z} dictionary"),
				"fov":               optStrProp("Field of view in degrees"),
			}, nil)
	}
}
