package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterAndroidTools registers Android deployment tools.
func RegisterAndroidTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "list_android_devices",
		"List Android devices visible to adb",
		map[string]any{}, nil)

	registerSimple(server, godotConn, "get_android_preset_info",
		"Read Android export preset metadata",
		map[string]any{
			"preset_name":  optStrProp("Preset name as shown in Project > Export"),
			"preset_index": numProp("Preset index (alternative to name)"),
		}, nil)

	registerSimple(server, godotConn, "deploy_to_android",
		"Export, install, and optionally launch an Android build",
		map[string]any{
			"preset_name":   optStrProp("Android export preset name"),
			"preset_index":  numProp("Preset index (alternative to name)"),
			"device_serial": optStrProp("adb device serial"),
			"debug":         boolProp("Debug export (default: true)"),
			"launch":        boolProp("Launch app after install (default: true)"),
			"skip_export":   boolProp("Skip export and install existing APK"),
		}, nil)
}
