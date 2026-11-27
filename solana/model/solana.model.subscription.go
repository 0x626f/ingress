package model

import (
	"github.com/0x626f/ingress/jsonrpc"
)

// SlotUpdate is emitted by slotSubscribe.
type SlotUpdate struct {
	Slot   Slot `json:"slot"`
	Parent Slot `json:"parent"`
	Root   Slot `json:"root"`
}

// RootUpdate is emitted by rootSubscribe.
type RootUpdate = Slot

// LogsUpdate is emitted by logsSubscribe.
type LogsUpdate = ContextResult[LogsValue]

// LogsValue contains a transaction log notification.
type LogsValue struct {
	Signature string             `json:"signature"`
	Err       jsonrpc.RawMessage `json:"err"`
	Logs      []string           `json:"logs"`
}

// ProgramUpdate is emitted by programSubscribe.
type ProgramUpdate = ContextResult[ProgramAccount]

// SignatureUpdate is emitted by signatureSubscribe.
type SignatureUpdate = ContextResult[SignatureNotification]

// SignatureNotification contains the signature subscription status.
type SignatureNotification struct {
	Err jsonrpc.RawMessage `json:"err"`
}

// SlotsUpdate is emitted by slotsUpdatesSubscribe.
type SlotsUpdate struct {
	Type      string  `json:"type"`
	Slot      Slot    `json:"slot"`
	Parent    *Slot   `json:"parent,omitempty"`
	Root      *Slot   `json:"root,omitempty"`
	Timestamp *int64  `json:"timestamp,omitempty"`
	Err       *string `json:"err,omitempty"`
}

// VoteUpdate is emitted by voteSubscribe.
type VoteUpdate struct {
	Hash      string `json:"hash"`
	Slots     []Slot `json:"slots"`
	Timestamp *int64 `json:"timestamp,omitempty"`
}
