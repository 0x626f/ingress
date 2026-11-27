package model

import (
	"bytes"
	"fmt"

	"github.com/0x626f/ingress/jsonrpc"
)

// SyncStatus is the result of eth_syncing. Syncing distinguishes an object from false.
type SyncStatus struct {
	Syncing       bool   `json:"-"`
	StartingBlock string `json:"startingBlock"`
	CurrentBlock  string `json:"currentBlock"`
	HighestBlock  string `json:"highestBlock"`
	PulledStates  string `json:"pulledStates,omitempty"`
	KnownStates   string `json:"knownStates,omitempty"`
}

// UnmarshalJSON decodes the false-or-object result of eth_syncing.
func (status *SyncStatus) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("false")) {
		*status = SyncStatus{}
		return nil
	}
	if len(data) == 0 || data[0] != '{' {
		return fmt.Errorf("evm model: sync status must be false or an object")
	}
	type syncStatus SyncStatus
	var decoded syncStatus
	if err := jsonrpc.Unmarshal(data, &decoded); err != nil {
		return err
	}
	decoded.Syncing = true
	*status = SyncStatus(decoded)
	return nil
}

// DecodeSyncStatus parses the raw result of eth_syncing.
func DecodeSyncStatus(data []byte) (*SyncStatus, error) {
	var status SyncStatus
	if err := decodeObject(data, &status); err != nil {
		return nil, err
	}
	return &status, nil
}
