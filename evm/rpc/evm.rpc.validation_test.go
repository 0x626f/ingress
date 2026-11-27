package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/0x626f/ingress/evm/model"
)

func TestClient_RequiredFieldsRejectEmptyValuesLocally(t *testing.T) {
	tests := []struct {
		name string
		call func(*ThinClient) ([]byte, error)
		want string
	}{
		{
			name: "get balance address",
			call: func(client *ThinClient) ([]byte, error) {
				return client.GetBalance(context.Background(), BalanceQuery{})
			},
			want: "eth_getBalance: address is required",
		},
		{
			name: "get code address",
			call: func(client *ThinClient) ([]byte, error) {
				return client.GetCode(context.Background(), CodeQuery{})
			},
			want: "eth_getCode: address is required",
		},
		{
			name: "storage address",
			call: func(client *ThinClient) ([]byte, error) {
				return client.GetStorageAt(context.Background(), GetStorageQuery{Slot: "0x0"})
			},
			want: "eth_getStorageAt: address is required",
		},
		{
			name: "storage slot",
			call: func(client *ThinClient) ([]byte, error) {
				return client.GetStorageAt(context.Background(), GetStorageQuery{AddressedQuery: AddressedQuery{Address: validAddress}})
			},
			want: "eth_getStorageAt: slot is required",
		},
		{
			name: "signed transaction",
			call: func(client *ThinClient) ([]byte, error) {
				return client.SendRawTransaction(context.Background(), TransactionQuery{})
			},
			want: "eth_sendRawTransaction: signed transaction is required",
		},
		{
			name: "transaction lookup hash",
			call: func(client *ThinClient) ([]byte, error) {
				return client.GetTransactionByHash(context.Background(), TransactionQuery{})
			},
			want: "eth_getTransactionByHash: transaction hash is required",
		},
		{
			name: "receipt hash",
			call: func(client *ThinClient) ([]byte, error) {
				return client.GetTransactionReceipt(context.Background(), TransactionQuery{})
			},
			want: "eth_getTransactionReceipt: transaction hash is required",
		},
		{
			name: "transaction count address",
			call: func(client *ThinClient) ([]byte, error) {
				return client.GetTransactionCount(context.Background(), AddressedQuery{})
			},
			want: "eth_getTransactionCount: address is required",
		},
		{
			name: "block hash",
			call: func(client *ThinClient) ([]byte, error) {
				return client.GetBlockByHash(context.Background(), BlockQuery{})
			},
			want: "eth_getBlockByHash: block hash is required",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			conn := okHTTP(t)
			_, err := test.call(withHTTP(t, conn))
			if err == nil || err.Error() != test.want {
				t.Fatalf("expected %q, got %v", test.want, err)
			}
			if conn.callCount != 0 {
				t.Fatalf("invalid request must not reach the transport, got %d calls", conn.callCount)
			}
		})
	}
}

func TestClient_InvalidQuantitiesReturnLocalErrorsInsteadOfEmptyFields(t *testing.T) {
	t.Run("estimate gas", func(t *testing.T) {
		conn := okHTTP(t)
		_, err := withHTTP(t, conn).EstimateGas(context.Background(), EstimateGasQuery{Value: "invalid"})
		if err == nil || err.Error() != "eth_estimateGas: value must be a decimal or 0x-prefixed quantity" {
			t.Fatalf("unexpected error: %v", err)
		}
		if conn.callCount != 0 {
			t.Fatal("invalid estimate gas quantity reached transport")
		}
	})

	t.Run("storage slot", func(t *testing.T) {
		conn := okHTTP(t)
		query := GetStorageQuery{AddressedQuery: AddressedQuery{Address: validAddress}, Slot: "invalid"}
		_, err := withHTTP(t, conn).GetStorageAt(context.Background(), query)
		if err == nil || err.Error() != "eth_getStorageAt: slot must be a decimal or 0x-prefixed quantity" {
			t.Fatalf("unexpected error: %v", err)
		}
		if conn.callCount != 0 {
			t.Fatal("invalid storage slot reached transport")
		}
	})

	t.Run("block number", func(t *testing.T) {
		conn := okHTTP(t)
		_, err := withHTTP(t, conn).GetBlockByNumber(context.Background(), BlockQuery{Number: "invalid"})
		if err == nil || err.Error() != "eth_getBlockByNumber: block number must be a decimal or 0x-prefixed quantity" {
			t.Fatalf("unexpected error: %v", err)
		}
		if conn.callCount != 0 {
			t.Fatal("invalid block number reached transport")
		}
	})
}

