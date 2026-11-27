package rpc

import (
	"context"
	"fmt"
)

// ChainId calls eth_chainId.
func (client *ThinClient) ChainId(ctx context.Context) ([]byte, error) {
	return omitStream(client.handle(ctx, APISpec{}.ChainId, DefaultQueryParams()))
}

// BlockNumber calls eth_blockNumber.
func (client *ThinClient) BlockNumber(ctx context.Context) ([]byte, error) {
	return omitStream(client.handle(ctx, APISpec{}.BlockNumber, DefaultQueryParams()))
}

// GetBalance calls eth_getBalance.
func (client *ThinClient) GetBalance(ctx context.Context, query BalanceQuery) ([]byte, error) {
	params, err := prepareGetBalance(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetBalance, QueryWithId(params.Id, params.Params...)))
}

// GetCode calls eth_getCode.
func (client *ThinClient) GetCode(ctx context.Context, query CodeQuery) ([]byte, error) {
	params, err := prepareGetCode(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetCode, QueryWithId(params.Id, params.Params...)))
}

// GetStorageAt calls eth_getStorageAt.
func (client *ThinClient) GetStorageAt(ctx context.Context, query GetStorageQuery) ([]byte, error) {
	params, err := prepareGetStorageAt(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetStorageAt, QueryWithId(params.Id, params.Params...)))
}

// Call calls eth_call.
func (client *ThinClient) Call(ctx context.Context, query CallQuery) ([]byte, error) {
	params, err := prepareCall(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.Call, QueryWithId(params.Id, params.Params...)))
}

// EstimateGas calls eth_estimateGas.
func (client *ThinClient) EstimateGas(ctx context.Context, query EstimateGasQuery) ([]byte, error) {
	params, err := prepareEstimateGas(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.EstimateGas, QueryWithId(params.Id, params.Params...)))
}

// SendRawTransaction calls eth_sendRawTransaction.
func (client *ThinClient) SendRawTransaction(ctx context.Context, query TransactionQuery) ([]byte, error) {
	params, err := prepareSendRawTransaction(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.SendRawTransaction, QueryWithId(params.Id, params.Params...)))
}

// GetTransactionByHash calls eth_getTransactionByHash.
func (client *ThinClient) GetTransactionByHash(ctx context.Context, query TransactionQuery) ([]byte, error) {
	params, err := prepareGetTransactionByHash(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetTransactionByHash, QueryWithId(params.Id, params.Params...)))
}

// GetTransactionReceipt calls eth_getTransactionReceipt.
func (client *ThinClient) GetTransactionReceipt(ctx context.Context, query TransactionQuery) ([]byte, error) {
	params, err := prepareGetTransactionReceipt(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetTransactionReceipt, QueryWithId(params.Id, params.Params...)))
}

// GetTransactionCount calls eth_getTransactionCount (nonce).
func (client *ThinClient) GetTransactionCount(ctx context.Context, query AddressedQuery) ([]byte, error) {
	params, err := prepareGetTransactionCount(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetTransactionCount, QueryWithId(params.Id, params.Params...)))
}

// GetBlockByNumber calls eth_getBlockByNumber.
func (client *ThinClient) GetBlockByNumber(ctx context.Context, query BlockQuery) ([]byte, error) {
	params, err := prepareGetBlockByNumber(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetBlockByNumber, QueryWithId(params.Id, params.Params...)))
}

// GetBlockByHash calls eth_getBlockByHash.
func (client *ThinClient) GetBlockByHash(ctx context.Context, query BlockQuery) ([]byte, error) {
	params, err := prepareGetBlockByHash(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetBlockByHash, QueryWithId(params.Id, params.Params...)))
}

// GetLogs calls eth_getLogs.
func (client *ThinClient) GetLogs(ctx context.Context, query LogsQuery) ([]byte, error) {
	params, err := prepareGetLogs(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetLogs, QueryWithId(params.Id, params.Params...)))
}

