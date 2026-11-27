package rpc

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/0x626f/ingress/jsonrpc"
	"github.com/0x626f/ingress/transport"
)

const (
	validAddress = "0x1111111111111111111111111111111111111111"
	zeroAddress  = "0x0000000000000000000000000000000000000000"
)

// ============================================================================
// Mock infrastructure
// ============================================================================

type mockConnection struct {
	kind        transport.Protocol
	response    []byte
	err         error
	lastPayload []byte
	callCount   int
}

func (m *mockConnection) Kind() transport.Protocol         { return m.kind }
func (m *mockConnection) Resource() string                 { return "" }
func (m *mockConnection) Timeout() time.Duration           { return 0 }
func (m *mockConnection) Stream() <-chan transport.Message { return nil }
func (m *mockConnection) Send(ctx context.Context, data []byte) ([]byte, error) {
	m.callCount++
	m.lastPayload = data
	return m.response, m.err
}

// rpcResp builds a JSON-RPC 2.0 string-result response.
func rpcResp(id uint, result string) []byte {
	return []byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":"%s"}`, id, result))
}

// rpcErrResp builds a JSON-RPC 2.0 error response.
func rpcErrResp(id uint, code int, message string) []byte {
	return []byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"error":{"code":%d,"message":"%s"}}`, id, code, message))
}

type rpcRequest struct {
	Jsonrpc string             `json:"jsonrpc"`
	ID      uint               `json:"id"`
	Method  string             `json:"method"`
	Params  jsonrpc.RawMessage `json:"params"`
}

func parseReq(t *testing.T, payload []byte) rpcRequest {
	t.Helper()
	var req rpcRequest
	if err := jsonrpc.Unmarshal(payload, &req); err != nil {
		t.Fatalf("failed to parse RPC request: %v\npayload: %s", err, payload)
	}
	return req
}

// withHTTP returns a ThinClient backed by a single mock HTTP connection.
func withHTTP(mock *mockConnection) *ThinClient {
	mgr := &transport.ConnectionManager{}
	mgr.AddConnection(mock)
	return newThinClient(transport.HTTP, mgr, new(transport.SequenceGenerator), 0)
}

// okHTTP returns a mock HTTP connection with a successful JSON-RPC response.
func okHTTP() *mockConnection {
	return &mockConnection{kind: transport.HTTP, response: rpcResp(1, "0x1")}
}

// failConn returns a mock connection that always fails with a transport error.
func failConn(k transport.Protocol) *mockConnection {
	return &mockConnection{kind: k, err: errors.New("fail")}
}

// ============================================================================
// WS mock infrastructure
// ============================================================================

type mockWSConnection struct {
	kind        transport.Protocol
	events      chan transport.Message
	lastPayload []byte
	callCount   int
	err         error
	result      string
	timeout     time.Duration
	noRespond   bool
}

func (m *mockWSConnection) Kind() transport.Protocol         { return m.kind }
func (m *mockWSConnection) Resource() string                 { return "" }
func (m *mockWSConnection) Timeout() time.Duration           { return m.timeout }
func (m *mockWSConnection) Stream() <-chan transport.Message { return m.events }
func (m *mockWSConnection) Send(ctx context.Context, data []byte) ([]byte, error) {
	m.callCount++
	m.lastPayload = data
	if m.err != nil {
		return nil, m.err
	}
	if m.noRespond {
		return nil, nil
	}
	var req struct {
		ID uint `json:"id"`
	}
	jsonrpc.Unmarshal(data, &req)
	resp := rpcResp(req.ID, m.result)
	go func() { m.events <- resp }()
	return nil, nil
}

// withWS returns a ThinClient backed by a single mock WS connection.
func withWS(mock *mockWSConnection) *ThinClient {
	mgr := &transport.ConnectionManager{}
	mgr.AddConnection(mock)
	return newThinClient(transport.WS, mgr, new(transport.SequenceGenerator), 10)
}

// okWS returns a mock WS connection that echoes a successful response.
func okWS() *mockWSConnection {
	return &mockWSConnection{
		kind:   transport.WS,
		events: make(chan transport.Message, 8),
		result: "0x1",
	}
}

// ============================================================================
// NewRawClient
// ============================================================================
