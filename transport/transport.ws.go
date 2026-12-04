package transport

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
)

const (
	defaultKeepAlivePeriod = 15 * time.Second
)

// WsConnection implements Connection over WebSocket/WebSocket-Secure.
// A single persistent connection is shared across all Send calls.
// Incoming messages are delivered on the channel returned by Stream.
type WsConnection struct {
	BaseConnection

	connMu  sync.Mutex
	writeMu sync.Mutex
	ws      net.Conn

	done       chan struct{}
	activity   chan struct{}
	events     chan Message
	eventsSize int
}

func newWsConnection(params ConnectionParams) *WsConnection {
	return &WsConnection{
		BaseConnection: BaseConnection{
			resource:                params.Resource,
			kind:                    WS,
			timeout:                 params.Timeout,
			keepAlivePeriod:         params.KeepAlivePeriod,
			keepAliveMessageFunctor: params.KeepAliveMessage,
		},
		events:     make(chan Message, params.StreamSize),
		eventsSize: params.StreamSize,
	}
}

func (connection *WsConnection) connect(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	connection.connMu.Lock()
	defer connection.connMu.Unlock()

	if connection.connected {
		return nil
	}

	if connection.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, connection.timeout)
		defer cancel()
	}

	conn, _, _, err := ws.Dial(ctx, connection.resource)
	if err != nil {
		return err
	}

	connection.ws = conn
	connection.done = make(chan struct{})
	connection.activity = make(chan struct{}, connection.eventsSize)
	if connection.events == nil {
		connection.events = make(chan Message, connection.eventsSize)
	}
	connection.connected = true

	go connection.listen(conn, connection.events, connection.done)
	// Capture this connection generation's activity channel before reconnect can replace it.
	go connection.keepAlive(conn, connection.activity)

	return nil
}

// listen delivers one connection generation's messages to events. It is the
// only sender on events, so it closes events when it returns: closing it from
// closeConn would race with a send in flight.
func (connection *WsConnection) listen(wsConn net.Conn, events chan<- Message, done <-chan struct{}) {
	defer close(events)
	for {
		data, op, err := wsutil.ReadServerData(wsConn)
		if err != nil {
			connection.closeConn(wsConn)
			return
		}

		switch op {
		case ws.OpClose:
			connection.closeConn(wsConn)
			return
		case ws.OpPing:
			connection.writeMu.Lock()
			_ = wsutil.WriteClientMessage(wsConn, ws.OpPong, data)
			connection.writeMu.Unlock()
			continue
		case ws.OpPong:
			continue
		}

		select {
		case events <- data:
		case <-done:
			return
		}
	}
}

func (connection *WsConnection) keepAlive(wsConn net.Conn, activity <-chan struct{}) {
	timer := time.NewTimer(connection.keepAlivePeriod)
	defer timer.Stop()

	for {
		select {
		case _, ok := <-activity:
			if !ok {
				return
			}
			timer.Reset(connection.keepAlivePeriod)
		case <-timer.C:
			connection.writeMu.Lock()
			if connection.keepAliveMessageFunctor != nil {
				msg := connection.keepAliveMessageFunctor()
				_ = wsutil.WriteClientText(wsConn, msg)
			} else {
				_ = wsutil.WriteClientMessage(wsConn, ws.OpPing, nil)
			}
			timer.Reset(connection.keepAlivePeriod)
			connection.writeMu.Unlock()
		}
	}
}

func (connection *WsConnection) close() {
	connection.closeConn(nil)
}

func (connection *WsConnection) closeConn(expected net.Conn) {
	connection.connMu.Lock()
	if !connection.connected {
		connection.connMu.Unlock()
		return
	}
	if expected != nil && connection.ws != expected {
		connection.connMu.Unlock()
		return
	}
	defer connection.connMu.Unlock()

	connection.connected = false

	// listen closes this generation's events when it sees done or the closed
	// socket.
	close(connection.done)
	close(connection.activity)

	connection.events = nil
	_ = connection.ws.Close()
}

// Send writes payload to the WebSocket connection, lazily establishing the
// connection on the first call. The response is not returned here; it arrives
// asynchronously on the channel returned by Stream.
func (connection *WsConnection) Send(ctx context.Context, payload []byte) ([]byte, error) {
	if err := connection.connect(ctx); err != nil {
		return nil, err
	}

	connection.writeMu.Lock()
	err := wsutil.WriteClientText(connection.ws, payload)
	connection.writeMu.Unlock()

	if err == nil {
		connection.connMu.Lock()
		defer connection.connMu.Unlock()
		if !connection.connected || connection.activity == nil {
			return nil, nil
		}
		select {
		case connection.activity <- struct{}{}:
		default:
		}
	}
	return nil, err
}

// Stream returns the channel on which all inbound WebSocket messages are delivered.
func (connection *WsConnection) Stream() RStream {
	connection.connMu.Lock()
	defer connection.connMu.Unlock()
	return connection.events
}
