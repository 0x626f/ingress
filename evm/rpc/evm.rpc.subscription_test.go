package rpc

import (
	"context"
	"testing"
	"time"

	"github.com/0x626f/ingress/jsonrpc"
	"github.com/0x626f/ingress/transport"
)

func TestClient_HTTP_Subscribe_ReturnsError(t *testing.T) {
	_, _, err := withHTTP(okHTTP()).Subscribe(context.Background(), SubscribeQuery{})
	if err == nil {
		t.Error("expected error: HTTP rpc does not support Subscribe")
	}
}

func TestClient_HTTP_UnSubscribe_ReturnsError(t *testing.T) {
	_, err := withHTTP(okHTTP()).UnSubscribe(context.Background(), UnSubscribeQuery{})
	if err == nil {
		t.Error("expected error: HTTP rpc does not support UnSubscribe")
	}
}

func TestWSClient_Subscribe_NewHeads_SendsSingleParam(t *testing.T) {
	conn := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), result: "0xsub1"}
	withWS(conn).Subscribe(context.Background(), SubscribeQuery{On: SubscriptionNewHeads})

	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_subscribe" {
		t.Errorf("expected eth_subscribe, got %s", req.Method)
	}
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(req.Params, &params)
	if len(params) != 1 {
		t.Errorf("newHeads must send exactly 1 param (no filter object), got %d", len(params))
	}
	var subType string
	jsonrpc.Unmarshal(params[0], &subType)
	if subType != SubscriptionNewHeads {
		t.Errorf("expected 'newHeads', got %q", subType)
	}
}

func TestWSClient_Subscribe_Logs_IncludesFilterParams(t *testing.T) {
	conn := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), result: "0xsub2"}
	withWS(conn).Subscribe(context.Background(), SubscribeQuery{
		On:      SubscriptionLogs,
		Address: "0xContract",
		Topics:  []string{"0xTopic"},
	})

	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	if len(params) != 2 {
		t.Fatalf("logs subscription must send 2 params, got %d", len(params))
	}
	var subType string
	jsonrpc.Unmarshal(params[0], &subType)
	if subType != SubscriptionLogs {
		t.Errorf("expected 'logs', got %q", subType)
	}
	var filter map[string]jsonrpc.RawMessage
	jsonrpc.Unmarshal(params[1], &filter)
	if _, ok := filter["address"]; !ok {
		t.Error("expected 'address' in filter object")
	}
	if _, ok := filter["topics"]; !ok {
		t.Error("expected 'topics' in filter object")
	}
}

func TestWSClient_Subscribe_PreservesZeroAddressAndOmitsUnsetTopics(t *testing.T) {
	conn := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), result: "0xsub-zero"}
	if _, _, err := withWS(conn).Subscribe(context.Background(), SubscribeQuery{On: SubscriptionLogs, Address: zeroAddress}); err != nil {
		t.Fatal(err)
	}

	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var filter map[string]jsonrpc.RawMessage
	jsonrpc.Unmarshal(params[1], &filter)
	var address string
	jsonrpc.Unmarshal(filter["address"], &address)
	if address != zeroAddress {
		t.Fatalf("expected zero address to be preserved, got %q", address)
	}
	if _, ok := filter["topics"]; ok {
		t.Fatalf("expected unset topics to be omitted, got %s", params[1])
	}
}

func TestWSClient_Subscribe_ReturnsSubscriptionIDAndListener(t *testing.T) {
	conn := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), result: "0xsub123"}
	subId, listener, err := withWS(conn).Subscribe(context.Background(), SubscribeQuery{On: SubscriptionNewHeads})
	if err != nil {
		t.Fatal(err)
	}
	if subId != "0xsub123" {
		t.Errorf("expected sub ID '0xsub123', got %q", subId)
	}
	if listener == nil {
		t.Error("expected non-nil listener channel")
	}
}