func TestWSClient_SubscribeAndUnsubscribe_RejectMissingRequiredFields(t *testing.T) {
	conn := okWS(t)
	client := withWS(t, conn)
	if _, _, err := client.Subscribe(context.Background(), SubscribeQuery{}); err == nil || err.Error() != "eth_subscribe: subscription type is required" {
		t.Fatalf("unexpected subscribe error: %v", err)
	}
	if _, err := client.UnSubscribe(context.Background(), UnSubscribeQuery{}); err == nil || err.Error() != "eth_unsubscribe: subscription ID is required" {
		t.Fatalf("unexpected unsubscribe error: %v", err)
	}
	if conn.callCount != 0 {
		t.Fatalf("invalid subscription requests must not reach transport, got %d calls", conn.callCount)
	}
}

func TestExtendedQueriesRejectConflictingInputsBeforeIO(t *testing.T) {
	tests := []methodFixture{
		{name: "Call", query: CallQuery{Input: "0xa", Data: "0xb"}},
		{name: "EstimateGas", query: EstimateGasQuery{Input: "0xa", Data: "0xb"}},
		{name: "Call", query: CallQuery{StateOverride: map[string]AccountOverride{"0xa": {State: map[string]string{}, StateDiff: map[string]string{}}}}},
		{name: "EstimateGas", query: EstimateGasQuery{StateOverride: map[string]AccountOverride{"0xa": {Nonce: "bad"}}}},
		{name: "Call", query: CallQuery{StateOverride: map[string]AccountOverride{"0xa": {Balance: "-1"}}}},
		{name: "Call", query: CallQuery{BlockOverrides: &BlockOverrides{Time: "0x"}}},
		{name: "Call", query: CallQuery{OnBlockQuery: OnBlockQuery{BlockTag: "latest", BlockHash: "0xb"}}},
		{name: "Call", query: CallQuery{OnBlockQuery: OnBlockQuery{RequireCanonical: true}}},
		{name: "Call", query: CallQuery{Gas: "0xzz"}},
		{name: "GetLogs", query: LogsQuery{BlockHash: "0xb", FromBlock: "latest"}},
		{name: "GetLogs", query: LogsQuery{Topics: []string{"0xa"}, TopicFilter: [][]string{{"0xb"}}}},
		{name: "Subscribe", query: SubscribeQuery{On: SubscriptionLogs, Topics: []string{"0xa"}, TopicFilter: [][]string{{"0xb"}}}},
		{name: "Subscribe", query: SubscribeQuery{On: SubscriptionLogs, FullTransactions: true}},
		{name: "Subscribe", query: SubscribeQuery{On: SubscriptionSyncing, Address: "0xa"}},
		{name: "Subscribe", query: SubscribeQuery{On: SubscriptionNewPendingTransactions, Address: "0xa"}},
	}
	for index, fixture := range tests {
		t.Run(fmt.Sprintf("%s/%d", fixture.name, index), func(t *testing.T) {
			mock := okHTTP(t)
			var client CoreClient = withHTTP(t, mock)
			ws := okWS(t)
			defer close(ws.events)
			if fixture.name == "Subscribe" {
				client = withWS(t, ws)
			}
			_, err := invokeMethodFixture(t, client, fixture)
			if !errors.Is(err, ErrInvalidQuery) {
				t.Fatalf("error = %v; want ErrInvalidQuery", err)
			}
			if mock.callCount != 0 || ws.callCount != 0 {
				t.Fatal("invalid query performed I/O")
			}
		})
	}
}

