package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"sync/atomic"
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

func (connection *mockConnection) Kind() transport.Protocol         { return connection.kind }
func (connection *mockConnection) Resource() string                 { return "" }
func (connection *mockConnection) Timeout() time.Duration           { return 0 }
func (connection *mockConnection) Stream() <-chan transport.Message { return nil }
func (connection *mockConnection) Send(ctx context.Context, data []byte) ([]byte, error) {
	connection.callCount++
	connection.lastPayload = data
	return connection.response, connection.err
}

// rpcResp builds a JSON-RPC 2.0 string-result response.
func rpcResp(t *testing.T, id uint, result string) []byte {
	t.Helper()
	return []byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":"%s"}`, id, result))
}

// rpcErrResp builds a JSON-RPC 2.0 error response.
func rpcErrResp(t *testing.T, id uint, code int, message string) []byte {
	t.Helper()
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
func withHTTP(t *testing.T, mock *mockConnection) *ThinClient {
	t.Helper()
	mgr := &transport.ConnectionManager{}
	mgr.AddConnection(mock)
	return newThinClient(transport.HTTP, mgr, new(transport.SequenceGenerator), 0)
}

// okHTTP returns a mock HTTP connection with a successful JSON-RPC response.
func okHTTP(t *testing.T) *mockConnection {
	t.Helper()
	return &mockConnection{kind: transport.HTTP, response: rpcResp(t, 1, "0x1")}
}

// failConn returns a mock connection that always fails with a transport error.
func failConn(t *testing.T, k transport.Protocol) *mockConnection {
	t.Helper()
	return &mockConnection{kind: k, err: errors.New("fail")}
}

// ============================================================================
// WS mock infrastructure
// ============================================================================

type mockWSConnection struct {
	sent        chan struct{}
	kind        transport.Protocol
	events      chan transport.Message
	lastPayload []byte
	callCount   int
	err         error
	result      string
	timeout     time.Duration
	noRespond   bool
}

func (connection *mockWSConnection) Kind() transport.Protocol         { return connection.kind }
func (connection *mockWSConnection) Resource() string                 { return "" }
func (connection *mockWSConnection) Timeout() time.Duration           { return connection.timeout }
func (connection *mockWSConnection) Stream() <-chan transport.Message { return connection.events }
func (connection *mockWSConnection) Send(ctx context.Context, data []byte) ([]byte, error) {
	if connection.sent != nil {
		close(connection.sent)
	}
	connection.callCount++
	connection.lastPayload = data
	if connection.err != nil {
		return nil, connection.err
	}
	if connection.noRespond {
		return nil, nil
	}
	var req struct {
		ID uint `json:"id"`
	}
	jsonrpc.Unmarshal(data, &req)
	resp := []byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":%q}`, req.ID, connection.result))
	go func() { connection.events <- resp }()
	return nil, nil
}

// withWS returns a ThinClient backed by a single mock WS connection.
func withWS(t *testing.T, mock *mockWSConnection) *ThinClient {
	t.Helper()
	mgr := &transport.ConnectionManager{}
	mgr.AddConnection(mock)
	return newThinClient(transport.WS, mgr, new(transport.SequenceGenerator), 10)
}

// okWS returns a mock WS connection that echoes a successful response.
func okWS(t *testing.T) *mockWSConnection {
	t.Helper()
	return &mockWSConnection{
		kind:   transport.WS,
		events: make(chan transport.Message, 8),
		result: "0x1",
	}
}

// ============================================================================
// NewRawClient
// ============================================================================

// methodFixture pins the exact positional JSON for a typed method.
type methodFixture struct {
	name   string
	method string
	query  any
	params string
}

func existingMethodFixtures(t *testing.T) []methodFixture {
	t.Helper()
	return []methodFixture{
		{"ChainId", chainId, nil, `[]`},
		{"BlockNumber", blockNumber, nil, `[]`},
		{"GetBalance", getBalance, BalanceQuery{AddressedQuery: AddressedQuery{Address: "0xa"}}, `["0xa","latest"]`},
		{"GetCode", getCode, CodeQuery{AddressedQuery: AddressedQuery{Address: "0xa"}}, `["0xa","latest"]`},
		{"GetStorageAt", getStorageAt, GetStorageQuery{AddressedQuery: AddressedQuery{Address: "0xa"}, Slot: "0"}, `["0xa","0x0","latest"]`},
		{"Call", call, CallQuery{To: "0xa", Data: "0xab"}, `[{"data":"0xab","to":"0xa"},"latest"]`},
		{"EstimateGas", estimateGas, EstimateGasQuery{To: "0xa", From: "0xb", Data: "0xab", Gas: "21000", GasPrice: "1", MaxFeePerGas: "2", MaxPriorityFeePerGas: "1", Value: "0", Nonce: "0"}, `[{"data":"0xab","from":"0xb","gas":"0x5208","gasPrice":"0x1","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","nonce":"0x0","to":"0xa","value":"0x0"},"latest"]`},
		{"SendRawTransaction", sendRawTransaction, TransactionQuery{Signed: "0xab"}, `["0xab"]`},
		{"GetTransactionByHash", getTransactionByHash, TransactionQuery{Hash: "0xab"}, `["0xab"]`},
		{"GetTransactionReceipt", getTransactionReceipt, TransactionQuery{Hash: "0xab"}, `["0xab"]`},
		{"GetTransactionCount", getTransactionCount, AddressedQuery{Address: "0xa"}, `["0xa","latest"]`},
		{"GetBlockByNumber", getBlockByNumber, BlockQuery{}, `["latest",false]`},
		{"GetBlockByHash", getBlockByHash, BlockQuery{Hash: "0xab"}, `["0xab",false]`},
		{"GetLogs", getLogs, LogsQuery{AddressedQuery: AddressedQuery{Address: "0xa"}, FromBlock: "0x0", ToBlock: "latest", Topics: []string{"0xt"}}, `[{"address":"0xa","fromBlock":"0x0","toBlock":"latest","topics":["0xt"]}]`},
		{"Subscribe", subscribe, SubscribeQuery{On: SubscriptionLogs, Address: "0xa", Topics: []string{"0xt"}}, `["logs",{"address":"0xa","topics":["0xt"]}]`},
		{"UnSubscribe", unsubscribe, UnSubscribeQuery{Subscription: "0x1"}, `["0x1"]`},
	}
}

func invokeMethodFixture(t *testing.T, client CoreClient, fixture methodFixture) ([]byte, error) {
	t.Helper()
	args := []reflect.Value{reflect.ValueOf(context.Background())}
	if fixture.query != nil {
		args = append(args, reflect.ValueOf(fixture.query))
	}
	values := reflect.ValueOf(client).MethodByName(fixture.name).Call(args)
	if err, ok := values[len(values)-1].Interface().(error); ok {
		return nil, err
	}
	if fixture.name == "Subscribe" {
		return []byte(values[0].String()), nil
	}
	return values[0].Interface().([]byte), nil
}

func fixtureHTTPClient(t *testing.T, respond func([]byte) []byte) *ThinClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		payload, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("read request: %v", err)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write(respond(payload))
	}))
	t.Cleanup(server.Close)
	raw, err := NewRawClient(&ClientConfig{Resources: []string{server.URL}})
	if err != nil {
		t.Fatal(err)
	}
	return raw.HTTP()
}

