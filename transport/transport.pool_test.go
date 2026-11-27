package transport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gobwas/ws"
)

func TestConnectionManager_Send_FirstSucceeds(t *testing.T) {
	mgr := &ConnectionManager{}
	mgr.AddConnection(&stubConn{response: []byte("first")})
	mgr.AddConnection(&stubConn{response: []byte("second")})

	result, _, _, err := mgr.Send(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "first" {
		t.Errorf("expected 'first', got %q", result)
	}
}

func TestConnectionManager_Send_FirstFails_FallsBackToSecond(t *testing.T) {
	mgr := &ConnectionManager{}
	mgr.AddConnection(&stubConn{err: errors.New("fail")})
	mgr.AddConnection(&stubConn{response: []byte("fallback")})

	result, _, _, err := mgr.Send(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "fallback" {
		t.Errorf("expected 'fallback', got %q", result)
	}
}

func TestConnectionManager_Send_AllFail_ReturnsError(t *testing.T) {
	mgr := &ConnectionManager{}
	mgr.AddConnection(&stubConn{err: errors.New("err1")})
	mgr.AddConnection(&stubConn{err: errors.New("err2")})

	if _, _, _, err := mgr.Send(context.Background(), nil); err == nil {
		t.Error("expected error when all connections fail")
	}
}

func TestConnectionManager_AddConnection_Chaining(t *testing.T) {
	mgr := (&ConnectionManager{}).
		AddConnection(&stubConn{}).
		AddConnection(&stubConn{})
	if len(mgr.connections) != 2 {
		t.Errorf("expected 2 connections, got %d", len(mgr.connections))
	}
}

func TestConnectionManager_MultipleWS_FallbackOnSendError(t *testing.T) {
	// srv1 accepts connection but immediately closes — subsequent writes fail.
	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, _, _, err := ws.UpgradeHTTP(r, w)
		if err != nil {
			return
		}
		conn.Close() // close immediately after upgrade
	}))
	defer srv1.Close()

	srv2 := newEchoServer(t)
	defer srv2.Close()

	conn1, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv1.URL)})
	conn2, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv2.URL)})

	// Trigger conn1 to connect (and discover the broken socket) before the manager test.
	stream1 := conn1.Stream()
	conn1.Send(context.Background(), []byte(`{}`))
	select {
	case _, open := <-stream1:
		if open {
			t.Fatal("expected disconnected connection stream to close")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for disconnected connection")
	}

	mgr := &ConnectionManager{}
	mgr.AddConnection(conn1)
	mgr.AddConnection(conn2)

	_, stream, _, err := mgr.Send(context.Background(), []byte(`{"id":1}`))
	if err != nil {
		t.Fatalf("expected fallback to succeed, got: %v", err)
	}
	if stream != conn2.Stream() {
		t.Error("expected manager to have fallen back to conn2's stream")
	}
}
