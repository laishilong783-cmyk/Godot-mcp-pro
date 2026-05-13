package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterResourceTools registers resource management tools.
func RegisterResourceTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "read_resource",
		"Read a .tres resource file properties",
		map[string]any{
			"path": strProp("Resource file path"),
		}, []string{"path"})

	registerSimple(server, godotConn, "edit_resource",
		"Edit resource properties",
		map[string]any{
			"path":       strProp("Resource file path"),
			"properties": recordProp("Properties to set"),
		}, []string{"path", "properties"})

	registerSimple(server, godotConn, "create_resource",
		"Create a new .tres resource file",
		map[string]any{
			"path":       strProp("Resource file path"),
			"type":       strProp("Resource type"),
			"properties": optStrProp("Initial properties"),
		}, []string{"path", "type"})

	registerSimple(server, godotConn, "get_resource_preview",
		"Get a resource thumbnail preview",
		map[string]any{
			"path": strProp("Resource file path"),
		}, []string{"path"})
}
