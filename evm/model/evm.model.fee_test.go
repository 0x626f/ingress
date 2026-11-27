package model

import "testing"

func TestDecodeFeeHistoryPreservesQuantitiesAndRewards(t *testing.T) {
	history, err := DecodeFeeHistory([]byte(`{"oldestBlock":"0xa","baseFeePerGas":["0x1","0x2"],"gasUsedRatio":[0.5],"reward":[["0x3"]],"baseFeePerBlobGas":["0x4"],"blobGasUsedRatio":[0.25]}`))
	if err != nil || history.OldestBlock != "0xa" || history.Reward[0][0] != "0x3" || history.BlobGasUsedRatio[0] != 0.25 {
		t.Fatalf("history=%+v, error=%v", history, err)
	}
	if _, err := DecodeFeeHistory([]byte(`{"oldestBlock":`)); err == nil {
		t.Fatal("malformed JSON accepted")
	}
}
