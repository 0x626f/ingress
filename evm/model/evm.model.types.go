// Package model provides typed response structures for all EVM JSON-RPC calls
// and helpers to decode the raw bytes returned by [rpc.CoreClient] methods.
//
// CoreClient strips quotes from JSON string results and preserves objects and
// arrays as valid JSON, so structured Decode functions can unmarshal directly.
package model

import (
	"github.com/0x626f/ingress/jsonrpc"
)

// HexString is the decoded form of scalar hex results such as ChainId,
// BlockNumber, GetBalance, GetCode, GetStorageAt, Call, EstimateGas,
// SendRawTransaction, and GetTransactionCount.
// The raw bytes from CoreClient already represent the bare hex value
// (e.g. []byte("0x1")), so a simple string cast is sufficient:
//
//	hex := model.HexString(result)
type HexString = string

// DecodeHex converts a raw scalar result to a hex string.
func DecodeHex(data []byte) HexString {
	return string(data)
}

// decodeObject unmarshals the result into v.
func decodeObject(data []byte, v any) error {
	return jsonrpc.Unmarshal(data, v)
}