// GetBlockReceipts calls eth_getBlockReceipts.
func (client *ThinClient) GetBlockReceipts(ctx context.Context, query BlockQuery) ([]byte, error) {
	params, err := prepareGetBlockReceipts(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetBlockReceipts, QueryWithId(params.Id, params.Params...)))
}

// GasPrice calls eth_gasPrice.
func (client *ThinClient) GasPrice(ctx context.Context) ([]byte, error) {
	return omitStream(client.handle(ctx, APISpec{}.GasPrice, QueryWithId(0)))
}

// MaxPriorityFeePerGas calls eth_maxPriorityFeePerGas.
func (client *ThinClient) MaxPriorityFeePerGas(ctx context.Context) ([]byte, error) {
	return omitStream(client.handle(ctx, APISpec{}.MaxPriorityFeePerGas, QueryWithId(0)))
}

// BlobBaseFee calls eth_blobBaseFee.
func (client *ThinClient) BlobBaseFee(ctx context.Context) ([]byte, error) {
	return omitStream(client.handle(ctx, APISpec{}.BlobBaseFee, QueryWithId(0)))
}

// FeeHistory calls eth_feeHistory.
func (client *ThinClient) FeeHistory(ctx context.Context, query FeeHistoryQuery) ([]byte, error) {
	params, err := prepareFeeHistory(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.FeeHistory, QueryWithId(params.Id, params.Params...)))
}

// NetVersion calls net_version.
func (client *ThinClient) NetVersion(ctx context.Context) ([]byte, error) {
	return omitStream(client.handle(ctx, APISpec{}.NetVersion, QueryWithId(0)))
}

// Syncing calls eth_syncing.
func (client *ThinClient) Syncing(ctx context.Context) ([]byte, error) {
	return omitStream(client.handle(ctx, APISpec{}.Syncing, QueryWithId(0)))
}

// ClientVersion calls web3_clientVersion.
func (client *ThinClient) ClientVersion(ctx context.Context) ([]byte, error) {
	return omitStream(client.handle(ctx, APISpec{}.ClientVersion, QueryWithId(0)))
}

// GetBlockTransactionCountByHash calls eth_getBlockTransactionCountByHash.
func (client *ThinClient) GetBlockTransactionCountByHash(ctx context.Context, query BlockQuery) ([]byte, error) {
	params, err := prepareGetBlockTransactionCountByHash(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx,
		APISpec{}.GetBlockTransactionCountByHash,
		QueryWithId(params.Id, params.Params...),
	))
}

// GetBlockTransactionCountByNumber calls eth_getBlockTransactionCountByNumber.
func (client *ThinClient) GetBlockTransactionCountByNumber(ctx context.Context, query BlockQuery) ([]byte, error) {
	params, err := prepareGetBlockTransactionCountByNumber(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx,
		APISpec{}.GetBlockTransactionCountByNumber,
		QueryWithId(params.Id, params.Params...),
	))
}

// GetTransactionByBlockHashAndIndex calls eth_getTransactionByBlockHashAndIndex.
func (client *ThinClient) GetTransactionByBlockHashAndIndex(
	ctx context.Context,
	query BlockIndexQuery,
) ([]byte, error) {
	params, err := prepareGetTransactionByBlockHashAndIndex(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx,
		APISpec{}.GetTransactionByBlockHashAndIndex,
		QueryWithId(params.Id, params.Params...),
	))
}

// GetTransactionByBlockNumberAndIndex calls eth_getTransactionByBlockNumberAndIndex.
func (client *ThinClient) GetTransactionByBlockNumberAndIndex(
	ctx context.Context,
	query BlockIndexQuery,
) ([]byte, error) {
	params, err := prepareGetTransactionByBlockNumberAndIndex(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx,
		APISpec{}.GetTransactionByBlockNumberAndIndex,
		QueryWithId(params.Id, params.Params...),
	))
}

// GetUncleCountByBlockHash calls eth_getUncleCountByBlockHash.
func (client *ThinClient) GetUncleCountByBlockHash(ctx context.Context, query BlockQuery) ([]byte, error) {
	params, err := prepareGetUncleCountByBlockHash(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx,
		APISpec{}.GetUncleCountByBlockHash,
		QueryWithId(params.Id, params.Params...),
	))
}

