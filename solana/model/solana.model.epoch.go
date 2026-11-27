package model

// EpochInfo contains information about the current epoch.
type EpochInfo struct {
	AbsoluteSlot     Slot   `json:"absoluteSlot"`
	BlockHeight      uint64 `json:"blockHeight,omitempty"`
	Epoch            uint64 `json:"epoch"`
	SlotIndex        uint64 `json:"slotIndex"`
	SlotsInEpoch     uint64 `json:"slotsInEpoch"`
	TransactionCount uint64 `json:"transactionCount,omitempty"`
}

func (info *EpochInfo) CalculateUtilization(slot Slot) float64 {
	return float64(slot-info.EpochStartSlot()) / float64(info.SlotsInEpoch)
}

func (info *EpochInfo) EpochStartSlot() Slot {
	return info.AbsoluteSlot - info.SlotIndex
}

// EpochSchedule describes Solana epoch scheduling.
type EpochSchedule struct {
	SlotsPerEpoch            uint64 `json:"slotsPerEpoch"`
	LeaderScheduleSlotOffset uint64 `json:"leaderScheduleSlotOffset"`
	Warmup                   bool   `json:"warmup"`
	FirstNormalEpoch         uint64 `json:"firstNormalEpoch"`
	FirstNormalSlot          Slot   `json:"firstNormalSlot"`
}
