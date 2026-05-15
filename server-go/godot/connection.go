package godot

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"os"
)

const (
	BasePort          = 6505
	MaxPort           = 6509
	CommandTimeout    = 30 * time.Second
	HeartbeatInterval = 10 * time.Second
	HeartbeatTimeout  = 30 * time.Second
	TCPKeepaliveDelay = 5 * time.Second
)

// GodotConnection manages a WebSocket server that accepts connections from the Godot editor plugin.
type GodotConnection struct {
	port           int
	fixedPort      bool
	upgrader       Upgrader
	server         *http.Server
	client         *WsConn
	mu             sync.RWMutex
	pending        map[string]chan JsonRpcResponse
	heartbeatTimer *time.Timer
	lastPongAt     time.Time
	ctx            context.Context
	cancel         context.CancelFunc
	started        bool
}

// New creates a new GodotConnection.
func New(port int, fixedPort bool) *GodotConnection {
	ctx, cancel := context.WithCancel(context.Background())
	return &GodotConnection{
		port:       port,
		fixedPort:  fixedPort,
		pending:    make(map[string]chan JsonRpcResponse),
		lastPongAt: time.Now(),
		ctx:        ctx,
		cancel:     cancel,
		upgrader: Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// isPortFree checks if a TCP port is available.
func isPortFree(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

// Connect starts the WebSocket server on the first available port.
func (g *GodotConnection) Connect() error {
	g.mu.Lock()
	if g.started {
		g.mu.Unlock()
		return nil
	}
	g.mu.Unlock()

	chosenPort := g.port

	if g.fixedPort {
		if !isPortFree(g.port) {
			fmt.Fprintf(os.Stderr, "[MCP] Warning: Configured port %d is already in use.\n", g.port)
		}
	} else {
		for p := BasePort; p <= MaxPort; p++ {
			if isPortFree(p) {
				chosenPort = p
				break
			}
			if p == MaxPort {
				fmt.Fprintf(os.Stderr, "[MCP] All ports %d-%d are in use. Trying configured port %d anyway.\n", BasePort, MaxPort, g.port)
			}
		}
	}
	g.port = chosenPort

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := g.upgrader.Upgrade(w, r)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[MCP] WebSocket upgrade failed: %v\n", err)
			return
		}
		g.handleConnection(conn)
	})

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", g.port))
	if err != nil {
		return fmt.Errorf("listen on 127.0.0.1:%d: %w", g.port, err)
	}

	g.server = &http.Server{
		Addr:    fmt.Sprintf("127.0.0.1:%d", g.port),
		Handler: mux,
	}

	fmt.Fprintf(os.Stderr, "[MCP] WebSocket server listening on ws://127.0.0.1:%d\n", g.port)

	g.mu.Lock()
	g.started = true
	g.mu.Unlock()

	go func() {
		if err := g.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "[MCP] WebSocket server error: %v\n", err)
			g.mu.Lock()
			g.started = false
			g.mu.Unlock()
		}
	}()

	return nil
}

// Disconnect shuts down the server.
func (g *GodotConnection) Disconnect() {
	g.cancel()
	g.stopHeartbeat()

	g.mu.Lock()
	if g.client != nil {
		g.client.Close()
		g.client = nil
	}
	g.mu.Unlock()

	if g.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		g.server.Shutdown(ctx)
	}
	g.mu.Lock()
	g.started = false
	g.mu.Unlock()

	g.rejectAllPending(fmt.Errorf("server shut down"))
}

// IsConnected returns whether Godot is currently connected.
func (g *GodotConnection) IsConnected() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.client != nil
}

// GetPort returns the listening port.
func (g *GodotConnection) GetPort() int {
	return g.port
}

// SendCommand sends a JSON-RPC command to Godot and waits for the response.
func (g *GodotConnection) SendCommand(method string, params map[string]any) (any, error) {
	g.mu.RLock()
	client := g.client
	g.mu.RUnlock()

	if client == nil {
		return nil, fmt.Errorf("Godot editor is not connected. Make sure the Godot MCP Pro plugin is enabled and the editor is running")
	}

	id := generateID()
	req := JsonRpcRequest{
		JsonRpc: "2.0",
		Method:  method,
		Params:  params,
		ID:      id,
	}

	respChan := make(chan JsonRpcResponse, 1)
	g.mu.Lock()
	g.pending[id] = respChan
	g.mu.Unlock()

	defer func() {
		g.mu.Lock()
		delete(g.pending, id)
		g.mu.Unlock()
	}()

	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	client.SetWriteDeadline(time.Now().Add(CommandTimeout))
	if err := client.WriteMessage(1, data); err != nil {
		return nil, fmt.Errorf("send command: %w", err)
	}

	select {
	case resp := <-respChan:
		if resp.Error != nil {
			msg := fmt.Sprintf("Godot error (%d): %s", resp.Error.Code, resp.Error.Message)
			if suggestion, ok := resp.Error.Data["suggestion"].(string); ok && suggestion != "" {
				msg += fmt.Sprintf("\nSuggestion: %s", suggestion)
			}
			return nil, fmt.Errorf("%s", msg)
		}
		return resp.Result, nil
	case <-time.After(CommandTimeout):
		return nil, fmt.Errorf("command '%s' timed out after %v", method, CommandTimeout)
	case <-g.ctx.Done():
		return nil, fmt.Errorf("connection closed")
	}
}

