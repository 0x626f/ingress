// Package model provides typed response structures for all EVM JSON-RPC calls
// and helpers to decode the raw bytes returned by [rpc.CoreClient] methods.
//
// CoreClient strips quotes from JSON string results and preserves objects and
// arrays as valid JSON, so structured Decode functions can unmarshal directly.
package model

// AccessListEntry is a single entry in an EIP-2930 access list.
type AccessListEntry struct {
	// Address is the account to pre-warm.
	Address string `json:"address"`
	// StorageKeys is the list of storage slots to pre-warm for Address.
	StorageKeys []string `json:"storageKeys"`
}

// Transaction is the full transaction object returned by eth_getTransactionByHash
// or embedded in a [Block] when FullTransactions is true.
type Transaction struct {
	// BlockHash is the hash of the block that includes this transaction.
	// Empty for pending transactions.
	BlockHash string `json:"blockHash"`
	// BlockNumber is the number of the block that includes this transaction.
	// Empty for pending transactions.
	BlockNumber string `json:"blockNumber"`
	// From is the sender address.
	From string `json:"from"`
	// Gas is the gas limit provided by the sender.
	Gas string `json:"gas"`
	// GasPrice is the effective gas price (legacy and EIP-1559).
	GasPrice string `json:"gasPrice"`
	// MaxFeePerGas is the EIP-1559 maximum fee per gas unit. Omitted for legacy transactions.
	MaxFeePerGas string `json:"maxFeePerGas,omitempty"`
	// MaxPriorityFeePerGas is the EIP-1559 maximum miner tip per gas unit. Omitted for legacy transactions.
	MaxPriorityFeePerGas string `json:"maxPriorityFeePerGas,omitempty"`
	// Hash is the transaction hash.
	Hash string `json:"hash"`
	// Input is the ABI-encoded call data or contract init code.
	Input string `json:"input"`
	// Nonce is the sender's transaction count at the time of inclusion.
	Nonce string `json:"nonce"`
	// To is the recipient address. Empty for contract-creation transactions.
	To string `json:"to"`
	// TransactionIndex is the position of this transaction within its block.
	TransactionIndex string `json:"transactionIndex"`
	// Value is the amount of native currency transferred in wei.
	Value string `json:"value"`
	// Type is the transaction type (0x0 legacy, 0x1 EIP-2930, 0x2 EIP-1559).
	Type string `json:"type"`
	// ChainId is the EIP-155 chain ID. Omitted for legacy transactions.
	ChainId string `json:"chainId,omitempty"`
	// AccessList is the EIP-2930 access list. Omitted when empty.
	AccessList []AccessListEntry `json:"accessList,omitempty"`
	// V is the ECDSA recovery identifier.
	V string `json:"v"`
	// R is the ECDSA signature R component.
	R string `json:"r"`
	// S is the ECDSA signature S component.
	S string `json:"s"`
}

// DecodeTransaction parses the raw result of eth_getTransactionByHash.
func DecodeTransaction(data []byte) (*Transaction, error) {
	var v Transaction
	if err := decodeObject(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}
