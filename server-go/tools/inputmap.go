package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterInputMapTools registers input map management tools.
func RegisterInputMapTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "get_input_actions",
		"Get all input actions defined in the project's Input Map with their key/button bindings",
		map[string]any{
			"filter":         optStrProp("Filter by action name substring"),
			"include_builtin": boolProp("Include built-in actions (default: true)"),
		}, nil)

	registerSimple(server, godotConn, "set_input_action",
		"Create or update an input action with key/mouse/joypad bindings",
		map[string]any{
			"action":    strProp("Action name"),
			"events":    arrayProp("Array of input event bindings", objectProp("Event definition", map[string]any{"type": enumProp("Event type", "key", "mouse_button", "joypad_button", "joypad_motion"), "keycode": strProp("Key name for 'key' type (e.g. 'W', 'Space', 'Escape', 'Shift')"), "physical_keycode": strProp("Physical key name for 'key' type"), "ctrl": boolProp("Ctrl modifier for 'key' type"), "shift": boolProp("Shift modifier for 'key' type"), "alt": boolProp("Alt modifier for 'key' type"), "meta": boolProp("Meta/Cmd modifier for 'key' type"), "button_index": numProp("Button index for mouse/joypad button types"), "axis": numProp("Axis index for joypad_motion type"), "axis_value": numProp("Axis value (-1.0 or 1.0) for joypad_motion type")}, []string{"type"})),
			"deadzone":  optNumProp("Deadzone 0.0-1.0 (default: 0.5)"),
		}, []string{"action", "events"})
}
