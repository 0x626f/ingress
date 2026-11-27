package rpc

import (
	"fmt"

	"github.com/mr-tron/base58"
)

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// EncodeBase58 returns the Bitcoin/Solana base58 encoding for binary values
// such as public keys, signatures, and transaction identifiers.
func EncodeBase58(data []byte) string {
	return base58.Encode(data)
}

// DecodeBase58 decodes a Bitcoin/Solana base58 value.
func DecodeBase58(encoded string) ([]byte, error) {
	return base58.Decode(encoded)
}

// Base58EncodedValue is the common tuple shape for explicitly encoded Solana
// binary data: ["<base58 data>", "base58"].
type Base58EncodedValue [2]string

// NewBase58EncodedValue encodes data into a base58 encoded-data tuple.
func NewBase58EncodedValue(data []byte) Base58EncodedValue {
	return Base58EncodedValue{EncodeBase58(data), "base58"}
}

// Decode decodes the first tuple element as base58.
func (value Base58EncodedValue) Decode() ([]byte, error) {
	if value[1] != "" && value[1] != "base58" {
		return nil, fmt.Errorf("unsupported encoding %q", value[1])
	}
	return DecodeBase58(value[0])
}
