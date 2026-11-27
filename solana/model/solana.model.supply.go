package model

// Supply is the result of getSupply.
type Supply = ContextResult[SupplyValue]

// SupplyValue contains Solana supply data.
type SupplyValue struct {
	Total                  Lamports `json:"total"`
	Circulating            Lamports `json:"circulating"`
	NonCirculating         Lamports `json:"nonCirculating"`
	NonCirculatingAccounts []string `json:"nonCirculatingAccounts"`
}
