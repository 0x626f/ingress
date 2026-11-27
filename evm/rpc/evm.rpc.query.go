package rpc

import (
	"encoding/json"

	"github.com/0x626f/ingress/evm/model"
)

// IdentifiedQuery carries an optional caller-supplied request ID.
// When Id is zero the sequencer assigns one automatically.
type IdentifiedQuery struct {
	Id uint
}

// OnBlockQuery extends IdentifiedQuery with a block tag (e.g. "latest", "earliest",
// a block number in hex). An empty BlockTag defaults to "latest".
// BlockHash selects an EIP-1898 hash object instead; it excludes BlockTag.
// RequireCanonical is valid only with BlockHash.
type OnBlockQuery struct {
	IdentifiedQuery
	BlockTag         string
	BlockHash        string `json:",omitempty"`
	RequireCanonical bool   `json:",omitempty"`
}

// AddressedQuery extends OnBlockQuery with a target Ethereum address.
type AddressedQuery struct {
	OnBlockQuery
	Address string
}

// BalanceQuery is the input for eth_getBalance.
type BalanceQuery struct {
	AddressedQuery
}

// CodeQuery is the input for eth_getCode.
type CodeQuery struct {
	AddressedQuery
}

// CallQuery is the input for eth_call.
type CallQuery struct {
	OnBlockQuery
	// To is the contract address to call. Leave it empty for contract creation.
	To string
	// Data is the optional ABI-encoded call data or contract creation bytecode.
	Data string

	From                 string
	Gas                  string
	GasPrice             string
	MaxFeePerGas         string
	MaxPriorityFeePerGas string
	MaxFeePerBlobGas     string
	Value                string
	Nonce                string
	Type                 string
	AccessList           []model.AccessListEntry
	BlobVersionedHashes  []string
	Input                string
	StateOverride        map[string]AccountOverride
	BlockOverrides       *BlockOverrides
}

// GetStorageQuery is the input for eth_getStorageAt.
type GetStorageQuery struct {
	AddressedQuery
	// Slot is the storage position (decimal or 0x-prefixed hex).
	Slot string
}

// EstimateGasQuery is the input for eth_estimateGas. All transaction fields are
// optional; in particular, To must be empty for contract creation.
// All numeric fields (Gas, GasPrice, MaxFeePerGas, MaxPriorityFeePerGas,
// MaxFeePerBlobGas, Value, Nonce and Type)
// may be supplied as decimal strings or 0x-prefixed hex strings.
type EstimateGasQuery struct {
	OnBlockQuery
	To                   string
	From                 string
	Data                 string
	Gas                  string
	GasPrice             string
	MaxFeePerGas         string
	MaxPriorityFeePerGas string
	Value                string
	Nonce                string
	AccessList           []model.AccessListEntry
	Type                 string
	MaxFeePerBlobGas     string
	BlobVersionedHashes  []string
	Input                string
	StateOverride        map[string]AccountOverride
}

// TransactionQuery is used for eth_sendRawTransaction, eth_getTransactionByHash,
// and eth_getTransactionReceipt.
type TransactionQuery struct {
	IdentifiedQuery
	// Signed is the RLP-encoded signed transaction (for SendRawTransaction).
	Signed string
	// Hash is the transaction hash (for GetTransactionByHash / GetTransactionReceipt).
	Hash string
}

// BlockQuery is the input for eth_getBlockByNumber and eth_getBlockByHash.
type BlockQuery struct {
	OnBlockQuery
	// Hash selects the block by hash (used by GetBlockByHash).
	Hash string
	// Number selects the block by number as a decimal or 0x-prefixed string
	// (used by GetBlockByNumber).
	Number string
	// FullTransactions controls whether full transaction objects or only hashes are returned.
	FullTransactions bool
}

// LogsQuery is the input for eth_getLogs.
type LogsQuery struct {
	AddressedQuery
	BlockHash string
	// FromBlock is the start of the block range (block tag or hex number).
	FromBlock string
	// ToBlock is the optional end of the block range.
	ToBlock string
	// Topics is the ordered list of log topic filters.
	Topics      []string
	Addresses   []string
	TopicFilter [][]string
}

