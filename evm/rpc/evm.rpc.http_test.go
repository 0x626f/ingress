package rpc

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/0x626f/ingress/jsonrpc"
	"github.com/0x626f/ingress/transport"
)

func TestClient_ChainId_Method(t *testing.T) {
	conn := okHTTP(t)
	if _, err := withHTTP(t, conn).ChainId(context.Background()); err != nil {
		t.Fatal(err)
	}
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_chainId" {
		t.Errorf("expected eth_chainId, got %s", req.Method)
	}
	var params []any
	jsonrpc.Unmarshal(req.Params, &params)
	if len(params) != 0 {
		t.Errorf("expected no params, got %v", params)
	}
}

// ============================================================================
// BlockNumber
// ============================================================================

func TestClient_BlockNumber_Method(t *testing.T) {
	conn := &mockConnection{kind: transport.HTTP, response: rpcResp(t, 1, "0x1234")}
	_, err := withHTTP(t, conn).BlockNumber(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_blockNumber" {
		t.Errorf("expected eth_blockNumber, got %s", req.Method)
	}
}

// ============================================================================
// GetBalance
// ============================================================================

func TestClient_GetBalance_DefaultBlockLatest(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetBalance(context.Background(), BalanceQuery{AddressedQuery: AddressedQuery{Address: "0xABC"}})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_getBalance" {
		t.Errorf("expected eth_getBalance, got %s", req.Method)
	}
	var params []string
	jsonrpc.Unmarshal(req.Params, &params)
	if len(params) != 2 || params[0] != "0xABC" || params[1] != BlockTagLatest {
		t.Errorf("expected [0xABC, latest], got %v", params)
	}
}

func TestClient_GetBalance_CustomBlockTag(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetBalance(context.Background(), BalanceQuery{AddressedQuery: AddressedQuery{
		OnBlockQuery: OnBlockQuery{BlockTag: BlockTagEarliest},
		Address:      "0xABC",
	}})
	var params []string
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	if params[1] != BlockTagEarliest {
		t.Errorf("expected 'earliest', got %q", params[1])
	}
}

// ============================================================================
// GetCode
// ============================================================================

func TestClient_GetCode_MethodAndParams(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetCode(context.Background(), CodeQuery{AddressedQuery: AddressedQuery{Address: "0xDEF"}})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_getCode" {
		t.Errorf("expected eth_getCode, got %s", req.Method)
	}
	var params []string
	jsonrpc.Unmarshal(req.Params, &params)
	if len(params) != 2 || params[0] != "0xDEF" || params[1] != BlockTagLatest {
		t.Errorf("expected [0xDEF, latest], got %v", params)
	}
}

// ============================================================================
// GetStorageAt
// ============================================================================

func TestClient_GetStorageAt_PreservesExplicitHexZeroSlot(t *testing.T) {
	conn := okHTTP(t)
	query := GetStorageQuery{AddressedQuery: AddressedQuery{Address: validAddress}, Slot: "0x0"}
	if _, err := withHTTP(t, conn).GetStorageAt(context.Background(), query); err != nil {
		t.Fatal(err)
	}

	var params []string
	if err := jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params); err != nil {
		t.Fatal(err)
	}
	want := []string{validAddress, "0x0", BlockTagLatest}
	if len(params) != len(want) {
		t.Fatalf("expected %v, got %v", want, params)
	}
	for i := range want {
		if params[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, params)
		}
	}
}

func TestClient_GetStorageAt_ConvertsDecimalZeroSlot(t *testing.T) {
	conn := okHTTP(t)
	query := GetStorageQuery{AddressedQuery: AddressedQuery{Address: validAddress}, Slot: "0"}
	if _, err := withHTTP(t, conn).GetStorageAt(context.Background(), query); err != nil {
		t.Fatal(err)
	}

	var params []string
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	if params[1] != "0x0" {
		t.Fatalf("expected decimal zero slot to serialize as 0x0, got %q", params[1])
	}
}

// ============================================================================
// Call
// ============================================================================

