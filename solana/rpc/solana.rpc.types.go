package rpc

import (
	"context"

	"github.com/0x626f/ingress/solana/model"
)

var _ CoreClient = (*ThinClient)(nil)

// CoreClient is the top-level interface for interacting with a Solana JSON-RPC node.
// It provides methods for common Solana RPC operations including slot and epoch
// information retrieval, cluster data access, transaction operations, and WebSocket
// subscriptions.
type CoreClient interface {
	RawCall(ctx context.Context, method string, params ...any) (model.RawResult, error)
	RawSubscribe(ctx context.Context, subscribeMethod, unsubscribeMethod string, params ...any) (*Subscription, error)

	GetAccountInfo(ctx context.Context, query GetAccountInfoQuery) (model.RawResult, error)
	GetBalance(ctx context.Context, query GetBalanceQuery) (model.RawResult, error)
	GetLargestAccounts(ctx context.Context, query GetLargestAccountsQuery) (model.RawResult, error)
	GetMinimumBalanceForRentExemption(ctx context.Context, query GetMinimumBalanceForRentExemptionQuery) (model.RawResult, error)
	GetMultipleAccounts(ctx context.Context, query GetMultipleAccountsQuery) (model.RawResult, error)
	GetProgramAccounts(ctx context.Context, query GetProgramAccountsQuery) (model.RawResult, error)
	GetTokenAccountBalance(ctx context.Context, query GetTokenAccountBalanceQuery) (model.RawResult, error)
	GetTokenAccountsByDelegate(ctx context.Context, query GetTokenAccountsByDelegateQuery) (model.RawResult, error)
	GetTokenAccountsByOwner(ctx context.Context, query GetTokenAccountsByOwnerQuery) (model.RawResult, error)
	GetTokenLargestAccounts(ctx context.Context, query GetTokenLargestAccountsQuery) (model.RawResult, error)
	GetTokenSupply(ctx context.Context, query GetTokenSupplyQuery) (model.RawResult, error)
	GetFeeForMessage(ctx context.Context, query GetFeeForMessageQuery) (model.RawResult, error)
	GetLatestBlockhash(ctx context.Context, query GetLatestBlockhashQuery) (model.RawResult, error)
	GetRecentPrioritizationFees(ctx context.Context, query GetRecentPrioritizationFeesQuery) (model.RawResult, error)
	GetSignaturesForAddress(ctx context.Context, query GetSignaturesForAddressQuery) (model.RawResult, error)
	GetSignatureStatuses(ctx context.Context, query GetSignatureStatusesQuery) (model.RawResult, error)
	GetTransactionCount(ctx context.Context, query GetTransactionCountQuery) (model.RawResult, error)
	IsBlockhashValid(ctx context.Context, query IsBlockhashValidQuery) (model.RawResult, error)
	RequestAirdrop(ctx context.Context, query RequestAirdropQuery) (model.RawResult, error)
	SendTransaction(ctx context.Context, query SendTransactionQuery) (model.RawResult, error)
	SendEncodedTransaction(ctx context.Context, query SendTransactionQuery) (model.RawResult, error)
	SimulateEncodedTransaction(ctx context.Context, query SimulateTransactionQuery) (model.RawResult, error)
	GetBlockCommitment(ctx context.Context, query SlotQuery) (model.RawResult, error)
	GetBlockHeight(ctx context.Context, query GetBlockHeightQuery) (model.RawResult, error)
	GetBlockProduction(ctx context.Context, query GetBlockProductionQuery) (model.RawResult, error)
	GetBlocks(ctx context.Context, query GetBlocksQuery) (model.RawResult, error)
	GetBlocksWithLimit(ctx context.Context, query GetBlocksWithLimitQuery) (model.RawResult, error)
	GetBlockTime(ctx context.Context, query SlotQuery) (model.RawResult, error)
	GetFirstAvailableBlock(ctx context.Context) (model.RawResult, error)
	GetRecentPerformanceSamples(ctx context.Context, query GetRecentPerformanceSamplesQuery) (model.RawResult, error)
	MinimumLedgerSlot(ctx context.Context) (model.RawResult, error)
	GetEpochSchedule(ctx context.Context) (model.RawResult, error)
	GetGenesisHash(ctx context.Context) (model.RawResult, error)
	GetHealth(ctx context.Context) (model.RawResult, error)
	GetHighestSnapshotSlot(ctx context.Context) (model.RawResult, error)
	GetIdentity(ctx context.Context) (model.RawResult, error)
	GetLeaderSchedule(ctx context.Context, query GetLeaderScheduleQuery) (model.RawResult, error)
	GetMaxRetransmitSlot(ctx context.Context) (model.RawResult, error)
	GetMaxShredInsertSlot(ctx context.Context) (model.RawResult, error)
	GetSlotLeader(ctx context.Context, query GetSlotLeaderQuery) (model.RawResult, error)
	GetVersion(ctx context.Context) (model.RawResult, error)
	GetInflationGovernor(ctx context.Context, query GetInflationGovernorQuery) (model.RawResult, error)
	GetInflationRate(ctx context.Context) (model.RawResult, error)
	GetInflationReward(ctx context.Context, query GetInflationRewardQuery) (model.RawResult, error)
	GetStakeMinimumDelegation(ctx context.Context, query GetStakeMinimumDelegationQuery) (model.RawResult, error)
	GetSupply(ctx context.Context, query GetSupplyQuery) (model.RawResult, error)

	// GetEpochInfo retrieves current epoch information with the specified commitment level
	GetEpochInfo(ctx context.Context, query GetEpochInfoQuery) (model.RawResult, error)

	// GetSlot returns the current slot number with the specified commitment level
	GetSlot(ctx context.Context, query GetSlotQuery) (model.Slot, error)

	// GetSlotLeaders returns the slot leaders starting from the specified slot up to the limit
	GetSlotLeaders(ctx context.Context, query GetSlotLeadersQuery) (model.SlotLeaders, error)

	// GetClusterNodes retrieves information about all nodes in the cluster
	GetClusterNodes(ctx context.Context) (model.RawResult, error)

	// GetVoteAccounts returns information about all vote accounts in the cluster
	GetVoteAccounts(ctx context.Context) (model.RawResult, error)

	// SimulateTransaction simulates a transaction with the specified commitment level
	SimulateTransaction(ctx context.Context, query SimulateTransactionQuery) error

	// GetTransaction retrieves transaction information by signature
	GetTransaction(ctx context.Context, query GetTransactionQuery) (model.RawResult, error)

	GetBlock(ctx context.Context, query GetBlockQuery) (model.RawResult, error)

	GetConfirmedSlots(ctx context.Context, query GetConfirmedSlotsQuery) (model.ConfirmedSlots, error)

	AccountSubscribe(ctx context.Context, query AccountSubscribeQuery) (*Subscription, error)
	BlockSubscribe(ctx context.Context, query BlockSubscribeQuery) (*Subscription, error)
	LogsSubscribe(ctx context.Context, query LogsSubscribeQuery) (*Subscription, error)
	ProgramSubscribe(ctx context.Context, query ProgramSubscribeQuery) (*Subscription, error)
	RootSubscribe(ctx context.Context) (*Subscription, error)
	SignatureSubscribe(ctx context.Context, query SignatureSubscribeQuery) (*Subscription, error)
	SlotSubscribe(ctx context.Context) (*Subscription, error)
	SlotsUpdatesSubscribe(ctx context.Context) (*Subscription, error)
	VoteSubscribe(ctx context.Context) (*Subscription, error)
	SubscribeSlot(ctx context.Context) (chan *Event[model.Slot], error)
}

// LiteRPC is kept as a compatibility alias for the previous interface name.
type LiteRPC = CoreClient
