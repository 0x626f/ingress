package evm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
)

// wsURL converts an httptest server URL to its ws:// equivalent.
func wsURL(u string) string {
	return "ws" + strings.TrimPrefix(u, "http")
}

// newEchoServer starts a WebSocket server that echoes every rpc frame back.
func newEchoServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			_ = wsutil.WriteServerMessage(conn, op, msg)
		}
	}))
}

// newPushServer starts a WebSocket server that sends messages once connected then closes.
func newPushServer(t *testing.T, messages [][]byte) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, _, _, err := ws.UpgradeHTTP(r, w)
		if err != nil {
			return
		}
		defer conn.Close()
		for _, msg := range messages {
			_ = wsutil.WriteServerText(conn, msg)
		}
	}))
}

func mustRecv(t *testing.T, ch <-chan Message, timeout time.Duration) (Message, bool) {
	t.Helper()
	select {
	case data, ok := <-ch:
		return data, ok
	case <-time.After(timeout):
		t.Error("timeout waiting for event")
		return nil, false
	}
}

type stubConn struct {
	response []byte
	err      error
}

func (connection *stubConn) Kind() ConnectionKind { return HTTP }

func (connection *stubConn) Resource() string { return "" }

func (connection *stubConn) Timeout() time.Duration { return 0 }

func (connection *stubConn) Stream() <-chan Message { return nil }

func (connection *stubConn) Send(context.Context, []byte) ([]byte, error) {
	return connection.response, connection.err
}

// newPingCountServer starts a WS server that counts ping frames and responds
// with pongs. It uses raw ws.ReadFrame so control frames are not swallowed by
// the wsutil high-level API.
func newPingCountServer(t *testing.T, pings *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, _, _, err := ws.UpgradeHTTP(r, w)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			fr, err := ws.ReadFrame(conn)
			if err != nil {
				return
			}
			// Client frames are masked; unmask before inspecting.
			if fr.Header.Masked {
				ws.Cipher(fr.Payload, fr.Header.Mask, 0)
				fr.Header.Masked = false
			}
			switch fr.Header.OpCode {
			case ws.OpPing:
				pings.Add(1)
				_ = ws.WriteFrame(conn, ws.NewPongFrame(fr.Payload))
			case ws.OpClose:
				_ = ws.WriteFrame(conn, ws.NewCloseFrame(nil))
				return
			}
		}
	}))
}
