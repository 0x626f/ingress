package rpc

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/0x626f/ingress/jsonrpc"
	"github.com/0x626f/ingress/transport"
)

func TestNewClient_NoResources_ReturnsError(t *testing.T) {
	if _, err := NewRawClient(&ClientConfig{}); err == nil {
		t.Error("expected error with no resources")
	}
}

func TestNewClient_InvalidResource_SkippedByDefault(t *testing.T) {
	_, err := NewRawClient(&ClientConfig{
		Resources: []string{"ftp://invalid", "ws://localhost:8546"},
	})
	if err != nil {
		t.Errorf("expected invalid resource to be skipped, got: %v", err)
	}
}

func TestNewClient_InvalidResource_ErrorWhenRequired(t *testing.T) {
	_, err := NewRawClient(&ClientConfig{
		Resources:              []string{"ftp://invalid"},
		ErrorOnInvalidResource: true,
	})
	if err == nil {
		t.Error("expected error for invalid resource with ErrorOnInvalidResource=true")
	}
}

func TestNewClient_InvalidResources_ReturnsErrorWhenNoneUsable(t *testing.T) {
	_, err := NewRawClient(&ClientConfig{
		Resources: []string{"ftp://invalid"},
	})
	if err == nil {
		t.Error("expected error when no valid resources remain")
	}
}

