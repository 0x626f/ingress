package rpc

import (
	"bytes"
	"testing"

	"github.com/0x626f/ingress/jsonrpc"
)

func TestBase58Helpers(t *testing.T) {
	raw := []byte("solana transaction bytes")
	encoded := EncodeBase58(raw)

	decoded, err := DecodeBase58(encoded)
	if err != nil {
		t.Fatalf("DecodeBase58: %v", err)
	}
	if !bytes.Equal(decoded, raw) {
		t.Fatalf("decoded bytes mismatch")
	}
}

func TestBase58Helpers_LeadingZeroes(t *testing.T) {
	raw := []byte{0, 0, 1, 2, 3, 4}
	encoded := EncodeBase58(raw)
	if encoded[:2] != "11" {
		t.Fatalf("expected leading zeroes encoded as 1s, got %q", encoded)
	}

	decoded, err := DecodeBase58(encoded)
	if err != nil {
		t.Fatalf("DecodeBase58: %v", err)
	}
	if !bytes.Equal(decoded, raw) {
		t.Fatalf("decoded bytes mismatch")
	}
}

func TestBase58EncodedValue(t *testing.T) {
	raw := []byte{1, 2, 3, 4}
	value := NewBase58EncodedValue(raw)
	if value[1] != "base58" {
		t.Fatalf("expected base58 encoding, got %q", value[1])
	}

	encoded, err := jsonrpc.Marshal(value)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(encoded) != `["2VfUX","base58"]` {
		t.Fatalf("unexpected JSON: %s", encoded)
	}

	decoded, err := value.Decode()
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if !bytes.Equal(decoded, raw) {
		t.Fatalf("decoded bytes mismatch")
	}
}

func TestBase58EncodedValue_UnsupportedEncoding(t *testing.T) {
	value := Base58EncodedValue{"2VfUX", "base64"}
	if _, err := value.Decode(); err == nil {
		t.Fatal("expected unsupported encoding error")
	}
}

func TestDecodeBase58_InvalidCharacter(t *testing.T) {
	if _, err := DecodeBase58("0OIl"); err == nil {
		t.Fatal("expected invalid character error")
	}
}
