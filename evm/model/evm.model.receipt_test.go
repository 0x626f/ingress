package model

import "testing"

func TestDecodeReceiptIncludesLogs(t *testing.T) {
	receipt, err := DecodeReceipt([]byte(`{"transactionHash":"0xa","status":"0x1","logs":[{"address":"0xb"}]}`))
	if err != nil || receipt.Status != "0x1" || receipt.Logs[0].Address != "0xb" {
		t.Fatalf("receipt=%+v, error=%v", receipt, err)
	}
	if _, err := DecodeReceipt([]byte(`[]`)); err == nil {
		t.Fatal("array accepted as receipt")
	}
}