func TestNewClient_HTTPResource_CreatesHTTPManager(t *testing.T) {
	c, err := NewRawClient(&ClientConfig{Resources: []string{"https://rpc.example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	if c.http == nil {
		t.Error("expected HTTP manager to be created")
	}
	if c.ws != nil {
		t.Error("expected no WS manager")
	}
	if !c.HasResourceByProtocol(transport.HTTP) {
		t.Error("expected HTTP resources to be available")
	}
	if c.HasResourceByProtocol(transport.WS) {
		t.Error("expected WS resources to be unavailable")
	}
	if c.HTTP() == nil {
		t.Error("expected HTTP thin client")
	}
	if c.WS() != nil {
		t.Error("expected nil WS thin client without WS resources")
	}
}

func TestNewClient_WSResource_CreatesWSManager(t *testing.T) {
	c, err := NewRawClient(&ClientConfig{Resources: []string{"ws://localhost:8546"}})
	if err != nil {
		t.Fatal(err)
	}
	if c.ws == nil {
		t.Error("expected WS manager to be created")
	}
	if !c.HasResourceByProtocol(transport.WS) {
		t.Error("expected WS resources to be available")
	}
	if c.HasResourceByProtocol(transport.HTTP) {
		t.Error("expected HTTP resources to be unavailable")
	}
	if c.WS() == nil {
		t.Error("expected WS thin client")
	}
	if c.HTTP() != nil {
		t.Error("expected nil HTTP thin client without HTTP resources")
	}
}

func TestRawClient_HasResourceByProtocol_UnknownKindReturnsFalse(t *testing.T) {
	c, err := NewRawClient(&ClientConfig{Resources: []string{"ws://localhost:8546"}})
	if err != nil {
		t.Fatal(err)
	}

	if c.HasResourceByProtocol(transport.Protocol(255)) {
		t.Error("expected unknown protocol to be unavailable")
	}
}

// ============================================================================
// ChainId
// ============================================================================

func TestClient_TransportError_ReturnsError(t *testing.T) {
	conn := failConn(t, transport.HTTP)
	if _, err := withHTTP(t, conn).ChainId(context.Background()); err == nil {
		t.Error("expected error when transport fails")
	}
}

// ============================================================================
// Request ID sequencing
// ============================================================================

// The sequencer now always assigns IDs regardless of transport. Caller-supplied
// IDs in query structs are ignored at the ThinClient level.
func TestClient_RequestID_StartsAtOne(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).ChainId(context.Background())
	if parseReq(t, conn.lastPayload).ID != 1 {
		t.Errorf("expected first sequenced ID to be 1, got %d", parseReq(t, conn.lastPayload).ID)
	}
}

func TestClient_RequestID_StrictlyIncreasing(t *testing.T) {
	conn := okHTTP(t)
	client := withHTTP(t, conn)

	client.ChainId(context.Background())
	id1 := parseReq(t, conn.lastPayload).ID
	client.BlockNumber(context.Background())
	id2 := parseReq(t, conn.lastPayload).ID

	if id2 <= id1 {
		t.Errorf("expected strictly increasing IDs, got %d then %d", id1, id2)
	}
}

// ============================================================================
// WS: sequence IDs
// ============================================================================

func TestWSClient_SequenceId_AutoAssigned(t *testing.T) {
	conn := okWS(t)
	if _, err := withWS(t, conn).ChainId(context.Background()); err != nil {
		t.Fatal(err)
	}
	if parseReq(t, conn.lastPayload).ID == 0 {
		t.Error("expected non-zero sequence ID for WS call")
	}
}

func TestWSClient_SequenceIds_Increment(t *testing.T) {
	conn := okWS(t)
	client := withWS(t, conn)

	var ids []uint
	for i := 0; i < 3; i++ {
		if _, err := client.ChainId(context.Background()); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		ids = append(ids, parseReq(t, conn.lastPayload).ID)
	}

	for i := 1; i < len(ids); i++ {
		if ids[i] <= ids[i-1] {
			t.Errorf("expected strictly increasing IDs, got %v", ids)
		}
	}
}

func TestWSClient_CallerProvidedId_IgnoredInFavourOfSequencer(t *testing.T) {
	conn := okWS(t)
	withWS(t, conn).GetBalance(context.Background(), BalanceQuery{AddressedQuery: AddressedQuery{
		OnBlockQuery: OnBlockQuery{IdentifiedQuery: IdentifiedQuery{Id: 9999}},
		Address:      "0xABC",
	}})
	id := parseReq(t, conn.lastPayload).ID
	if id == 9999 {
		t.Error("sequencer must override caller-supplied ID")
	}
	if id == 0 {
		t.Error("expected non-zero sequencer ID")
	}
}

// ============================================================================
// WS: method and params encoding
// ============================================================================

func TestWSClient_ChainId_CorrectMethod(t *testing.T) {
	conn := okWS(t)
	if _, err := withWS(t, conn).ChainId(context.Background()); err != nil {
		t.Fatal(err)
	}
	if req := parseReq(t, conn.lastPayload); req.Method != "eth_chainId" {
		t.Errorf("expected eth_chainId, got %s", req.Method)
	}
}

func TestWSClient_BlockNumber_CorrectMethod(t *testing.T) {
	conn := okWS(t)
	if _, err := withWS(t, conn).BlockNumber(context.Background()); err != nil {
		t.Fatal(err)
	}
	if req := parseReq(t, conn.lastPayload); req.Method != "eth_blockNumber" {
		t.Errorf("expected eth_blockNumber, got %s", req.Method)
	}
}

func TestWSClient_GetBalance_CorrectParams(t *testing.T) {
	conn := okWS(t)
	withWS(t, conn).GetBalance(context.Background(), BalanceQuery{AddressedQuery: AddressedQuery{Address: "0xABC"}})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_getBalance" {
		t.Errorf("expected eth_getBalance, got %s", req.Method)
	}
	var params []string
	jsonrpc.Unmarshal(req.Params, &params)
	if len(params) != 2 || params[0] != "0xABC" || params[1] != BlockTagLatest {
		t.Errorf("expected [0xABC, latest], got %v", params)
	}
}

func TestWSClient_EstimateGas_UsesSharedOptionalFieldSerialization(t *testing.T) {
	conn := okWS(t)
	query := EstimateGasQuery{From: validAddress, Data: "0x60006000", Value: "0x0"}
	if _, err := withWS(t, conn).EstimateGas(context.Background(), query); err != nil {
		t.Fatal(err)
	}

	var params []jsonrpc.RawMessage
	if err := jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params); err != nil {
		t.Fatal(err)
	}
	if len(params) != 2 {
		t.Fatalf("expected omitted to and compatible default block selector, got %s", parseReq(t, conn.lastPayload).Params)
	}
	var callObj map[string]string
	if err := jsonrpc.Unmarshal(params[0], &callObj); err != nil {
		t.Fatal(err)
	}
	if _, ok := callObj["to"]; ok {
		t.Fatalf("contract creation must omit to: %s", params[0])
	}
	if len(callObj) != 3 || callObj["from"] != validAddress || callObj["data"] != "0x60006000" || callObj["value"] != "0x0" {
		t.Fatalf("unexpected estimate gas object: %s", params[0])
	}
}

