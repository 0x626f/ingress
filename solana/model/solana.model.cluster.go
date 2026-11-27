package model

// HighestSnapshotSlot is the result of getHighestSnapshotSlot.
type HighestSnapshotSlot struct {
	Full        Slot `json:"full"`
	Incremental Slot `json:"incremental,omitempty"`
}

// Identity is the result of getIdentity.
type Identity struct {
	Identity string `json:"identity"`
}

// LeaderSchedule maps validator identities to their leader slot indexes.
type LeaderSchedule map[string][]uint64

// ClusterNode is a node returned by getClusterNodes.
type ClusterNode struct {
	Pubkey       string  `json:"pubkey"`
	Gossip       *string `json:"gossip"`
	TPU          *string `json:"tpu"`
	TPUQUIC      *string `json:"tpuQuic,omitempty"`
	RPC          *string `json:"rpc"`
	Version      *string `json:"version"`
	FeatureSet   *uint32 `json:"featureSet,omitempty"`
	ShredVersion *uint16 `json:"shredVersion,omitempty"`
}

// ClusterNodes is the result of getClusterNodes.
type ClusterNodes []ClusterNode

// TPUQuick represents a validator's TPU QUIC endpoint information.
type TPUQuick struct {
	Pubkey string  `json:"pubkey"`
	URL    *string `json:"tpuQuic,omitempty"`
}

// ShortTransactionInfo contains basic transaction timing and slot information.
type ShortTransactionInfo struct {
	BlockTime UnixTimestamp `json:"blockTime"`
	Slot      Slot          `json:"slot"`
}

// ShortBlock contains basic block hash and parent slot information.
type ShortBlock struct {
	Hash       string `json:"blockhash"`
	ParentSlot Slot   `json:"parentSlot"`
}

// Version is the result of getVersion.
type Version struct {
	SolanaCore string  `json:"solana-core"`
	FeatureSet *uint32 `json:"feature-set,omitempty"`
}
