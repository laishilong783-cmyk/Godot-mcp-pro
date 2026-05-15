package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/godot-mcp-pro/server/mcp"
)

func TestStreamablePostJSON(t *testing.T) {
	server := mcp.NewServer("test", "1.0.0", "instructions")
	tr := newStreamableTransport(server)

	reqBody := `{"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{}},"id":1}`
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	tr.ServeHTTP(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if result["jsonrpc"] != "2.0" {
		t.Errorf("expected jsonrpc 2.0, got %v", result["jsonrpc"])
	}
}

func TestStreamablePostNotification(t *testing.T) {
	server := mcp.NewServer("test", "1.0.0", "instructions")
	tr := newStreamableTransport(server)

	reqBody := `{"jsonrpc":"2.0","method":"initialized"}`
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(reqBody))
	w := httptest.NewRecorder()

	tr.ServeHTTP(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if len(body) != 0 {
		t.Errorf("expected empty body for notification, got %s", string(body))
	}
}

func TestStreamablePostSSE(t *testing.T) {
	server := mcp.NewServer("test", "1.0.0", "instructions")
	tr := newStreamableTransport(server)

	reqBody := `{"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{}},"id":1}`
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	w := httptest.NewRecorder()

	// Use a context with timeout so the SSE loop doesn't run forever
	ctx, cancel := context.WithTimeout(req.Context(), 200*time.Millisecond)
	defer cancel()
	req = req.WithContext(ctx)

	tr.ServeHTTP(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("expected text/event-stream, got %s", ct)
	}
	sessionID := resp.Header.Get("Mcp-Session-Id")
	if sessionID == "" {
		t.Error("expected Mcp-Session-Id header")
	}

	body, _ := io.ReadAll(resp.Body)
	if !bytes.Contains(body, []byte("event: message")) {
		t.Errorf("expected SSE event format, got %s", string(body))
	}
}

func TestStreamableGetSSE(t *testing.T) {
	server := mcp.NewServer("test", "1.0.0", "instructions")
	tr := newStreamableTransport(server)

	req := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	req.Header.Set("Accept", "text/event-stream")
	w := httptest.NewRecorder()

	ctx, cancel := context.WithTimeout(req.Context(), 200*time.Millisecond)
	defer cancel()
	req = req.WithContext(ctx)

	tr.ServeHTTP(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("expected text/event-stream, got %s", ct)
	}
	sessionID := resp.Header.Get("Mcp-Session-Id")
	if sessionID == "" {
		t.Error("expected Mcp-Session-Id header")
	}
}

func TestStreamableDelete(t *testing.T) {
	server := mcp.NewServer("test", "1.0.0", "instructions")
	tr := newStreamableTransport(server)

	// Create a session first via GET
	req := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	req.Header.Set("Accept", "text/event-stream")
	w := httptest.NewRecorder()
	ctx, cancel := context.WithTimeout(req.Context(), 50*time.Millisecond)
	req = req.WithContext(ctx)
	tr.ServeHTTP(w, req)
	cancel()

	sessionID := w.Result().Header.Get("Mcp-Session-Id")
	if sessionID == "" {
		t.Fatal("failed to create session")
	}

	// Delete it
	delReq := httptest.NewRequest(http.MethodDelete, "/mcp", nil)
	delReq.Header.Set("Mcp-Session-Id", sessionID)
	delW := httptest.NewRecorder()
	tr.ServeHTTP(delW, delReq)

	if delW.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete, got %d", delW.Code)
	}

	// Verify session is gone by trying to send an event
	if tr.SendEvent(sessionID, []byte("test")) {
		t.Error("expected SendEvent to fail after deletion")
	}
}

func TestStreamableSessionReuse(t *testing.T) {
	server := mcp.NewServer("test", "1.0.0", "instructions")
	tr := newStreamableTransport(server)

	// Create session via GET
	req := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	req.Header.Set("Accept", "text/event-stream")
	w := httptest.NewRecorder()
	ctx, cancel := context.WithTimeout(req.Context(), 50*time.Millisecond)
	req = req.WithContext(ctx)
	tr.ServeHTTP(w, req)
	cancel()

	sessionID := w.Result().Header.Get("Mcp-Session-Id")

	// Send a POST with the same session ID
	reqBody := `{"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{}},"id":1}`
	postReq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(reqBody))
	postReq.Header.Set("Mcp-Session-Id", sessionID)
	postW := httptest.NewRecorder()
	tr.ServeHTTP(postW, postReq)

	resp := postW.Result()
	if resp.Header.Get("Mcp-Session-Id") != sessionID {
		t.Error("expected same session ID in response")
	}
}

func TestStreamableSendEvent(t *testing.T) {
	server := mcp.NewServer("test", "1.0.0", "instructions")
	tr := newStreamableTransport(server)

	// Create session
	req := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	req.Header.Set("Accept", "text/event-stream")
	w := httptest.NewRecorder()

	// Use a buffered channel to collect output
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		ctx, cancel := context.WithTimeout(req.Context(), 300*time.Millisecond)
		defer cancel()
		req = req.WithContext(ctx)
		tr.ServeHTTP(&flushingRecorder{r: w, buf: &buf}, req)
	}()

	// Wait a bit for the session to be created, then send an event
	time.Sleep(50 * time.Millisecond)
	sessionID := w.Header().Get("Mcp-Session-Id")
	if sessionID == "" {
		t.Fatal("failed to create session")
	}

	tr.SendEvent(sessionID, []byte(`{"test":"event"}`))

	<-done
	output := buf.String()
	if !strings.Contains(output, `{"test":"event"}`) {
		t.Errorf("expected event data in SSE output, got: %s", output)
	}
}

// flushingRecorder wraps httptest.ResponseRecorder to implement http.Flusher.
type flushingRecorder struct {
	r   *httptest.ResponseRecorder
	buf *bytes.Buffer
}

func (f *flushingRecorder) Header() http.Header { return f.r.Header() }
func (f *flushingRecorder) Write(b []byte) (int, error) {
	f.buf.Write(b)
	return f.r.Write(b)
}
func (f *flushingRecorder) WriteHeader(code int) { f.r.WriteHeader(code) }
func (f *flushingRecorder) Flush() {
	f.buf.Write(f.r.Body.Bytes())
}