func TestClient_Call_MethodAndParams(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).Call(context.Background(), CallQuery{
		OnBlockQuery: OnBlockQuery{BlockTag: BlockTagLatest},
		To:           validAddress,
		Data:         "0xdeadbeef",
	})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_call" {
		t.Errorf("expected eth_call, got %s", req.Method)
	}
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(req.Params, &params)
	if len(params) != 2 {
		t.Fatalf("expected 2 params, got %d", len(params))
	}
	var callObj map[string]string
	jsonrpc.Unmarshal(params[0], &callObj)
	if callObj["to"] != validAddress || callObj["data"] != "0xdeadbeef" {
		t.Errorf("unexpected call object: %v", callObj)
	}
	var blockTag string
	jsonrpc.Unmarshal(params[1], &blockTag)
	if blockTag != BlockTagLatest {
		t.Errorf("expected block tag 'latest', got %q", blockTag)
	}
}

func TestClient_Call_OmitsUnsetOptionalFields(t *testing.T) {
	conn := okHTTP(t)
	if _, err := withHTTP(t, conn).Call(context.Background(), CallQuery{}); err != nil {
		t.Fatal(err)
	}

	var params []jsonrpc.RawMessage
	if err := jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params); err != nil {
		t.Fatal(err)
	}
	if len(params) != 2 {
		t.Fatalf("expected transaction object and compatible default block, got %d params", len(params))
	}
	var callObj map[string]jsonrpc.RawMessage
	if err := jsonrpc.Unmarshal(params[0], &callObj); err != nil {
		t.Fatal(err)
	}
	if len(callObj) != 0 {
		t.Fatalf("expected unset optional call fields to be absent, got %s", params[0])
	}
	var block string
	jsonrpc.Unmarshal(params[1], &block)
	if block != BlockTagLatest {
		t.Fatalf("expected compatible latest block default, got %q", block)
	}
}

func TestClient_Call_ContractCreationOmitsTo(t *testing.T) {
	conn := okHTTP(t)
	if _, err := withHTTP(t, conn).Call(context.Background(), CallQuery{Data: "0x60006000"}); err != nil {
		t.Fatal(err)
	}

	var params []jsonrpc.RawMessage
	if err := jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params); err != nil {
		t.Fatal(err)
	}
	if len(params) != 2 {
		t.Fatalf("expected transaction object and block param, got %d params", len(params))
	}
	var callObj map[string]string
	if err := jsonrpc.Unmarshal(params[0], &callObj); err != nil {
		t.Fatal(err)
	}
	if _, ok := callObj["to"]; ok {
		t.Fatalf("contract creation must omit to: %v", callObj)
	}
	if callObj["data"] != "0x60006000" {
		t.Fatalf("expected creation data to be preserved, got %v", callObj)
	}
}

func TestClient_Call_PreservesZeroAddress(t *testing.T) {
	conn := okHTTP(t)
	if _, err := withHTTP(t, conn).Call(context.Background(), CallQuery{To: zeroAddress}); err != nil {
		t.Fatal(err)
	}

	var params []jsonrpc.RawMessage
	if err := jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params); err != nil {
		t.Fatal(err)
	}
	var callObj map[string]string
	jsonrpc.Unmarshal(params[0], &callObj)
	if callObj["to"] != zeroAddress {
		t.Fatalf("expected zero address to be preserved, got %q", callObj["to"])
	}
}

func TestClient_Call_CustomBlockTag(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).Call(context.Background(), CallQuery{OnBlockQuery: OnBlockQuery{BlockTag: "pending"}, To: "0x0"})
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var tag string
	jsonrpc.Unmarshal(params[1], &tag)
	if tag != "pending" {
		t.Errorf("expected 'pending', got %q", tag)
	}
}

// ============================================================================
// EstimateGas
// ============================================================================

func TestClient_EstimateGas_NonEmptyToIsSerialized(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).EstimateGas(context.Background(), EstimateGasQuery{To: validAddress})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_estimateGas" {
		t.Errorf("expected eth_estimateGas, got %s", req.Method)
	}
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(req.Params, &params)
	var callObj map[string]string
	jsonrpc.Unmarshal(params[0], &callObj)
	if callObj["to"] != validAddress {
		t.Errorf("expected to=%q, got %q", validAddress, callObj["to"])
	}
	for _, optional := range []string{"from", "data", "gas", "gasPrice", "maxFeePerGas", "maxPriorityFeePerGas", "value", "nonce"} {
		if _, ok := callObj[optional]; ok {
			t.Errorf("expected %q to be absent when empty", optional)
		}
	}
}