// SubscribeQuery is the input for eth_subscribe.
type SubscribeQuery struct {
	IdentifiedQuery
	// On is the subscription type, e.g. "newHeads", "logs", "newPendingTransactions".
	On string
	// Address filters log subscriptions to a specific contract address.
	Address string
	// Topics filters log subscriptions to specific topics.
	Topics      []string
	Addresses   []string
	TopicFilter [][]string
	// FullTransactions requests full objects for newPendingTransactions, a widely supported extension.
	FullTransactions bool
}

// UnSubscribeQuery is the input for eth_unsubscribe.
type UnSubscribeQuery struct {
	IdentifiedQuery
	// Subscription is the ID returned by a prior eth_subscribe call.
	Subscription string
}

// QueryParams holds the request ID and positional parameters for a JSON-RPC call.
type QueryParams struct {
	// Id is the JSON-RPC request identifier. Zero is replaced with 1 by Adjust.
	Id uint
	// Params is the ordered list of parameters sent in the "params" array.
	Params []any
}

// DefaultQueryParams returns a QueryParams with Id 1 and an empty params slice.
func DefaultQueryParams() *QueryParams {
	return &QueryParams{
		Id:     1,
		Params: []any{},
	}
}

// Query returns a QueryParams with no Id (assigned later by the sequencer) and
// the provided positional params.
func Query(params ...any) *QueryParams {
	return &QueryParams{
		Params: params,
	}
}

// QueryWithId returns a QueryParams with an explicit Id and the provided params.
func QueryWithId(id uint, params ...any) *QueryParams {
	return &QueryParams{
		Id:     id,
		Params: params,
	}
}

// Adjust normalizes the params before serialization:
// a zero Id is promoted to 1, and a nil Params slice is replaced with an empty slice.
func (params *QueryParams) Adjust() {
	if params.Id == 0 {
		params.Id = 1
	}

	if params.Params == nil {
		params.Params = []any{}
	}
}

// TransactionCall is the shared transaction object for call, estimateGas and createAccessList.
// Numeric fields accept decimal strings or 0x-prefixed hex quantities.
type TransactionCall struct {
	To   string
	Data string

	From                 string
	Gas                  string
	GasPrice             string
	MaxFeePerGas         string
	MaxPriorityFeePerGas string
	MaxFeePerBlobGas     string
	Value                string
	Nonce                string
	Type                 string
	AccessList           []model.AccessListEntry
	BlobVersionedHashes  []string
	Input                string
}

// AccountOverride replaces selected account state for a simulated call.
// State and StateDiff are mutually exclusive, including explicitly empty maps.
type AccountOverride struct {
	Balance   string            `json:"balance,omitempty"`
	Nonce     string            `json:"nonce,omitempty"`
	Code      string            `json:"code,omitempty"`
	State     map[string]string `json:"state,omitempty"`
	StateDiff map[string]string `json:"stateDiff,omitempty"`
}

// BlockOverrides replaces block context for eth_call.
type BlockOverrides struct {
	Number        string `json:"number,omitempty"`
	Time          string `json:"time,omitempty"`
	GasLimit      string `json:"gasLimit,omitempty"`
	FeeRecipient  string `json:"feeRecipient,omitempty"`
	PrevRandao    string `json:"prevRandao,omitempty"`
	BaseFeePerGas string `json:"baseFeePerGas,omitempty"`
	BlobBaseFee   string `json:"blobBaseFee,omitempty"`
}

// FeeHistoryQuery is the input for eth_feeHistory.
type FeeHistoryQuery struct {
	IdentifiedQuery
	BlockCount        string
	NewestBlock       string
	RewardPercentiles []float64
}

// BlockIndexQuery is the input for eth_getTransactionByBlockHashAndIndex and eth_getTransactionByBlockNumberAndIndex.
type BlockIndexQuery struct {
	BlockQuery
	// Index is the transaction position, as a decimal or 0x-prefixed quantity.
	Index string
}

// ProofQuery is the input for eth_getProof.
type ProofQuery struct {
	AddressedQuery
	StorageKeys []string
}

// SimulateV1Query is the input for eth_simulateV1.
// Payload must be a JSON object; its evolving contents are passed through unchanged.
type SimulateV1Query struct {
	OnBlockQuery
	Payload json.RawMessage
}

// Sha3Query is the input for web3_sha3.
type Sha3Query struct {
	IdentifiedQuery
	Data string
}

// FilterQuery is the input for eth_getFilterChanges, eth_getFilterLogs and eth_uninstallFilter.
type FilterQuery struct {
	IdentifiedQuery
	FilterID string
}