// switchableConnection lets affinity tests move the pool's default without losing the node.
type switchableConnection struct {
	transport.Connection
	fail atomic.Bool
}

func (connection *switchableConnection) Send(ctx context.Context, payload []byte) ([]byte, error) {
	if connection.fail.Load() {
		return nil, errors.New("fixture: disconnected")
	}
	return connection.Connection.Send(ctx, payload)
}

func filterNode(t *testing.T, label string) (transport.Connection, *atomic.Bool, *atomic.Int32) {
	t.Helper()
	missing := new(atomic.Bool)
	requests := new(atomic.Int32)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		var frame rpcRequest
		if err := json.NewDecoder(request.Body).Decode(&frame); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}
		if frame.Method == newFilter || frame.Method == newBlockFilter || frame.Method == newPendingTransactionFilter {
			_, _ = writer.Write(rpcResp(t, frame.ID, "0xfilter"))
			return
		}
		if missing.Load() {
			_, _ = writer.Write(rpcErrResp(t, frame.ID, -32000, "filter not found"))
			return
		}
		_, _ = writer.Write(rpcResp(t, frame.ID, label))
	}))
	t.Cleanup(server.Close)
	connection, err := transport.NewRPCConnection(transport.ConnectionParams{Resource: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	return connection, missing, requests
}

func allMethodFixtures(t *testing.T) []methodFixture {
	t.Helper()
	fixtures := existingMethodFixtures(t)
	fixtures = append(fixtures, GetBlockReceiptsFixtures(t)...)
	fixtures = append(fixtures, GetBlockTransactionCountByHashFixtures(t)...)
	return append(fixtures, NewFilterFixtures(t)...)
}

type batchFixtureClient struct {
	CoreClient
	batch   func(context.Context, []BatchCall) ([]BatchResult, error)
	chainID func(context.Context) ([]byte, error)
}

func (client *batchFixtureClient) Batch(ctx context.Context, calls []BatchCall) ([]BatchResult, error) {
	return client.batch(ctx, calls)
}
func (client *batchFixtureClient) ChainId(ctx context.Context) ([]byte, error) {
	return client.chainID(ctx)
}

// observedWaitContext signals when a follower starts waiting, without timing sleeps.
type observedWaitContext struct {
	context.Context
	waiting chan struct{}
	once    sync.Once
}

func (ctx *observedWaitContext) Done() <-chan struct{} {
	ctx.once.Do(func() { close(ctx.waiting) })
	return ctx.Context.Done()
}
