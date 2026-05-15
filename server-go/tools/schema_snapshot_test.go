package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// nodeToolSnapshot represents the expected schema from the Node.js version's real MCP tools/list output.
type nodeToolSnapshot struct {
	Tools []struct {
		Name        string         `json:"name"`
		InputSchema map[string]any `json:"inputSchema"`
	} `json:"tools"`
}

func loadNodeSnapshot(t *testing.T) *nodeToolSnapshot {
	data, err := os.ReadFile("../node_tools_snapshot.json")
	if err != nil {
		t.Fatalf("failed to read node_tools_snapshot.json: %v", err)
	}
	var snap nodeToolSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatalf("failed to unmarshal snapshot: %v", err)
	}
	return &snap
}

func getGoToolSchemas(t *testing.T) map[string]mcp.ToolDefinition {
	server := mcp.NewServer("test", "1.0.0", "")
	conn := godot.New(6505, false)

	RegisterProjectTools(server, conn, false)
	RegisterSceneTools(server, conn, false)
	RegisterNodeTools(server, conn, false)
	RegisterScriptTools(server, conn, false)
	RegisterEditorTools(server, conn, false)
	RegisterInputTools(server, conn, false)
	RegisterRuntimeTools(server, conn, false)
	RegisterInputMapTools(server, conn, false)
	RegisterPhysicsTools(server, conn)
	RegisterAnimationTreeTools(server, conn)
	RegisterNavigationTools(server, conn)
	RegisterAnimationTools(server, conn)
	RegisterAudioTools(server, conn)
	RegisterBatchTools(server, conn)
	RegisterExportTools(server, conn)
	RegisterParticleTools(server, conn)
	RegisterProfilingTools(server, conn)
	RegisterResourceTools(server, conn)
	RegisterScene3DTools(server, conn)
	RegisterShaderTools(server, conn)
	RegisterTestTools(server, conn)
	RegisterThemeTools(server, conn)
	RegisterTilemapTools(server, conn)
	RegisterAnalysisTools(server, conn)
	RegisterAndroidTools(server, conn)

	req := mcp.Request{JsonRpc: "2.0", Method: "tools/list", ID: 1}
	resp, _ := server.HandleJSON(mustMarshal(req))
	if resp == nil {
		t.Fatal("tools/list returned nil")
	}
	var wrapper struct {
		Result mcp.ListToolsResult `json:"result"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		t.Fatalf("failed to unmarshal tools/list: %v", err)
	}

	schemas := make(map[string]mcp.ToolDefinition)
	for _, td := range wrapper.Result.Tools {
		schemas[td.Name] = td
	}
	return schemas
}

func extractProps(inputSchema map[string]any) []string {
	props, _ := inputSchema["properties"].(map[string]any)
	var names []string
	for n := range props {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func extractRequired(inputSchema map[string]any) []string {
	var names []string
	if arr, ok := inputSchema["required"].([]any); ok {
		for _, v := range arr {
			if s, ok := v.(string); ok {
				names = append(names, s)
			}
		}
	}
	sort.Strings(names)
	return names
}

// normalizedType returns a stable string representation of a JSON Schema type.
func normalizedType(schema map[string]any) string {
	if schema == nil {
		return ""
	}
	if _, ok := schema["anyOf"]; ok {
		return "anyOf"
	}
	if _, ok := schema["oneOf"]; ok {
		return "oneOf"
	}
	if _, ok := schema["allOf"]; ok {
		return "allOf"
	}
	raw, ok := schema["type"]
	if !ok {
		return ""
	}
	switch v := raw.(type) {
	case string:
		return v
	case []any:
		var parts []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				parts = append(parts, s)
			}
		}
		sort.Strings(parts)
		return strings.Join(parts, "|")
	default:
		return ""
	}
}

// normalizedEnum returns a stable string representation of enum values.
func normalizedEnum(schema map[string]any) string {
	raw, ok := schema["enum"]
	if !ok {
		return ""
	}
	arr, ok := raw.([]any)
	if !ok {
		return ""
	}
	var parts []string
	for _, v := range arr {
		b, err := json.Marshal(v)
		if err != nil {
			parts = append(parts, "")
			continue
		}
		parts = append(parts, string(b))
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

// compareSchemaArray compares a schema array (anyOf, oneOf, allOf) between Node and Go.
func compareSchemaArray(path string, key string, nodeSchema map[string]any, goSchema map[string]any, diffs *[]string) {
	nodeArr, nodeOk := nodeSchema[key].([]any)
	goArr, goOk := goSchema[key].([]any)

	if !nodeOk && !goOk {
		return
	}
	if !nodeOk || !goOk {
		*diffs = append(*diffs, fmt.Sprintf("%s.%s: presence mismatch Node=%v Go=%v", path, key, nodeOk, goOk))
		return
	}
	if len(nodeArr) != len(goArr) {
		*diffs = append(*diffs, fmt.Sprintf("%s.%s: length mismatch Node=%d Go=%d", path, key, len(nodeArr), len(goArr)))
		return
	}
	for i := 0; i < len(nodeArr); i++ {
		ns, nok := nodeArr[i].(map[string]any)
		gs, gok := goArr[i].(map[string]any)
		if !nok || !gok {
			*diffs = append(*diffs, fmt.Sprintf("%s.%s[%d]: schema type mismatch", path, key, i))
			continue
		}
		compareSchemaTypes(fmt.Sprintf("%s.%s[%d]", path, key, i), ns, gs, diffs)
	}
}

// compareSchemaTypes recursively compares JSON Schema types between Node and Go.
func compareSchemaTypes(path string, nodeSchema map[string]any, goSchema map[string]any, diffs *[]string) {
	if nodeSchema == nil && goSchema == nil {
		return
	}
	if nodeSchema == nil || goSchema == nil {
		*diffs = append(*diffs, path+": schema nil mismatch")
		return
	}

	// Compare type
	nodeType := normalizedType(nodeSchema)
	goType := normalizedType(goSchema)
	if nodeType != goType {
		*diffs = append(*diffs, path+": type mismatch Node="+nodeType+" Go="+goType)
	}

	// Compare enum
	nodeEnum := normalizedEnum(nodeSchema)
	goEnum := normalizedEnum(goSchema)
	if nodeEnum != goEnum {
		*diffs = append(*diffs, path+": enum mismatch Node="+nodeEnum+" Go="+goEnum)
	}

	// Compare required
	nodeReq := extractRequired(nodeSchema)
	goReq := extractRequired(goSchema)
	if !stringSliceEqual(nodeReq, goReq) {
		*diffs = append(*diffs, path+": required mismatch Node="+sliceStr(nodeReq)+" Go="+sliceStr(goReq))
	}

	// Recurse into anyOf / oneOf / allOf
	for _, key := range []string{"anyOf", "oneOf", "allOf"} {
		if _, nodeHas := nodeSchema[key]; nodeHas {
			if _, goHas := goSchema[key]; goHas {
				compareSchemaArray(path, key, nodeSchema, goSchema, diffs)
			} else if nodeHas {
				*diffs = append(*diffs, path+"."+key+": missing in Go")
			}
		} else if _, goHas := goSchema[key]; goHas {
			*diffs = append(*diffs, path+"."+key+": missing in Node")
		}
	}

	// Recurse into object properties
	nodeProps, _ := nodeSchema["properties"].(map[string]any)
	goProps, _ := goSchema["properties"].(map[string]any)
	if len(nodeProps) > 0 || len(goProps) > 0 {
		allPropNames := make(map[string]bool)
		for k := range nodeProps {
			allPropNames[k] = true
		}
		for k := range goProps {
			allPropNames[k] = true
		}
		for name := range allPropNames {
			np, nok := nodeProps[name].(map[string]any)
			gp, gok := goProps[name].(map[string]any)
			if !nok {
				*diffs = append(*diffs, path+".properties."+name+": missing in Node")
				continue
			}
			if !gok {
				*diffs = append(*diffs, path+".properties."+name+": missing in Go")
				continue
			}
			compareSchemaTypes(path+"."+name, np, gp, diffs)
		}
	}

	// Recurse into array items
	nodeItems, _ := nodeSchema["items"].(map[string]any)
	goItems, _ := goSchema["items"].(map[string]any)
	if nodeItems != nil || goItems != nil {
		compareSchemaTypes(path+".items", nodeItems, goItems, diffs)
	}

	// Recurse into additionalProperties if it's a schema
	nodeAP, nodeHasAP := nodeSchema["additionalProperties"]
	goAP, goHasAP := goSchema["additionalProperties"]
	if nodeHasAP && goHasAP {
		nodeAPMap, nodeIsMap := nodeAP.(map[string]any)
		goAPMap, goIsMap := goAP.(map[string]any)
		if nodeIsMap && goIsMap {
			compareSchemaTypes(path+".additionalProperties", nodeAPMap, goAPMap, diffs)
		} else if nodeIsMap != goIsMap {
			*diffs = append(*diffs, path+": additionalProperties type mismatch")
		}
		// If both are bool, no need to recurse; presence is enough
	} else if nodeHasAP != goHasAP {
		*diffs = append(*diffs, path+": additionalProperties presence mismatch")
	}
}

func TestSchemaSnapshotMatch(t *testing.T) {
	snap := loadNodeSnapshot(t)
	goSchemas := getGoToolSchemas(t)

	// Build lookup from snapshot
	nodeTools := make(map[string]map[string]any)
	for _, tool := range snap.Tools {
		nodeTools[tool.Name] = tool.InputSchema
	}

	// 1. Tool count match
	if len(nodeTools) != len(goSchemas) {
		t.Errorf("tool count mismatch: Node=%d, Go=%d", len(nodeTools), len(goSchemas))
	}

	allNames := make(map[string]bool)
	for name := range nodeTools {
		allNames[name] = true
	}
	for name := range goSchemas {
		allNames[name] = true
	}
	var names []string
	for name := range allNames {
		names = append(names, name)
	}
	sort.Strings(names)

	var propMismatches []string
	var typeMismatches []string
	for _, name := range names {
		nodeSchema, nodeOk := nodeTools[name]
		goTool, goOk := goSchemas[name]
		if !nodeOk {
			propMismatches = append(propMismatches, name+": missing in Node snapshot")
			continue
		}
		if !goOk {
			propMismatches = append(propMismatches, name+": missing in Go")
			continue
		}

		nodeProps := extractProps(nodeSchema)
		goProps := extractProps(goTool.InputSchema)

		if !stringSliceEqual(nodeProps, goProps) {
			propMismatches = append(propMismatches, name+": properties mismatch Node="+sliceStr(nodeProps)+" Go="+sliceStr(goProps))
		}

		// Full recursive type schema comparison for inputSchema
		compareSchemaTypes(name, nodeSchema, goTool.InputSchema, &typeMismatches)
	}

	if len(propMismatches) > 0 {
		t.Logf("Property mismatches (%d):", len(propMismatches))
		for _, m := range propMismatches {
			t.Logf("  - %s", m)
		}
		t.Fatalf("%d property mismatches found", len(propMismatches))
	}

	if len(typeMismatches) > 0 {
		t.Logf("Type mismatches (%d):", len(typeMismatches))
		for _, m := range typeMismatches {
			t.Logf("  - %s", m)
		}
		t.Fatalf("%d type mismatches found", len(typeMismatches))
	}
}

func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sliceStr(s []string) string {
	if len(s) == 0 {
		return "[]"
	}
	out := "["
	for i, v := range s {
		if i > 0 {
			out += ", "
		}
		out += v
	}
	out += "]"
	return out
}
