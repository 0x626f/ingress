// Package model provides typed response structures for all EVM JSON-RPC calls
// and helpers to decode the raw bytes returned by [rpc.CoreClient] methods.
//
// CoreClient strips quotes from JSON string results and preserves objects and
// arrays as valid JSON, so structured Decode functions can unmarshal directly.
package model

import (
	"github.com/0x626f/ingress/jsonrpc"
)

// Block is the block object returned by eth_getBlockByNumber and eth_getBlockByHash.
//
// The Transactions field is a raw JSON value because its element type depends
// on the FullTransactions flag used in the query: when false it is []string
// (transaction hashes); when true it is [][Transaction]. Use [Block.TxHashes]
// or [Block.TxObjects] to decode it.
type Block struct {
	// Number is the block number.
	Number string `json:"number"`
	// Hash is the block hash.
	Hash string `json:"hash"`
	// ParentHash is the hash of the parent block.
	ParentHash string `json:"parentHash"`
	// Nonce is the proof-of-work nonce. Zero for post-merge blocks.
	Nonce string `json:"nonce"`
	// Sha3Uncles is the SHA3 hash of the uncles list.
	Sha3Uncles string `json:"sha3Uncles"`
	// LogsBloom is the 2048-bit bloom filter for the logs in this block.
	LogsBloom string `json:"logsBloom"`
	// TransactionsRoot is the root of the transaction trie.
	TransactionsRoot string `json:"transactionsRoot"`
	// StateRoot is the root of the state trie after this block.
	StateRoot string `json:"stateRoot"`
	// ReceiptsRoot is the root of the receipts trie.
	ReceiptsRoot string `json:"receiptsRoot"`
	// Miner is the address of the block producer.
	Miner string `json:"miner"`
	// Difficulty is the proof-of-work difficulty. Zero for post-merge blocks.
	Difficulty string `json:"difficulty"`
	// TotalDifficulty is the cumulative difficulty of the chain up to this block.
	TotalDifficulty string `json:"totalDifficulty"`
	// ExtraData is an arbitrary byte array set by the miner.
	ExtraData string `json:"extraData"`
	// Size is the size of the block in bytes.
	Size string `json:"size"`
	// GasLimit is the maximum gas allowed in this block.
	GasLimit string `json:"gasLimit"`
	// GasUsed is the total gas consumed by all transactions in this block.
	GasUsed string `json:"gasUsed"`
	// Timestamp is the Unix timestamp at which the block was collated.
	Timestamp string `json:"timestamp"`
	// Transactions is either a JSON array of transaction hashes (strings) or
	// full transaction objects depending on the FullTransactions query flag.
	// Use TxHashes or TxObjects to decode.
	Transactions jsonrpc.RawMessage `json:"transactions"`
	// Uncles is the list of uncle block hashes.
	Uncles []string `json:"uncles"`
	// BaseFeePerGas is the EIP-1559 base fee per gas. Omitted for pre-London blocks.
	BaseFeePerGas string `json:"baseFeePerGas,omitempty"`
	// WithdrawalsRoot is the EIP-4895 withdrawals trie root. Omitted for pre-Shanghai blocks.
	WithdrawalsRoot string `json:"withdrawalsRoot,omitempty"`
}

// TxHashes decodes the Transactions field as a slice of transaction hash strings.
// Use this when the block was fetched with FullTransactions = false.
func (b *Block) TxHashes() ([]string, error) {
	var hashes []string
	if err := jsonrpc.Unmarshal(b.Transactions, &hashes); err != nil {
		return nil, err
	}
	return hashes, nil
}

// TxObjects decodes the Transactions field as a slice of full Transaction objects.
// Use this when the block was fetched with FullTransactions = true.
func (b *Block) TxObjects() ([]Transaction, error) {
	var txs []Transaction
	if err := jsonrpc.Unmarshal(b.Transactions, &txs); err != nil {
		return nil, err
	}
	return txs, nil
}

// DecodeBlock parses the raw result of eth_getBlockByNumber or eth_getBlockByHash.
func DecodeBlock(data []byte) (*Block, error) {
	var v Block
	if err := decodeObject(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}