func TestWSClient_Subscribe_ListenerReceivesEvents(t *testing.T) {
	conn := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), result: "0xsub123"}
	_, listener, err := withWS(conn).Subscribe(context.Background(), SubscribeQuery{On: SubscriptionNewHeads})
	if err != nil {
		t.Fatal(err)
	}

	// Push a subscription notification directly onto the connection stream.
	event := []byte(`{"jsonrpc":"2.0","method":"eth_subscription","params":{"subscription":"0xsub123","result":"0xblockdata"}}`)
	conn.events <- event

	select {
	case data, ok := <-listener:
		if !ok {
			t.Fatal("listener closed unexpectedly")
		}
		// ParseSubscriptionResponse returns params.result as raw JSON.
		if string(data) != `"0xblockdata"` {
			t.Errorf("expected '\"0xblockdata\"', got %q", data)
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("timeout waiting for subscription event on listener")
	}
}

func TestWSClient_Subscribe_ListenerRegisteredInMap(t *testing.T) {
	conn := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), result: "0xsub999"}
	client := withWS(conn)

	if _, _, err := client.Subscribe(context.Background(), SubscribeQuery{On: SubscriptionNewHeads}); err != nil {
		t.Fatal(err)
	}

	client.mu.Lock()
	_, ok := client.listeners["0xsub999"]
	client.mu.Unlock()

	if !ok {
		t.Error("expected subscription listener registered in listeners map")
	}
}

func TestWSClient_UnSubscribe_RemovesAndClosesListener(t *testing.T) {
	conn := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), result: "0xsub999"}
	client := withWS(conn)

	sub, listener, err := client.Subscribe(context.Background(), SubscribeQuery{On: SubscriptionNewHeads})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.UnSubscribe(context.Background(), UnSubscribeQuery{Subscription: sub}); err != nil {
		t.Fatal(err)
	}

	client.mu.Lock()
	listenerCount := len(client.listeners)
	client.mu.Unlock()
	if listenerCount != 0 {
		t.Errorf("expected listeners to be empty, got %d", listenerCount)
	}

	if _, ok := <-listener; ok {
		t.Error("expected listener to be closed")
	}
}

// ============================================================================
// Transport error propagation
// ============================================================================

func TestWSClient_Resources_SubscriptionListener_ClosedWhenStreamDrops(t *testing.T) {
	conn := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), result: "0xsub123"}
	_, listener, err := withWS(conn).Subscribe(context.Background(), SubscribeQuery{On: SubscriptionNewHeads})
	if err != nil {
		t.Fatal(err)
	}

	close(conn.events)

	select {
	case _, ok := <-listener:
		if ok {
			t.Error("expected listener closed after stream drop, got a value")
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("listener not closed after stream drop")
	}
}

func TestWSClient_Resources_SubscriptionsMap_ClearedWhenStreamDrops(t *testing.T) {
	conn := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), result: "0xsub456"}
	client := withWS(conn)

	if _, _, err := client.Subscribe(context.Background(), SubscribeQuery{On: SubscriptionNewHeads}); err != nil {
		t.Fatal(err)
	}

	stream := conn.Stream()
	close(conn.events)
	time.Sleep(50 * time.Millisecond) // let clearStream run

	client.mu.Lock()
	inner := client.subscriptions[stream]
	client.mu.Unlock()

	if len(inner) != 0 {
		t.Errorf("expected subscriptions[stream] empty after stream drop, got %d entries", len(inner))
	}
}

// TestWSClient_Resources_RejectSubscription_ClosesListener verifies that
// rejectSubscription closes the listener channel and removes both the
// listeners and subscriptions map entries.
func TestWSClient_Resources_RejectSubscription_ClosesListener(t *testing.T) {
	conn := &mockWSConnection{kind: transport.WS, events: make(chan transport.Message, 8), result: "0xsub789"}
	client := withWS(conn)

	subId, listener, err := client.Subscribe(context.Background(), SubscribeQuery{On: SubscriptionNewHeads})
	if err != nil {
		t.Fatal(err)
	}

	stream := conn.Stream()
	client.rejectSubscription(stream, subId)

	select {
	case _, ok := <-listener:
		if ok {
			t.Error("expected listener closed by rejectSubscription")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("listener not closed after rejectSubscription")
	}

	client.mu.Lock()
	_, inListeners := client.listeners[subId]
	_, inSubscriptions := client.subscriptions[stream][subId]
	client.mu.Unlock()

	if inListeners {
		t.Error("expected listener key removed from listeners map")
	}
	if inSubscriptions {
		t.Error("expected subscription key removed from subscriptions map")
	}
}
