package model

import (
	"github.com/0x626f/ingress/jsonrpc"
)

// Block is a Solana block returned by getBlock. Transactions are raw because
// they may be encoded, parsed, or signature-only depending on configuration.
type Block struct {
	Blockhash         string             `json:"blockhash"`
	PreviousBlockhash string             `json:"previousBlockhash"`
	ParentSlot        Slot               `json:"parentSlot"`
	Transactions      jsonrpc.RawMessage `json:"transactions,omitempty"`
	Signatures        []string           `json:"signatures,omitempty"`
	Rewards           []Reward           `json:"rewards,omitempty"`
	BlockTime         *UnixTimestamp     `json:"blockTime"`
	BlockHeight       *uint64            `json:"blockHeight"`
}

// Reward describes a reward entry returned by getBlock and inflation endpoints.
type Reward struct {
	Pubkey      string   `json:"pubkey"`
	Lamports    int64    `json:"lamports"`
	PostBalance Lamports `json:"postBalance"`
	RewardType  *string  `json:"rewardType"`
	Commission  *uint8   `json:"commission,omitempty"`
}

// BlockCommitment is the result of getBlockCommitment.
type BlockCommitment struct {
	Commitment []uint64 `json:"commitment"`
	TotalStake Lamports `json:"totalStake"`
}

// BlockProduction is the result of getBlockProduction.
type BlockProduction = ContextResult[BlockProductionValue]

// BlockProductionValue contains per-leader block production counts.
type BlockProductionValue struct {
	ByIdentity map[string][2]uint64 `json:"byIdentity"`
	Range      SlotRange            `json:"range"`
}

// SlotRange is an inclusive slot range.
type SlotRange struct {
	FirstSlot Slot `json:"firstSlot"`
	LastSlot  Slot `json:"lastSlot"`
}

// PerformanceSample is one sample returned by getRecentPerformanceSamples.
type PerformanceSample struct {
	Slot             Slot   `json:"slot"`
	NumTransactions  uint64 `json:"numTransactions"`
	NumSlots         uint64 `json:"numSlots"`
	SamplePeriodSecs uint64 `json:"samplePeriodSecs"`
}

// RecentPerformanceSamples is the result of getRecentPerformanceSamples.
type RecentPerformanceSamples []PerformanceSample
