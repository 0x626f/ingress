package model

import (
	"github.com/0x626f/ingress/jsonrpc"
)

// LatestBlockhashValue is the value returned by getLatestBlockhash.
type LatestBlockhashValue struct {
	Blockhash            string `json:"blockhash"`
	LastValidBlockHeight uint64 `json:"lastValidBlockHeight"`
}

// LatestBlockhash is the result of getLatestBlockhash.
type LatestBlockhash = ContextResult[LatestBlockhashValue]

// RecentPrioritizationFee is one entry returned by getRecentPrioritizationFees.
type RecentPrioritizationFee struct {
	Slot              Slot   `json:"slot"`
	PrioritizationFee uint64 `json:"prioritizationFee"`
}

// RecentPrioritizationFees is the result of getRecentPrioritizationFees.
type RecentPrioritizationFees []RecentPrioritizationFee

// SignatureInfo is one signature record returned by getSignaturesForAddress.
type SignatureInfo struct {
	Signature          string             `json:"signature"`
	Slot               Slot               `json:"slot"`
	Err                jsonrpc.RawMessage `json:"err"`
	Memo               *string            `json:"memo"`
	BlockTime          *UnixTimestamp     `json:"blockTime"`
	ConfirmationStatus *string            `json:"confirmationStatus,omitempty"`
}

// SignaturesForAddress is the result of getSignaturesForAddress.
type SignaturesForAddress []SignatureInfo

// SignatureStatus is one status returned by getSignatureStatuses.
type SignatureStatus struct {
	Slot               Slot               `json:"slot"`
	Confirmations      *uint64            `json:"confirmations"`
	Err                jsonrpc.RawMessage `json:"err"`
	ConfirmationStatus *string            `json:"confirmationStatus,omitempty"`
	Status             jsonrpc.RawMessage `json:"status,omitempty"`
}

// SignatureStatuses is the result of getSignatureStatuses.
type SignatureStatuses = ContextResult[[]*SignatureStatus]

// BlockhashValid is the result of isBlockhashValid.
type BlockhashValid = ContextResult[bool]

// Transaction is a Solana transaction response. The Transaction and Meta fields
// are raw because their JSON shape varies with encoding and transaction version.
type Transaction struct {
	Slot        Slot               `json:"slot"`
	BlockTime   *UnixTimestamp     `json:"blockTime"`
	Transaction jsonrpc.RawMessage `json:"transaction"`
	Meta        jsonrpc.RawMessage `json:"meta"`
	Version     jsonrpc.RawMessage `json:"version,omitempty"`
}

// SimulatedTransaction is the result of simulateTransaction.
type SimulatedTransaction = ContextResult[SimulatedTransactionValue]

// SimulatedTransactionValue contains transaction simulation output.
type SimulatedTransactionValue struct {
	Err                  jsonrpc.RawMessage    `json:"err"`
	Logs                 []string              `json:"logs"`
	Accounts             []jsonrpc.RawMessage  `json:"accounts,omitempty"`
	UnitsConsumed        *uint64               `json:"unitsConsumed,omitempty"`
	ReturnData           *ReturnData           `json:"returnData,omitempty"`
	InnerInstructions    jsonrpc.RawMessage    `json:"innerInstructions,omitempty"`
	ReplacementBlockhash *LatestBlockhashValue `json:"replacementBlockhash,omitempty"`
}

// ReturnData is program return data emitted during transaction simulation.
type ReturnData struct {
	ProgramID string    `json:"programId"`
	Data      [2]string `json:"data"`
}
