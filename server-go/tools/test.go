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
			"steps":      arrayProp("Array of test steps. Each step has a 'type' field: 'input', 'wait', 'assert', 'screenshot'.", recordProp("Step data")),
		}, []string{"steps"})

	registerSimple(server, godotConn, "assert_node_state",
		"Assert a node's property value in the running game",
		map[string]any{
			"node_path": strProp("Node path"),
			"property":  strProp("Property name"),
			"expected":  unionProp("Expected value to compare against", strProp("String value"), numProp("Number value"), boolProp("Boolean value")),
			"operator":  enumProp("Comparison operator: eq, ne, gt, lt, gte, lte (default: eq)", "eq", "neq", "gt", "lt", "gte", "lte", "contains", "type_is"),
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
			"duration": optNumProp("Duration in seconds (default: 5)"),
			"actions":  arrayProp("Additional input action names to include in random input pool (e.g. ['jump', 'attack', 'dash'])", strProp("")),
		}, nil)

	registerSimple(server, godotConn, "get_test_report",
		"Collect and format results from all assertions run so far",
		map[string]any{
			"clear": boolProp("Clear results after reporting (default: false)"),
		}, nil)
}
