package evm

import (
	"context"
	"time"
)

// ConnectionKind distinguishes the transport protocol of a connection.
type ConnectionKind uint8

const (
	// HTTP represents an HTTP or HTTPS JSON-RPC connection.
	HTTP ConnectionKind = iota
	// WS represents a WebSocket or WebSocket-Secure JSON-RPC connection.
	WS
)

// String returns a human-readable name for the connection kind.
func (kind ConnectionKind) String() string {
	switch kind {
	case HTTP:
		return "rpc"
	case WS:
		return "ws"
	}
	return "unknown"
}

// Message is a raw JSON-RPC message payload.
type Message = []byte

// RStream is a read-only channel of incoming messages from a connection.
type RStream = <-chan Message

// RWStream is a bidirectional channel used to buffer messages within the proxy layer.
type RWStream = chan Message

// Subscription is the opaque identifier returned by the node for an active eth_subscribe subscription.
type Subscription = string

// Connection is the interface that wraps a single JSON-RPC transport endpoint.
type Connection interface {
	// Resource returns the endpoint URL this connection targets.
	Resource() string
	// Kind returns whether this is an HTTP or WebSocket connection.
	Kind() ConnectionKind

	// Send serializes and dispatches a JSON-RPC request.
	// For HTTP it returns the response body directly.
	// For WebSocket it returns nil and the response arrives on Stream.
	Send(context.Context, []byte) ([]byte, error)
	// Timeout returns the per-request deadline configured for this connection.
	Timeout() time.Duration
	// Stream returns the channel on which incoming WebSocket messages are delivered.
	// Returns nil for HTTP connections.
	Stream() RStream
}