func TestFeeHistoryRejectsInvalidInputsBeforeIO(t *testing.T) {
	for _, query := range []FeeHistoryQuery{
		{}, {BlockCount: "-1"}, {BlockCount: "0x"},
		{BlockCount: "1", NewestBlock: "wrong"},
		{BlockCount: "1", RewardPercentiles: []float64{51, 50}},
		{BlockCount: "1", RewardPercentiles: []float64{50, 50}},
		{BlockCount: "1", RewardPercentiles: []float64{-1}},
		{BlockCount: "1", RewardPercentiles: []float64{101}},
		{BlockCount: "1", RewardPercentiles: []float64{math.NaN()}},
		{BlockCount: "1", RewardPercentiles: []float64{math.Inf(1)}},
	} {
		mock := okHTTP(t)
		_, err := withHTTP(t, mock).FeeHistory(context.Background(), query)
		if !errors.Is(err, ErrInvalidQuery) || mock.callCount != 0 {
			t.Fatalf("error=%v; calls=%d", err, mock.callCount)
		}
	}
}

func TestPriorityTwoRejectsInvalidInputsBeforeIO(t *testing.T) {
	for index, fixture := range []methodFixture{
		{name: "GetBlockTransactionCountByHash", query: BlockQuery{}},
		{name: "GetBlockTransactionCountByNumber", query: BlockQuery{Hash: "0xb"}},
		{name: "GetBlockTransactionCountByNumber", query: BlockQuery{Number: "-1"}},
		{name: "GetBlockTransactionCountByNumber", query: BlockQuery{Number: "1", OnBlockQuery: OnBlockQuery{BlockTag: "latest"}}},
		{name: "GetBlockReceipts", query: BlockQuery{Hash: "0xa", OnBlockQuery: OnBlockQuery{BlockHash: "0xb"}}},
		{name: "GetBlockReceipts", query: BlockQuery{Hash: "0xa", Number: "1"}},
		{name: "GetBlockReceipts", query: BlockQuery{OnBlockQuery: OnBlockQuery{RequireCanonical: true}}},
		{name: "GetTransactionByBlockHashAndIndex", query: BlockIndexQuery{BlockQuery: BlockQuery{Hash: "0xb"}}},
		{name: "GetTransactionByBlockNumberAndIndex", query: BlockIndexQuery{Index: "-1"}},
		{name: "GetUncleCountByBlockHash", query: BlockQuery{}},
		{name: "GetProof", query: ProofQuery{}},
		{name: "GetProof", query: ProofQuery{AddressedQuery: AddressedQuery{Address: "0xa", OnBlockQuery: OnBlockQuery{BlockTag: "latest", BlockHash: "0xb"}}}},
		{name: "CreateAccessList", query: CallQuery{StateOverride: map[string]AccountOverride{}}},
		{name: "CreateAccessList", query: CallQuery{BlockOverrides: &BlockOverrides{}}},
		{name: "CreateAccessList", query: CallQuery{Input: "0xa", Data: "0xb"}},
		{name: "SimulateV1", query: SimulateV1Query{}},
		{name: "SimulateV1", query: SimulateV1Query{Payload: json.RawMessage(`[]`)}},
		{name: "SimulateV1", query: SimulateV1Query{Payload: json.RawMessage(`null`)}},
		{name: "SimulateV1", query: SimulateV1Query{Payload: json.RawMessage(`{} trailing`)}},
		{name: "Sha3", query: Sha3Query{}},
		{name: "Sha3", query: Sha3Query{Data: "0x1"}},
		{name: "Sha3", query: Sha3Query{Data: "0xgg"}},
	} {
		t.Run(fmt.Sprintf("%s/%d", fixture.name, index), func(t *testing.T) {
			mock := okHTTP(t)
			_, err := invokeMethodFixture(t, withHTTP(t, mock), fixture)
			if !errors.Is(err, ErrInvalidQuery) || mock.callCount != 0 {
				t.Fatalf("error=%v; calls=%d", err, mock.callCount)
			}
		})
	}
}

