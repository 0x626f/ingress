package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
)

func TestWsConnection_Send_WritesPayload(t *testing.T) {
	received := make(chan []byte, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, _, _, err := ws.UpgradeHTTP(r, w)
		if err != nil {
			return
		}
		defer conn.Close()
		msg, _, _ := wsutil.ReadClientData(conn)
		received <- msg
	}))
	defer srv.Close()

	conn, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv.URL)})
	if _, err := conn.Send(context.Background(), []byte(`{"id":1,"method":"test"}`)); err != nil {
		t.Fatal(err)
	}

	select {
	case msg := <-received:
		if string(msg) != `{"id":1,"method":"test"}` {
			t.Errorf("server received unexpected payload: %s", msg)
		}
	case <-time.After(time.Second):
		t.Error("timeout waiting for server to receive payload")
	}
}

func TestWsConnection_Send_ReturnsNilBytes(t *testing.T) {
	srv := newEchoServer(t)
	defer srv.Close()

	conn, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv.URL)})
	result, err := conn.Send(context.Background(), []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Errorf("expected nil result bytes from async send, got %v", result)
	}
}

func TestWsConnection_Send_ConnectError(t *testing.T) {
	conn, _ := NewRPCConnection(ConnectionParams{Resource: "ws://127.0.0.1:1"})
	if _, err := conn.Send(context.Background(), []byte(`{}`)); err == nil {
		t.Error("expected error when connecting to unreachable endpoint")
	}
}

func TestWsConnection_Send_ConcurrentSafe(t *testing.T) {
	srv := newEchoServer(t)
	defer srv.Close()

	conn, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv.URL)})

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			conn.Send(context.Background(), []byte(`{"id":1}`))
		})
	}
	wg.Wait()
}

func TestWsConnection_Stream_AvailableBeforeConnect(t *testing.T) {
	conn, err := NewRPCConnection(ConnectionParams{Resource: "ws://localhost:8546"})
	if err != nil {
		t.Fatal(err)
	}
	if conn.Stream() == nil {
		t.Error("expected non-nil stream channel immediately after construction")
	}
}

func TestWsConnection_Stream_ReceivesServerEvents(t *testing.T) {
	payload := []byte(`{"id":1,"result":"0x1"}`)
	srv := newPushServer(t, [][]byte{payload})
	defer srv.Close()

	conn, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv.URL)})

	// Obtain stream before Send so we hold the channel for this connection cycle
	// before the server closes and close nulls connection.events.
	stream := conn.Stream()
	conn.Send(context.Background(), []byte(`{}`))

	data, ok := mustRecv(t, stream, time.Second)
	if !ok {
		return
	}
	if string(data) != string(payload) {
		t.Errorf("expected %q, got %q", payload, data)
	}
}

func TestWsConnection_Stream_ClosedOnServerDisconnect(t *testing.T) {
	srv := newPushServer(t, nil) // upgrades then immediately closes
	defer srv.Close()

	conn, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv.URL)})

	// Obtain stream before Send — same reasoning as above.
	stream := conn.Stream()
	conn.Send(context.Background(), []byte(`{}`))

	// Drain any buffered events; the channel must eventually close.
	deadline := time.After(time.Second)
	for {
		select {
		case _, ok := <-stream:
			if !ok {
				return // closed as expected
			}
		case <-deadline:
			t.Error("timeout waiting for stream to close after server disconnect")
			return
		}
	}
}

func TestWsConnection_Stream_DropsOldListenersOnReconnect(t *testing.T) {
	srv := newEchoServer(t)
	defer srv.Close()

	conn, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv.URL)})

	// First connection cycle.
	conn.Send(context.Background(), []byte(`{}`))
	first := conn.Stream()

	// Force disconnect — old channel must close to signal previous listeners.
	// The echo of the first Send may still be buffered ahead of the close.
	conn.(*WsConnection).close()

	deadline := time.After(time.Second)
	for closed := false; !closed; {
		select {
		case _, ok := <-first:
			closed = !ok
		case <-deadline:
			t.Fatal("timeout waiting for first stream to close")
		}
	}

	// Reconnect and verify a distinct fresh channel is returned.
	conn.Send(context.Background(), []byte(`{}`))
	second := conn.Stream()

	if second == first {
		t.Error("expected a new stream channel after reconnect")
	}
	if second == nil {
		t.Error("expected non-nil stream after reconnect")
	}
}

func TestWsConnection_CloseConn_Idempotent(t *testing.T) {
	srv := newEchoServer(t)
	defer srv.Close()

	conn := &WsConnection{
		BaseConnection: BaseConnection{resource: wsURL(srv.URL), kind: WS, keepAlivePeriod: time.Minute},
		events:         make(chan Message, 64),
		eventsSize:     64,
	}
	if err := conn.connect(context.Background()); err != nil {
		t.Fatal(err)
	}

	// Must not panic on double close.
	conn.close()
	conn.close()
}

func TestWsConnection_CloseConn_ClosesStream(t *testing.T) {
	srv := newEchoServer(t)
	defer srv.Close()

	conn := &WsConnection{
		BaseConnection: BaseConnection{resource: wsURL(srv.URL), kind: WS, keepAlivePeriod: time.Minute},
		events:         make(chan Message, 64),
		eventsSize:     64,
	}
	if err := conn.connect(context.Background()); err != nil {
		t.Fatal(err)
	}

	stream := conn.Stream()
	conn.close()

	select {
	case _, ok := <-stream:
		if ok {
			t.Error("expected stream to be closed")
		}
	case <-time.After(time.Second):
		t.Error("timeout waiting for stream to close after close")
	}
}

