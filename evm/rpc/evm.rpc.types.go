package rpc

import (
	"context"
	"errors"

	"github.com/0x626f/ingress/transport"
)

// CoreClient is the top-level interface for interacting with an EVM-compatible
// JSON-RPC node. All methods return raw result bytes with the outer JSON
// delimiter stripped (see APISpec.ParseResponse). Callers are responsible for
// further deserialization.
type CoreClient interface {
	// ChainId returns the chain ID as a hex string (e.g. 0x1 for Ethereum mainnet).
	ChainId(context.Context) ([]byte, error)
	// BlockNumber returns the current head block number as a hex string.
	BlockNumber(context.Context) ([]byte, error)
	// GetBalance returns the native balance of the given address.
	GetBalance(context.Context, BalanceQuery) ([]byte, error)
	// GetCode returns the bytecode deployed at the given address.
	GetCode(context.Context, CodeQuery) ([]byte, error)
	// GetStorageAt returns the value stored at a specific storage slot.
	GetStorageAt(context.Context, GetStorageQuery) ([]byte, error)
	// Call executes a read-only contract call without creating a transaction.
	Call(context.Context, CallQuery) ([]byte, error)
	// EstimateGas estimates the gas required for the described transaction.
	EstimateGas(context.Context, EstimateGasQuery) ([]byte, error)
	// SendRawTransaction broadcasts a signed, RLP-encoded transaction.
	SendRawTransaction(context.Context, TransactionQuery) ([]byte, error)
	// GetTransactionByHash returns the transaction object for the given hash.
	GetTransactionByHash(context.Context, TransactionQuery) ([]byte, error)
	// GetTransactionReceipt returns the receipt for the given transaction hash.
	GetTransactionReceipt(context.Context, TransactionQuery) ([]byte, error)
	// GetTransactionCount returns the nonce (transaction count) for an address.
	GetTransactionCount(context.Context, AddressedQuery) ([]byte, error)
	// GetBlockByNumber returns a block selected by tag or number.
	GetBlockByNumber(context.Context, BlockQuery) ([]byte, error)
	// GetBlockByHash returns a block selected by hash.
	GetBlockByHash(context.Context, BlockQuery) ([]byte, error)
	// GetLogs returns logs matching the given filter.
	GetLogs(context.Context, LogsQuery) ([]byte, error)
	// GetBlockReceipts calls eth_getBlockReceipts.
	GetBlockReceipts(context.Context, BlockQuery) ([]byte, error)
	// GasPrice calls eth_gasPrice.
	GasPrice(context.Context) ([]byte, error)
	// MaxPriorityFeePerGas calls eth_maxPriorityFeePerGas.
	MaxPriorityFeePerGas(context.Context) ([]byte, error)
	// BlobBaseFee calls eth_blobBaseFee.
	BlobBaseFee(context.Context) ([]byte, error)
	// FeeHistory calls eth_feeHistory.
	FeeHistory(context.Context, FeeHistoryQuery) ([]byte, error)
	// NetVersion calls net_version.
	NetVersion(context.Context) ([]byte, error)
	// Syncing calls eth_syncing.
	Syncing(context.Context) ([]byte, error)
	// ClientVersion calls web3_clientVersion.
	ClientVersion(context.Context) ([]byte, error)
	// GetBlockTransactionCountByHash calls eth_getBlockTransactionCountByHash.
	GetBlockTransactionCountByHash(context.Context, BlockQuery) ([]byte, error)
	// GetBlockTransactionCountByNumber calls eth_getBlockTransactionCountByNumber.
	GetBlockTransactionCountByNumber(context.Context, BlockQuery) ([]byte, error)
	// GetTransactionByBlockHashAndIndex calls eth_getTransactionByBlockHashAndIndex.
	GetTransactionByBlockHashAndIndex(context.Context, BlockIndexQuery) ([]byte, error)
	// GetTransactionByBlockNumberAndIndex calls eth_getTransactionByBlockNumberAndIndex.
	GetTransactionByBlockNumberAndIndex(context.Context, BlockIndexQuery) ([]byte, error)
	// GetUncleCountByBlockHash calls eth_getUncleCountByBlockHash.
	GetUncleCountByBlockHash(context.Context, BlockQuery) ([]byte, error)
	// GetUncleCountByBlockNumber calls eth_getUncleCountByBlockNumber.
	GetUncleCountByBlockNumber(context.Context, BlockQuery) ([]byte, error)
	// GetProof calls eth_getProof.
	GetProof(context.Context, ProofQuery) ([]byte, error)
	// CreateAccessList calls eth_createAccessList.
	CreateAccessList(context.Context, CallQuery) ([]byte, error)
	// SimulateV1 calls eth_simulateV1.
	SimulateV1(context.Context, SimulateV1Query) ([]byte, error)
	// NetListening calls net_listening.
	NetListening(context.Context) ([]byte, error)
	// NetPeerCount calls net_peerCount.
	NetPeerCount(context.Context) ([]byte, error)
	// Sha3 calls web3_sha3.
	Sha3(context.Context, Sha3Query) ([]byte, error)
	// NewFilter calls eth_newFilter.
	NewFilter(context.Context, LogsQuery) ([]byte, error)
	// NewBlockFilter calls eth_newBlockFilter.
	NewBlockFilter(context.Context) ([]byte, error)
	// NewPendingTransactionFilter calls eth_newPendingTransactionFilter.
	NewPendingTransactionFilter(context.Context) ([]byte, error)
	// GetFilterChanges calls eth_getFilterChanges.
	GetFilterChanges(context.Context, FilterQuery) ([]byte, error)
	// GetFilterLogs calls eth_getFilterLogs.
	GetFilterLogs(context.Context, FilterQuery) ([]byte, error)
	// UninstallFilter calls eth_uninstallFilter.
	UninstallFilter(context.Context, FilterQuery) ([]byte, error)
	// Batch calls typed methods over HTTP and returns results in input order.
	Batch(context.Context, []BatchCall) ([]BatchResult, error)
	// Subscribe creates an eth_subscribe subscription (WebSocket only).
	// It returns the subscription ID and a channel on which push events are delivered.
	Subscribe(context.Context, SubscribeQuery) (transport.Subscription, transport.RStream, error)
	// UnSubscribe cancels an active eth_subscribe subscription (WebSocket only).
	UnSubscribe(context.Context, UnSubscribeQuery) ([]byte, error)
}

// Block tag constants for use in query BlockTag fields.
const (
	BlockTagLatest    = "latest"
	BlockTagEarliest  = "earliest"
	BlockTagPending   = "pending"
	BlockTagSafe      = "safe"
	BlockTagFinalized = "finalized"
)

// Subscription event type constants for use in SubscribeQuery.On.
const (
	SubscriptionNewHeads               = "newHeads"
	SubscriptionLogs                   = "logs"
	SubscriptionNewPendingTransactions = "newPendingTransactions"
	SubscriptionSyncing                = "syncing"
)

var (
	// ErrInvalidQuery identifies invalid or conflicting query inputs.
	ErrInvalidQuery = errors.New("evm rpc: invalid query")
	// ErrMissingBatchResponse identifies an element omitted by the node.
	ErrMissingBatchResponse = errors.New("evm rpc: missing batch response")
	// ErrInvalidBatchResponse identifies an invalid JSON-RPC batch response.
	ErrInvalidBatchResponse = errors.New("evm rpc: invalid batch response")
)

var _ CoreClient = (*ThinClient)(nil)
