package model

// AccessListResult is the result of eth_createAccessList.
type AccessListResult struct {
	AccessList []AccessListEntry `json:"accessList"`
	GasUsed    string            `json:"gasUsed"`
	Error      string            `json:"error,omitempty"`
}

// DecodeAccessListResult parses the raw result of eth_createAccessList.
func DecodeAccessListResult(data []byte) (*AccessListResult, error) {
	var result AccessListResult
	if err := decodeObject(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
