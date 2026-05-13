package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterTestTools registers testing and QA tools.
func RegisterTestTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "run_test_scenario",
		"Run an automated test scenario",
		map[string]any{
			"scenario": strProp("Scenario name or JSON definition"),
			"timeout":  optStrProp("Timeout in seconds"),
		}, []string{"scenario"})

	registerSimple(server, godotConn, "assert_node_state",
		"Assert a node property value",
		map[string]any{
			"node_path": strProp("Node path"),
			"property":  strProp("Property name"),
			"expected":  anyProp("Expected value"),
			"tolerance": optStrProp("Tolerance for float comparison"),
		}, []string{"node_path", "property", "expected"})

	registerSimple(server, godotConn, "assert_screen_text",
		"Check for text on screen",
		map[string]any{
			"text":           strProp("Text to search for"),
			"partial":        boolProp("Allow partial match (default: true)"),
			"case_sensitive": boolProp("Case-sensitive comparison (default: true)"),
		}, []string{"text"})

	registerSimple(server, godotConn, "run_stress_test",
		"Run a performance stress test",
		map[string]any{
			"duration": intProp("Duration in seconds (default: 5)"),
			"actions":  arrayProp("Additional input actions", strProp("")),
		}, nil)

	registerSimple(server, godotConn, "get_test_report",
		"Get test results report",
		map[string]any{}, nil)
}