// GetUncleCountByBlockNumber calls eth_getUncleCountByBlockNumber.
func (client *ThinClient) GetUncleCountByBlockNumber(ctx context.Context, query BlockQuery) ([]byte, error) {
	params, err := prepareGetUncleCountByBlockNumber(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx,
		APISpec{}.GetUncleCountByBlockNumber,
		QueryWithId(params.Id, params.Params...),
	))
}

// GetProof calls eth_getProof.
func (client *ThinClient) GetProof(ctx context.Context, query ProofQuery) ([]byte, error) {
	params, err := prepareGetProof(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetProof, QueryWithId(params.Id, params.Params...)))
}

// CreateAccessList calls eth_createAccessList.
func (client *ThinClient) CreateAccessList(ctx context.Context, query CallQuery) ([]byte, error) {
	params, err := prepareCreateAccessList(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.CreateAccessList, QueryWithId(params.Id, params.Params...)))
}

// SimulateV1 calls eth_simulateV1.
func (client *ThinClient) SimulateV1(ctx context.Context, query SimulateV1Query) ([]byte, error) {
	params, err := prepareSimulateV1(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.SimulateV1, QueryWithId(params.Id, params.Params...)))
}

// NetListening calls net_listening.
func (client *ThinClient) NetListening(ctx context.Context) ([]byte, error) {
	return omitStream(client.handle(ctx, APISpec{}.NetListening, QueryWithId(0)))
}

// NetPeerCount calls net_peerCount.
func (client *ThinClient) NetPeerCount(ctx context.Context) ([]byte, error) {
	return omitStream(client.handle(ctx, APISpec{}.NetPeerCount, QueryWithId(0)))
}

// Sha3 calls web3_sha3.
func (client *ThinClient) Sha3(ctx context.Context, query Sha3Query) ([]byte, error) {
	params, err := prepareSha3(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.Sha3, QueryWithId(params.Id, params.Params...)))
}

func prepareGetBalance(query BalanceQuery) (*QueryParams, error) {
	if err := requireQueryField(getBalance, "address", query.Address); err != nil {
		return nil, err
	}
	block, err := validateOnBlockQuery(getBalance, query.OnBlockQuery)
	if err != nil {
		return nil, err
	}

	return QueryWithId(query.Id, query.Address, block), nil
}

func prepareGetCode(query CodeQuery) (*QueryParams, error) {
	if err := requireQueryField(getCode, "address", query.Address); err != nil {
		return nil, err
	}
	block, err := validateOnBlockQuery(getCode, query.OnBlockQuery)
	if err != nil {
		return nil, err
	}

	return QueryWithId(query.Id, query.Address, block), nil
}

func prepareGetStorageAt(query GetStorageQuery) (*QueryParams, error) {
	if err := requireQueryField(getStorageAt, "address", query.Address); err != nil {
		return nil, err
	}
	if err := requireQueryField(getStorageAt, "slot", query.Slot); err != nil {
		return nil, err
	}

	slot := stringToHexOrDefault(query.Slot)
	if slot == "" {
		return nil, fmt.Errorf("%s: slot must be a decimal or 0x-prefixed quantity", getStorageAt)
	}
	block, err := validateOnBlockQuery(getStorageAt, query.OnBlockQuery)
	if err != nil {
		return nil, err
	}

	return QueryWithId(query.Id, query.Address, slot, block), nil
}

func prepareCall(query CallQuery) (*QueryParams, error) {
	params, err := callParams(call, query)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, params...), nil
}

func prepareEstimateGas(query EstimateGasQuery) (*QueryParams, error) {
	params, err := estimateGasParams(query)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, params...), nil
}

func prepareSendRawTransaction(query TransactionQuery) (*QueryParams, error) {
	if err := requireQueryField(sendRawTransaction, "signed transaction", query.Signed); err != nil {
		return nil, err
	}
	return QueryWithId(
		query.Id,
		query.Signed,
	), nil
}

