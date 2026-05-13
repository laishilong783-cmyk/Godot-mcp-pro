package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterNodeTools registers node-related tools.
func RegisterNodeTools(server *mcp.Server, godotConn *godot.GodotConnection, minimal bool) {
	registerSimple(server, godotConn, "add_node",
		"Add a new node to the current scene. Supports built-in Godot types and script-defined classes.",
		map[string]any{
			"type":       strProp("Node type — built-in (e.g. 'Sprite2D') or script class_name"),
			"parent_path": optStrProp("Parent node path (default: root '.')"),
			"name":        optStrProp("Node name"),
			"properties":  recordProp("Properties to set (e.g. {\"position\": \"Vector2(100, 200)\"})"),
		}, []string{"type"})

	registerSimple(server, godotConn, "delete_node",
		"Delete a node from the current scene (supports undo)",
		map[string]any{
			"node_path": strProp("Path to the node to delete"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "update_property",
		"Change a property on any node. Supports Vector2, Color, and other Godot types via string parsing.",
		map[string]any{
			"node_path": strProp("Path to the target node"),
			"property":  strProp("Property name (e.g. 'position', 'modulate', 'visible')"),
			"value":     anyProp("New value. Strings are auto-parsed."),
		}, []string{"node_path", "property", "value"})

	registerSimple(server, godotConn, "get_node_properties",
		"Get all editor-visible properties of a node with their current values",
		map[string]any{
			"node_path": strProp("Path to the node"),
			"category":  optStrProp("Filter by property category prefix (e.g. 'transform')"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "connect_signal",
		"Connect a signal from one node to a method on another node",
		map[string]any{
			"source_path":  strProp("Path to the source node (emitter)"),
			"signal_name":  strProp("Signal name to connect"),
			"target_path":  strProp("Path to the target node (receiver)"),
			"method_name":  strProp("Method name on target to call"),
		}, []string{"source_path", "signal_name", "target_path", "method_name"})

	if !minimal {
		registerSimple(server, godotConn, "duplicate_node",
			"Duplicate a node and all its children in the current scene",
			map[string]any{
				"node_path": strProp("Path to the node to duplicate"),
				"name":      optStrProp("Name for the duplicate (default: original_copy)"),
			}, []string{"node_path"})

		registerSimple(server, godotConn, "move_node",
			"Move/reparent a node to a new parent in the scene tree",
			map[string]any{
				"node_path":       strProp("Path to the node to move"),
				"new_parent_path": strProp("Path to the new parent node"),
			}, []string{"node_path", "new_parent_path"})

		registerSimple(server, godotConn, "add_resource",
			"Add a resource (Shape2D, Material, Texture, etc.) to a node's property",
			map[string]any{
				"node_path":           strProp("Path to the target node"),
				"property":            strProp("Property to set the resource on"),
				"resource_type":       strProp("Resource class name (e.g. 'RectangleShape2D')"),
				"resource_properties": recordProp("Properties to set on the created resource"),
			}, []string{"node_path", "property", "resource_type"})

		registerSimple(server, godotConn, "set_anchor_preset",
			"Set a Control node's anchor preset",
			map[string]any{
				"node_path":    strProp("Path to the Control node"),
				"preset":       strProp("Anchor preset name: top_left, top_right, bottom_left, bottom_right, center_left, center_top, center_right, center_bottom, center, left_wide, top_wide, right_wide, bottom_wide, vcenter_wide, hcenter_wide, full_rect"),
				"keep_offsets": boolProp("Keep current offsets (default: false)"),
			}, []string{"node_path", "preset"})

		registerSimple(server, godotConn, "rename_node",
			"Rename a node in the current scene",
			map[string]any{
				"node_path": strProp("Path to the node to rename"),
				"new_name":  strProp("New name for the node"),
			}, []string{"node_path", "new_name"})

		registerSimple(server, godotConn, "disconnect_signal",
			"Disconnect a signal connection between two nodes",
			map[string]any{
				"source_path": strProp("Path to the source node (emitter)"),
				"signal_name": strProp("Signal name to disconnect"),
				"target_path": strProp("Path to the target node (receiver)"),
				"method_name": strProp("Method name on target"),
			}, []string{"source_path", "signal_name", "target_path", "method_name"})

		registerSimple(server, godotConn, "get_node_groups",
			"Get all groups a node belongs to",
			map[string]any{
				"node_path": strProp("Path to the node"),
			}, []string{"node_path"})

		registerSimple(server, godotConn, "set_node_groups",
			"Set the groups a node belongs to. Computes diff with current groups.",
			map[string]any{
				"node_path": strProp("Path to the node"),
				"groups":    arrayProp("Desired list of group names (replaces current groups)", strProp("")),
			}, []string{"node_path", "groups"})

		registerSimple(server, godotConn, "find_nodes_in_group",
			"Find all nodes in the current scene that belong to a specific group",
			map[string]any{
				"group": strProp("Group name to search for"),
			}, []string{"group"})
	}
}
