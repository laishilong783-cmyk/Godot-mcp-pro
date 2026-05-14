package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterTestTools registers testing and QA tools.
func RegisterTestTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "run_test_scenario",
		"Execute a test scenario in the running game",
		map[string]any{
			"scene_path": optStrProp("Scene path to play before running tests"),
			"steps":      optStrProp("Test steps as JSON array of actions"),
		}, []string{})

	registerSimple(server, godotConn, "assert_node_state",
		"Assert a node's property value in the running game",
		map[string]any{
			"node_path": strProp("Node path"),
			"property":  strProp("Property name"),
			"expected":  anyProp("Expected value"),
			"operator":  optStrProp("Comparison operator: eq, ne, gt, lt, gte, lte (default: eq)"),
			"tolerance": optStrProp("Tolerance for float comparison (default: 0.0001)"),
		}, []string{"node_path", "property", "expected"})

	registerSimple(server, godotConn, "assert_screen_text",
		"Assert that specific text is visible on screen in the running game",
		map[string]any{
			"text":           strProp("Text to search for"),
			"partial":        boolProp("Allow partial match (default: true)"),
			"case_sensitive": boolProp("Case-sensitive comparison (default: true)"),
		}, []string{"text"})

	registerSimple(server, godotConn, "run_stress_test",
		"Run rapid random input events for a specified duration",
		map[string]any{
			"duration": optStrProp("Duration in seconds (default: 5)"),
			"actions":  optStrProp("Additional action types to include"),
		}, nil)

	registerSimple(server, godotConn, "get_test_report",
		"Collect and format results from all assertions run so far",
		map[string]any{
			"clear": boolProp("Clear results after reporting (default: false)"),
		}, nil)
}