func prepareGetTransactionByHash(query TransactionQuery) (*QueryParams, error) {
	if err := requireQueryField(getTransactionByHash, "transaction hash", query.Hash); err != nil {
		return nil, err
	}
	return QueryWithId(
		query.Id,
		query.Hash,
	), nil
}

func prepareGetTransactionReceipt(query TransactionQuery) (*QueryParams, error) {
	if err := requireQueryField(getTransactionReceipt, "transaction hash", query.Hash); err != nil {
		return nil, err
	}
	return QueryWithId(
		query.Id,
		query.Hash,
	), nil
}

func prepareGetTransactionCount(query AddressedQuery) (*QueryParams, error) {
	if err := requireQueryField(getTransactionCount, "address", query.Address); err != nil {
		return nil, err
	}
	block, err := validateOnBlockQuery(getTransactionCount, query.OnBlockQuery)
	if err != nil {
		return nil, err
	}

	return QueryWithId(
		query.Id,
		query.Address,
		block,
	), nil
}

func prepareGetBlockByNumber(query BlockQuery) (*QueryParams, error) {
	tag := getOrDefault(BlockTagLatest, query.BlockTag)

	if query.Number != "" {
		tag = stringToHexOrDefault(query.Number)
		if tag == "" {
			return nil, fmt.Errorf("%s: block number must be a decimal or 0x-prefixed quantity", getBlockByNumber)
		}
	}

	return QueryWithId(query.Id, tag, query.FullTransactions), nil
}

func prepareGetBlockByHash(query BlockQuery) (*QueryParams, error) {
	if err := requireQueryField(getBlockByHash, "block hash", query.Hash); err != nil {
		return nil, err
	}

	return QueryWithId(query.Id, query.Hash, query.FullTransactions), nil
}

func prepareGetLogs(query LogsQuery) (*QueryParams, error) {
	fields, err := validateLogsQuery(query)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, fields), nil
}

func prepareGetBlockReceipts(query BlockQuery) (*QueryParams, error) {
	block, err := validateBlockQuery(getBlockReceipts, query, true)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, block), nil
}

func prepareFeeHistory(query FeeHistoryQuery) (*QueryParams, error) {
	params, err := feeHistoryParams(query)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, params...), nil
}

func prepareGetBlockTransactionCountByHash(query BlockQuery) (*QueryParams, error) {
	if err := requireQueryField(getBlockTransactionCountByHash, "block hash", query.Hash); err != nil {
		return nil, err
	}
	block, err := validateBlockQuery(getBlockTransactionCountByHash, query, true)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, block), nil
}

func prepareGetBlockTransactionCountByNumber(query BlockQuery) (*QueryParams, error) {
	block, err := validateBlockQuery(getBlockTransactionCountByNumber, query, false)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, block), nil
}

func prepareGetTransactionByBlockHashAndIndex(query BlockIndexQuery) (*QueryParams, error) {
	if err := requireQueryField(getTransactionByBlockHashAndIndex, "block hash", query.Hash); err != nil {
		return nil, err
	}
	block, err := validateBlockQuery(getTransactionByBlockHashAndIndex, query.BlockQuery, true)
	if err != nil {
		return nil, err
	}
	if err := requireQueryField(getTransactionByBlockHashAndIndex, "index", query.Index); err != nil {
		return nil, err
	}
	index, err := normalizeQuantity(getTransactionByBlockHashAndIndex, "index", query.Index)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, block, index), nil
}

func prepareGetTransactionByBlockNumberAndIndex(query BlockIndexQuery) (*QueryParams, error) {
	block, err := validateBlockQuery(getTransactionByBlockNumberAndIndex, query.BlockQuery, false)
	if err != nil {
		return nil, err
	}
	if err := requireQueryField(getTransactionByBlockNumberAndIndex, "index", query.Index); err != nil {
		return nil, err
	}
	index, err := normalizeQuantity(getTransactionByBlockNumberAndIndex, "index", query.Index)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, block, index), nil
}

func prepareGetUncleCountByBlockHash(query BlockQuery) (*QueryParams, error) {
	if err := requireQueryField(getUncleCountByBlockHash, "block hash", query.Hash); err != nil {
		return nil, err
	}
	block, err := validateBlockQuery(getUncleCountByBlockHash, query, true)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, block), nil
}

