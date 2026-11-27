package model

import "testing"

func TestDecodeLogsPreservesRemovedAndTopics(t *testing.T) {
	logs, err := DecodeLogs([]byte(`[{"removed":true,"topics":["0xa"]}]`))
	if err != nil || len(logs) != 1 || !logs[0].Removed || logs[0].Topics[0] != "0xa" {
		t.Fatalf("logs=%+v, error=%v", logs, err)
	}
	if _, err := DecodeLogs([]byte(`{}`)); err == nil {
		t.Fatal("object accepted as logs")
	}
}
