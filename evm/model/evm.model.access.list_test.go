package model

import "testing"

func TestDecodeAccessListResultPreservesExecutionErrors(t *testing.T) {
	result, err := DecodeAccessListResult([]byte(`{"accessList":[{"address":"0xa","storageKeys":["0x0"]}],"gasUsed":"0x5208","error":"execution reverted"}`))
	if err != nil || result.GasUsed != "0x5208" || result.Error != "execution reverted" || result.AccessList[0].StorageKeys[0] != "0x0" {
		t.Fatalf("result=%+v, error=%v", result, err)
	}
	if _, err := DecodeAccessListResult([]byte(`{`)); err == nil {
		t.Fatal("malformed JSON accepted")
	}
}
