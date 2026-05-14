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
			"events":    arrayProp("Array of input event definitions", recordProp("Event definition: {type, keycode, physical_keycode, button_index, axis, axis_value, shift, ctrl, alt, meta}")),
			"deadzone":  optStrProp("Deadzone 0.0-1.0 (default: 0.5)"),
		}, []string{"action", "events"})
}
