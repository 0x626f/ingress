package rpc

import "github.com/0x626f/ingress/jsonrpc"

const (
	chainId                             = "eth_chainId"
	blockNumber                         = "eth_blockNumber"
	getBalance                          = "eth_getBalance"
	getTransactionCount                 = "eth_getTransactionCount"
	getCode                             = "eth_getCode"
	getStorageAt                        = "eth_getStorageAt"
	call                                = "eth_call"
	estimateGas                         = "eth_estimateGas"
	sendRawTransaction                  = "eth_sendRawTransaction"
	getTransactionByHash                = "eth_getTransactionByHash"
	getTransactionReceipt               = "eth_getTransactionReceipt"
	getBlockByNumber                    = "eth_getBlockByNumber"
	getBlockByHash                      = "eth_getBlockByHash"
	getLogs                             = "eth_getLogs"
	subscribe                           = "eth_subscribe"
	unsubscribe                         = "eth_unsubscribe"
	getBlockReceipts                    = "eth_getBlockReceipts"
	gasPrice                            = "eth_gasPrice"
	maxPriorityFeePerGas                = "eth_maxPriorityFeePerGas"
	blobBaseFee                         = "eth_blobBaseFee"
	feeHistory                          = "eth_feeHistory"
	netVersion                          = "net_version"
	syncing                             = "eth_syncing"
	clientVersion                       = "web3_clientVersion"
	getBlockTransactionCountByHash      = "eth_getBlockTransactionCountByHash"
	getBlockTransactionCountByNumber    = "eth_getBlockTransactionCountByNumber"
	getTransactionByBlockHashAndIndex   = "eth_getTransactionByBlockHashAndIndex"
	getTransactionByBlockNumberAndIndex = "eth_getTransactionByBlockNumberAndIndex"
	getUncleCountByBlockHash            = "eth_getUncleCountByBlockHash"
	getUncleCountByBlockNumber          = "eth_getUncleCountByBlockNumber"
	getProof                            = "eth_getProof"
	createAccessList                    = "eth_createAccessList"
	simulateV1                          = "eth_simulateV1"
	netListening                        = "net_listening"
	netPeerCount                        = "net_peerCount"
	sha3                                = "web3_sha3"
	newFilter                           = "eth_newFilter"
	newBlockFilter                      = "eth_newBlockFilter"
	newPendingTransactionFilter         = "eth_newPendingTransactionFilter"
	getFilterChanges                    = "eth_getFilterChanges"
	getFilterLogs                       = "eth_getFilterLogs"
	uninstallFilter                     = "eth_uninstallFilter"
)

// APISpec builds and parses JSON-RPC 2.0 messages for the Ethereum API.
type APISpec struct {
}

// APIError represents a JSON-RPC error object returned by the node.
type APIError = jsonrpc.Error

// BuildQuery serialises a JSON-RPC 2.0 request frame.
func (spec APISpec) BuildQuery(id uint, method string, params []any) ([]byte, error) {
	return jsonrpc.BuildRequest(id, method, params)
}

// ParseResponse deserialises a JSON-RPC 2.0 response frame and returns the
// inner value of the "result" field. JSON strings are returned without their
// quotes; objects, arrays, booleans, and numbers are returned as valid JSON.
// Returns nil without an error when the result field is absent or null.
// Returns an APIError when the response contains an error object.
func (spec APISpec) ParseResponse(response []byte) ([]byte, error) {
	return jsonrpc.ParseResponse(response)
}

// ParseSubscriptionResponse extracts the result payload from an eth_subscribe
// push notification (params.result field).
func (spec APISpec) ParseSubscriptionResponse(request []byte) ([]byte, error) {
	return jsonrpc.ParseSubscriptionResult(request)
}

// MessageId identifies a JSON-RPC message as either a regular response (Id > 0)
// or a subscription push notification (Subscription non-empty).
type MessageId = jsonrpc.MessageID

