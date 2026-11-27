// Package model provides typed response structures for all EVM JSON-RPC calls
// and helpers to decode the raw bytes returned by [rpc.CoreClient] methods.
//
// CoreClient strips quotes from JSON string results and preserves objects and
// arrays as valid JSON, so structured Decode functions can unmarshal directly.
package model

// Log is a single event log entry as returned by eth_getLogs or embedded
// inside a [Receipt].
type Log struct {
	// Address is the contract that emitted the event.
	Address string `json:"address"`
	// Topics is the indexed event signature and up to three indexed parameters.
	Topics []string `json:"topics"`
	// Data contains the ABI-encoded non-indexed parameters.
	Data string `json:"data"`
	// BlockNumber is the block in which the log was included.
	BlockNumber string `json:"blockNumber"`
	// TransactionHash is the hash of the transaction that produced this log.
	TransactionHash string `json:"transactionHash"`
	// TransactionIndex is the position of the transaction within its block.
	TransactionIndex string `json:"transactionIndex"`
	// BlockHash is the hash of the block containing this log.
	BlockHash string `json:"blockHash"`
	// LogIndex is the position of this log within the block.
	LogIndex string `json:"logIndex"`
	// Removed is true when the log was reverted due to a chain re-org.
	Removed bool `json:"removed"`
}

// DecodeLogs parses the raw result of eth_getLogs into a slice of Log values.
func DecodeLogs(data []byte) ([]Log, error) {
	var v []Log
	if err := decodeObject(data, &v); err != nil {
		return nil, err
	}
	return v, nil
}
