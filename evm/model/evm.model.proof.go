package model

// AccountProof is the result of eth_getProof.
type AccountProof struct {
	Address      string         `json:"address"`
	AccountProof []string       `json:"accountProof"`
	Balance      string         `json:"balance"`
	CodeHash     string         `json:"codeHash"`
	Nonce        string         `json:"nonce"`
	StorageHash  string         `json:"storageHash"`
	StorageProof []StorageProof `json:"storageProof"`
}

// StorageProof proves the value at one requested storage key.
type StorageProof struct {
	Key   string   `json:"key"`
	Value string   `json:"value"`
	Proof []string `json:"proof"`
}

// DecodeAccountProof parses the raw result of eth_getProof.
func DecodeAccountProof(data []byte) (*AccountProof, error) {
	var proof AccountProof
	if err := decodeObject(data, &proof); err != nil {
		return nil, err
	}
	return &proof, nil
}
