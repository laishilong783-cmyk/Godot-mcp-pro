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
		"Create a new animation in an AnimationPlayer",
		map[string]any{
			"node_path":  strProp("Path to the AnimationPlayer node"),
			"name":       strProp("Animation name"),
			"length":     optNumProp("Animation length in seconds (default: 1.0)"),
			"loop_mode":  optNumProp("Loop mode: none, linear, pingpong (default: none)"),
		}, []string{"node_path", "name"})

	registerSimple(server, godotConn, "add_animation_track",
		"Add a track to an animation (value, position, rotation, scale, method, bezier)",
		map[string]any{
			"node_path":   strProp("Path to the AnimationPlayer node"),
			"animation":   strProp("Animation name"),
			"track_type":  strProp("Track type: value, position_2d, position_3d, rotation_2d, rotation_3d, scale_2d, scale_3d, method, bezier, blend_shape"),
			"track_path":  strProp("Node path for the track target (e.g. Node/Sprite2D:position)"),
			"update_mode": optStrProp("Update mode: continuous, discrete, trigger, capture (default: continuous)"),
		}, []string{"node_path", "animation", "track_path"})

	registerSimple(server, godotConn, "set_animation_keyframe",
		"Insert a keyframe into a track",
		map[string]any{
			"node_path":   strProp("Path to the AnimationPlayer node"),
			"animation":   strProp("Animation name"),
			"track_index": numProp("Track index"),
			"time":        numProp("Time in seconds"),
			"value":       unionProp("Keyframe value. Strings auto-parsed for Vector2, Color, etc.", strProp("String value"), numProp("Number value"), boolProp("Boolean value")),
			"easing":      optNumProp("Easing type: linear, ease_in, ease_out, ease_in_out (default: linear)"),
		}, []string{"node_path", "animation", "track_index", "time", "value"})

	registerSimple(server, godotConn, "get_animation_info",
		"Get detailed animation info with all tracks and keys",
		map[string]any{
			"node_path":  strProp("Path to the AnimationPlayer node"),
			"animation":  strProp("Animation name"),
		}, []string{"node_path", "animation"})

	registerSimple(server, godotConn, "remove_animation",
		"Remove an animation from the AnimationPlayer",
		map[string]any{
			"node_path": strProp("Path to the AnimationPlayer node"),
			"name":      strProp("Animation name to remove"),
		}, []string{"node_path", "name"})
}