// ParseMessageId extracts the routing identity from an inbound WebSocket message.
// For ordinary responses it populates Id; for subscription notifications it
// populates Subscription.
func (spec APISpec) ParseMessageId(response []byte) (MessageId, error) {
	return jsonrpc.ParseMessageID(response)
}

// SupportedMethod returns the list of Ethereum JSON-RPC method names that
// this spec handles.
func (spec APISpec) SupportedMethod() []string {
	return []string{
		chainId,
		blockNumber,
		getBalance,
		getTransactionCount,
		getCode,
		call,
		estimateGas,
		sendRawTransaction,
		getTransactionByHash,
		getTransactionReceipt,
		getBlockByNumber,
		getBlockByHash,
		getLogs,
		getStorageAt,
		subscribe,
		unsubscribe,
		getBlockReceipts,
		gasPrice,
		maxPriorityFeePerGas,
		blobBaseFee,
		feeHistory,
		netVersion,
		syncing,
		clientVersion,
		getBlockTransactionCountByHash,
		getBlockTransactionCountByNumber,
		getTransactionByBlockHashAndIndex,
		getTransactionByBlockNumberAndIndex,
		getUncleCountByBlockHash,
		getUncleCountByBlockNumber,
		getProof,
		createAccessList,
		simulateV1,
		netListening,
		netPeerCount,
		sha3,
		newFilter,
		newBlockFilter,
		newPendingTransactionFilter,
		getFilterChanges,
		getFilterLogs,
		uninstallFilter,
	}
}

// ChainId builds an eth_chainId request.
func (spec APISpec) ChainId(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(chainId, params)
}

// BlockNumber builds an eth_blockNumber request.
func (spec APISpec) BlockNumber(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(blockNumber, params)
}

// GetBalance builds an eth_getBalance request.
func (spec APISpec) GetBalance(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getBalance, params)
}

// GetTransactionCount builds an eth_getTransactionCount request.
func (spec APISpec) GetTransactionCount(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getTransactionCount, params)
}

// GetCode builds an eth_getCode request.
func (spec APISpec) GetCode(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getCode, params)
}

// Call builds an eth_call request.
func (spec APISpec) Call(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(call, params)
}

// GetStorageAt builds an eth_getStorageAt request.
func (spec APISpec) GetStorageAt(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getStorageAt, params)
}

// EstimateGas builds an eth_estimateGas request.
func (spec APISpec) EstimateGas(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(estimateGas, params)
}

// SendRawTransaction builds an eth_sendRawTransaction request.
func (spec APISpec) SendRawTransaction(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(sendRawTransaction, params)
}

// GetTransactionByHash builds an eth_getTransactionByHash request.
func (spec APISpec) GetTransactionByHash(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getTransactionByHash, params)
}

// GetTransactionReceipt builds an eth_getTransactionReceipt request.
func (spec APISpec) GetTransactionReceipt(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getTransactionReceipt, params)
}

// GetBlockByNumber builds an eth_getBlockByNumber request.
func (spec APISpec) GetBlockByNumber(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getBlockByNumber, params)
}

// GetBlockByHash builds an eth_getBlockByHash request.
func (spec APISpec) GetBlockByHash(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getBlockByHash, params)
}

// GetLogs builds an eth_getLogs request.
func (spec APISpec) GetLogs(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getLogs, params)
}

// Subscribe builds an eth_subscribe request.
func (spec APISpec) Subscribe(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(subscribe, params)
}

// Unsubscribe builds an eth_unsubscribe request.
func (spec APISpec) Unsubscribe(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(unsubscribe, params)
}

// GetBlockReceipts builds a eth_getBlockReceipts request.
func (spec APISpec) GetBlockReceipts(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getBlockReceipts, params)
}

// GasPrice builds a eth_gasPrice request.
func (spec APISpec) GasPrice(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(gasPrice, params)
}

