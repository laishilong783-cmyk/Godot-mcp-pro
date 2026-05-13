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
			"parent_path":          strProp("Parent node path"),
			"name":                 optStrProp("Node name (default: AnimationTree)"),
			"anim_player_path":     strProp("Path to the AnimationPlayer node"),
			"tree_root_type":       optStrProp("Root type: AnimationNodeStateMachine, AnimationNodeBlendTree, AnimationNodeBlendSpace2D, AnimationNodeBlendSpace3D"),
		}, []string{"parent_path", "anim_player_path"})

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
			"node_path":      strProp("Path to the AnimationTree or AnimationNodeStateMachine"),
			"state_name":     strProp("Name for the new state"),
			"animation_name": optStrProp("Animation name to play in this state"),
			"position":       optStrProp("Position in the graph {x, y}"),
		}, []string{"node_path", "state_name"})

	registerSimple(server, godotConn, "remove_state_machine_state",
		"Remove a state from a state machine",
		map[string]any{
			"node_path":  strProp("Path to the AnimationTree or AnimationNodeStateMachine"),
			"state_name": strProp("State name to remove"),
		}, []string{"node_path", "state_name"})

	registerSimple(server, godotConn, "add_state_machine_transition",
		"Add a transition between states",
		map[string]any{
			"node_path":   strProp("Path to the AnimationTree or AnimationNodeStateMachine"),
			"from_state":  strProp("Source state name"),
			"to_state":    strProp("Target state name"),
			"conditions":  optStrProp("Transition conditions"),
			"auto_advance": boolProp("Auto-advance (default: false)"),
			"switch_mode": optStrProp("Switch mode: immediate, sync, at_end"),
		}, []string{"node_path", "from_state", "to_state"})

	registerSimple(server, godotConn, "remove_state_machine_transition",
		"Remove a transition between states",
		map[string]any{
			"node_path":  strProp("Path to the AnimationTree or AnimationNodeStateMachine"),
			"from_state": strProp("Source state name"),
			"to_state":   strProp("Target state name"),
		}, []string{"node_path", "from_state", "to_state"})

	registerSimple(server, godotConn, "set_blend_tree_node",
		"Configure a blend tree node",
		map[string]any{
			"node_path":    strProp("Path to the AnimationTree"),
			"node_name":    strProp("Blend tree node name"),
			"blend_amount": optStrProp("Blend amount 0.0-1.0"),
			"filters":      optStrProp("Animation filters"),
		}, []string{"node_path", "node_name"})
}
