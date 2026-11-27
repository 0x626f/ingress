package model

// VoteAccounts is the result of getVoteAccounts.
type VoteAccounts struct {
	Current    []VoteAccount `json:"current"`
	Delinquent []VoteAccount `json:"delinquent"`
}

// VoteAccount represents a validator vote account.
type VoteAccount struct {
	VotePubkey       string      `json:"votePubkey"`
	NodePubkey       string      `json:"nodePubkey"`
	ActivatedStake   Lamports    `json:"activatedStake"`
	EpochVoteAccount bool        `json:"epochVoteAccount"`
	Commission       uint8       `json:"commission"`
	LastVote         Slot        `json:"lastVote"`
	RootSlot         *Slot       `json:"rootSlot"`
	EpochCredits     [][3]uint64 `json:"epochCredits"`
}
