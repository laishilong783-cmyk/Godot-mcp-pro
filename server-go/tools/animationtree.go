package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterAnimationTreeTools registers AnimationTree tools.
func RegisterAnimationTreeTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "create_animation_tree",
		"Create an AnimationTree node and configure it",
		map[string]any{
			"node_path":      optStrProp("Path to the parent node (default: root)"),
			"name":           optStrProp("Node name (default: AnimationTree)"),
			"anim_player":    strProp("Path to the AnimationPlayer node"),
		}, []string{"anim_player"})

	registerSimple(server, godotConn, "get_animation_tree_structure",
		"Get the tree structure of an AnimationTree",
		map[string]any{
			"node_path": strProp("Path to the AnimationTree node"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "set_tree_parameter",
		"Set an AnimationTree parameter value",
		map[string]any{
			"node_path": strProp("Path to the AnimationTree node"),
			"parameter": strProp("Parameter name (e.g. parameters/playback)"),
			"value":     anyProp("Parameter value"),
		}, []string{"node_path", "parameter", "value"})

	registerSimple(server, godotConn, "add_state_machine_state",
		"Add a state to a state machine",
		map[string]any{
			"node_path":          strProp("Path to the AnimationTree node"),
			"state_name":         strProp("Name for the new state"),
			"state_machine_path": optStrProp("Path to nested state machine (default: root)"),
			"state_type":         optStrProp("State type: animation, blend_tree, state_machine (default: animation)"),
			"animation":          optStrProp("Animation name to play in this state (for animation type)"),
			"position_x":         optStrProp("X position in the graph (default: 0)"),
			"position_y":         optStrProp("Y position in the graph (default: 0)"),
		}, []string{"node_path", "state_name"})

	registerSimple(server, godotConn, "remove_state_machine_state",
		"Remove a state from a state machine",
		map[string]any{
			"node_path":          strProp("Path to the AnimationTree node"),
			"state_name":         strProp("State name to remove"),
			"state_machine_path": optStrProp("Path to nested state machine (default: root)"),
		}, []string{"node_path", "state_name"})

	registerSimple(server, godotConn, "add_state_machine_transition",
		"Add a transition between states",
		map[string]any{
			"node_path":          strProp("Path to the AnimationTree node"),
			"from_state":         strProp("Source state name"),
			"to_state":           strProp("Target state name"),
			"state_machine_path": optStrProp("Path to nested state machine (default: root)"),
			"switch_mode":        optStrProp("Switch mode: at_end, immediate, sync (default: immediate)"),
			"advance_mode":       optStrProp("Advance mode: disabled, enabled, auto (default: enabled)"),
			"advance_expression": optStrProp("Advance expression (for auto mode)"),
			"xfade_time":         optStrProp("Cross-fade time in seconds (default: 0)"),
		}, []string{"node_path", "from_state", "to_state"})

	registerSimple(server, godotConn, "remove_state_machine_transition",
		"Remove a transition between states",
		map[string]any{
			"node_path":          strProp("Path to the AnimationTree node"),
			"from_state":         strProp("Source state name"),
			"to_state":           strProp("Target state name"),
			"state_machine_path": optStrProp("Path to nested state machine (default: root)"),
		}, []string{"node_path", "from_state", "to_state"})

	registerSimple(server, godotConn, "set_blend_tree_node",
		"Configure a blend tree node",
		map[string]any{
			"node_path":          strProp("Path to the AnimationTree node"),
			"state_machine_path": optStrProp("Path to nested state machine containing the blend tree (default: root)"),
			"blend_tree_state":   optStrProp("Name of the state containing the blend tree"),
			"bt_node_name":       strProp("Blend tree node name to configure"),
			"bt_node_type":       optStrProp("Node type: Add2, Blend2, Blend3, TimeScale, TimeSeek, OneShot, Animation"),
			"animation":          optStrProp("Animation name (for Animation node type)"),
			"connect_to":         optStrProp("Target node to connect output to (default: output)"),
			"connect_port":       optStrProp("Input port index on target node (default: 0)"),
			"position_x":         optStrProp("Node X position in graph"),
			"position_y":         optStrProp("Node Y position in graph"),
		}, []string{"node_path", "bt_node_name"})
}