// ============================================================================
// WS: response routing by ID
// ============================================================================

func TestWSClient_ResponseRoutedById(t *testing.T) {
	events := make(chan transport.Message, 8)
	events <- rpcResp(t, 1, "0xDEAD") // sequencer starts at 1

	conn := &mockWSConnection{
		kind:      transport.WS,
		events:    events,
		noRespond: true,
		sent:      make(chan struct{}),
	}
	result, err := withWS(t, conn).ChainId(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "0xDEAD" {
		t.Errorf("expected '0xDEAD', got %q", result)
	}
}

func TestWSClient_WrongIdInResponse_NotDelivered(t *testing.T) {
	events := make(chan transport.Message, 8)
	events <- rpcResp(t, 99, "0xBAD") // ID 99 != sequencer ID 1

	conn := &mockWSConnection{
		kind:      transport.WS,
		events:    events,
		timeout:   20 * time.Millisecond,
		noRespond: true,
		sent:      make(chan struct{}),
	}
	result, err := withWS(t, conn).ChainId(context.Background())
	if result != nil {
		t.Errorf("expected nil result when response ID does not match, got %q", result)
	}
	_ = err
}

func TestWSClient_SequentialCalls_EachGetsOwnResponse(t *testing.T) {
	conn := &mockWSConnection{
		kind:   transport.WS,
		events: make(chan transport.Message, 8),
		result: "0x42",
	}
	client := withWS(t, conn)

	for i := 0; i < 3; i++ {
		result, err := client.BlockNumber(context.Background())
		if err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		if string(result) != "0x42" {
			t.Errorf("call %d: expected '0x42', got %q", i, result)
		}
	}
}

// ============================================================================
// WS: transport error
// ============================================================================

func TestWSClient_TransportError_ReturnsError(t *testing.T) {
	conn := &mockWSConnection{
		kind:   transport.WS,
		events: make(chan transport.Message, 8),
		err:    errors.New("ws send failed"),
	}
	if _, err := withWS(t, conn).ChainId(context.Background()); err == nil {
		t.Error("expected error when WS transport fails")
	}
}

// ============================================================================
// WS: multiple connections
// ============================================================================

func TestWSClient_MultipleConnections_UsesFirstHealthy(t *testing.T) {
	first := okWS(t)
	second := okWS(t)

	mgr := &transport.ConnectionManager{}
	mgr.AddConnection(first)
	mgr.AddConnection(second)

	client := newThinClient(transport.WS, mgr, new(transport.SequenceGenerator), 10)

	for i := 0; i < 3; i++ {
		if _, err := client.ChainId(context.Background()); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}

	if second.callCount != 0 {
		t.Errorf("second connection must not be used while first is healthy, got %d calls", second.callCount)
	}
}

func TestWSClient_MultipleConnections_FallsBackToSecond(t *testing.T) {
	first := &mockWSConnection{
		kind:   transport.WS,
		events: make(chan transport.Message, 8),
		err:    errors.New("send failed"),
	}
	second := okWS(t)

	mgr := &transport.ConnectionManager{}
	mgr.AddConnection(first)
	mgr.AddConnection(second)

	client := newThinClient(transport.WS, mgr, new(transport.SequenceGenerator), 10)

	result, err := client.ChainId(context.Background())
	if err != nil {
		t.Fatalf("expected fallback to second connection, got: %v", err)
	}
	if string(result) != "0x1" {
		t.Errorf("expected result from second connection, got %q", result)
	}
	if first.callCount != 1 {
		t.Errorf("expected first connection tried once, got %d", first.callCount)
	}
	if second.callCount != 1 {
		t.Errorf("expected second connection called once, got %d", second.callCount)
	}
}

func TestWSClient_MultipleConnections_AllFail_ReturnsError(t *testing.T) {
	first := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), err: errors.New("fail1")}
	second := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), err: errors.New("fail2")}

	mgr := &transport.ConnectionManager{}
	mgr.AddConnection(first)
	mgr.AddConnection(second)

	if _, err := newThinClient(transport.WS, mgr, new(transport.SequenceGenerator), 10).ChainId(context.Background()); err == nil {
		t.Error("expected error when all connections fail")
	}
}

