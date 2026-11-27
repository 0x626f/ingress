package rpc

import (
	"context"
	"errors"
	"testing"

	"github.com/0x626f/ingress/transport"
)

func TestFilterCallsRetainCreatingResourceAfterDefaultChanges(t *testing.T) {
	first, missing, firstRequests := filterNode(t, "first")
	second, _, secondRequests := filterNode(t, "second")
	switchable := &switchableConnection{Connection: first}
	manager := new(transport.ConnectionManager).AddConnection(switchable).AddConnection(second)
	client := newThinClient(transport.HTTP, manager, new(transport.SequenceGenerator), 0)
	ctx := context.Background()
	for _, fixture := range []methodFixture{
		{name: "NewFilter", query: LogsQuery{}},
		{name: "NewBlockFilter"},
		{name: "NewPendingTransactionFilter"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			// Restore first as the creating default in a fresh pool.
			manager = new(transport.ConnectionManager).AddConnection(switchable).AddConnection(second)
			client = newThinClient(transport.HTTP, manager, new(transport.SequenceGenerator), 0)
			id, err := invokeMethodFixture(t, client, fixture)
			if err != nil {
				t.Fatal(err)
			}
			switchable.fail.Store(true)
			if _, err := client.BlockNumber(ctx); err != nil {
				t.Fatal(err)
			}
			switchable.fail.Store(false)
			before := secondRequests.Load()
			for _, name := range []string{"GetFilterChanges", "GetFilterLogs"} {
				result, err := invokeMethodFixture(t, client, methodFixture{name: name, query: FilterQuery{FilterID: string(id)}})
				if err != nil || string(result) != "first" {
					t.Fatalf("%s result=%s, error=%v", name, result, err)
				}
			}
			if secondRequests.Load() != before {
				t.Fatal("known filter reached default resource")
			}
			result, err := client.GetFilterChanges(ctx, FilterQuery{FilterID: "unknown"})
			if err != nil || string(result) != "second" {
				t.Fatalf("unknown result=%s, error=%v", result, err)
			}
			missing.Store(true)
			_, err = client.GetFilterChanges(ctx, FilterQuery{FilterID: string(id)})
			var nodeError *APIError
			if !errors.As(err, &nodeError) || nodeError.Code != -32000 || nodeError.Message != "filter not found" {
				t.Fatalf("node error changed: %v", err)
			}
			missing.Store(false)
			if client.filterConnection(string(id)) != nil {
				t.Fatal("expired filter mapping retained")
			}
		})
	}
	if firstRequests.Load() == 0 {
		t.Fatal("creating resource was not used")
	}
}

func TestUninstallFilterRemovesAffinity(t *testing.T) {
	connection, _, _ := filterNode(t, "false")
	manager := new(transport.ConnectionManager).AddConnection(connection)
	client := newThinClient(transport.HTTP, manager, new(transport.SequenceGenerator), 0)
	id, err := client.NewBlockFilter(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.UninstallFilter(context.Background(), FilterQuery{FilterID: string(id)}); err != nil {
		t.Fatal(err)
	}
	if client.filterConnection(string(id)) != nil {
		t.Fatal("uninstalled mapping retained")
	}
}

func TestRawClientSharesFilterRoutesAcrossHTTPAccessors(t *testing.T) {
	client := fixtureHTTPClient(t, func(payload []byte) []byte { return rpcResp(t, parseReq(t, payload).ID, "0xf") })
	raw, err := NewRawClient(&ClientConfig{Resources: []string{"http://unused.invalid"}})
	if err != nil {
		t.Fatal(err)
	}
	raw.http = client.manager
	first, second := raw.HTTP(), raw.HTTP()
	id, err := first.NewBlockFilter(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if second.filterConnection(string(id)) == nil {
		t.Fatal("HTTP accessor lost filter affinity")
	}
}
