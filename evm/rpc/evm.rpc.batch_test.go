package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/0x626f/ingress/jsonrpc"
	"github.com/0x626f/ingress/transport"
)

func TestBatchUsesEverySupportedTypedBuilder(t *testing.T) {
	var fixtures []methodFixture
	var calls []BatchCall
	for _, fixture := range allMethodFixtures(t) {
		switch fixture.method {
		case subscribe, unsubscribe, newFilter, newBlockFilter, newPendingTransactionFilter:
			continue
		}
		fixtures = append(fixtures, fixture)
		calls = append(calls, BatchCall{Method: fixture.method, Query: fixture.query})
	}
	client := fixtureHTTPClient(t, func(payload []byte) []byte {
		var frames []json.RawMessage
		if err := jsonrpc.Unmarshal(payload, &frames); err != nil {
			t.Errorf("batch: %v", err)
			return []byte(`[]`)
		}
		if len(frames) != len(fixtures) {
			t.Errorf("frames=%d; want %d", len(frames), len(fixtures))
			return []byte(`[]`)
		}
		responses := make([]json.RawMessage, len(frames))
		for index, frame := range frames {
			fixture := fixtures[index]
			want := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`, index+1, fixture.method, fixture.params)
			if string(frame) != want {
				t.Errorf("element %d=%s; want %s", index, frame, want)
			}
			// Reverse the reply order; each result still carries its input index.
			responses[len(responses)-index-1] = rpcResp(t, uint(index+1), fmt.Sprint(index))
		}
		result, err := jsonrpc.Marshal(responses)
		if err != nil {
			t.Error(err)
		}
		return result
	})
	results, err := client.Batch(context.Background(), calls)
	if err != nil {
		t.Fatal(err)
	}
	for index, result := range results {
		if result.Err != nil || string(result.Result) != fmt.Sprint(index) {
			t.Fatalf("element %d=%+v", index, result)
		}
	}
}

func TestBatchMatchesErrorsNullResultsAndMissingIDs(t *testing.T) {
	client := fixtureHTTPClient(t, func(payload []byte) []byte {
		return []byte(`[{"id":3,"result":null},{"id":2,"error":{"code":-32000,"message":"failed"}},{"id":1,"result":[1,true]},{"id":999,"result":"ignore"}]`)
	})
	calls := make([]BatchCall, 4)
	for index := range calls {
		calls[index] = BatchCall{Method: chainId}
	}
	results, err := client.Batch(context.Background(), calls)
	if err != nil {
		t.Fatal(err)
	}
	if string(results[0].Result) != `[1,true]` || results[0].Err != nil {
		t.Fatalf("first=%+v", results[0])
	}
	var nodeError *APIError
	if !errors.As(results[1].Err, &nodeError) || nodeError.Code != -32000 {
		t.Fatalf("second=%+v", results[1])
	}
	if results[2].Result != nil || results[2].Err != nil {
		t.Fatalf("third=%+v", results[2])
	}
	if !errors.Is(results[3].Err, ErrMissingBatchResponse) {
		t.Fatalf("fourth=%+v", results[3])
	}
}

func TestBatchRejectsMalformedReplies(t *testing.T) {
	for _, response := range []string{`{}`, `null`, ``, `[{`, `[true]`} {
		t.Run(response, func(t *testing.T) {
			client := fixtureHTTPClient(t, func([]byte) []byte { return []byte(response) })
			_, err := client.Batch(context.Background(), []BatchCall{{Method: chainId}})
			if !errors.Is(err, ErrInvalidBatchResponse) {
				t.Fatalf("error=%v; want ErrInvalidBatchResponse", err)
			}
		})
	}
}

func TestBatchMarksDuplicateResponseIDs(t *testing.T) {
	client := fixtureHTTPClient(t, func([]byte) []byte { return []byte(`[{"id":1,"result":"first"},{"id":1,"result":"second"}]`) })
	results, err := client.Batch(context.Background(), []BatchCall{{Method: chainId}})
	if err != nil || !errors.Is(results[0].Err, ErrInvalidBatchResponse) {
		t.Fatalf("results=%+v, error=%v", results, err)
	}
}

func TestBatchReturnsTransportErrorsAndSendsNothingWhenEmpty(t *testing.T) {
	connection := failConn(t, transport.HTTP)
	client := withHTTP(t, connection)
	if _, err := client.Batch(context.Background(), []BatchCall{{Method: chainId}}); !errors.Is(err, connection.err) {
		t.Fatalf("error=%v", err)
	}
	before := connection.callCount
	results, err := client.Batch(context.Background(), nil)
	if err != nil || results == nil || len(results) != 0 || connection.callCount != before {
		t.Fatalf("empty results=%+v, error=%v, calls=%d", results, err, connection.callCount)
	}
	ws := newThinClient(transport.WS, nil, new(transport.SequenceGenerator), 0)
	if _, err := ws.Batch(context.Background(), []BatchCall{{Method: chainId}}); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("WS error=%v", err)
	}
	if results, err := ws.Batch(context.Background(), nil); err != nil || results == nil {
		t.Fatalf("empty WS=%v, %v", results, err)
	}
}

func TestBatchRetainsFilterAffinityAcrossResources(t *testing.T) {
	var firstRequests, secondRequests atomic.Int32
	node := func(label string, counter *atomic.Int32) *ThinClient {
		return fixtureHTTPClient(t, func(payload []byte) []byte {
			counter.Add(1)
			if payload[0] != '[' {
				return rpcResp(t, parseReq(t, payload).ID, "0xf")
			}
			var frames []json.RawMessage
			if err := jsonrpc.Unmarshal(payload, &frames); err != nil {
				t.Error(err)
			}
			responses := make([]json.RawMessage, len(frames))
			for index, frame := range frames {
				responses[index] = rpcResp(t, parseReq(t, frame).ID, label)
			}
			result, _ := jsonrpc.Marshal(responses)
			return result
		})
	}
	first, second := node("first", &firstRequests), node("second", &secondRequests)
	// Each local server is represented by its own real HTTP connection.
	// Retain the selected connection from the first client's pool.
	_, _, _, connection, err := first.manager.SendWithConnection(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"eth_blockNumber","params":[]}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	second.filters.connections["0xf"] = connection
	results, err := second.Batch(context.Background(), []BatchCall{{Method: getFilterChanges, Query: FilterQuery{FilterID: "0xf"}}, {Method: chainId}, {Method: uninstallFilter, Query: FilterQuery{FilterID: "0xf"}}})
	if err != nil {
		t.Fatal(err)
	}
	for index, want := range []string{"first", "second", "first"} {
		if string(results[index].Result) != want {
			t.Fatalf("result %d=%s; want %s", index, results[index].Result, want)
		}
	}
	if second.filterConnection("0xf") != nil {
		t.Fatal("batch uninstall retained route")
	}
	if firstRequests.Load() != 2 || secondRequests.Load() != 1 {
		t.Fatalf("requests=%d, %d", firstRequests.Load(), secondRequests.Load())
	}
}
