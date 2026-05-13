package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterProfilingTools registers profiling tools.
func RegisterProfilingTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "get_performance_monitors",
		"Get all performance monitors (FPS, memory, physics, draw calls, etc.)",
		map[string]any{
			"category": optStrProp("Filter by category: render, memory, physics, audio, network"),
		}, nil)

	registerSimple(server, godotConn, "get_editor_performance",
		"Get a quick performance summary",
		map[string]any{}, nil)
}
