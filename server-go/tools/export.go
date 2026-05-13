package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterExportTools registers export-related tools.
func RegisterExportTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "list_export_presets",
		"List all export presets",
		map[string]any{}, nil)

	registerSimple(server, godotConn, "export_project",
		"Get export command for a preset",
		map[string]any{
			"preset":     strProp("Export preset name"),
			"output_path": optStrProp("Output file or directory path"),
		}, []string{"preset"})

	registerSimple(server, godotConn, "get_export_info",
		"Get export-related project info (templates, versions)",
		map[string]any{}, nil)
}