func TestFilterMethodsRejectMissingIDsBeforeIO(t *testing.T) {
	for _, name := range []string{"GetFilterChanges", "GetFilterLogs", "UninstallFilter"} {
		mock := okHTTP(t)
		_, err := invokeMethodFixture(t, withHTTP(t, mock), methodFixture{name: name, query: FilterQuery{}})
		if !errors.Is(err, ErrInvalidQuery) || mock.callCount != 0 {
			t.Fatalf("%s error=%v, calls=%d", name, err, mock.callCount)
		}
	}
	mock := okHTTP(t)
	_, err := withHTTP(t, mock).NewFilter(context.Background(), LogsQuery{BlockHash: "0xb", ToBlock: "latest"})
	if !errors.Is(err, ErrInvalidQuery) || mock.callCount != 0 {
		t.Fatalf("new filter error=%v, calls=%d", err, mock.callCount)
	}
}

func TestBatchValidatesAllElementsBeforeIO(t *testing.T) {
	for _, call := range []BatchCall{
		{Method: "debug_traceTransaction"},
		{Method: subscribe, Query: SubscribeQuery{On: SubscriptionNewHeads}},
		{Method: unsubscribe, Query: UnSubscribeQuery{Subscription: "0xf"}},
		{Method: newFilter, Query: LogsQuery{}}, {Method: newBlockFilter}, {Method: newPendingTransactionFilter},
		{Method: getBalance, Query: CodeQuery{}}, {Method: getBalance},
		{Method: chainId, Query: BalanceQuery{}},
		{Method: getProof, Query: ProofQuery{}},
		{Method: simulateV1, Query: SimulateV1Query{Payload: json.RawMessage(`[]`)}},
	} {
		t.Run(call.Method, func(t *testing.T) {
			mock := okHTTP(t)
			_, err := withHTTP(t, mock).Batch(context.Background(), []BatchCall{{Method: chainId}, call})
			if !errors.Is(err, ErrInvalidQuery) || mock.callCount != 0 {
				t.Fatalf("error=%v, calls=%d", err, mock.callCount)
			}
		})
	}
}

func TestQueriesLeaveCollectionLengthsToCallers(t *testing.T) {
	const count = 1025
	addresses := make([]string, count)
	topics := make([][]string, count)
	percentiles := make([]float64, count)
	calls := make([]BatchCall, count)
	for index := 0; index < count; index++ {
		addresses[index] = fmt.Sprintf("0x%x", index)
		topics[index] = []string{"0xt"}
		percentiles[index] = 100 * float64(index) / float64(count-1)
		calls[index] = BatchCall{Method: chainId}
	}
	for _, fixture := range []methodFixture{
		{name: "GetLogs", query: LogsQuery{Addresses: addresses, TopicFilter: topics}},
		{name: "Call", query: CallQuery{AccessList: []model.AccessListEntry{{Address: "0xa", StorageKeys: addresses}}}},
		{name: "GetProof", query: ProofQuery{AddressedQuery: AddressedQuery{Address: "0xa"}, StorageKeys: addresses}},
		{name: "FeeHistory", query: FeeHistoryQuery{BlockCount: "1000000", RewardPercentiles: percentiles}},
	} {
		mock := okHTTP(t)
		if _, err := invokeMethodFixture(t, withHTTP(t, mock), fixture); err != nil {
			t.Fatalf("%s: %v", fixture.name, err)
		}
		if mock.callCount != 1 {
			t.Fatalf("%s calls=%d; want 1", fixture.name, mock.callCount)
		}
	}
	mock := okHTTP(t)
	mock.response = []byte(`[]`)
	results, err := withHTTP(t, mock).Batch(context.Background(), calls)
	if err != nil || len(results) != count || mock.callCount != 1 {
		t.Fatalf("batch results=%d, error=%v, calls=%d", len(results), err, mock.callCount)
	}
}
