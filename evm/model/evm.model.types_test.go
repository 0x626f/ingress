package model

import "testing"

func TestDecodeHexPreservesRawScalar(t *testing.T) {
	if got := DecodeHex([]byte("0x01")); got != "0x01" {
		t.Fatalf("hex=%s", got)
	}
}
