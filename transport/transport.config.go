package transport

import (
	"time"
)

// ConnectionParams is the configuration used to construct a new Connection.
type ConnectionParams struct {
	// Resource is the endpoint URL (http/https/ws/wss).
	Resource string
	// Timeout is the per-request deadline. Zero means no deadline.
	Timeout time.Duration
	// KeepAlivePeriod is the idle interval after which a keep-alive probe is sent.
	// Defaults to 15 s when zero.
	KeepAlivePeriod time.Duration
	// KeepAliveMessage is an optional factory that produces application-level
	// keep-alive payloads. When nil a WebSocket ping frame is sent instead.
	KeepAliveMessage func() []byte
	// StreamSize is the buffer depth of the WebSocket event channel.
	// Defaults to 64 when zero.
	StreamSize int
}
