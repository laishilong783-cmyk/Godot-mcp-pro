package tools

import (
	"encoding/json"
	"testing"

	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

func countTools(mode string) int {
	server := mcp.NewServer("test", "1.0.0", "")
	conn := godot.New(6505, false)

	minimalMode := mode == "minimal"
	threeDMode := mode == "3d"
	liteMode := mode == "lite" || minimalMode || threeDMode

	RegisterProjectTools(server, conn, minimalMode)
	RegisterSceneTools(server, conn, minimalMode)
	RegisterNodeTools(server, conn, minimalMode)
	RegisterScriptTools(server, conn, minimalMode)
	RegisterEditorTools(server, conn, minimalMode)
	RegisterInputTools(server, conn, minimalMode)
	RegisterRuntimeTools(server, conn, minimalMode)
	RegisterInputMapTools(server, conn, minimalMode)

	if !liteMode || threeDMode {
		RegisterPhysicsTools(server, conn)
		RegisterAnimationTreeTools(server, conn)
		RegisterNavigationTools(server, conn)
	}

	if !liteMode {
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
	}

	if minimalMode {
		server.FilterTools(MinimalToolSet)
	}

	// Count registered tools by calling tools/list
	req := mcp.Request{JsonRpc: "2.0", Method: "tools/list", ID: 1}
	resp, _ := server.HandleJSON(mustMarshal(req))
	if resp == nil {
		return 0
	}
	var wrapper struct {
		Result mcp.ListToolsResult `json:"result"`
	}
	_ = unmarshal(resp, &wrapper)
	return len(wrapper.Result.Tools)
}

func mustMarshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func unmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

func TestToolCounts(t *testing.T) {
	tests := []struct {
		mode     string
		expected int
	}{
		{"full", 172},
		{"lite", 81},
		{"minimal", 35},
		{"3d", 100},
	}
	for _, tt := range tests {
		t.Run(tt.mode, func(t *testing.T) {
			got := countTools(tt.mode)
			if got != tt.expected {
				t.Errorf("%s mode: expected %d tools, got %d", tt.mode, tt.expected, got)
			}
		})
	}
}
