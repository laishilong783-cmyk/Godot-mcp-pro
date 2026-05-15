package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
)

// Handler is a function that handles a tool call.
type Handler func(params map[string]any) (any, error)

// Tool represents a registered MCP tool.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]any
	Handler     Handler
}

// Server is a lightweight MCP server over stdio.
type Server struct {
	name         string
	version      string
	instructions string
	tools        map[string]Tool
	toolsMu      sync.RWMutex
	initialized  bool
	writer       io.Writer
}

// NewServer creates a new MCP server.
func NewServer(name, version, instructions string) *Server {
	return &Server{
		name:         name,
		version:      version,
		instructions: instructions,
		tools:        make(map[string]Tool),
		writer:       os.Stdout,
	}
}

// RegisterTool registers a tool with the server.
func (s *Server) RegisterTool(tool Tool) {
	s.toolsMu.Lock()
	defer s.toolsMu.Unlock()
	s.tools[tool.Name] = tool
}

// FilterTools removes tools not in the allow set.
func (s *Server) FilterTools(allowSet map[string]bool) {
	s.toolsMu.Lock()
	defer s.toolsMu.Unlock()
	for name := range s.tools {
		if !allowSet[name] {
			delete(s.tools, name)
		}
	}
}

// Run starts the stdio transport loop, reading from stdin and writing to stdout.
func (s *Server) Run() error {
	return s.run(os.Stdin, os.Stdout)
}

func (s *Server) run(input io.Reader, output io.Writer) error {
	s.writer = output
	reader := bufio.NewReader(input)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			s.writeResponse(Response{
				JsonRpc: "2.0",
				Error:   &Error{Code: -32700, Message: "Parse error"},
				ID:      nil,
			})
			continue
		}

		s.handleRequest(req)
	}
}

// RunWithIO is like Run but uses custom reader/writer (for testing).
func (s *Server) RunWithIO(reader io.Reader, writer io.Writer) error {
	return s.run(reader, writer)
}

func (s *Server) handleRequest(req Request) {
	resp, ok := s.handleRequestMessage(req)
	if ok {
		s.writeResponse(resp)
	}
}

// HandleJSON handles one JSON-RPC message and returns a JSON response when the
// request expects one. Notifications such as initialized return ok=false.
func (s *Server) HandleJSON(data []byte) ([]byte, bool) {
	var req Request
	if err := json.Unmarshal(data, &req); err != nil {
		resp := Response{
			JsonRpc: "2.0",
			Error:   &Error{Code: -32700, Message: "Parse error"},
			ID:      nil,
		}
		out, _ := json.Marshal(resp)
		return out, true
	}

	resp, ok := s.handleRequestMessage(req)
	if !ok {
		return nil, false
	}
	out, err := json.Marshal(resp)
	if err != nil {
		return nil, false
	}
	return out, true
}

func (s *Server) handleRequestMessage(req Request) (Response, bool) {
	switch req.Method {
	case "initialize":
		return s.initializeResponse(req), true
	case "initialized", "notifications/initialized":
		// Notification, no response needed
		s.initialized = true
		return Response{}, false
	case "tools/list":
		return s.listToolsResponse(req), true
	case "tools/call":
		return s.callToolResponse(req), true
	default:
		return Response{
			JsonRpc: "2.0",
			Error:   &Error{Code: -32601, Message: fmt.Sprintf("Method not found: %s", req.Method)},
			ID:      req.ID,
		}, true
	}
}

func (s *Server) initializeResponse(req Request) Response {
	result := InitializeResult{
		ProtocolVersion: "2024-11-05",
		Capabilities: Capabilities{
			Tools: &ToolsCapability{ListChanged: false},
		},
		ServerInfo: ServerInfo{
			Name:    s.name,
			Version: s.version,
		},
		Instructions: s.instructions,
	}
	return Response{
		JsonRpc: "2.0",
		Result:  result,
		ID:      req.ID,
	}
}

func (s *Server) listToolsResponse(req Request) Response {
	s.toolsMu.RLock()
	tools := make([]ToolDefinition, 0, len(s.tools))
	for _, t := range s.tools {
		tools = append(tools, ToolDefinition{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.InputSchema,
		})
	}
	s.toolsMu.RUnlock()

	return Response{
		JsonRpc: "2.0",
		Result:  ListToolsResult{Tools: tools},
		ID:      req.ID,
	}
}

func (s *Server) callToolResponse(req Request) Response {
	name, _ := req.Params["name"].(string)
	if name == "" {
		return Response{
			JsonRpc: "2.0",
			Error:   &Error{Code: -32602, Message: "Missing tool name"},
			ID:      req.ID,
		}
	}

	s.toolsMu.RLock()
	tool, ok := s.tools[name]
	s.toolsMu.RUnlock()

	if !ok {
		return Response{
			JsonRpc: "2.0",
			Error:   &Error{Code: -32601, Message: fmt.Sprintf("Tool not found: %s", name)},
			ID:      req.ID,
		}
	}

	arguments, _ := req.Params["arguments"].(map[string]any)
	if arguments == nil {
		arguments = make(map[string]any)
	}

	result, err := tool.Handler(arguments)
	if err != nil {
		text := err.Error()
		return Response{
			JsonRpc: "2.0",
			Result: CallToolResult{
				Content: []ContentItem{{Type: "text", Text: text}},
				IsError: true,
			},
			ID: req.ID,
		}
	}

	var text string
	switch v := result.(type) {
	case string:
		text = v
	default:
		b, _ := json.MarshalIndent(result, "", "  ")
		text = string(b)
	}

	return Response{
		JsonRpc: "2.0",
		Result: CallToolResult{
			Content: []ContentItem{{Type: "text", Text: text}},
		},
		ID: req.ID,
	}
}

func (s *Server) writeResponse(resp Response) {
	data, err := json.Marshal(resp)
	if err != nil {
		return
	}
	fmt.Fprintln(s.writer, string(data))
}
