package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterResourceTools registers resource management tools.
func RegisterResourceTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "read_resource",
		"Read a .tres resource file and return its properties",
		map[string]any{
			"path": strProp("Resource file path"),
		}, []string{"path"})

	registerSimple(server, godotConn, "edit_resource",
		"Edit properties of an existing .tres resource file",
		map[string]any{
			"path":       strProp("Resource file path"),
			"properties": recordProp("Properties to set"),
		}, []string{"path", "properties"})

	registerSimple(server, godotConn, "create_resource",
		"Create a new .tres resource file of a given type with optional initial properties",
		map[string]any{
			"path":      strProp("Resource file path"),
			"type":      strProp("Resource type"),
			"overwrite": boolProp("Overwrite if exists (default: false)"),
		}, []string{"path", "type"})

	registerSimple(server, godotConn, "get_resource_preview",
		"Get a visual preview of an image or texture resource as a PNG",
		map[string]any{
			"path":     strProp("Resource file path"),
			"max_size": optStrProp("Max preview dimension in pixels (default: 256)"),
		}, []string{"path"})
}