func TestClient_EstimateGas_ContractCreationOmitsTo(t *testing.T) {
	conn := okHTTP(t)
	query := EstimateGasQuery{From: validAddress, Data: "0x60006000"}
	if _, err := withHTTP(t, conn).EstimateGas(context.Background(), query); err != nil {
		t.Fatal(err)
	}

	var params []jsonrpc.RawMessage
	if err := jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params); err != nil {
		t.Fatal(err)
	}
	if len(params) != 2 {
		t.Fatalf("expected transaction object and compatible default block, got %d params", len(params))
	}
	var callObj map[string]string
	if err := jsonrpc.Unmarshal(params[0], &callObj); err != nil {
		t.Fatal(err)
	}
	if _, ok := callObj["to"]; ok {
		t.Fatalf("contract creation must omit to: %s", params[0])
	}
	if len(callObj) != 2 || callObj["from"] != validAddress || callObj["data"] != "0x60006000" {
		t.Fatalf("unexpected contract creation object: %s", params[0])
	}
}

func TestClient_EstimateGas_OmitsEveryUnsetOptionalField(t *testing.T) {
	conn := okHTTP(t)
	if _, err := withHTTP(t, conn).EstimateGas(context.Background(), EstimateGasQuery{}); err != nil {
		t.Fatal(err)
	}

	var params []jsonrpc.RawMessage
	if err := jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params); err != nil {
		t.Fatal(err)
	}
	if len(params) != 2 || string(params[0]) != "{}" {
		t.Fatalf("expected empty transaction object and compatible default block, got %s", parseReq(t, conn.lastPayload).Params)
	}
}

func TestClient_EstimateGas_AllFields_HexEncoded(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).EstimateGas(context.Background(), EstimateGasQuery{
		To:                   "0xTo",
		From:                 "0xFrom",
		Data:                 "0xData",
		Gas:                  "21000",
		GasPrice:             "1000000000",
		MaxFeePerGas:         "2000000000",
		MaxPriorityFeePerGas: "100000000",
		Value:                "1000000000000000000",
		Nonce:                "5",
	})
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var obj map[string]string
	jsonrpc.Unmarshal(params[0], &obj)

	cases := map[string]string{
		"from":                 "0xFrom",
		"data":                 "0xData",
		"gas":                  "0x5208",
		"gasPrice":             "0x3b9aca00",
		"maxFeePerGas":         "0x77359400",
		"maxPriorityFeePerGas": "0x5f5e100",
		"value":                "0xde0b6b3a7640000",
		"nonce":                "0x5",
	}
	for field, want := range cases {
		if got := obj[field]; got != want {
			t.Errorf("field %q: expected %q, got %q", field, want, got)
		}
	}
}

func TestClient_EstimateGas_PreservesExplicitHexZeroQuantities(t *testing.T) {
	conn := okHTTP(t)
	query := EstimateGasQuery{
		Gas:                  "0x0",
		GasPrice:             "0x0",
		MaxFeePerGas:         "0x0",
		MaxPriorityFeePerGas: "0x0",
		Value:                "0x0",
		Nonce:                "0x0",
	}
	if _, err := withHTTP(t, conn).EstimateGas(context.Background(), query); err != nil {
		t.Fatal(err)
	}

	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var callObj map[string]string
	jsonrpc.Unmarshal(params[0], &callObj)
	for _, field := range []string{"gas", "gasPrice", "maxFeePerGas", "maxPriorityFeePerGas", "value", "nonce"} {
		if callObj[field] != "0x0" {
			t.Errorf("expected %s=0x0, got %q", field, callObj[field])
		}
	}
}

func TestClient_EstimateGas_PreservesZeroAddresses(t *testing.T) {
	conn := okHTTP(t)
	if _, err := withHTTP(t, conn).EstimateGas(context.Background(), EstimateGasQuery{To: zeroAddress, From: zeroAddress}); err != nil {
		t.Fatal(err)
	}

	var params []jsonrpc.RawMessage
	if err := jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params); err != nil {
		t.Fatal(err)
	}
	var callObj map[string]string
	jsonrpc.Unmarshal(params[0], &callObj)
	if callObj["to"] != zeroAddress || callObj["from"] != zeroAddress {
		t.Fatalf("expected zero addresses to be preserved, got %v", callObj)
	}
}

