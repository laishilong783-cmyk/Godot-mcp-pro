package godot

import (
	"bufio"
	"net"
	"testing"
	"time"
)

// writeRawFrame writes a raw WebSocket frame to the connection.
func writeRawFrame(conn net.Conn, fin bool, opcode byte, payload []byte) error {
	var buf []byte
	b1 := opcode
	if fin {
		b1 |= 0x80
	}
	buf = append(buf, b1)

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
	_, err := conn.Write(buf)
	return err
}

func TestWriteReadRoundTrip(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	ws := &WsConn{conn: serverConn, reader: bufio.NewReader(serverConn)}

	go func() {
		// Server writes a text message
		if err := ws.WriteMessage(1, []byte("hello")); err != nil {
			t.Errorf("write failed: %v", err)
		}
	}()

	// Client reads the raw frame and verifies
	buf := make([]byte, 128)
	n, err := clientConn.Read(buf)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if n < 3 {
		t.Fatalf("expected at least 3 bytes, got %d", n)
	}
	if buf[0] != 0x81|0x01 { // FIN=1, opcode=text
		t.Errorf("expected text frame, got 0x%02x", buf[0])
	}
	payloadLen := int(buf[1] & 0x7F)
	if payloadLen != 5 {
		t.Errorf("expected payload len 5, got %d", payloadLen)
	}
	if string(buf[2:2+payloadLen]) != "hello" {
		t.Errorf("expected hello, got %s", string(buf[2:2+payloadLen]))
	}
}

func TestReadMessageSingleFrame(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	ws := &WsConn{conn: serverConn, reader: bufio.NewReader(serverConn)}

	go func() {
		if err := writeRawFrame(clientConn, true, 0x1, []byte("single")); err != nil {
			t.Errorf("write frame failed: %v", err)
		}
	}()

	mt, data, err := ws.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}
	if mt != 1 {
		t.Errorf("expected message type 1, got %d", mt)
	}
	if string(data) != "single" {
		t.Errorf("expected single, got %s", string(data))
	}
}

func TestContinuationFrames(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	ws := &WsConn{conn: serverConn, reader: bufio.NewReader(serverConn)}

	go func() {
		// Frame 1: FIN=0, opcode=text, payload="Hello "
		if err := writeRawFrame(clientConn, false, 0x1, []byte("Hello ")); err != nil {
			t.Errorf("write frame 1 failed: %v", err)
		}
		// Frame 2: FIN=0, opcode=continuation, payload="World"
		if err := writeRawFrame(clientConn, false, 0x0, []byte("World")); err != nil {
			t.Errorf("write frame 2 failed: %v", err)
		}
		// Frame 3: FIN=1, opcode=continuation, payload="!"
		if err := writeRawFrame(clientConn, true, 0x0, []byte("!")); err != nil {
			t.Errorf("write frame 3 failed: %v", err)
		}
	}()

	mt, data, err := ws.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}
	if mt != 1 {
		t.Errorf("expected message type 1, got %d", mt)
	}
	if string(data) != "Hello World!" {
		t.Errorf("expected Hello World!, got %s", string(data))
	}
}

func TestPingPong(t *testing.T) {
	// Use TCP to avoid net.Pipe deadlock
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen failed: %v", err)
	}
	defer ln.Close()

	serverReady := make(chan *WsConn, 1)
	go func() {
		conn, _ := ln.Accept()
		ws := &WsConn{conn: conn, reader: bufio.NewReader(conn)}
		serverReady <- ws
	}()

	clientConn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer clientConn.Close()

	ws := <-serverReady

	go func() {
		if err := writeRawFrame(clientConn, true, 0x9, []byte("pingdata")); err != nil {
			t.Errorf("write ping failed: %v", err)
		}
		if err := writeRawFrame(clientConn, true, 0x1, []byte("after-ping")); err != nil {
			t.Errorf("write text failed: %v", err)
		}
	}()

	mt, data, err := ws.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}
	if mt != 1 {
		t.Errorf("expected message type 1, got %d", mt)
	}
	if string(data) != "after-ping" {
		t.Errorf("expected after-ping, got %s", string(data))
	}

	// Verify pong was sent back
	buf := make([]byte, 128)
	clientConn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	n, err := clientConn.Read(buf)
	if err != nil {
		t.Fatalf("expected pong frame, got error: %v", err)
	}
	if n < 2 {
		t.Fatalf("expected at least 2 bytes, got %d", n)
	}
	opcode := buf[0] & 0x0F
	if opcode != 0xA {
		t.Errorf("expected pong opcode 0xA, got 0x%x", opcode)
	}
}

func TestCloseFrame(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	ws := &WsConn{conn: serverConn, reader: bufio.NewReader(serverConn)}

	go func() {
		if err := writeRawFrame(clientConn, true, 0x8, []byte{}); err != nil {
			t.Errorf("write close failed: %v", err)
		}
	}()

	mt, _, err := ws.ReadMessage()
	if err == nil {
		t.Fatal("expected error for close frame")
	}
	if mt != 8 {
		t.Errorf("expected message type 8 (close), got %d", mt)
	}
}

func TestLargeMessage(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	ws := &WsConn{conn: serverConn, reader: bufio.NewReader(serverConn)}

	// Create a payload larger than 125 bytes (triggers extended length field)
	largePayload := make([]byte, 1000)
	for i := range largePayload {
		largePayload[i] = byte('a' + (i % 26))
	}

	go func() {
		if err := writeRawFrame(clientConn, true, 0x1, largePayload); err != nil {
			t.Errorf("write large frame failed: %v", err)
		}
	}()

	mt, data, err := ws.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}
	if mt != 1 {
		t.Errorf("expected message type 1, got %d", mt)
	}
	if len(data) != len(largePayload) {
		t.Errorf("expected %d bytes, got %d", len(largePayload), len(data))
	}
	for i := range largePayload {
		if data[i] != largePayload[i] {
			t.Errorf("byte mismatch at %d: expected %d, got %d", i, largePayload[i], data[i])
			break
		}
	}
}
