package rpc

import (
	"context"
	"fmt"

	"github.com/0x626f/ingress/transport"
)

// RawClient manages HTTP and WebSocket connection pools for a Solana JSON-RPC node.
// Use HTTP() and WS() to obtain a ThinClient for the desired transport.
type RawClient struct {
	ctx    context.Context
	config *ClientConfig

	http *transport.ConnectionManager
	ws   *transport.ConnectionManager

	sequencer *transport.SequenceGenerator
}

// NewRawClient constructs a RawClient from the provided config, dialing and
// registering each resource URL in the appropriate connection pool (HTTP or WS).
// Returns an error if no resources are provided, or if a resource is invalid
// and ErrorOnInvalidResource is set.
func NewRawClient(config *ClientConfig) (*RawClient, error) {
	return NewRawClientWithContext(context.Background(), config)
}

// NewRawClientWithContext constructs a RawClient with an explicit context for
// subscription lifetimes.
func NewRawClientWithContext(ctx context.Context, config *ClientConfig) (*RawClient, error) {
	if config == nil {
		return nil, fmt.Errorf("nil config")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if len(config.Resources) == 0 {
		return nil, fmt.Errorf("no resources specified")
	}

	client := &RawClient{
		ctx:       ctx,
		config:    config,
		sequencer: new(transport.SequenceGenerator),
	}

	genKeepAliveMessage := func() []byte {
		payload, _ := buildRequestWithID(client.sequencer.Next(), RPCMethodGetHealth, nil)
		return payload
	}

	for _, resource := range config.Resources {
		conn, err := transport.NewRPCConnection(transport.ConnectionParams{
			Resource:         resource,
			Timeout:          config.RequestTimeout,
			KeepAlivePeriod:  config.KeepAlivePeriod,
			KeepAliveMessage: genKeepAliveMessage,
			StreamSize:       config.SubscriptionStreamSize,
		})
		if err != nil {
			if config.ErrorOnInvalidResource {
				return nil, err
			}
			continue
		}

		switch conn.Kind() {
		case transport.HTTP:
			if client.http == nil {
				client.http = &transport.ConnectionManager{}
			}
			client.http.AddConnection(conn)
		case transport.WS:
			if client.ws == nil {
				client.ws = &transport.ConnectionManager{}
			}
			client.ws.AddConnection(conn)
		default:
			if config.ErrorOnInvalidResource {
				return nil, fmt.Errorf("rpc does not support %s resources", conn.Kind())
			}
		}
	}

	if client.http == nil && client.ws == nil {
		return nil, fmt.Errorf("no valid resources specified")
	}

	return client, nil
}

func (client *RawClient) HTTP() *ThinClient {
	if !client.HasResourceByProtocol(transport.HTTP) {
		return nil
	}
	return newThinClientWithContext(client.ctx, transport.HTTP, client.http, client.sequencer, 0)
}

func (client *RawClient) WS() *ThinClient {
	if !client.HasResourceByProtocol(transport.WS) {
		return nil
	}
	return newThinClientWithContext(client.ctx, transport.WS, client.ws, client.sequencer, client.config.SubscriptionStreamSize)
}

func (client *RawClient) HasResourceByProtocol(kind transport.Protocol) bool {
	if client == nil {
		return false
	}
	switch kind {
	case transport.HTTP:
		return client.http != nil
	case transport.WS:
		return client.ws != nil
	default:
		return false
	}
}

func newThinClient(
	kind transport.Protocol,
	manager *transport.ConnectionManager,
	sequencer *transport.SequenceGenerator,
	subscriptionBufSize int,
) *ThinClient {
	return newThinClientWithContext(context.Background(), kind, manager, sequencer, subscriptionBufSize)
}

func newThinClientWithContext(
	ctx context.Context,
	kind transport.Protocol,
	manager *transport.ConnectionManager,
	sequencer *transport.SequenceGenerator,
	subscriptionBufSize int,
) *ThinClient {
	if subscriptionBufSize == 0 {
		subscriptionBufSize = 64
	}
	client := &ThinClient{
		ctx:                 ctx,
		kind:                kind,
		manager:             manager,
		sequencer:           sequencer,
		subscriptionBufSize: subscriptionBufSize,
	}
	if kind == transport.WS {
		client.pending = make(map[uint]transport.RWStream)
		client.streams = make(map[transport.RStream]map[uint]struct{})
		client.subscriptions = make(map[transport.RStream]map[string]struct{})
		client.listeners = make(map[string]transport.RWStream)
	}
	return client
}
