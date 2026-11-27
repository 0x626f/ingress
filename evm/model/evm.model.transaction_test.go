package model

import "testing"

func TestDecodeTransactionPreservesAccessList(t *testing.T) {
	transaction, err := DecodeTransaction([]byte(`{"hash":"0xa","accessList":[{"address":"0xb","storageKeys":["0x0"]}]}`))
	if err != nil || transaction.Hash != "0xa" || transaction.AccessList[0].StorageKeys[0] != "0x0" {
		t.Fatalf("transaction=%+v, error=%v", transaction, err)
	}
	if _, err := DecodeTransaction([]byte(`[]`)); err == nil {
		t.Fatal("array accepted as transaction")
	}
}
