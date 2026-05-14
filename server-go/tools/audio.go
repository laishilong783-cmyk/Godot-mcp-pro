package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterAudioTools registers audio-related tools.
func RegisterAudioTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "add_audio_player",
		"Add an AudioStreamPlayer, AudioStreamPlayer2D, or AudioStreamPlayer3D node",
		map[string]any{
			"node_path":         optStrProp("Parent node path (default: root)"),
			"name":              optStrProp("Node name"),
			"type":              optStrProp("Player type: AudioStreamPlayer, AudioStreamPlayer2D, AudioStreamPlayer3D (default: AudioStreamPlayer)"),
			"stream":            optStrProp("Path to audio stream resource"),
			"autoplay":          boolProp("Autoplay (default: false)"),
			"bus":               optStrProp("Audio bus name (default: Master)"),
			"volume_db":         optStrProp("Volume in dB (default: 0.0)"),
			"pitch_scale":       optStrProp("Pitch scale (default: 1.0)"),
			"loop":              boolProp("Loop (default: false)"),
			"max_distance":      optStrProp("Max hearing distance (2D/3D only, default: 2000)"),
			"attenuation":       optStrProp("Attenuation model: inverse, logarithmic, disabled (2D/3D only)"),
			"attenuation_model": optStrProp("Attenuation model (alias for attenuation)"),
			"unit_size":         optStrProp("Unit size for 3D attenuation (3D only, default: 10.0)"),
		}, []string{})

	registerSimple(server, godotConn, "add_audio_bus",
		"Add a new audio bus",
		map[string]any{
			"name":        strProp("Bus name"),
			"at_position": optStrProp("Insert position index (default: end)"),
		}, []string{"name"})

	registerSimple(server, godotConn, "add_audio_bus_effect",
		"Add an audio effect to a bus",
		map[string]any{
			"bus":         strProp("Target bus name"),
			"effect_type": strProp("Effect type: Amplify, BandLimitFilter, BandPassFilter, Capture, Chorus, Compressor, Delay, Distortion, EQ, EQ6, EQ10, EQ21, HighPassFilter, HighShelfFilter, Limiter, LowPassFilter, LowShelfFilter, NotchFilter, Panner, Phaser, PitchShift, Record, Reverb, SpectrumAnalyzer, StereoEnhance"),
			"params":      recordProp("Effect-specific parameters"),
			"at_position": optStrProp("Insert position index (default: end)"),
		}, []string{"bus", "effect_type"})

	registerSimple(server, godotConn, "set_audio_bus",
		"Configure audio bus properties",
		map[string]any{
			"name":            strProp("Bus name"),
			"volume_db":       optStrProp("Volume in dB"),
			"solo":            boolProp("Solo"),
			"mute":            boolProp("Mute"),
			"bypass_effects":  boolProp("Bypass effects"),
			"rename":          optStrProp("New name for the bus"),
		}, []string{"name"})

	registerSimple(server, godotConn, "get_audio_bus_layout",
		"Get the entire audio bus layout",
		map[string]any{}, nil)

	registerSimple(server, godotConn, "get_audio_info",
		"Get audio setup for a node subtree",
		map[string]any{
			"node_path": strProp("Path to the audio node"),
		}, []string{"node_path"})
}
