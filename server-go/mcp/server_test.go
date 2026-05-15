package mcp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestInitialize(t *testing.T) {
	s := NewServer("test-server", "1.0.0", "test instructions")

	req := Request{
		JsonRpc: "2.0",
		Method:  "initialize",
		Params:  map[string]any{"protocolVersion": "2024-11-05", "capabilities": map[string]any{}},
		ID:      json.RawMessage(`1`),
	}
	resp, ok := s.handleRequestMessage(req)
	if !ok {
		t.Fatal("initialize should return a response")
	}
	if resp.Error != nil {
		t.Fatalf("initialize failed: %v", resp.Error)
	}
	result, ok := resp.Result.(InitializeResult)
	if !ok {
		t.Fatalf("initialize result should be InitializeResult, got %T", resp.Result)
	}
	if result.ServerInfo.Name != "test-server" {
		t.Errorf("expected server name test-server, got %v", result.ServerInfo.Name)
	}
}

func TestInitializedNotification(t *testing.T) {
	s := NewServer("test-server", "1.0.0", "test instructions")

	// Standard form
	req := Request{JsonRpc: "2.0", Method: "initialized", ID: nil}
	_, ok := s.handleRequestMessage(req)
	if ok {
		t.Error("initialized notification should not return a response")
	}
	if !s.initialized {
		t.Error("server should be marked as initialized")
	}

	// Prefixed form (some clients send this)
	s2 := NewServer("test-server", "1.0.0", "test instructions")
	req2 := Request{JsonRpc: "2.0", Method: "notifications/initialized", ID: nil}
	_, ok2 := s2.handleRequestMessage(req2)
	if ok2 {
		t.Error("notifications/initialized should not return a response")
	}
	if !s2.initialized {
		t.Error("server should be marked as initialized for notifications/initialized")
	}
}

func TestToolsList(t *testing.T) {
	s := NewServer("test-server", "1.0.0", "test instructions")
	s.RegisterTool(Tool{Name: "tool-a", Description: "A", InputSchema: map[string]any{"type": "object"}})
	s.RegisterTool(Tool{Name: "tool-b", Description: "B", InputSchema: map[string]any{"type": "object"}})

	req := Request{JsonRpc: "2.0", Method: "tools/list", ID: json.RawMessage(`1`)}
	resp, ok := s.handleRequestMessage(req)
	if !ok {
		t.Fatal("tools/list should return a response")
	}
	result, ok := resp.Result.(ListToolsResult)
	if !ok {
		t.Fatalf("tools/list result should be ListToolsResult, got %T", resp.Result)
	}
	if len(result.Tools) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(result.Tools))
	}
}

func TestToolsCall(t *testing.T) {
	s := NewServer("test-server", "1.0.0", "test instructions")
	s.RegisterTool(Tool{
		Name:        "echo",
		Description: "Echo",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"msg": map[string]any{"type": "string"}}},
		Handler: func(params map[string]any) (any, error) {
			return map[string]any{"result": params["msg"]}, nil
		},
	})

	req := Request{
		JsonRpc: "2.0",
		Method:  "tools/call",
		Params:  map[string]any{"name": "echo", "arguments": map[string]any{"msg": "hello"}},
		ID:      json.RawMessage(`1`),
	}
	resp, ok := s.handleRequestMessage(req)
	if !ok {
		t.Fatal("tools/call should return a response")
	}
	if resp.Error != nil {
		t.Fatalf("tools/call failed: %v", resp.Error)
	}
	result, ok := resp.Result.(CallToolResult)
	if !ok {
		t.Fatalf("tools/call result should be CallToolResult, got %T", resp.Result)
	}
	if len(result.Content) == 0 {
		t.Fatal("expected content in result")
	}
	var inner map[string]any
	json.Unmarshal([]byte(result.Content[0].Text), &inner)
	if inner["result"] != "hello" {
		t.Errorf("expected hello, got %v", inner["result"])
	}
}

func TestRunWithIO(t *testing.T) {
	s := NewServer("test-server", "1.0.0", "test instructions")

	input := `{"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{}},"id":1}` + "\n"
	reader := strings.NewReader(input)
	var buf bytes.Buffer

	err := s.RunWithIO(reader, &buf)
	if err != nil {
		t.Fatalf("RunWithIO failed: %v", err)
	}

	var resp Response
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp.Result == nil {
		t.Fatal("expected result in response")
	}
}
