// Package model provides typed response structures for all EVM JSON-RPC calls
// and helpers to decode the raw bytes returned by [rpc.CoreClient] methods.
//
// CoreClient strips quotes from JSON string results and preserves objects and
// arrays as valid JSON, so structured Decode functions can unmarshal directly.
package model

// Receipt is the transaction receipt returned by eth_getTransactionReceipt.
type Receipt struct {
	// TransactionHash is the hash of the transaction.
	TransactionHash string `json:"transactionHash"`
	// TransactionIndex is the position of the transaction within its block.
	TransactionIndex string `json:"transactionIndex"`
	// BlockHash is the hash of the block containing the transaction.
	BlockHash string `json:"blockHash"`
	// BlockNumber is the number of the block containing the transaction.
	BlockNumber string `json:"blockNumber"`
	// From is the sender address.
	From string `json:"from"`
	// To is the recipient address. Empty for contract-creation transactions.
	To string `json:"to"`
	// CumulativeGasUsed is the total gas used in the block up to and including this transaction.
	CumulativeGasUsed string `json:"cumulativeGasUsed"`
	// EffectiveGasPrice is the actual gas price paid per unit.
	EffectiveGasPrice string `json:"effectiveGasPrice"`
	// GasUsed is the gas consumed by this transaction alone.
	GasUsed string `json:"gasUsed"`
	// ContractAddress is the address of the deployed contract for
	// contract-creation transactions. Empty otherwise.
	ContractAddress string `json:"contractAddress"`
	// Logs is the list of events emitted by this transaction.
	Logs []Log `json:"logs"`
	// LogsBloom is the 2048-bit bloom filter of all log topics and addresses.
	LogsBloom string `json:"logsBloom"`
	// Type is the transaction type (0x0 legacy, 0x1 EIP-2930, 0x2 EIP-1559).
	Type string `json:"type"`
	// Status is 0x1 for success and 0x0 for revert (post EIP-658).
	Status string `json:"status"`
}

// DecodeReceipt parses the raw result of eth_getTransactionReceipt.
func DecodeReceipt(data []byte) (*Receipt, error) {
	var v Receipt
	if err := decodeObject(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}
