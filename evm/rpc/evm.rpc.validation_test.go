package rpc

import (
	"context"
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
