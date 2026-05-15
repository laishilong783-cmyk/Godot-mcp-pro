package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterBatchTools registers batch and refactoring tools.
func RegisterBatchTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "find_nodes_by_type",
		"Find all nodes of a type in the current scene",
		map[string]any{
			"type":      strProp("Node type or class name"),
			"recursive": boolProp("Search recursively through children (default: true)"),
		}, []string{"type"})

	registerSimple(server, godotConn, "find_signal_connections",
		"Find all signal connections in the current scene",
		map[string]any{
			"node_path":   optStrProp("Filter by node path"),
			"signal_name": optStrProp("Filter by signal name"),
		}, nil)

	registerSimple(server, godotConn, "batch_set_property",
		"Set a property on all nodes of a type",
		map[string]any{
			"type":     strProp("Node type to target"),
			"property": strProp("Property name"),
			"value":    unionProp("Value to set. Strings auto-parsed for Vector2, Color, etc.", strProp("String value"), numProp("Number value"), boolProp("Boolean value")),
		}, []string{"type", "property", "value"})

	registerSimple(server, godotConn, "batch_add_nodes",
		"Add multiple nodes in a single call",
		map[string]any{
			"nodes": arrayProp("Array of node definitions to add, processed in order", objectProp("Node definition", map[string]any{"type": strProp("Node type (e.g. 'Sprite2D', 'CharacterBody2D', 'Label')"), "parent_path": strProp("Parent node path (default: root '.'). Can reference nodes created earlier in this batch."), "name": strProp("Node name"), "properties": map[string]any{"type": "object", "description": "Properties to set (e.g. {\"position\": \"Vector2(100, 200)\"})", "propertyNames": map[string]any{"type": "string"}, "additionalProperties": map[string]any{}}}, []string{"type"})),
		}, []string{"nodes"})

	registerSimple(server, godotConn, "find_node_references",
		"Search project files for a pattern",
		map[string]any{
			"pattern":     strProp("Search pattern"),
		}, []string{"pattern"})

	registerSimple(server, godotConn, "get_scene_dependencies",
		"Get resource dependencies of a scene",
		map[string]any{
			"path": strProp("Scene file path"),
		}, []string{"path"})

	registerSimple(server, godotConn, "cross_scene_set_property",
		"Set a property across all scenes",
		map[string]any{
			"type":           strProp("Node type to target"),
			"property":       strProp("Property name"),
			"value":          unionProp("Value to set. Strings auto-parsed for Vector2, Color, etc.", strProp("String value"), numProp("Number value"), boolProp("Boolean value")),
			"path_filter":    optStrProp("Directory to search in (default: res://)"),
			"exclude_addons": boolProp("Exclude addons directory (default: true)"),
		}, []string{"type", "property", "value"})
}