func TestClient_EstimateGas_DefaultsUnsetBlockAndSerializesExplicitBlock(t *testing.T) {
	conn := okHTTP(t)
	client := withHTTP(t, conn)
	if _, err := client.EstimateGas(context.Background(), EstimateGasQuery{}); err != nil {
		t.Fatal(err)
	}
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	if len(params) != 2 {
		t.Fatalf("expected compatible default block selector, got %s", parseReq(t, conn.lastPayload).Params)
	}
	var tag string
	jsonrpc.Unmarshal(params[1], &tag)
	if tag != BlockTagLatest {
		t.Fatalf("expected latest default block, got %q", tag)
	}

	if _, err := client.EstimateGas(context.Background(), EstimateGasQuery{OnBlockQuery: OnBlockQuery{BlockTag: BlockTagPending}}); err != nil {
		t.Fatal(err)
	}
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	if len(params) != 2 {
		t.Fatalf("expected explicit block selector, got %s", parseReq(t, conn.lastPayload).Params)
	}
	jsonrpc.Unmarshal(params[1], &tag)
	if tag != BlockTagPending {
		t.Fatalf("expected pending block, got %q", tag)
	}
}

// ============================================================================
// SendRawTransaction
// ============================================================================

func TestClient_SendRawTransaction_MethodAndParams(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).SendRawTransaction(context.Background(), TransactionQuery{Signed: "0xSignedTx"})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_sendRawTransaction" {
		t.Errorf("expected eth_sendRawTransaction, got %s", req.Method)
	}
	var params []string
	jsonrpc.Unmarshal(req.Params, &params)
	if len(params) != 1 || params[0] != "0xSignedTx" {
		t.Errorf("expected ['0xSignedTx'], got %v", params)
	}
}

// ============================================================================
// GetTransactionByHash
// ============================================================================

func TestClient_GetTransactionByHash_MethodAndParams(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetTransactionByHash(context.Background(), TransactionQuery{Hash: "0xHash"})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_getTransactionByHash" {
		t.Errorf("expected eth_getTransactionByHash, got %s", req.Method)
	}
	var params []string
	jsonrpc.Unmarshal(req.Params, &params)
	if len(params) != 1 || params[0] != "0xHash" {
		t.Errorf("expected ['0xHash'], got %v", params)
	}
}

// ============================================================================
// GetTransactionReceipt
// ============================================================================

func TestClient_GetTransactionReceipt_MethodAndParams(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetTransactionReceipt(context.Background(), TransactionQuery{Hash: "0xHash"})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_getTransactionReceipt" {
		t.Errorf("expected eth_getTransactionReceipt, got %s", req.Method)
	}
	var params []string
	jsonrpc.Unmarshal(req.Params, &params)
	if len(params) != 1 || params[0] != "0xHash" {
		t.Errorf("expected ['0xHash'], got %v", params)
	}
}

// ============================================================================
// GetTransactionCount
// ============================================================================

func TestClient_GetTransactionCount_MethodAndParams(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetTransactionCount(context.Background(), AddressedQuery{Address: "0xAddr"})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_getTransactionCount" {
		t.Errorf("expected eth_getTransactionCount, got %s", req.Method)
	}
	var params []string
	jsonrpc.Unmarshal(req.Params, &params)
	if len(params) < 2 || params[0] != "0xAddr" || params[1] != BlockTagLatest {
		t.Errorf("expected ['0xAddr', 'latest'], got %v", params)
	}
}

// ============================================================================
// GetBlockByNumber
// ============================================================================

func TestClient_GetBlockByNumber_DefaultsToLatest(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetBlockByNumber(context.Background(), BlockQuery{})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_getBlockByNumber" {
		t.Errorf("expected eth_getBlockByNumber, got %s", req.Method)
	}
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(req.Params, &params)
	var tag string
	jsonrpc.Unmarshal(params[0], &tag)
	if tag != BlockTagLatest {
		t.Errorf("expected 'latest', got %q", tag)
	}
}

func TestClient_GetBlockByNumber_NumberConvertedToHex(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetBlockByNumber(context.Background(), BlockQuery{Number: "1000"})
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var tag string
	jsonrpc.Unmarshal(params[0], &tag)
	if tag != "0x3e8" {
		t.Errorf("expected '0x3e8' (1000), got %q", tag)
	}
}

