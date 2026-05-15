package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// MinimalToolSet defines the 35 tools available in minimal mode.
var MinimalToolSet = map[string]bool{
	"get_project_info": true, "get_filesystem_tree": true, "search_files": true,
	"search_in_files": true, "set_project_setting": true,
	"get_scene_tree": true, "create_scene": true, "open_scene": true,
	"play_scene": true, "stop_scene": true, "save_scene": true,
	"add_node": true, "delete_node": true, "update_property": true,
	"get_node_properties": true, "connect_signal": true,
	"read_script": true, "create_script": true, "edit_script": true,
	"attach_script": true, "validate_script": true,
	"get_editor_errors": true, "get_output_log": true, "get_game_screenshot": true,
	"execute_editor_script": true, "reload_project": true,
	"simulate_key": true, "simulate_mouse_click": true, "simulate_action": true,
	"get_game_scene_tree": true, "get_game_node_properties": true,
	"set_game_node_property": true, "execute_game_script": true,
	"find_ui_elements": true, "get_input_actions": true,
}

// wrapHandler creates a handler that calls godot.SendCommand.
func wrapHandler(godotConn *godot.GodotConnection, method string) mcp.Handler {
	return func(params map[string]any) (any, error) {
		result, err := godotConn.SendCommand(method, params)
		if err != nil {
			return nil, err
		}
		return result, nil
	}
}

// registerSimple registers a tool that directly forwards to Godot.
func registerSimple(server *mcp.Server, godotConn *godot.GodotConnection, name, description string, properties map[string]any, required []string) {
	schema := map[string]any{
		"type":       "object",
		"properties": properties,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	server.RegisterTool(mcp.Tool{
		Name:        name,
		Description: description,
		InputSchema: schema,
		Handler:     wrapHandler(godotConn, name),
	})
}

// strProp creates a string property schema.
func strProp(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

// optStrProp creates an optional string property schema.
func optStrProp(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

// intProp creates an integer property schema.
func intProp(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

// numProp creates a number property schema.
func numProp(description string) map[string]any {
	return map[string]any{"type": "number", "description": description}
}

// optNumProp creates an optional number property schema.
func optNumProp(description string) map[string]any {
	return map[string]any{"type": "number", "description": description}
}

// boolProp creates a boolean property schema.
func boolProp(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}

// anyProp creates an any-type property schema.
func anyProp(description string) map[string]any {
	return map[string]any{"description": description}
}

// unionProp creates a union/anyOf property schema.
func unionProp(description string, schemas ...map[string]any) map[string]any {
	return map[string]any{"anyOf": schemas, "description": description}
}

// objectProp creates an object property schema with defined properties.
func objectProp(description string, properties map[string]any, required []string) map[string]any {
	m := map[string]any{"type": "object", "description": description, "properties": properties}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}

// recordProp creates a record/dictionary property schema.
func recordProp(description string) map[string]any {
	return map[string]any{"type": "object", "description": description, "additionalProperties": map[string]any{}}
}

// arrayProp creates an array property schema.
func arrayProp(description string, items map[string]any) map[string]any {
	m := map[string]any{"type": "array", "description": description}
	if items != nil {
		m["items"] = items
	}
	return m
}

// enumProp creates a string property schema with enum values.
func enumProp(description string, values ...string) map[string]any {
	vals := make([]any, len(values))
	for i, v := range values {
		vals[i] = v
	}
	return map[string]any{"type": "string", "description": description, "enum": vals}
}
