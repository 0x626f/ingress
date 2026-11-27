package model

// FeeHistory is the result of eth_feeHistory. Fee values are hex quantities.
type FeeHistory struct {
	OldestBlock       string     `json:"oldestBlock"`
	BaseFeePerGas     []string   `json:"baseFeePerGas"`
	GasUsedRatio      []float64  `json:"gasUsedRatio"`
	Reward            [][]string `json:"reward,omitempty"`
	BaseFeePerBlobGas []string   `json:"baseFeePerBlobGas,omitempty"`
	BlobGasUsedRatio  []float64  `json:"blobGasUsedRatio,omitempty"`
}

// DecodeFeeHistory parses the raw result of eth_feeHistory.
func DecodeFeeHistory(data []byte) (*FeeHistory, error) {
	var history FeeHistory
	if err := decodeObject(data, &history); err != nil {
		return nil, err
	}
	return &history, nil
}
