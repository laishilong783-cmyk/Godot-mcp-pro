package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterInputTools registers input simulation tools.
func RegisterInputTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "simulate_key",
		"Simulate keyboard key press/release in the running game",
		map[string]any{
			"keycode":  strProp("Key name (e.g. W, A, S, D, Space, Enter)"),
			"pressed":  boolProp("true=press, false=release (default: true)"),
			"duration": optStrProp("Hold duration in seconds (e.g. '0.5')"),
			"shift":    boolProp("Hold Shift (default: false)"),
			"ctrl":     boolProp("Hold Ctrl (default: false)"),
			"alt":      boolProp("Hold Alt (default: false)"),
		}, []string{"keycode"})

	registerSimple(server, godotConn, "simulate_mouse_click",
		"Simulate mouse click at position in the running game",
		map[string]any{
			"x":            intProp("X coordinate"),
			"y":            intProp("Y coordinate"),
			"button":       intProp("Mouse button: 1=left, 2=right, 3=middle (default: 1)"),
			"pressed":      boolProp("true=press, false=release (default: true)"),
			"double_click": boolProp("Double click (default: false)"),
			"auto_release": boolProp("Auto-release after press (default: true)"),
		}, []string{"x", "y"})

	registerSimple(server, godotConn, "simulate_action",
		"Simulate a Godot Input Action in the running game",
		map[string]any{
			"action":   strProp("Action name (e.g. ui_accept, move_left)"),
			"pressed":  boolProp("true=press, false=release (default: true)"),
			"strength": optStrProp("Action strength 0.0-1.0 (default: 1.0)"),
			"duration": optStrProp("Hold duration in seconds"),
		}, []string{"action"})

	if !minimal {
		registerSimple(server, godotConn, "simulate_mouse_move",
			"Simulate mouse movement in the running game",
			map[string]any{
				"x":          intProp("X coordinate"),
				"y":          intProp("Y coordinate"),
				"relative_x": intProp("Relative X movement"),
				"relative_y": intProp("Relative Y movement"),
				"button_mask": intProp("Button mask for drag detection (default: 0)"),
				"unhandled":  boolProp("Force unhandled input (default: auto for drags)"),
			}, []string{"x", "y"})

		registerSimple(server, godotConn, "simulate_sequence",
			"Sequence of input events with frame delays",
			map[string]any{
				"events":      arrayProp("Array of event dictionaries", recordProp("Event data")),
				"frame_delay": intProp("Frames between events (default: 1)"),
			}, []string{"events"})
	}
}