func TestWSClient_MultipleConnections_EachHasOwnStream(t *testing.T) {
	first := okWS(t)
	second := okWS(t)
	if first.Stream() == second.Stream() {
		t.Error("expected each mock connection to have its own independent stream channel")
	}
}

// ============================================================================
// WS: resource cleanup — pending channels
// ============================================================================

// TestWSClient_Resources_PendingChannel_ClosedWhenStreamDrops verifies that
// a caller blocked in postProcess is unblocked when the underlying stream
// closes, and that no open pending channels remain afterward.
func TestWSClient_Resources_PendingChannel_ClosedWhenStreamDrops(t *testing.T) {
	conn := &mockWSConnection{
		kind:      transport.WS,
		events:    make(chan transport.Message, 8),
		noRespond: true,
		sent:      make(chan struct{}),
	}
	client := withWS(t, conn)

	done := make(chan error, 1)
	go func() {
		_, err := client.ChainId(context.Background())
		done <- err
	}()

	// Wait for preProcess to register the pending channel before closing.
	<-conn.sent
	close(conn.events)

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("pending caller not unblocked after stream drop")
	}

	// Every channel still referenced by pending must be closed.
	// Note: clearStream closes channels but does not delete the keys — a
	// separate memory-leak issue in the implementation.
	client.mu.Lock()
	for id, ch := range client.pending {
		select {
		case _, ok := <-ch:
			if ok {
				t.Errorf("pending[%d] channel still open after stream drop", id)
			}
		default:
			t.Errorf("pending[%d] channel is neither closed nor carries a value", id)
		}
	}
	client.mu.Unlock()
}

func TestWSClient_Resources_StreamsMap_ClearedWhenStreamDrops(t *testing.T) {
	conn := &mockWSConnection{
		kind:      transport.WS,
		events:    make(chan transport.Message, 8),
		noRespond: true,
		sent:      make(chan struct{}),
	}
	client := withWS(t, conn)

	done := make(chan error, 1)
	go func() {
		_, err := client.ChainId(context.Background())
		done <- err
	}()

	<-conn.sent
	stream := conn.Stream()
	close(conn.events)
	<-done

	client.mu.Lock()
	inner := client.streams[stream]
	client.mu.Unlock()

	if len(inner) != 0 {
		t.Errorf("expected streams[stream] inner map empty after clearStream, got %d entries", len(inner))
	}
}

// TestWSClient_Resources_RejectListener_ClosesPendingChannel verifies that
// rejectListener (called on postProcess timeout) removes the pending entry
// entirely — no leaked key unlike clearStream.
func TestWSClient_Resources_RejectListener_ClosesPendingChannel(t *testing.T) {
	conn := &mockWSConnection{
		kind:      transport.WS,
		events:    make(chan transport.Message, 8),
		timeout:   20 * time.Millisecond,
		noRespond: true,
		sent:      make(chan struct{}),
	}
	client := withWS(t, conn)

	// Times out internally, triggering rejectListener.
	client.ChainId(context.Background())

	client.mu.Lock()
	pendingCount := len(client.pending)
	client.mu.Unlock()

	if pendingCount != 0 {
		t.Errorf("expected pending map empty after timeout/rejectListener, got %d entries", pendingCount)
	}
}

// ============================================================================
// WS: resource cleanup — subscription listeners
// ============================================================================
