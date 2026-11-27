package rpc

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

func requireQueryField(method, field, value string) error {
	if value == "" {
		return invalidQueryError{fmt.Sprintf("%s: %s is required", method, field)}
	}
	return nil
}

func validateOnBlockQuery(method string, query OnBlockQuery) (any, error) {
	if query.BlockHash != "" {
		if query.BlockTag != "" {
			return nil, fmt.Errorf("%s: block tag and block hash are mutually exclusive: %w", method, ErrInvalidQuery)
		}
		return struct {
			BlockHash        string `json:"blockHash"`
			RequireCanonical bool   `json:"requireCanonical"`
		}{query.BlockHash, query.RequireCanonical}, nil
	}
	if query.RequireCanonical {
		return nil, fmt.Errorf("%s: requireCanonical requires blockHash: %w", method, ErrInvalidQuery)
	}
	return getOrDefault(BlockTagLatest, query.BlockTag), nil
}

func validateCallQuery(method string, query TransactionCall) (map[string]any, error) {
	if query.Input != "" && query.Data != "" && query.Input != query.Data {
		return nil, fmt.Errorf("%s: input and data must match: %w", method, ErrInvalidQuery)
	}
	fields := make(map[string]any)
	for _, field := range []struct{ name, value string }{
		{"to", query.To}, {"from", query.From}, {"data", query.Data}, {"input", query.Input},
	} {
		if field.value != "" {
			fields[field.name] = field.value
		}
	}
	for _, field := range []struct{ name, value string }{
		{"gas", query.Gas}, {"gasPrice", query.GasPrice}, {"maxFeePerGas", query.MaxFeePerGas},
		{"maxPriorityFeePerGas", query.MaxPriorityFeePerGas}, {"maxFeePerBlobGas", query.MaxFeePerBlobGas},
		{"value", query.Value}, {"nonce", query.Nonce}, {"type", query.Type},
	} {
		if field.value == "" {
			continue
		}
		quantity, err := normalizeQuantity(method, field.name, field.value)
		if err != nil {
			return nil, err
		}
		fields[field.name] = quantity
	}
	if query.AccessList != nil {
		fields["accessList"] = query.AccessList
	}
	if query.BlobVersionedHashes != nil {
		fields["blobVersionedHashes"] = query.BlobVersionedHashes
	}
	return fields, nil
}

func validateStateOverride(method string, overrides map[string]AccountOverride) (map[string]any, error) {
	result := make(map[string]any, len(overrides))
	for address, override := range overrides {
		if override.State != nil && override.StateDiff != nil {
			return nil, fmt.Errorf("%s: state and stateDiff are mutually exclusive: %w", method, ErrInvalidQuery)
		}
		fields := make(map[string]any)
		for _, field := range []struct{ name, value string }{{"balance", override.Balance}, {"nonce", override.Nonce}} {
			if field.value == "" {
				continue
			}
			quantity, err := normalizeQuantity(method, field.name, field.value)
			if err != nil {
				return nil, err
			}
			fields[field.name] = quantity
		}
		if override.Code != "" {
			fields["code"] = override.Code
		}
		if override.State != nil {
			fields["state"] = override.State
		}
		if override.StateDiff != nil {
			fields["stateDiff"] = override.StateDiff
		}
		result[address] = fields
	}
	return result, nil
}

func validateBlockOverrides(method string, override *BlockOverrides) (map[string]any, error) {
	fields := make(map[string]any)
	for _, field := range []struct{ name, value string }{
		{"number", override.Number}, {"time", override.Time}, {"gasLimit", override.GasLimit},
		{"baseFeePerGas", override.BaseFeePerGas}, {"blobBaseFee", override.BlobBaseFee},
	} {
		if field.value == "" {
			continue
		}
		quantity, err := normalizeQuantity(method, field.name, field.value)
		if err != nil {
			return nil, err
		}
		fields[field.name] = quantity
	}
	if override.FeeRecipient != "" {
		fields["feeRecipient"] = override.FeeRecipient
	}
	if override.PrevRandao != "" {
		fields["prevRandao"] = override.PrevRandao
	}
	return fields, nil
}

