package model

// TokenAmount is an SPL token amount response.
type TokenAmount struct {
	Amount         string   `json:"amount"`
	Decimals       uint8    `json:"decimals"`
	UIAmount       *float64 `json:"uiAmount"`
	UIAmountString string   `json:"uiAmountString"`
}

// TokenAccountBalance is the result of getTokenAccountBalance.
type TokenAccountBalance = ContextResult[TokenAmount]

// TokenSupply is the result of getTokenSupply.
type TokenSupply = ContextResult[TokenAmount]

// TokenLargestAccount is a single account returned by getTokenLargestAccounts.
type TokenLargestAccount struct {
	Address        string   `json:"address"`
	Amount         string   `json:"amount"`
	Decimals       uint8    `json:"decimals"`
	UIAmount       *float64 `json:"uiAmount"`
	UIAmountString string   `json:"uiAmountString"`
}

// TokenLargestAccounts is the result of getTokenLargestAccounts.
type TokenLargestAccounts = ContextResult[[]TokenLargestAccount]

// TokenAccount is a token account returned by owner/delegate token-account queries.
type TokenAccount struct {
	Pubkey  string  `json:"pubkey"`
	Account Account `json:"account"`
}

// TokenAccounts is the result of getTokenAccountsByOwner and getTokenAccountsByDelegate.
type TokenAccounts = ContextResult[[]TokenAccount]
