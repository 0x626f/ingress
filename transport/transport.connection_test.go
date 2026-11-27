package transport

import (
	"testing"
)

func TestNewRPCConnection_HTTP(t *testing.T) {
	conn, err := NewRPCConnection(ConnectionParams{Resource: "http://localhost:8545"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := conn.(*HttpConnection); !ok {
		t.Fatalf("expected *HttpConnection, got %T", conn)
	}
	if conn.Kind() != HTTP {
		t.Errorf("expected HTTP kind, got %v", conn.Kind())
	}
	if conn.Resource() != "http://localhost:8545" {
		t.Errorf("unexpected resource: %s", conn.Resource())
	}
}

func TestNewRPCConnection_HTTPS(t *testing.T) {
	conn, err := NewRPCConnection(ConnectionParams{Resource: "https://rpc.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := conn.(*HttpConnection); !ok {
		t.Fatalf("expected *HttpConnection, got %T", conn)
	}
	if conn.Kind() != HTTP {
		t.Errorf("expected HTTP kind, got %v", conn.Kind())
	}
}

func TestNewRPCConnection_WS(t *testing.T) {
	conn, err := NewRPCConnection(ConnectionParams{Resource: "ws://localhost:8546"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := conn.(*WsConnection); !ok {
		t.Fatalf("expected *WsConnection, got %T", conn)
	}
	if conn.Kind() != WS {
		t.Errorf("expected WS kind, got %v", conn.Kind())
	}
}

func TestNewRPCConnection_WSS(t *testing.T) {
	conn, err := NewRPCConnection(ConnectionParams{Resource: "wss://rpc.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if conn.Kind() != WS {
		t.Errorf("expected WS kind, got %v", conn.Kind())
	}
}

func TestNewRPCConnection_UnsupportedScheme(t *testing.T) {
	if _, err := NewRPCConnection(ConnectionParams{Resource: "ftp://bad"}); err == nil {
		t.Error("expected error for unsupported scheme")
	}
}

func TestNewRPCConnection_WS_DefaultBufferSize(t *testing.T) {
	conn, err := NewRPCConnection(ConnectionParams{Resource: "ws://localhost:8546"})
	if err != nil {
		t.Fatal(err)
	}
	if cap(conn.Stream()) != 64 {
		t.Errorf("expected default stream capacity 64, got %d", cap(conn.Stream()))
	}
}

func TestNewRPCConnection_WS_CustomBufferSize(t *testing.T) {
	conn, err := NewRPCConnection(ConnectionParams{Resource: "ws://localhost:8546", StreamSize: 128})
	if err != nil {
		t.Fatal(err)
	}
	if cap(conn.Stream()) != 128 {
		t.Errorf("expected stream capacity 128, got %d", cap(conn.Stream()))
	}
}