func validateLogsQuery(query LogsQuery) (map[string]any, error) {
	if query.BlockHash != "" && (query.FromBlock != "" || query.ToBlock != "") {
		return nil, fmt.Errorf("%s: blockHash and block range are mutually exclusive: %w", getLogs, ErrInvalidQuery)
	}
	if len(query.Topics) > 0 && query.TopicFilter != nil {
		return nil, fmt.Errorf("%s: topics and topicFilter are mutually exclusive: %w", getLogs, ErrInvalidQuery)
	}
	fields := make(map[string]any)
	for _, field := range []struct{ name, value string }{
		{"blockHash", query.BlockHash}, {"fromBlock", query.FromBlock}, {"toBlock", query.ToBlock},
	} {
		if field.value != "" {
			fields[field.name] = field.value
		}
	}
	addresses := make([]string, 0, len(query.Addresses)+1)
	if query.Address != "" {
		addresses = append(addresses, query.Address)
	}
	addresses = append(addresses, query.Addresses...)
	if len(addresses) == 1 {
		fields["address"] = addresses[0]
	} else if len(addresses) > 1 {
		fields["address"] = addresses
	}
	if len(query.Topics) > 0 {
		fields["topics"] = query.Topics
	}
	length := len(query.TopicFilter)
	for length > 0 && query.TopicFilter[length-1] == nil {
		length--
	}
	if length > 0 {
		topics := make([]any, length)
		for index, alternatives := range query.TopicFilter[:length] {
			switch len(alternatives) {
			case 0:
				if alternatives != nil {
					topics[index] = []string{}
				}
			case 1:
				topics[index] = alternatives[0]
			default:
				topics[index] = alternatives
			}
		}
		fields["topics"] = topics
	}
	return fields, nil
}

type invalidQueryError struct{ message string }

func (err invalidQueryError) Error() string { return err.message }
func (err invalidQueryError) Unwrap() error { return ErrInvalidQuery }

func validateBlockNumber(method, value string) (string, error) {
	switch value {
	case BlockTagLatest, BlockTagEarliest, BlockTagPending, BlockTagSafe, BlockTagFinalized:
		return value, nil
	default:
		return normalizeQuantity(method, "block number", value)
	}
}

func validateBlockQuery(method string, query BlockQuery, allowHash bool) (string, error) {
	hash := query.Hash
	if query.BlockHash != "" {
		if hash != "" {
			return "", fmt.Errorf("%s: multiple block hashes: %w", method, ErrInvalidQuery)
		}
		hash = query.BlockHash
	}
	if hash != "" {
		if !allowHash || query.Number != "" || query.BlockTag != "" || query.RequireCanonical {
			return "", fmt.Errorf("%s: conflicting block selectors: %w", method, ErrInvalidQuery)
		}
		return hash, nil
	}
	if query.RequireCanonical {
		return "", fmt.Errorf("%s: requireCanonical is unavailable for this selector: %w", method, ErrInvalidQuery)
	}
	if query.Number != "" {
		if query.BlockTag != "" {
			return "", fmt.Errorf("%s: number and tag are mutually exclusive: %w", method, ErrInvalidQuery)
		}
		return normalizeQuantity(method, "block number", query.Number)
	}
	return validateBlockNumber(method, getOrDefault(BlockTagLatest, query.BlockTag))
}

func feeHistoryParams(query FeeHistoryQuery) ([]any, error) {
	if err := requireQueryField(feeHistory, "block count", query.BlockCount); err != nil {
		return nil, err
	}
	count, err := normalizeQuantity(feeHistory, "block count", query.BlockCount)
	if err != nil {
		return nil, err
	}
	if count == "0x0" {
		return nil, fmt.Errorf("%s: block count must be positive: %w", feeHistory, ErrInvalidQuery)
	}
	block, err := validateBlockNumber(feeHistory, getOrDefault(BlockTagLatest, query.NewestBlock))
	if err != nil {
		return nil, err
	}
	for index, percentile := range query.RewardPercentiles {
		if math.IsNaN(percentile) || math.IsInf(percentile, 0) || percentile < 0 || percentile > 100 || (index > 0 && percentile < query.RewardPercentiles[index-1]) {
			return nil, fmt.Errorf("%s: percentiles must be finite, ascending, and between 0 and 100: %w", feeHistory, ErrInvalidQuery)
		}
	}
	percentiles := query.RewardPercentiles
	if percentiles == nil {
		percentiles = []float64{}
	}
	return []any{count, block, percentiles}, nil
}

func validateSimulateV1Query(query SimulateV1Query) error {
	payload := bytes.TrimSpace(query.Payload)
	if !json.Valid(payload) || len(payload) == 0 || payload[0] != '{' {
		return fmt.Errorf("%s: payload must be a JSON object: %w", simulateV1, ErrInvalidQuery)
	}
	return nil
}

func validateData(method, field, value string) error {
	if !strings.HasPrefix(value, "0x") {
		return fmt.Errorf("%s: %s requires a 0x prefix: %w", method, field, ErrInvalidQuery)
	}
	if _, err := hex.DecodeString(value[2:]); err != nil {
		return fmt.Errorf("%s: %s must be hex data: %w", method, field, ErrInvalidQuery)
	}
	return nil
}
