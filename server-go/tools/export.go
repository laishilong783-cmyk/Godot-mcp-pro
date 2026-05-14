package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterExportTools registers export-related tools.
func RegisterExportTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "list_export_presets",
		"List all export presets configured in export_presets.cfg",
		map[string]any{}, nil)

	registerSimple(server, godotConn, "export_project",
		"Get the export command for a preset",
		map[string]any{
			"preset_name":  optStrProp("Export preset name"),
			"preset_index": optStrProp("Export preset index (alternative to name)"),
			"debug":        boolProp("Debug export (default: true)"),
		}, []string{})

	registerSimple(server, godotConn, "get_export_info",
		"Get export-related project info (executable path, templates, project path)",
		map[string]any{}, nil)
}
