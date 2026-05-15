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
			"duration": optNumProp("Hold duration in seconds (e.g. 0.5)"),
			"shift":    boolProp("Hold Shift (default: false)"),
			"ctrl":     boolProp("Hold Ctrl (default: false)"),
			"alt":      boolProp("Hold Alt (default: false)"),
		}, []string{"keycode"})

	registerSimple(server, godotConn, "simulate_mouse_click",
		"Simulate mouse click at position in the running game",
		map[string]any{
			"x":            numProp("X coordinate"),
			"y":            numProp("Y coordinate"),
			"button":       numProp("Mouse button: 1=left, 2=right, 3=middle (default: 1)"),
			"pressed":      boolProp("true=press, false=release (default: true)"),
			"double_click": boolProp("Double click (default: false)"),
			"auto_release": boolProp("Auto-release after press (default: true)"),
		}, []string{})

	registerSimple(server, godotConn, "simulate_action",
		"Simulate a Godot Input Action in the running game",
		map[string]any{
			"action":   strProp("Action name (e.g. ui_accept, move_left)"),
			"pressed":  boolProp("true=press, false=release (default: true)"),
			"strength": optNumProp("Action strength 0.0-1.0 (default: 1.0)"),
		}, []string{"action"})

	if !minimal {
		registerSimple(server, godotConn, "simulate_mouse_move",
			"Simulate mouse movement in the running game",
			map[string]any{
				"x":          numProp("X coordinate"),
				"y":          numProp("Y coordinate"),
				"relative_x": numProp("Relative X movement"),
				"relative_y": numProp("Relative Y movement"),
				"button_mask": numProp("Button mask for drag detection (default: 0)"),
				"unhandled":  boolProp("Force unhandled input (default: auto for drags)"),
			}, []string{})

		registerSimple(server, godotConn, "simulate_sequence",
			"Sequence of input events with frame delays",
			map[string]any{
				"events":      arrayProp("Array of input events to send", objectProp("Event data", map[string]any{"type": strProp("Event type: 'key', 'mouse_button', 'mouse_motion', or 'action'"), "keycode": strProp("For 'key': key constant (e.g. 'KEY_SPACE')"), "action": strProp("For 'action': action name"), "button": numProp("For 'mouse_button': button index"), "pressed": boolProp("Press state (default: true)"), "x": numProp("X position for mouse events"), "y": numProp("Y position for mouse events"), "relative_x": numProp("Relative X for mouse_motion"), "relative_y": numProp("Relative Y for mouse_motion"), "button_mask": numProp("Mouse button mask for mouse_motion drag: 1=left, 2=right, 4=middle"), "unhandled": boolProp("Bypass GUI, send directly to _unhandled_input. Auto-enabled for mouse_motion with button_mask > 0"), "shift": boolProp("Shift modifier"), "ctrl": boolProp("Ctrl modifier"), "alt": boolProp("Alt modifier"), "strength": numProp("Action strength"), "double_click": boolProp("Double click")}, []string{"type"})),
				"frame_delay": numProp("Frames between events (default: 1)"),
			}, []string{"events"})
	}
}
