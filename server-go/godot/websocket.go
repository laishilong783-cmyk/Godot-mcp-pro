package godot

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const websocketGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// WsConn is a minimal WebSocket connection for text messages only.
type WsConn struct {
	conn   net.Conn
	reader *bufio.Reader
	mu     sync.Mutex
	closed bool
}

// Upgrade hijacks an HTTP connection into a WebSocket.
func Upgrade(w http.ResponseWriter, r *http.Request) (*WsConn, error) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		return nil, errors.New("missing Sec-WebSocket-Key")
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("hijacking not supported")
	}

	conn, bufrw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}

	accept := computeAccept(key)
	resp := fmt.Sprintf("HTTP/1.1 101 Switching Protocols\r\n"+
		"Upgrade: websocket\r\n"+
		"Connection: Upgrade\r\n"+
		"Sec-WebSocket-Accept: %s\r\n\r\n", accept)
	if _, err := conn.Write([]byte(resp)); err != nil {
		conn.Close()
		return nil, err
	}

	return &WsConn{conn: conn, reader: bufrw.Reader}, nil
}

func computeAccept(key string) string {
	h := sha1.New()
	h.Write([]byte(key + websocketGUID))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// ReadMessage reads a single text message, handling continuation frames.
func (c *WsConn) ReadMessage() (int, []byte, error) {
	var payload []byte
	for {
		frame, err := c.readFrame()
		if err != nil {
			return 0, nil, err
		}
		if frame.opcode == 0x8 { // close
			return 8, nil, errors.New("connection closed")
		}
		if frame.opcode == 0x9 { // ping
			c.writePong(frame.payload)
			continue
		}
		if frame.opcode == 0xA { // pong
			continue
		}
		if frame.opcode == 0x1 || frame.opcode == 0x0 { // text or continuation
			payload = append(payload, frame.payload...)
			if frame.fin {
				return 1, payload, nil
			}
			continue
		}
		// ignore other opcodes
	}
}

// WriteMessage writes a text message.
func (c *WsConn) WriteMessage(messageType int, data []byte) error {
	if messageType != 1 {
		return errors.New("only text messages supported")
	}
	return c.writeFrame(0x1, data)
}

// Close closes the connection.
func (c *WsConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	// Send close frame
	c.writeFrame(0x8, []byte{})
	return c.conn.Close()
}

// SetReadDeadline sets the read deadline.
func (c *WsConn) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

// SetWriteDeadline sets the write deadline.
func (c *WsConn) SetWriteDeadline(t time.Time) error {
	return c.conn.SetWriteDeadline(t)
}

// UnderlyingConn returns the underlying TCP connection.
func (c *WsConn) UnderlyingConn() net.Conn {
	return c.conn
}

// wsFrame represents a parsed WebSocket frame.
type wsFrame struct {
	opcode  byte
	fin     bool
	payload []byte
}

func (c *WsConn) readFrame() (*wsFrame, error) {
	// Read first byte
	b1, err := c.reader.ReadByte()
	if err != nil {
		return nil, err
	}
	opcode := b1 & 0x0F
	fin := (b1 & 0x80) != 0

	// Read second byte
	b2, err := c.reader.ReadByte()
	if err != nil {
		return nil, err
	}
	masked := (b2 & 0x80) != 0
	payloadLen := int(b2 & 0x7F)

	if payloadLen == 126 {
		var extended uint16
		if err := binaryRead(c.reader, &extended); err != nil {
			return nil, err
		}
		payloadLen = int(extended)
	} else if payloadLen == 127 {
		var extended uint64
		if err := binaryRead(c.reader, &extended); err != nil {
			return nil, err
		}
		payloadLen = int(extended)
	}

	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(c.reader, maskKey[:]); err != nil {
			return nil, err
		}
	}

	payload := make([]byte, payloadLen)
	if _, err := io.ReadFull(c.reader, payload); err != nil {
		return nil, err
	}

	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}

	return &wsFrame{opcode: opcode, fin: fin, payload: payload}, nil
}

func (c *WsConn) writeFrame(opcode byte, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("connection closed")
	}

	var buf []byte
	buf = append(buf, 0x80|opcode) // FIN=1

	length := len(payload)
	if length <= 125 {
		buf = append(buf, byte(length))
	} else if length <= 65535 {
		buf = append(buf, 126)
		buf = append(buf, byte(length>>8), byte(length))
	} else {
		buf = append(buf, 127)
		for i := 7; i >= 0; i-- {
			buf = append(buf, byte(length>>(i*8)))
		}
	}

	buf = append(buf, payload...)
	_, err := c.conn.Write(buf)
	return err
}

func (c *WsConn) writePong(payload []byte) error {
	return c.writeFrame(0xA, payload)
}

func binaryRead(r *bufio.Reader, v any) error {
	// Minimal binary read for uint16/uint64 big-endian
	switch val := v.(type) {
	case *uint16:
		b := make([]byte, 2)
		if _, err := io.ReadFull(r, b); err != nil {
			return err
		}
		*val = uint16(b[0])<<8 | uint16(b[1])
	case *uint64:
		b := make([]byte, 8)
		if _, err := io.ReadFull(r, b); err != nil {
			return err
		}
		for i := 0; i < 8; i++ {
			*val = *val<<8 | uint64(b[i])
		}
	}
	return nil
}

// Simple HTTP upgrader for WebSocket.
type Upgrader struct {
	CheckOrigin func(r *http.Request) bool
}

// Upgrade upgrades the HTTP connection.
func (u *Upgrader) Upgrade(w http.ResponseWriter, r *http.Request) (*WsConn, error) {
	if u.CheckOrigin != nil && !u.CheckOrigin(r) {
		return nil, errors.New("origin not allowed")
	}
	return Upgrade(w, r)
}

// IsWebSocketRequest checks if a request is a WebSocket upgrade.
func IsWebSocketRequest(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket") &&
		strings.Contains(strings.ToLower(r.Header.Get("Connection")), "upgrade")
}