func TestClient_GetBlockByNumber_PreservesExplicitHexZero(t *testing.T) {
	conn := okHTTP(t)
	if _, err := withHTTP(t, conn).GetBlockByNumber(context.Background(), BlockQuery{Number: "0x0"}); err != nil {
		t.Fatal(err)
	}
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var tag string
	jsonrpc.Unmarshal(params[0], &tag)
	if tag != "0x0" {
		t.Fatalf("expected explicit block number 0x0 to be preserved, got %q", tag)
	}
}

func TestClient_GetBlockByNumber_NumberOverridesBlockTag(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetBlockByNumber(context.Background(), BlockQuery{
		OnBlockQuery: OnBlockQuery{BlockTag: BlockTagLatest},
		Number:       "100",
	})
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var tag string
	jsonrpc.Unmarshal(params[0], &tag)
	if tag != "0x64" {
		t.Errorf("expected Number to override BlockTag, got %q", tag)
	}
}

func TestClient_GetBlockByNumber_BlockTagPropagated(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetBlockByNumber(context.Background(), BlockQuery{OnBlockQuery: OnBlockQuery{BlockTag: BlockTagFinalized}})
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var tag string
	jsonrpc.Unmarshal(params[0], &tag)
	if tag != BlockTagFinalized {
		t.Errorf("expected 'finalized', got %q", tag)
	}
}

func TestClient_GetBlockByNumber_FullTransactions(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetBlockByNumber(context.Background(), BlockQuery{FullTransactions: true})
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	if len(params) < 2 {
		t.Fatal("expected 2 params")
	}
	var full bool
	jsonrpc.Unmarshal(params[1], &full)
	if !full {
		t.Error("expected FullTransactions=true as second param")
	}
}

// ============================================================================
// GetBlockByHash
// ============================================================================

func TestClient_GetBlockByHash_UsesHash(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetBlockByHash(context.Background(), BlockQuery{Hash: "0xBlockHash"})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_getBlockByHash" {
		t.Errorf("expected eth_getBlockByHash, got %s", req.Method)
	}
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(req.Params, &params)
	var hash string
	jsonrpc.Unmarshal(params[0], &hash)
	if hash != "0xBlockHash" {
		t.Errorf("expected hash='0xBlockHash', got %q", hash)
	}
}

func TestClient_GetBlockByHash_MissingHashReturnsLocalError(t *testing.T) {
	conn := okHTTP(t)
	_, err := withHTTP(t, conn).GetBlockByHash(context.Background(), BlockQuery{OnBlockQuery: OnBlockQuery{BlockTag: BlockTagSafe}})
	if err == nil || err.Error() != "eth_getBlockByHash: block hash is required" {
		t.Fatalf("expected clear missing block hash error, got %v", err)
	}
	if conn.callCount != 0 {
		t.Fatalf("invalid request must not reach the transport, got %d calls", conn.callCount)
	}
}

func TestClient_GetBlockByHash_SerializesRequiredFalseBoolean(t *testing.T) {
	conn := okHTTP(t)
	if _, err := withHTTP(t, conn).GetBlockByHash(context.Background(), BlockQuery{Hash: "0xBlockHash"}); err != nil {
		t.Fatal(err)
	}
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	if len(params) != 2 || string(params[1]) != "false" {
		t.Fatalf("required hydrated-transactions flag must remain present as false, got %s", parseReq(t, conn.lastPayload).Params)
	}
}

// ============================================================================
// GetLogs
// ============================================================================

func TestClient_GetLogs_Method(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetLogs(context.Background(), LogsQuery{
		AddressedQuery: AddressedQuery{Address: "0xContract"},
		FromBlock:      "0x0",
		ToBlock:        "0x100",
		Topics:         []string{"0xTopic"},
	})
	req := parseReq(t, conn.lastPayload)
	if req.Method != "eth_getLogs" {
		t.Errorf("expected eth_getLogs, got %s", req.Method)
	}
}

func TestClient_GetLogs_OmitsUnsetOptionalFields(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetLogs(context.Background(), LogsQuery{})
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var filterObj map[string]jsonrpc.RawMessage
	jsonrpc.Unmarshal(params[0], &filterObj)
	if len(filterObj) != 0 {
		t.Fatalf("expected every unset optional filter field to be absent, got %s", params[0])
	}
}

