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
	return omitStream(client.handle(ctx,
		APISpec{}.GetBalance,
		QueryWithId(query.Id, query.Address, getOrDefault(BlockTagLatest, query.BlockTag)),
	))
}

// GetCode calls eth_getCode.
func (client *ThinClient) GetCode(ctx context.Context, query CodeQuery) ([]byte, error) {
	if err := requireQueryField(getCode, "address", query.Address); err != nil {
		return nil, err
	}
	return omitStream(client.handle(ctx,
		APISpec{}.GetCode,
		QueryWithId(query.Id, query.Address, getOrDefault(BlockTagLatest, query.BlockTag)),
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
	return omitStream(client.handle(ctx,
		APISpec{}.GetStorageAt,
		QueryWithId(query.Id, query.Address, slot, getOrDefault(BlockTagLatest, query.BlockTag)),
	))
}

// Call calls eth_call.
func (client *ThinClient) Call(ctx context.Context, query CallQuery) ([]byte, error) {
	rpcCallData := make(map[string]string)
	addOptionalString(rpcCallData, "to", query.To)
	addOptionalString(rpcCallData, "data", query.Data)

	return omitStream(client.handle(ctx,
		APISpec{}.Call,
		QueryWithId(query.Id, rpcCallData, getOrDefault(BlockTagLatest, query.BlockTag)),
	))
}

// EstimateGas calls eth_estimateGas.
func (client *ThinClient) EstimateGas(ctx context.Context, query EstimateGasQuery) ([]byte, error) {
	rpcCallData := make(map[string]string)
	addOptionalString(rpcCallData, "to", query.To)
	addOptionalString(rpcCallData, "from", query.From)
	addOptionalString(rpcCallData, "data", query.Data)

	quantities := []struct {
		field string
		value string
	}{
		{field: "gas", value: query.Gas},
		{field: "gasPrice", value: query.GasPrice},
		{field: "maxFeePerGas", value: query.MaxFeePerGas},
		{field: "maxPriorityFeePerGas", value: query.MaxPriorityFeePerGas},
		{field: "value", value: query.Value},
		{field: "nonce", value: query.Nonce},
	}
	for _, quantity := range quantities {
		if err := addOptionalQuantity(rpcCallData, estimateGas, quantity.field, quantity.value); err != nil {
			return nil, err
		}
	}

	return omitStream(client.handle(ctx,
		APISpec{}.EstimateGas,
		QueryWithId(query.Id, rpcCallData, getOrDefault(BlockTagLatest, query.BlockTag)),
	))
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
	return omitStream(client.handle(ctx,
		APISpec{}.GetTransactionCount,
		QueryWithId(
			query.Id,
			query.Address,
			getOrDefault(BlockTagLatest, query.BlockTag),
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
	rpcCallData := map[string]any{}

	if query.FromBlock != "" {
		rpcCallData["fromBlock"] = query.FromBlock
	}

	if query.ToBlock != "" {
		rpcCallData["toBlock"] = query.ToBlock
	}

	if query.Address != "" {
		rpcCallData["address"] = query.Address
	}

	if len(query.Topics) != 0 {
		rpcCallData["topics"] = query.Topics
	}

	return omitStream(client.handle(ctx,
		APISpec{}.GetLogs,
		QueryWithId(query.Id, rpcCallData),
	))
}