// MaxPriorityFeePerGas builds a eth_maxPriorityFeePerGas request.
func (spec APISpec) MaxPriorityFeePerGas(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(maxPriorityFeePerGas, params)
}

// BlobBaseFee builds a eth_blobBaseFee request.
func (spec APISpec) BlobBaseFee(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(blobBaseFee, params)
}

// FeeHistory builds a eth_feeHistory request.
func (spec APISpec) FeeHistory(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(feeHistory, params)
}

// NetVersion builds a net_version request.
func (spec APISpec) NetVersion(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(netVersion, params)
}

// Syncing builds a eth_syncing request.
func (spec APISpec) Syncing(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(syncing, params)
}

// ClientVersion builds a web3_clientVersion request.
func (spec APISpec) ClientVersion(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(clientVersion, params)
}

// GetBlockTransactionCountByHash builds a eth_getBlockTransactionCountByHash request.
func (spec APISpec) GetBlockTransactionCountByHash(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getBlockTransactionCountByHash, params)
}

// GetBlockTransactionCountByNumber builds a eth_getBlockTransactionCountByNumber request.
func (spec APISpec) GetBlockTransactionCountByNumber(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getBlockTransactionCountByNumber, params)
}

// GetTransactionByBlockHashAndIndex builds a eth_getTransactionByBlockHashAndIndex request.
func (spec APISpec) GetTransactionByBlockHashAndIndex(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getTransactionByBlockHashAndIndex, params)
}

// GetTransactionByBlockNumberAndIndex builds a eth_getTransactionByBlockNumberAndIndex request.
func (spec APISpec) GetTransactionByBlockNumberAndIndex(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getTransactionByBlockNumberAndIndex, params)
}

// GetUncleCountByBlockHash builds a eth_getUncleCountByBlockHash request.
func (spec APISpec) GetUncleCountByBlockHash(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getUncleCountByBlockHash, params)
}

// GetUncleCountByBlockNumber builds a eth_getUncleCountByBlockNumber request.
func (spec APISpec) GetUncleCountByBlockNumber(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getUncleCountByBlockNumber, params)
}

// GetProof builds a eth_getProof request.
func (spec APISpec) GetProof(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getProof, params)
}

// CreateAccessList builds a eth_createAccessList request.
func (spec APISpec) CreateAccessList(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(createAccessList, params)
}

// SimulateV1 builds a eth_simulateV1 request.
func (spec APISpec) SimulateV1(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(simulateV1, params)
}

// NetListening builds a net_listening request.
func (spec APISpec) NetListening(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(netListening, params)
}

// NetPeerCount builds a net_peerCount request.
func (spec APISpec) NetPeerCount(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(netPeerCount, params)
}

// Sha3 builds a web3_sha3 request.
func (spec APISpec) Sha3(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(sha3, params)
}

// NewFilter builds a eth_newFilter request.
func (spec APISpec) NewFilter(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(newFilter, params)
}

// NewBlockFilter builds a eth_newBlockFilter request.
func (spec APISpec) NewBlockFilter(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(newBlockFilter, params)
}

// NewPendingTransactionFilter builds a eth_newPendingTransactionFilter request.
func (spec APISpec) NewPendingTransactionFilter(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(newPendingTransactionFilter, params)
}

// GetFilterChanges builds a eth_getFilterChanges request.
func (spec APISpec) GetFilterChanges(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getFilterChanges, params)
}

// GetFilterLogs builds a eth_getFilterLogs request.
func (spec APISpec) GetFilterLogs(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(getFilterLogs, params)
}

// UninstallFilter builds a eth_uninstallFilter request.
func (spec APISpec) UninstallFilter(params *QueryParams) ([]byte, error) {
	return spec.buildMethodCall(uninstallFilter, params)
}

func (spec APISpec) buildMethodCall(method string, params *QueryParams) ([]byte, error) {
	if params == nil {
		params = DefaultQueryParams()
	}
	params.Adjust()
	return spec.BuildQuery(params.Id, method, params.Params)
}