func TestWsConnection_KeepAlive_SendsPingWhenIdle(t *testing.T) {
	var pings atomic.Int32
	srv := newPingCountServer(t, &pings)
	defer srv.Close()

	conn, _ := NewRPCConnection(ConnectionParams{
		Resource:        wsURL(srv.URL),
		KeepAlivePeriod: 30 * time.Millisecond,
	})
	conn.Send(context.Background(), []byte(`{}`)) // trigger connection

	// Wait for at least one ping.
	deadline := time.After(300 * time.Millisecond)
	for {
		if pings.Load() >= 1 {
			return
		}
		select {
		case <-deadline:
			t.Errorf("expected at least one ping when idle, got %d", pings.Load())
			return
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func TestWsConnection_KeepAlive_TimerResetsOnActivity(t *testing.T) {
	var pings atomic.Int32
	srv := newPingCountServer(t, &pings)
	defer srv.Close()

	period := 60 * time.Millisecond
	conn, _ := NewRPCConnection(ConnectionParams{
		Resource:        wsURL(srv.URL),
		KeepAlivePeriod: period,
	})
	conn.Send(context.Background(), []byte(`{}`)) // trigger connection

	// Keep sending within the period — timer should keep resetting so no ping fires.
	end := time.After(period * 3)
	tick := time.NewTicker(period / 4)
	defer tick.Stop()
	for {
		select {
		case <-end:
			if got := pings.Load(); got > 1 {
				t.Errorf("expected at most 1 ping with continuous activity, got %d", got)
			}
			return
		case <-tick.C:
			conn.Send(context.Background(), []byte(`{}`))
		}
	}
}

func TestWsConnection_KeepAlive_ApplicationLevelMessage(t *testing.T) {
	received := make(chan []byte, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, _, _, err := ws.UpgradeHTTP(r, w)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			msg, op, err := wsutil.ReadClientData(conn)
			if err != nil {
				return
			}
			if op == ws.OpText {
				select {
				case received <- msg:
				default:
				}
			}
		}
	}))
	defer srv.Close()

	keepAliveMsg := []byte(`{"jsonrpc":"2.0","id":99,"method":"eth_blockNumber","params":[]}`)
	conn, _ := NewRPCConnection(ConnectionParams{
		Resource:         wsURL(srv.URL),
		KeepAlivePeriod:  30 * time.Millisecond,
		KeepAliveMessage: func() []byte { return keepAliveMsg },
	})

	conn.Send(context.Background(), []byte(`{"id":1}`))
	<-received // consume the initial send

	select {
	case msg := <-received:
		if string(msg) != string(keepAliveMsg) {
			t.Errorf("expected keepalive message %q, got %q", keepAliveMsg, msg)
		}
	case <-time.After(300 * time.Millisecond):
		t.Error("timeout: no application-level keepalive sent while idle")
	}
}

func TestWsConnection_MultipleConnections_IndependentStreams(t *testing.T) {
	srv1 := newEchoServer(t)
	defer srv1.Close()
	srv2 := newEchoServer(t)
	defer srv2.Close()

	conn1, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv1.URL)})
	conn2, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv2.URL)})

	stream1 := conn1.Stream()
	stream2 := conn2.Stream()

	if stream1 == stream2 {
		t.Fatal("expected separate stream channels for independent connections")
	}

	// Send on conn1 only.
	conn1.Send(context.Background(), []byte(`{"id":1}`))

	select {
	case <-stream1:
		// echo from srv1 — expected
	case <-time.After(time.Second):
		t.Error("timeout waiting for echo on stream1")
	}

	// stream2 must remain silent.
	select {
	case msg := <-stream2:
		t.Errorf("unexpected message on stream2: %s", msg)
	case <-time.After(50 * time.Millisecond):
		// silence as expected
	}
}

func TestWsConnection_MultipleConnections_CloseOneDoesNotAffectOther(t *testing.T) {
	srv1 := newEchoServer(t)
	defer srv1.Close()
	srv2 := newEchoServer(t)
	defer srv2.Close()

	conn1, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv1.URL)})
	conn2, _ := NewRPCConnection(ConnectionParams{Resource: wsURL(srv2.URL)})

	conn1.Send(context.Background(), []byte(`{}`))
	conn2.Send(context.Background(), []byte(`{}`))

	stream1 := conn1.Stream()
	stream2 := conn2.Stream()

	// Drain echo frames.
	mustRecv(t, stream1, time.Second)
	mustRecv(t, stream2, time.Second)

	// Close conn1.
	conn1.(*WsConnection).close()

	select {
	case _, ok := <-stream1:
		if ok {
			t.Error("expected stream1 closed after conn1.close()")
		}
	case <-time.After(time.Second):
		t.Error("timeout waiting for stream1 to close")
	}

	// conn2 must still work.
	if _, err := conn2.Send(context.Background(), []byte(`{"id":2}`)); err != nil {
		t.Errorf("conn2 should still be functional: %v", err)
	}
	mustRecv(t, stream2, time.Second)
}