// handleConnection handles a new WebSocket connection from Godot.
func (g *GodotConnection) handleConnection(conn *WsConn) {
	fmt.Fprintf(os.Stderr, "[MCP] Godot editor connected\n")

	// Enable TCP keepalive
	if tcpConn, ok := conn.UnderlyingConn().(*net.TCPConn); ok {
		tcpConn.SetKeepAlive(true)
		tcpConn.SetKeepAlivePeriod(TCPKeepaliveDelay)
	}

	g.mu.Lock()
	if g.client != nil {
		g.client.Close()
	}
	g.client = conn
	g.lastPongAt = time.Now()
	g.mu.Unlock()

	g.startHeartbeat()

	defer func() {
		fmt.Fprintf(os.Stderr, "[MCP] Godot editor disconnected\n")
		g.mu.Lock()
		if g.client == conn {
			g.client = nil
			g.mu.Unlock()
			g.stopHeartbeat()
			g.rejectAllPending(fmt.Errorf("Godot disconnected"))
		} else {
			g.mu.Unlock()
		}
		conn.Close()
	}()

	for {
		select {
		case <-g.ctx.Done():
			return
		default:
		}

		conn.SetReadDeadline(time.Now().Add(HeartbeatTimeout + 10*time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			if err != nil && !strings.Contains(err.Error(), "closed") {
				fmt.Fprintf(os.Stderr, "[MCP] WebSocket read error: %v\n", err)
			}
			return
		}

		g.handleMessage(data)
	}
}

// handleMessage processes incoming WebSocket messages.
func (g *GodotConnection) handleMessage(data []byte) {
	var msg struct {
		Method string `json:"method"`
	}
	if err := json.Unmarshal(data, &msg); err == nil {
		if msg.Method == "pong" {
			g.mu.Lock()
			g.lastPongAt = time.Now()
			g.mu.Unlock()
			return
		}
		if msg.Method == "ping" {
			g.mu.RLock()
			client := g.client
			g.mu.RUnlock()
			if client != nil {
				pong := JsonRpcRequest{JsonRpc: "2.0", Method: "pong", Params: map[string]any{}, ID: ""}
				b, _ := json.Marshal(pong)
				client.WriteMessage(1, b)
			}
			g.mu.Lock()
			g.lastPongAt = time.Now()
			g.mu.Unlock()
			return
		}
	}

	var resp JsonRpcResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		fmt.Fprintf(os.Stderr, "[MCP] Failed to parse message from Godot: %s\n", string(data))
		return
	}

	g.mu.Lock()
	ch, ok := g.pending[resp.ID]
	g.mu.Unlock()
	if ok {
		select {
		case ch <- resp:
		default:
		}
	}
}

// startHeartbeat begins sending periodic pings.
func (g *GodotConnection) startHeartbeat() {
	g.stopHeartbeat()
	g.heartbeatTimer = time.AfterFunc(HeartbeatInterval, func() {
		g.mu.Lock()
		lastPong := g.lastPongAt
		client := g.client
		g.mu.Unlock()

		if client == nil {
			return
		}

		if time.Since(lastPong) > HeartbeatTimeout {
			fmt.Fprintf(os.Stderr, "[MCP] Heartbeat timeout (no pong for %v) — terminating dead connection\n", HeartbeatTimeout)
			g.mu.Lock()
			g.client = nil
			g.mu.Unlock()
			client.Close()
			g.rejectAllPending(fmt.Errorf("heartbeat timeout — Godot connection lost"))
			return
		}

		ping := JsonRpcRequest{JsonRpc: "2.0", Method: "ping", Params: map[string]any{}, ID: ""}
		b, _ := json.Marshal(ping)
		client.SetWriteDeadline(time.Now().Add(CommandTimeout))
		client.WriteMessage(1, b)

		g.startHeartbeat()
	})
}

// stopHeartbeat stops the heartbeat timer.
func (g *GodotConnection) stopHeartbeat() {
	if g.heartbeatTimer != nil {
		g.heartbeatTimer.Stop()
		g.heartbeatTimer = nil
	}
}

// rejectAllPending rejects all pending requests with the given error.
func (g *GodotConnection) rejectAllPending(err error) {
	g.mu.Lock()
	pending := make(map[string]chan JsonRpcResponse, len(g.pending))
	for k, v := range g.pending {
		pending[k] = v
	}
	g.pending = make(map[string]chan JsonRpcResponse)
	g.mu.Unlock()

	for _, ch := range pending {
		select {
		case ch <- JsonRpcResponse{Error: &JsonRpcError{Code: -32603, Message: err.Error()}}:
		default:
		}
	}
}

func generateID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), time.Now().UnixMicro())
}
