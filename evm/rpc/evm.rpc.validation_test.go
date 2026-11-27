package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"testing"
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
			conn := okHTTP()
			_, err := test.call(withHTTP(conn))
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
		conn := okHTTP()
		_, err := withHTTP(conn).EstimateGas(context.Background(), EstimateGasQuery{Value: "invalid"})
		if err == nil || err.Error() != "eth_estimateGas: value must be a decimal or 0x-prefixed quantity" {
			t.Fatalf("unexpected error: %v", err)
		}
		if conn.callCount != 0 {
			t.Fatal("invalid estimate gas quantity reached transport")
		}
	})

	t.Run("storage slot", func(t *testing.T) {
		conn := okHTTP()
		query := GetStorageQuery{AddressedQuery: AddressedQuery{Address: validAddress}, Slot: "invalid"}
		_, err := withHTTP(conn).GetStorageAt(context.Background(), query)
		if err == nil || err.Error() != "eth_getStorageAt: slot must be a decimal or 0x-prefixed quantity" {
			t.Fatalf("unexpected error: %v", err)
		}
		if conn.callCount != 0 {
			t.Fatal("invalid storage slot reached transport")
		}
	})

	t.Run("block number", func(t *testing.T) {
		conn := okHTTP()
		_, err := withHTTP(conn).GetBlockByNumber(context.Background(), BlockQuery{Number: "invalid"})
		if err == nil || err.Error() != "eth_getBlockByNumber: block number must be a decimal or 0x-prefixed quantity" {
			t.Fatalf("unexpected error: %v", err)
		}
		if conn.callCount != 0 {
			t.Fatal("invalid block number reached transport")
		}
	})
}

func TestWSClient_SubscribeAndUnsubscribe_RejectMissingRequiredFields(t *testing.T) {
	conn := okWS()
	client := withWS(conn)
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
		{name: "Subscribe", query: SubscribeQuery{On: "unknown"}},
	}
	for index, fixture := range tests {
		t.Run(fmt.Sprintf("%s/%d", fixture.name, index), func(t *testing.T) {
			mock := okHTTP()
			var client CoreClient = withHTTP(mock)
			ws := okWS()
			defer close(ws.events)
			if fixture.name == "Subscribe" {
				client = withWS(ws)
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
		{}, {BlockCount: "0"}, {BlockCount: "-1"}, {BlockCount: "0x"},
		{BlockCount: "1", NewestBlock: "wrong"},
		{BlockCount: "1", RewardPercentiles: []float64{51, 50}},
		{BlockCount: "1", RewardPercentiles: []float64{-1}},
		{BlockCount: "1", RewardPercentiles: []float64{101}},
		{BlockCount: "1", RewardPercentiles: []float64{math.NaN()}},
		{BlockCount: "1", RewardPercentiles: []float64{math.Inf(1)}},
	} {
		mock := okHTTP()
		_, err := withHTTP(mock).FeeHistory(context.Background(), query)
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
			mock := okHTTP()
			_, err := invokeMethodFixture(t, withHTTP(mock), fixture)
			if !errors.Is(err, ErrInvalidQuery) || mock.callCount != 0 {
				t.Fatalf("error=%v; calls=%d", err, mock.callCount)
			}
		})
	}
}

func TestFilterMethodsRejectMissingIDsBeforeIO(t *testing.T) {
	for _, name := range []string{"GetFilterChanges", "GetFilterLogs", "UninstallFilter"} {
		mock := okHTTP()
		_, err := invokeMethodFixture(t, withHTTP(mock), methodFixture{name: name, query: FilterQuery{}})
		if !errors.Is(err, ErrInvalidQuery) || mock.callCount != 0 {
			t.Fatalf("%s error=%v, calls=%d", name, err, mock.callCount)
		}
	}
	mock := okHTTP()
	_, err := withHTTP(mock).NewFilter(context.Background(), LogsQuery{BlockHash: "0xb", ToBlock: "latest"})
	if !errors.Is(err, ErrInvalidQuery) || mock.callCount != 0 {
		t.Fatalf("new filter error=%v, calls=%d", err, mock.callCount)
	}
}
