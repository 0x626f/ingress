package model

import (
	"github.com/0x626f/ingress/jsonrpc"
)

// Account is a Solana account object. Data is raw because its JSON shape
// depends on the requested encoding.
type Account struct {
	Lamports   Lamports           `json:"lamports"`
	Owner      string             `json:"owner"`
	Data       jsonrpc.RawMessage `json:"data"`
	Executable bool               `json:"executable"`
	RentEpoch  uint64             `json:"rentEpoch"`
	Space      uint64             `json:"space,omitempty"`
}

// AccountInfo is the result of getAccountInfo or accountSubscribe.
type AccountInfo = ContextResult[*Account]

// Balance is the result of getBalance.
type Balance = ContextResult[Lamports]

// LargestAccount is a single account returned by getLargestAccounts.
type LargestAccount struct {
	Address  string   `json:"address"`
	Lamports Lamports `json:"lamports"`
}

// LargestAccounts is the result of getLargestAccounts.
type LargestAccounts = ContextResult[[]LargestAccount]

// MultipleAccounts is the result of getMultipleAccounts.
type MultipleAccounts = ContextResult[[]*Account]

// ProgramAccount is a program-owned account returned by getProgramAccounts.
type ProgramAccount struct {
	Pubkey  string  `json:"pubkey"`
	Account Account `json:"account"`
}

// ProgramAccounts is the result of getProgramAccounts.
type ProgramAccounts []ProgramAccount