func TestClient_GetLogs_PreservesExplicitHexZeroBlocksAndZeroAddress(t *testing.T) {
	conn := okHTTP(t)
	query := LogsQuery{
		AddressedQuery: AddressedQuery{Address: zeroAddress},
		FromBlock:      "0x0",
		ToBlock:        "0x0",
	}
	if _, err := withHTTP(t, conn).GetLogs(context.Background(), query); err != nil {
		t.Fatal(err)
	}
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var filterObj map[string]string
	if err := jsonrpc.Unmarshal(params[0], &filterObj); err != nil {
		t.Fatal(err)
	}
	if filterObj["fromBlock"] != "0x0" || filterObj["toBlock"] != "0x0" || filterObj["address"] != zeroAddress {
		t.Fatalf("expected explicit zero values to be preserved, got %v", filterObj)
	}
}

func TestClient_GetLogs_AddressAndTopics(t *testing.T) {
	conn := okHTTP(t)
	withHTTP(t, conn).GetLogs(context.Background(), LogsQuery{
		AddressedQuery: AddressedQuery{Address: "0xContract"},
		Topics:         []string{"0xTopic1", "0xTopic2"},
	})
	var params []jsonrpc.RawMessage
	jsonrpc.Unmarshal(parseReq(t, conn.lastPayload).Params, &params)
	var filterObj map[string]jsonrpc.RawMessage
	jsonrpc.Unmarshal(params[0], &filterObj)
	var address string
	jsonrpc.Unmarshal(filterObj["address"], &address)
	if address != "0xContract" {
		t.Errorf("expected address='0xContract', got %q", address)
	}
	var topics []string
	jsonrpc.Unmarshal(filterObj["topics"], &topics)
	if len(topics) != 2 {
		t.Errorf("expected 2 topics, got %d", len(topics))
	}
}

// ============================================================================
// Subscribe / UnSubscribe
// ============================================================================

func TestHTTPMethodsReturnRawResultsAndNodeErrors(t *testing.T) {
	fixtures := append(existingMethodFixtures(t), partAQueryFixtures(t)...)
	for index, fixture := range fixtures {
		if fixture.name == "Subscribe" || fixture.name == "UnSubscribe" {
			continue
		}
		t.Run(fmt.Sprintf("%s/%d", fixture.name, index), func(t *testing.T) { assertHTTPFixture(t, fixture) })
	}
}

func assertHTTPFixture(t *testing.T, fixture methodFixture) {
	t.Helper()
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprintf("node error=%v", fail), func(t *testing.T) {
			client := fixtureHTTPClient(t, func(payload []byte) []byte {
				request := parseReq(t, payload)
				if request.Method != fixture.method {
					t.Errorf("method = %s; want %s", request.Method, fixture.method)
				}
				if fail {
					return rpcErrResp(t, request.ID, -32000, "test failure")
				}
				return []byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"raw":true}}`, request.ID))
			})
			result, err := invokeMethodFixture(t, client, fixture)
			if fail {
				var nodeError *APIError
				if !errors.As(err, &nodeError) || nodeError.Code != -32000 {
					t.Fatalf("node error = %v", err)
				}
			} else if err != nil || string(result) != `{"raw":true}` {
				t.Fatalf("result = %s, %v", result, err)
			}
		})
	}
}

func TestGetBlockReceiptsMethodsReturnResultsAndErrors(t *testing.T) {
	for _, fixture := range GetBlockReceiptsFixtures(t) {
		t.Run(fixture.name, func(t *testing.T) { assertHTTPFixture(t, fixture) })
	}
}

func TestGetBlockTransactionCountByHashMethodsReturnResultsAndErrors(t *testing.T) {
	for _, fixture := range GetBlockTransactionCountByHashFixtures(t) {
		t.Run(fixture.name, func(t *testing.T) { assertHTTPFixture(t, fixture) })
	}
}

func TestNewFilterMethodsReturnResultsAndErrors(t *testing.T) {
	for _, fixture := range NewFilterFixtures(t) {
		t.Run(fixture.name, func(t *testing.T) { assertHTTPFixture(t, fixture) })
	}
}
