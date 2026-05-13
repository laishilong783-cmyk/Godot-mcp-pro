package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterInputMapTools registers input map management tools.
func RegisterInputMapTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "get_input_actions",
		"List all configured input actions",
		map[string]any{}, nil)

	registerSimple(server, godotConn, "set_input_action",
		"Create or modify an input action",
		map[string]any{
			"action": strProp("Action name"),
			"events": arrayProp("Input event configurations", recordProp("Event config")),
		}, []string{"action", "events"})
}
