package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterAudioTools registers audio-related tools.
func RegisterAudioTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "add_audio_player",
		"Add an AudioStreamPlayer node",
		map[string]any{
			"parent_path":  strProp("Parent node path"),
			"name":         optStrProp("Node name (default: AudioStreamPlayer)"),
			"stream_path":  optStrProp("Path to audio resource"),
			"autoplay":     boolProp("Autoplay (default: false)"),
			"bus":          optStrProp("Audio bus name (default: Master)"),
			"volume_db":    optStrProp("Volume in dB (default: 0.0)"),
			"pitch_scale":  optStrProp("Pitch scale (default: 1.0)"),
			"loop":         boolProp("Loop (default: false)"),
		}, []string{"parent_path"})

	registerSimple(server, godotConn, "add_audio_bus",
		"Add an audio bus",
		map[string]any{
			"name":        strProp("Bus name"),
			"after":       optStrProp("Insert after existing bus name (default: end)"),
			"send":        optStrProp("Bus send target (default: Master)"),
			"volume_db":   optStrProp("Volume in dB (default: 0.0)"),
			"solo":        boolProp("Solo (default: false)"),
			"mute":        boolProp("Mute (default: false)"),
			"bypass_fx":   boolProp("Bypass effects (default: false)"),
		}, []string{"name"})

	registerSimple(server, godotConn, "add_audio_bus_effect",
		"Add an effect to an audio bus",
		map[string]any{
			"bus_name":      strProp("Target bus name"),
			"effect_type":   strProp("Effect type: Amplify, BandLimitFilter, BandPassFilter, Capture, Chorus, Compressor, Delay, Distortion, EQ, EQ6, EQ10, EQ21, HighPassFilter, HighShelfFilter, Limiter, LowPassFilter, LowShelfFilter, NotchFilter, Panner, Phaser, PitchShift, Record, Reverb, SpectrumAnalyzer, StereoEnhance"),
			"effect_name":   optStrProp("Effect name"),
			"properties":    recordProp("Effect-specific properties"),
		}, []string{"bus_name", "effect_type"})

	registerSimple(server, godotConn, "set_audio_bus",
		"Configure audio bus properties",
		map[string]any{
			"name":        strProp("Bus name"),
			"volume_db":   optStrProp("Volume in dB"),
			"solo":        boolProp("Solo"),
			"mute":        boolProp("Mute"),
			"bypass_fx":   boolProp("Bypass effects"),
			"send":        optStrProp("Bus send target"),
		}, []string{"name"})

	registerSimple(server, godotConn, "get_audio_bus_layout",
		"Get audio bus layout info",
		map[string]any{}, nil)

	registerSimple(server, godotConn, "get_audio_info",
		"Get audio-related node info",
		map[string]any{
			"node_path": strProp("Path to the audio node"),
		}, []string{"node_path"})
}
