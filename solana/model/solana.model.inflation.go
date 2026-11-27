package model

// InflationGovernor is the result of getInflationGovernor.
type InflationGovernor struct {
	Initial        float64 `json:"initial"`
	Terminal       float64 `json:"terminal"`
	Taper          float64 `json:"taper"`
	Foundation     float64 `json:"foundation"`
	FoundationTerm float64 `json:"foundationTerm"`
}

// InflationRate is the result of getInflationRate.
type InflationRate struct {
	Total      float64 `json:"total"`
	Validator  float64 `json:"validator"`
	Foundation float64 `json:"foundation"`
	Epoch      uint64  `json:"epoch"`
}

// InflationReward is one reward returned by getInflationReward.
type InflationReward struct {
	Epoch         uint64   `json:"epoch"`
	EffectiveSlot Slot     `json:"effectiveSlot"`
	Amount        Lamports `json:"amount"`
	PostBalance   Lamports `json:"postBalance"`
	Commission    *uint8   `json:"commission"`
}

// InflationRewards is the result of getInflationReward.
type InflationRewards []*InflationReward
