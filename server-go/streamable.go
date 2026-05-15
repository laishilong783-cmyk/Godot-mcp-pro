package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/godot-mcp-pro/server/mcp"
)

const (
	sessionHeader      = "Mcp-Session-Id"
	sessionExpiry      = 30 * time.Minute
	sessionCleanupInterval = 5 * time.Minute
	sseKeepAliveInterval   = 15 * time.Second
)

// streamableTransport implements the MCP Streamable HTTP transport.
type streamableTransport struct {
	mcpServer *mcp.Server
	sessions  map[string]*session
	mu        sync.RWMutex
}

type session struct {
	id        string
	events    chan []byte
	createdAt time.Time
	lastUsed  time.Time
}

func newStreamableTransport(mcpServer *mcp.Server) *streamableTransport {
	t := &streamableTransport{
		mcpServer: mcpServer,
		sessions:  make(map[string]*session),
	}
	go t.cleanupLoop()
	return t
}

func (t *streamableTransport) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		t.handlePost(w, r)
	case http.MethodGet:
		t.handleGet(w, r)
	case http.MethodDelete:
		t.handleDelete(w, r)
	default:
		w.Header().Set("Allow", "POST, GET, DELETE")
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

// handlePost processes JSON-RPC requests via HTTP POST.
func (t *streamableTransport) handlePost(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	sessionID := r.Header.Get(sessionHeader)
	if sessionID != "" {
		t.touchSession(sessionID)
	}

	respData, ok := t.mcpServer.HandleJSON(body)
	if !ok {
		// Notification (e.g. initialized) — no response body per MCP spec
		if sessionID != "" {
			w.Header().Set(sessionHeader, sessionID)
		}
		w.WriteHeader(http.StatusAccepted)
		return
	}

	// Client wants SSE streaming response
	if strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
		t.writeSSE(w, r, respData, sessionID)
		return
	}

	// Standard JSON response
	w.Header().Set("Content-Type", "application/json")
	if sessionID != "" {
		w.Header().Set(sessionHeader, sessionID)
	}
	w.Write(respData)
}

// writeSSE sends the response as an SSE event, then keeps the connection open
// for future server-to-client notifications.
func (t *streamableTransport) writeSSE(w http.ResponseWriter, r *http.Request, data []byte, sessionID string) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	if sessionID == "" {
		sessionID = t.createSession()
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set(sessionHeader, sessionID)
	w.WriteHeader(http.StatusOK)

	// Send the initial response as an SSE event
	fmt.Fprintf(w, "event: message\ndata: %s\n\n", data)
	flusher.Flush()

	// Keep connection open for future notifications
	sess := t.getSession(sessionID)
	if sess == nil {
		return
	}

	ticker := time.NewTicker(sseKeepAliveInterval)
	defer ticker.Stop()

	for {
		select {
		case evt, ok := <-sess.events:
			if !ok {
				return
			}
			fmt.Fprintf(w, "event: message\ndata: %s\n\n", evt)
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprint(w, ":ok\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// handleGet establishes an SSE connection for server-to-client notifications.
func (t *streamableTransport) handleGet(w http.ResponseWriter, r *http.Request) {
	if !strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
		http.Error(w, "Accept: text/event-stream required", http.StatusBadRequest)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	sessionID := r.Header.Get(sessionHeader)
	if sessionID == "" || t.getSession(sessionID) == nil {
		sessionID = t.createSession()
	}
	t.touchSession(sessionID)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set(sessionHeader, sessionID)
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	sess := t.getSession(sessionID)
	if sess == nil {
		return
	}

	ticker := time.NewTicker(sseKeepAliveInterval)
	defer ticker.Stop()

	for {
		select {
		case evt, ok := <-sess.events:
			if !ok {
				return
			}
			fmt.Fprintf(w, "event: message\ndata: %s\n\n", evt)
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprint(w, ":ok\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// handleDelete terminates a session.
func (t *streamableTransport) handleDelete(w http.ResponseWriter, r *http.Request) {
	sessionID := r.Header.Get(sessionHeader)
	if sessionID == "" {
		http.Error(w, "Mcp-Session-Id header required", http.StatusBadRequest)
		return
	}
	t.deleteSession(sessionID)
	w.WriteHeader(http.StatusOK)
}

// --- session management ---

func (t *streamableTransport) createSession() string {
	id := generateSessionID()
	t.mu.Lock()
	t.sessions[id] = &session{
		id:        id,
		events:    make(chan []byte, 16),
		createdAt: time.Now(),
		lastUsed:  time.Now(),
	}
	t.mu.Unlock()
	return id
}

func (t *streamableTransport) getSession(id string) *session {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.sessions[id]
}

func (t *streamableTransport) touchSession(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if s := t.sessions[id]; s != nil {
		s.lastUsed = time.Now()
	}
}

func (t *streamableTransport) deleteSession(id string) {
	t.mu.Lock()
	s := t.sessions[id]
	delete(t.sessions, id)
	t.mu.Unlock()
	if s != nil {
		close(s.events)
	}
}

func (t *streamableTransport) cleanupLoop() {
	ticker := time.NewTicker(sessionCleanupInterval)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		t.mu.Lock()
		for id, s := range t.sessions {
			if now.Sub(s.lastUsed) > sessionExpiry {
				close(s.events)
				delete(t.sessions, id)
			}
		}
		t.mu.Unlock()
	}
}

func generateSessionID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// SendEvent sends an event to a specific session's SSE stream.
// Used by external code to push notifications to HTTP clients.
func (t *streamableTransport) SendEvent(sessionID string, data []byte) bool {
	t.mu.RLock()
	s := t.sessions[sessionID]
	t.mu.RUnlock()
	if s == nil {
		return false
	}
	select {
	case s.events <- data:
		return true
	default:
		return false
	}
}

// SendEventToAll sends an event to all active sessions.
func (t *streamableTransport) SendEventToAll(data []byte) {
	t.mu.RLock()
	ids := make([]string, 0, len(t.sessions))
	for id := range t.sessions {
		ids = append(ids, id)
	}
	t.mu.RUnlock()
	for _, id := range ids {
		t.SendEvent(id, data)
	}
}

// marshalJSON helper for the transport layer.
func marshalJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