func prepareGetUncleCountByBlockNumber(query BlockQuery) (*QueryParams, error) {
	block, err := validateBlockQuery(getUncleCountByBlockNumber, query, false)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, block), nil
}

func prepareGetProof(query ProofQuery) (*QueryParams, error) {
	if err := requireQueryField(getProof, "address", query.Address); err != nil {
		return nil, err
	}
	block, err := validateOnBlockQuery(getProof, query.OnBlockQuery)
	if err != nil {
		return nil, err
	}
	keys := query.StorageKeys
	if keys == nil {
		keys = []string{}
	}
	return QueryWithId(query.Id, query.Address, keys, block), nil
}

func prepareCreateAccessList(query CallQuery) (*QueryParams, error) {
	if query.StateOverride != nil || query.BlockOverrides != nil {
		return nil, fmt.Errorf("%s: overrides are unavailable: %w", createAccessList, ErrInvalidQuery)
	}
	params, err := callParams(createAccessList, query)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, params...), nil
}

func prepareSimulateV1(query SimulateV1Query) (*QueryParams, error) {
	if err := validateSimulateV1Query(query); err != nil {
		return nil, err
	}
	block, err := validateOnBlockQuery(simulateV1, query.OnBlockQuery)
	if err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, query.Payload, block), nil
}

func prepareSha3(query Sha3Query) (*QueryParams, error) {
	if err := validateData(sha3, "data", query.Data); err != nil {
		return nil, err
	}
	return QueryWithId(query.Id, query.Data), nil
}

func callParams(method string, query CallQuery) ([]any, error) {
	return transactionParams(method, query.OnBlockQuery, TransactionCall{
		To:                   query.To,
		From:                 query.From,
		Data:                 query.Data,
		Input:                query.Input,
		Gas:                  query.Gas,
		GasPrice:             query.GasPrice,
		MaxFeePerGas:         query.MaxFeePerGas,
		MaxPriorityFeePerGas: query.MaxPriorityFeePerGas,
		MaxFeePerBlobGas:     query.MaxFeePerBlobGas,
		Value:                query.Value,
		Nonce:                query.Nonce,
		Type:                 query.Type,
		AccessList:           query.AccessList,
		BlobVersionedHashes:  query.BlobVersionedHashes,
	}, query.StateOverride, query.BlockOverrides)
}

func estimateGasParams(query EstimateGasQuery) ([]any, error) {
	return transactionParams(estimateGas, query.OnBlockQuery, TransactionCall{
		To:                   query.To,
		From:                 query.From,
		Data:                 query.Data,
		Input:                query.Input,
		Gas:                  query.Gas,
		GasPrice:             query.GasPrice,
		MaxFeePerGas:         query.MaxFeePerGas,
		MaxPriorityFeePerGas: query.MaxPriorityFeePerGas,
		MaxFeePerBlobGas:     query.MaxFeePerBlobGas,
		Value:                query.Value,
		Nonce:                query.Nonce,
		Type:                 query.Type,
		AccessList:           query.AccessList,
		BlobVersionedHashes:  query.BlobVersionedHashes,
	}, query.StateOverride, nil)
}

func transactionParams(
	method string,
	blockQuery OnBlockQuery,
	query TransactionCall,
	state map[string]AccountOverride,
	overrides *BlockOverrides,
) ([]any, error) {
	fields, err := validateCallQuery(method, query)
	if err != nil {
		return nil, err
	}
	block, err := validateOnBlockQuery(method, blockQuery)
	if err != nil {
		return nil, err
	}
	params := []any{fields, block}
	if state != nil || overrides != nil {
		normalized, err := validateStateOverride(method, state)
		if err != nil {
			return nil, err
		}
		params = append(params, normalized)
	}
	if overrides != nil {
		normalized, err := validateBlockOverrides(method, overrides)
		if err != nil {
			return nil, err
		}
		params = append(params, normalized)
	}
	return params, nil
}
