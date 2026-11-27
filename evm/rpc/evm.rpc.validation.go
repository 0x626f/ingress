package rpc

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/0x626f/ingress/evm/model"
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
		// Existing estimateGas hex fields retain their spelling for wire compatibility.
		if method == estimateGas && field.name != "type" && field.name != "maxFeePerBlobGas" && strings.HasPrefix(field.value, "0x") {
			quantity = field.value
		}
		fields[field.name] = quantity
	}
	if query.AccessList != nil {
		entries := make([]model.AccessListEntry, len(query.AccessList))
		for index, entry := range query.AccessList {
			keys := append([]string{}, entry.StorageKeys...)
			entries[index] = model.AccessListEntry{Address: entry.Address, StorageKeys: keys}
		}
		fields["accessList"] = entries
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
	return validateLogFilter(getLogs, query)
}

func validateLogFilter(method string, query LogsQuery) (map[string]any, error) {
	if query.BlockHash != "" && (query.FromBlock != "" || query.ToBlock != "") {
		return nil, fmt.Errorf("%s: blockHash and block range are mutually exclusive: %w", method, ErrInvalidQuery)
	}
	if query.Topics != nil && query.TopicFilter != nil {
		return nil, fmt.Errorf("%s: topics and topicFilter are mutually exclusive: %w", method, ErrInvalidQuery)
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
	block, err := validateBlockNumber(feeHistory, getOrDefault(BlockTagLatest, query.NewestBlock))
	if err != nil {
		return nil, err
	}
	for index, percentile := range query.RewardPercentiles {
		if math.IsNaN(percentile) || math.IsInf(percentile, 0) || percentile < 0 || percentile > 100 || (index > 0 && percentile <= query.RewardPercentiles[index-1]) {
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

func validateBatch(calls []BatchCall) ([]batchRequest, error) {
	requests := make([]batchRequest, len(calls))
	for index, call := range calls {
		request, err := prepareBatchCall(call)
		if err != nil {
			return nil, fmt.Errorf("evm rpc: batch element %d: %w", index, err)
		}
		requests[index] = request
	}
	return requests, nil
}

func invalidBatchQuery(method string) error {
	return fmt.Errorf("%s: query has the wrong type: %w", method, ErrInvalidQuery)
}

func prepareBatchCall(batchCall BatchCall) (batchRequest, error) {
	request := batchRequest{call: batchCall}
	var err error
	switch batchCall.Method {
	case getBalance:
		query, ok := batchCall.Query.(BalanceQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetBalance"
		request.builder = APISpec{}.GetBalance
		request.params, err = prepareGetBalance(query)
	case getCode:
		query, ok := batchCall.Query.(CodeQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetCode"
		request.builder = APISpec{}.GetCode
		request.params, err = prepareGetCode(query)
	case getStorageAt:
		query, ok := batchCall.Query.(GetStorageQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetStorageAt"
		request.builder = APISpec{}.GetStorageAt
		request.params, err = prepareGetStorageAt(query)
	case call:
		query, ok := batchCall.Query.(CallQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "Call"
		request.builder = APISpec{}.Call
		request.params, err = prepareCall(query)
	case estimateGas:
		query, ok := batchCall.Query.(EstimateGasQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "EstimateGas"
		request.builder = APISpec{}.EstimateGas
		request.params, err = prepareEstimateGas(query)
	case sendRawTransaction:
		query, ok := batchCall.Query.(TransactionQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "SendRawTransaction"
		request.builder = APISpec{}.SendRawTransaction
		request.params, err = prepareSendRawTransaction(query)
	case getTransactionByHash:
		query, ok := batchCall.Query.(TransactionQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetTransactionByHash"
		request.builder = APISpec{}.GetTransactionByHash
		request.params, err = prepareGetTransactionByHash(query)
	case getTransactionReceipt:
		query, ok := batchCall.Query.(TransactionQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetTransactionReceipt"
		request.builder = APISpec{}.GetTransactionReceipt
		request.params, err = prepareGetTransactionReceipt(query)
	case getTransactionCount:
		query, ok := batchCall.Query.(AddressedQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetTransactionCount"
		request.builder = APISpec{}.GetTransactionCount
		request.params, err = prepareGetTransactionCount(query)
	case getBlockByNumber:
		query, ok := batchCall.Query.(BlockQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetBlockByNumber"
		request.builder = APISpec{}.GetBlockByNumber
		request.params, err = prepareGetBlockByNumber(query)
	case getBlockByHash:
		query, ok := batchCall.Query.(BlockQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetBlockByHash"
		request.builder = APISpec{}.GetBlockByHash
		request.params, err = prepareGetBlockByHash(query)
	case getLogs:
		query, ok := batchCall.Query.(LogsQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetLogs"
		request.builder = APISpec{}.GetLogs
		request.params, err = prepareGetLogs(query)
	case getBlockReceipts:
		query, ok := batchCall.Query.(BlockQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetBlockReceipts"
		request.builder = APISpec{}.GetBlockReceipts
		request.params, err = prepareGetBlockReceipts(query)
	case feeHistory:
		query, ok := batchCall.Query.(FeeHistoryQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "FeeHistory"
		request.builder = APISpec{}.FeeHistory
		request.params, err = prepareFeeHistory(query)
	case getBlockTransactionCountByHash:
		query, ok := batchCall.Query.(BlockQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetBlockTransactionCountByHash"
		request.builder = APISpec{}.GetBlockTransactionCountByHash
		request.params, err = prepareGetBlockTransactionCountByHash(query)
	case getBlockTransactionCountByNumber:
		query, ok := batchCall.Query.(BlockQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetBlockTransactionCountByNumber"
		request.builder = APISpec{}.GetBlockTransactionCountByNumber
		request.params, err = prepareGetBlockTransactionCountByNumber(query)
	case getTransactionByBlockHashAndIndex:
		query, ok := batchCall.Query.(BlockIndexQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetTransactionByBlockHashAndIndex"
		request.builder = APISpec{}.GetTransactionByBlockHashAndIndex
		request.params, err = prepareGetTransactionByBlockHashAndIndex(query)
	case getTransactionByBlockNumberAndIndex:
		query, ok := batchCall.Query.(BlockIndexQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetTransactionByBlockNumberAndIndex"
		request.builder = APISpec{}.GetTransactionByBlockNumberAndIndex
		request.params, err = prepareGetTransactionByBlockNumberAndIndex(query)
	case getUncleCountByBlockHash:
		query, ok := batchCall.Query.(BlockQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetUncleCountByBlockHash"
		request.builder = APISpec{}.GetUncleCountByBlockHash
		request.params, err = prepareGetUncleCountByBlockHash(query)
	case getUncleCountByBlockNumber:
		query, ok := batchCall.Query.(BlockQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetUncleCountByBlockNumber"
		request.builder = APISpec{}.GetUncleCountByBlockNumber
		request.params, err = prepareGetUncleCountByBlockNumber(query)
	case getProof:
		query, ok := batchCall.Query.(ProofQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetProof"
		request.builder = APISpec{}.GetProof
		request.params, err = prepareGetProof(query)
	case createAccessList:
		query, ok := batchCall.Query.(CallQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "CreateAccessList"
		request.builder = APISpec{}.CreateAccessList
		request.params, err = prepareCreateAccessList(query)
	case simulateV1:
		query, ok := batchCall.Query.(SimulateV1Query)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "SimulateV1"
		request.builder = APISpec{}.SimulateV1
		request.params, err = prepareSimulateV1(query)
	case sha3:
		query, ok := batchCall.Query.(Sha3Query)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "Sha3"
		request.builder = APISpec{}.Sha3
		request.params, err = prepareSha3(query)
	case chainId:
		if batchCall.Query != nil {
			if _, ok := batchCall.Query.(IdentifiedQuery); !ok {
				return request, invalidBatchQuery(batchCall.Method)
			}
		}
		request.name = "ChainId"
		request.builder = APISpec{}.ChainId
		request.params = QueryWithId(0)
	case blockNumber:
		if batchCall.Query != nil {
			if _, ok := batchCall.Query.(IdentifiedQuery); !ok {
				return request, invalidBatchQuery(batchCall.Method)
			}
		}
		request.name = "BlockNumber"
		request.builder = APISpec{}.BlockNumber
		request.params = QueryWithId(0)
	case gasPrice:
		if batchCall.Query != nil {
			if _, ok := batchCall.Query.(IdentifiedQuery); !ok {
				return request, invalidBatchQuery(batchCall.Method)
			}
		}
		request.name = "GasPrice"
		request.builder = APISpec{}.GasPrice
		request.params = QueryWithId(0)
	case maxPriorityFeePerGas:
		if batchCall.Query != nil {
			if _, ok := batchCall.Query.(IdentifiedQuery); !ok {
				return request, invalidBatchQuery(batchCall.Method)
			}
		}
		request.name = "MaxPriorityFeePerGas"
		request.builder = APISpec{}.MaxPriorityFeePerGas
		request.params = QueryWithId(0)
	case blobBaseFee:
		if batchCall.Query != nil {
			if _, ok := batchCall.Query.(IdentifiedQuery); !ok {
				return request, invalidBatchQuery(batchCall.Method)
			}
		}
		request.name = "BlobBaseFee"
		request.builder = APISpec{}.BlobBaseFee
		request.params = QueryWithId(0)
	case netVersion:
		if batchCall.Query != nil {
			if _, ok := batchCall.Query.(IdentifiedQuery); !ok {
				return request, invalidBatchQuery(batchCall.Method)
			}
		}
		request.name = "NetVersion"
		request.builder = APISpec{}.NetVersion
		request.params = QueryWithId(0)
	case syncing:
		if batchCall.Query != nil {
			if _, ok := batchCall.Query.(IdentifiedQuery); !ok {
				return request, invalidBatchQuery(batchCall.Method)
			}
		}
		request.name = "Syncing"
		request.builder = APISpec{}.Syncing
		request.params = QueryWithId(0)
	case clientVersion:
		if batchCall.Query != nil {
			if _, ok := batchCall.Query.(IdentifiedQuery); !ok {
				return request, invalidBatchQuery(batchCall.Method)
			}
		}
		request.name = "ClientVersion"
		request.builder = APISpec{}.ClientVersion
		request.params = QueryWithId(0)
	case netListening:
		if batchCall.Query != nil {
			if _, ok := batchCall.Query.(IdentifiedQuery); !ok {
				return request, invalidBatchQuery(batchCall.Method)
			}
		}
		request.name = "NetListening"
		request.builder = APISpec{}.NetListening
		request.params = QueryWithId(0)
	case netPeerCount:
		if batchCall.Query != nil {
			if _, ok := batchCall.Query.(IdentifiedQuery); !ok {
				return request, invalidBatchQuery(batchCall.Method)
			}
		}
		request.name = "NetPeerCount"
		request.builder = APISpec{}.NetPeerCount
		request.params = QueryWithId(0)
	case getFilterChanges:
		query, ok := batchCall.Query.(FilterQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetFilterChanges"
		request.builder = APISpec{}.GetFilterChanges
		request.params, err = prepareFilterQuery(batchCall.Method, query)
	case getFilterLogs:
		query, ok := batchCall.Query.(FilterQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "GetFilterLogs"
		request.builder = APISpec{}.GetFilterLogs
		request.params, err = prepareFilterQuery(batchCall.Method, query)
	case uninstallFilter:
		query, ok := batchCall.Query.(FilterQuery)
		if !ok {
			return request, invalidBatchQuery(batchCall.Method)
		}
		request.name = "UninstallFilter"
		request.builder = APISpec{}.UninstallFilter
		request.params, err = prepareFilterQuery(batchCall.Method, query)

	case subscribe, unsubscribe, newFilter, newBlockFilter, newPendingTransactionFilter:
		return request, fmt.Errorf("%s: method is unavailable in a batch: %w", batchCall.Method, ErrInvalidQuery)
	default:
		return request, fmt.Errorf("%s: unsupported batch method: %w", batchCall.Method, ErrInvalidQuery)
	}
	return request, err
}

func prepareFilterQuery(method string, query FilterQuery) (*QueryParams, error) {
	if err := requireQueryField(method, "filter id", query.FilterID); err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, query.FilterID), nil
}

func validateSubscribeQuery(query SubscribeQuery) (map[string]any, error) {
	if err := requireQueryField(subscribe, "subscription type", query.On); err != nil {
		return nil, err
	}
	fields, err := validateLogFilter(subscribe, LogsQuery{
		AddressedQuery: AddressedQuery{Address: query.Address}, Addresses: query.Addresses,
		Topics: query.Topics, TopicFilter: query.TopicFilter,
	})
	if err != nil {
		return nil, err
	}
	switch query.On {
	case SubscriptionNewPendingTransactions:
		if len(fields) > 0 {
			return nil, fmt.Errorf("%s: log fields require logs: %w", subscribe, ErrInvalidQuery)
		}
	case SubscriptionNewHeads, SubscriptionSyncing:
		if len(fields) > 0 || query.FullTransactions {
			return nil, fmt.Errorf("%s: unexpected subscription parameters: %w", subscribe, ErrInvalidQuery)
		}
	default:
		// Unknown event names retain the existing node-extension behavior.
		if query.FullTransactions {
			return nil, fmt.Errorf("%s: fullTransactions requires newPendingTransactions: %w", subscribe, ErrInvalidQuery)
		}
	}
	return fields, nil
}
