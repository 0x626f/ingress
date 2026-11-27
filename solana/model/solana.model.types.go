package model

import (
	"time"
)

// Commitment represents the commitment level for Solana RPC requests.
type Commitment = string

const (
	// SupportedJsonRpcVersion is the JSON-RPC protocol version supported by this rpc.
	SupportedJsonRpcVersion = "2.0"

	// DefaultSlotWindow is the default time window for slot updates on Solana.
	DefaultSlotWindow = 400 * time.Millisecond

	// ProcessedCommitment means the node has processed the transaction but it
	// has not been confirmed by the cluster.
	ProcessedCommitment Commitment = "processed"

	// ConfirmedCommitment means the transaction has been confirmed by the
	// cluster with maximum lockout.
	ConfirmedCommitment Commitment = "confirmed"

	// FinalizedCommitment means the transaction has been finalized and cannot
	// be rolled back.
	FinalizedCommitment Commitment = "finalized"

	// MaxSlotLeadersRange is the maximum number of slot leaders per request.
	MaxSlotLeadersRange uint16 = 5000

	// MinSlotLeadersRange is the minimum number of slot leaders per request.
	MinSlotLeadersRange = 1
)

// RawResult represents raw JSON response data from RPC calls.
type RawResult []byte

// Slot represents a Solana slot number.
type Slot = uint64

// SlotLeaders represents validator public keys scheduled to produce consecutive slots.
type SlotLeaders = []string

// SlotLeaderTPUAddress represents a validator TPU endpoint address.
type SlotLeaderTPUAddress = string

// ConfirmedSlots represents a collection of confirmed slot numbers.
type ConfirmedSlots = []Slot

// UnixTimestamp is a Unix timestamp in seconds.
type UnixTimestamp = int64

// Lamports is an amount of Solana native currency.
type Lamports = uint64

// Context is the RPC context returned by many Solana endpoints.
type Context struct {
	Slot       Slot    `json:"slot"`
	APIVersion *string `json:"apiVersion,omitempty"`
}

// ContextResult wraps a value returned with an RPC context.
type ContextResult[T any] struct {
	Context Context `json:"context"`
	Value   T       `json:"value"`
}
