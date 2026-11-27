package model

import "testing"

func TestDecodeSyncStatusDistinguishesFalseAndProgress(t *testing.T) {
	status, err := DecodeSyncStatus([]byte(`false`))
	if err != nil || status.Syncing {
		t.Fatalf("status=%+v, error=%v", status, err)
	}
	status, err = DecodeSyncStatus([]byte(`{"startingBlock":"0x0","currentBlock":"0x1","highestBlock":"0x2"}`))
	if err != nil || !status.Syncing || status.HighestBlock != "0x2" {
		t.Fatalf("status=%+v, error=%v", status, err)
	}
	for _, raw := range []string{`true`, `null`, `[]`, `"false"`, `{`} {
		if _, err := DecodeSyncStatus([]byte(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}
