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
	if err := requireQueryField(getBalance, "address", query.Address); err != nil {
		return nil, err
	}
	block, err := validateOnBlockQuery(getBalance, query.OnBlockQuery)
	if err != nil {
		return nil, err
	}

	return omitStream(client.handle(ctx,
		APISpec{}.GetBalance,
		QueryWithId(query.Id, query.Address, block),
	))
}

// GetCode calls eth_getCode.
func (client *ThinClient) GetCode(ctx context.Context, query CodeQuery) ([]byte, error) {
	if err := requireQueryField(getCode, "address", query.Address); err != nil {
		return nil, err
	}
	block, err := validateOnBlockQuery(getCode, query.OnBlockQuery)
	if err != nil {
		return nil, err
	}

	return omitStream(client.handle(ctx,
		APISpec{}.GetCode,
		QueryWithId(query.Id, query.Address, block),
	))
}

// GetStorageAt calls eth_getStorageAt.
func (client *ThinClient) GetStorageAt(ctx context.Context, query GetStorageQuery) ([]byte, error) {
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

	return omitStream(client.handle(ctx,
		APISpec{}.GetStorageAt,
		QueryWithId(query.Id, query.Address, slot, block),
	))
}

// Call calls eth_call.
func (client *ThinClient) Call(ctx context.Context, query CallQuery) ([]byte, error) {
	params, err := callParams(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.Call, QueryWithId(query.Id, params...)))
}

// EstimateGas calls eth_estimateGas.
func (client *ThinClient) EstimateGas(ctx context.Context, query EstimateGasQuery) ([]byte, error) {
	params, err := estimateGasParams(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.EstimateGas, QueryWithId(query.Id, params...)))
}

// SendRawTransaction calls eth_sendRawTransaction.
func (client *ThinClient) SendRawTransaction(ctx context.Context, query TransactionQuery) ([]byte, error) {
	if err := requireQueryField(sendRawTransaction, "signed transaction", query.Signed); err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx,
		APISpec{}.SendRawTransaction,
		QueryWithId(
			query.Id,
			query.Signed,
		),
	))
}

// GetTransactionByHash calls eth_getTransactionByHash.
func (client *ThinClient) GetTransactionByHash(ctx context.Context, query TransactionQuery) ([]byte, error) {
	if err := requireQueryField(getTransactionByHash, "transaction hash", query.Hash); err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx,
		APISpec{}.GetTransactionByHash,
		QueryWithId(
			query.Id,
			query.Hash,
		),
	))
}

// GetTransactionReceipt calls eth_getTransactionReceipt.
func (client *ThinClient) GetTransactionReceipt(ctx context.Context, query TransactionQuery) ([]byte, error) {
	if err := requireQueryField(getTransactionReceipt, "transaction hash", query.Hash); err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx,
		APISpec{}.GetTransactionReceipt,
		QueryWithId(
			query.Id,
			query.Hash,
		),
	))
}

// GetTransactionCount calls eth_getTransactionCount (nonce).
func (client *ThinClient) GetTransactionCount(ctx context.Context, query AddressedQuery) ([]byte, error) {
	if err := requireQueryField(getTransactionCount, "address", query.Address); err != nil {
		return nil, err
	}
	block, err := validateOnBlockQuery(getTransactionCount, query.OnBlockQuery)
	if err != nil {
		return nil, err
	}

	return omitStream(client.handle(ctx,
		APISpec{}.GetTransactionCount,
		QueryWithId(
			query.Id,
			query.Address,
			block,
		),
	))
}

// GetBlockByNumber calls eth_getBlockByNumber.
func (client *ThinClient) GetBlockByNumber(ctx context.Context, query BlockQuery) ([]byte, error) {
	tag := getOrDefault(BlockTagLatest, query.BlockTag)

	if query.Number != "" {
		tag = stringToHexOrDefault(query.Number)
		if tag == "" {
			return nil, fmt.Errorf("%s: block number must be a decimal or 0x-prefixed quantity", getBlockByNumber)
		}
	}

	return omitStream(client.handle(ctx,
		APISpec{}.GetBlockByNumber,
		QueryWithId(query.Id, tag, query.FullTransactions),
	))
}

// GetBlockByHash calls eth_getBlockByHash.
func (client *ThinClient) GetBlockByHash(ctx context.Context, query BlockQuery) ([]byte, error) {
	if err := requireQueryField(getBlockByHash, "block hash", query.Hash); err != nil {
		return nil, err
	}

	return omitStream(client.handle(ctx,
		APISpec{}.GetBlockByHash,
		QueryWithId(query.Id, query.Hash, query.FullTransactions),
	))
}

// GetLogs calls eth_getLogs.
func (client *ThinClient) GetLogs(ctx context.Context, query LogsQuery) ([]byte, error) {
	fields, err := validateLogsQuery(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetLogs, QueryWithId(query.Id, fields)))
}

func callParams(query CallQuery) ([]any, error) {
	return transactionParams(call, query.OnBlockQuery, TransactionCall{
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

func transactionParams(method string, blockQuery OnBlockQuery, query TransactionCall, state map[string]AccountOverride, overrides *BlockOverrides) ([]any, error) {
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

// GetBlockReceipts calls eth_getBlockReceipts.
func (client *ThinClient) GetBlockReceipts(ctx context.Context, query BlockQuery) ([]byte, error) {
	block, err := validateBlockQuery(getBlockReceipts, query, true)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.GetBlockReceipts, QueryWithId(query.Id, block)))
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
	params, err := feeHistoryParams(query)
	if err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx, APISpec{}.FeeHistory, QueryWithId(query.Id, params...)))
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
