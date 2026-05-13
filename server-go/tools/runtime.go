package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterRuntimeTools registers runtime game inspection tools.
func RegisterRuntimeTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "get_game_scene_tree",
		"Get the scene tree of the running game",
		map[string]any{
			"max_depth":     intProp("Max depth (-1 for unlimited)"),
			"script_filter": optStrProp("Filter by script path substring"),
			"type_filter":   optStrProp("Filter by node class name"),
			"named_only":    boolProp("Exclude auto-named nodes starting with @"),
		}, nil)

	registerSimple(server, godotConn, "get_game_node_properties",
		"Get node properties in the running game",
		map[string]any{
			"node_path":  strProp("Node path"),
			"properties": arrayProp("Property names to include (default: all)", strProp("")),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "set_game_node_property",
		"Set a node property in the running game",
		map[string]any{
			"node_path": strProp("Node path"),
			"property":  strProp("Property name"),
			"value":     anyProp("New value"),
		}, []string{"node_path", "property", "value"})

	registerSimple(server, godotConn, "execute_game_script",
		"Run GDScript in the running game context",
		map[string]any{
			"code":      strProp("GDScript code. Use _mcp_print(value) to return output."),
			"node_path": optStrProp("Node context path (default: /root)"),
		}, []string{"code"})

	registerSimple(server, godotConn, "find_ui_elements",
		"Find UI elements in the running game",
		map[string]any{
			"type_filter": optStrProp("Filter by type (Button, Label, etc.)"),
		}, nil)

	if !minimal {
		registerSimple(server, godotConn, "capture_frames",
			"Multi-frame screenshot capture from the running game",
			map[string]any{
				"count":           intProp("Number of frames (default: 5, max: 30)"),
				"frame_interval":  intProp("Frames between captures (default: 10)"),
				"half_resolution": boolProp("Capture at half resolution (default: true)"),
				"node_data":       recordProp("Optional node/property capture configuration"),
			}, nil)

		registerSimple(server, godotConn, "record_frames",
			"Record many screenshots to files on disk for long-running observation",
			map[string]any{
				"count":           intProp("Number of frames (default: 30, max: 600)"),
				"frame_interval":  intProp("Frames between captures (default: 10)"),
				"half_resolution": boolProp("Capture at half resolution (default: true)"),
				"node_data":       recordProp("Optional node/property capture configuration"),
			}, nil)

		registerSimple(server, godotConn, "monitor_properties",
			"Record property values over time in the running game",
			map[string]any{
				"node_path":      strProp("Node path"),
				"properties":     arrayProp("Property names to monitor", strProp("")),
				"frame_count":    intProp("Number of samples (default: 60, max: 600)"),
				"frame_interval": intProp("Frames between samples (default: 1)"),
			}, []string{"node_path", "properties"})

		registerSimple(server, godotConn, "start_recording",
			"Start input recording in the running game",
			map[string]any{}, nil)

		registerSimple(server, godotConn, "stop_recording",
			"Stop input recording and return events",
			map[string]any{}, nil)

		registerSimple(server, godotConn, "replay_recording",
			"Replay recorded input events in the running game",
			map[string]any{
				"events": arrayProp("Recorded event array", recordProp("Event data")),
				"speed":  optStrProp("Playback speed multiplier (default: 1.0)"),
			}, []string{"events"})

		registerSimple(server, godotConn, "find_nodes_by_script",
			"Find game nodes by attached script path",
			map[string]any{
				"script":     strProp("Script path substring or filename"),
				"properties": arrayProp("Properties to include", strProp("")),
			}, []string{"script"})

		registerSimple(server, godotConn, "get_autoload",
			"Get autoload node properties in the running game",
			map[string]any{
				"name":       strProp("Autoload name"),
				"properties": arrayProp("Properties to include", strProp("")),
			}, []string{"name"})

		registerSimple(server, godotConn, "batch_get_properties",
			"Batch get multiple node properties in the running game",
			map[string]any{
				"nodes": arrayProp("Array of node specs", recordProp("Node spec")),
			}, []string{"nodes"})

		registerSimple(server, godotConn, "click_button_by_text",
			"Click a button by its text content in the running game",
			map[string]any{
				"text":    strProp("Button text to search for"),
				"partial": boolProp("Allow partial text match (default: true)"),
			}, []string{"text"})

		registerSimple(server, godotConn, "wait_for_node",
			"Wait for a node to appear in the running game",
			map[string]any{
				"node_path":   strProp("Node path to wait for"),
				"timeout":     optStrProp("Timeout in seconds (default: 5.0)"),
				"poll_frames": intProp("Frames between polls (default: 5)"),
			}, []string{"node_path"})

		registerSimple(server, godotConn, "find_nearby_nodes",
			"Find nodes near a position in the running game",
			map[string]any{
				"position":     strProp("Position as {x, y} or {x, y, z}"),
				"radius":       optStrProp("Search radius (default: 100)"),
				"type_filter":  optStrProp("Filter by node type"),
				"group_filter": optStrProp("Filter by group name"),
				"max_results":  intProp("Max results (default: 20)"),
			}, []string{"position"})

		registerSimple(server, godotConn, "navigate_to",
			"Navigate a character to a target position in the running game",
			map[string]any{
				"target":      strProp("Target position {x, y} or {x, y, z}"),
				"player_path": optStrProp("Player node path (default: auto-detect)"),
				"camera_path": optStrProp("Camera node path"),
				"move_speed":  optStrProp("Movement speed override"),
			}, []string{"target"})

		registerSimple(server, godotConn, "move_to",
			"Walk character to target position using input simulation",
			map[string]any{
				"target":         strProp("Target position {x, y} or {x, y, z}"),
				"player_path":    optStrProp("Player node path"),
				"camera_path":    optStrProp("Camera node path"),
				"arrival_radius": optStrProp("Arrival radius (default: 1.5)"),
				"timeout":        optStrProp("Timeout in seconds (default: 15.0)"),
				"run":            boolProp("Run instead of walk (default: false)"),
				"look_at_target": boolProp("Face target while moving (default: true)"),
			}, []string{"target"})

		registerSimple(server, godotConn, "watch_signals",
			"Watch and log signals emitted by nodes in the running game",
			map[string]any{
				"node_paths":    arrayProp("Node paths to watch", strProp("")),
				"signal_filter": arrayProp("Signal name substrings to filter", strProp("")),
				"duration_ms":   intProp("Watch duration in ms (default: 5000, max: 30000)"),
			}, []string{"node_paths"})
	}
}
