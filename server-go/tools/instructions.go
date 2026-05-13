package tools

import (
	"os"
	"path/filepath"
)

const fallbackInstructions = "# Godot MCP Pro\n\n" +
	"You have access to the Godot MCP Pro toolset for building and testing Godot games through the editor.\n\n" +
	"## Critical rules\n" +
	"- Tools are split into editor (always available) and runtime (require play_scene first).\n" +
	"- Never edit project.godot directly -- use set_project_setting.\n" +
	"- For input simulation, use short simulate_key durations (0.3-0.5s), not integer seconds.\n" +
	"- execute_editor_script / execute_game_script must be valid GDScript; use _mcp_print(value) to return output.\n\n" +
	"## Getting oriented\n" +
	"- get_project_info -- project overview\n" +
	"- get_scene_tree -- current scene structure\n" +
	"- For a full usage guide, see instructions/CLAUDE.md in the installed package.\n"

// LoadInstructions loads CLAUDE.md from the instructions directory.
func LoadInstructions() string {
	ex, err := os.Executable()
	if err != nil {
		return fallbackInstructions
	}
	exeDir := filepath.Dir(ex)

	candidates := []string{
		filepath.Join(exeDir, "..", "..", "instructions", "CLAUDE.md"),
		filepath.Join(exeDir, "..", "..", "..", "instructions", "CLAUDE.md"),
		filepath.Join(exeDir, "..", "..", "..", "..", "instructions", "CLAUDE.md"),
	}

	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err == nil && len(data) > 0 {
			return string(data)
		}
	}

	return fallbackInstructions
}
