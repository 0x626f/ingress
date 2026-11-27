package evm

import (
	"fmt"
	"net/url"
	"time"
)

// BaseConnection holds fields shared by all connection types.
type BaseConnection struct {
	kind ConnectionKind

	timeout   time.Duration
	connected bool
	resource  string

	keepAlivePeriod         time.Duration
	keepAliveMessageFunctor func() []byte
}

// Kind returns the transport kind of this connection.
func (connection *BaseConnection) Kind() ConnectionKind {
	return connection.kind
}

// Resource returns the endpoint URL of this connection.
func (connection *BaseConnection) Resource() string {
	return connection.resource
}

// Timeout returns the per-request deadline of this connection.
func (connection *BaseConnection) Timeout() time.Duration {
	return connection.timeout
}

// NewRPCConnection creates a Connection for the given params.
// The transport is selected from the URL scheme: http/https → HttpConnection,
// ws/wss → WsConnection. Any other scheme returns an error.
func NewRPCConnection(params ConnectionParams) (Connection, error) {
	rpcUrl, err := url.Parse(params.Resource)
	if err != nil {
		return nil, err
	}

	if params.StreamSize == 0 {
		params.StreamSize = 64
	}

	if params.KeepAlivePeriod == 0 {
		params.KeepAlivePeriod = defaultKeepAlivePeriod
	}

	switch rpcUrl.Scheme {
	case "http", "https":
		return newHttpConnection(params), nil
	case "ws", "wss":
		return newWsConnection(params), nil
	}
	return nil, fmt.Errorf("unsupported resource schema: %s", rpcUrl.String())
}
