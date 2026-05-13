package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterAnimationTools registers animation tools.
func RegisterAnimationTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "list_animations",
		"List all animations in an AnimationPlayer",
		map[string]any{
			"node_path": strProp("Path to the AnimationPlayer node"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "create_animation",
		"Create a new animation",
		map[string]any{
			"node_path":  strProp("Path to the AnimationPlayer node"),
			"anim_name":  strProp("Animation name"),
			"length":     optStrProp("Animation length in seconds (default: 1.0)"),
			"loop":       boolProp("Loop the animation (default: false)"),
			"step":       optStrProp("Step value (default: 0.1)"),
		}, []string{"node_path", "anim_name"})

	registerSimple(server, godotConn, "add_animation_track",
		"Add a track to an animation (value/position/rotation/method/bezier)",
		map[string]any{
			"node_path":   strProp("Path to the AnimationPlayer node"),
			"anim_name":   strProp("Animation name"),
			"track_type":  strProp("Track type: value, position_2d, position_3d, rotation_2d, rotation_3d, scale_2d, scale_3d, method, bezier, blend_shape"),
			"target_path": strProp("Node path for the track target"),
			"property":    optStrProp("Property name (for value tracks)"),
		}, []string{"node_path", "anim_name", "track_type", "target_path"})

	registerSimple(server, godotConn, "set_animation_keyframe",
		"Insert a keyframe into a track",
		map[string]any{
			"node_path":  strProp("Path to the AnimationPlayer node"),
			"anim_name":  strProp("Animation name"),
			"track_idx":  intProp("Track index"),
			"time":       strProp("Time in seconds"),
			"value":      anyProp("Keyframe value"),
			"transition": optStrProp("Transition easing"),
		}, []string{"node_path", "anim_name", "track_idx", "time", "value"})

	registerSimple(server, godotConn, "get_animation_info",
		"Get detailed animation info with all tracks and keys",
		map[string]any{
			"node_path": strProp("Path to the AnimationPlayer node"),
			"anim_name": strProp("Animation name"),
		}, []string{"node_path", "anim_name"})

	registerSimple(server, godotConn, "remove_animation",
		"Remove an animation from the AnimationPlayer",
		map[string]any{
			"node_path": strProp("Path to the AnimationPlayer node"),
			"anim_name": strProp("Animation name to remove"),
		}, []string{"node_path", "anim_name"})
}
