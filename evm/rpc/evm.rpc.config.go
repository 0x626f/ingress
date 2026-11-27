package rpc

import (
	"time"
)

// ClientConfig holds the configuration used to construct a RawClient.
type ClientConfig struct {
	// Resources is the list of endpoint URLs (http/https/ws/wss).
	// At least one must be provided.
	Resources []string
	// ErrorOnInvalidResource causes NewRawClient to return an error when a resource
	// URL cannot be parsed or has an unsupported scheme. When false, invalid
	// resources are silently skipped.
	ErrorOnInvalidResource bool
	// RequestTimeout is the per-request deadline forwarded to each connection.
	// Zero means no deadline.
	RequestTimeout time.Duration
	// KeepAlivePeriod is the idle interval after which a keep-alive probe is sent
	// on WebSocket connections. Defaults to 15 s when zero.
	KeepAlivePeriod time.Duration
	// SubscriptionStreamSize is the buffer depth of the channel returned by Subscribe.
	SubscriptionStreamSize int
}
