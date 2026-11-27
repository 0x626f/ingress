package rpc

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/0x626f/ingress/evm/model"
)

func TestQueriesPreserveV022RequestBytes(t *testing.T) {
	for _, fixture := range existingMethodFixtures(t) {
		t.Run(fixture.name, func(t *testing.T) { assertQueryGolden(t, fixture) })
	}
}

func assertQueryGolden(t *testing.T, fixture methodFixture) {
	t.Helper()
	mock := okHTTP(t)
	var client CoreClient = withHTTP(t, mock)
	var payload func() []byte = func() []byte { return mock.lastPayload }
	if fixture.name == "Subscribe" || fixture.name == "UnSubscribe" {
		ws := okWS(t)
		t.Cleanup(func() { close(ws.events) })
		client = withWS(t, ws)
		payload = func() []byte { return ws.lastPayload }
	}
	if _, err := invokeMethodFixture(t, client, fixture); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":%q,"params":%s}`, fixture.method, fixture.params)
	if got := string(payload()); got != want {
		t.Fatalf("request = %s\nwant      %s", got, want)
	}
}

func partAQueryFixtures(t *testing.T) []methodFixture {
	t.Helper()
	return []methodFixture{
		{"Call", call, CallQuery{From: "0xf", Gas: "21000", GasPrice: "1", MaxFeePerGas: "2", MaxPriorityFeePerGas: "1", MaxFeePerBlobGas: "3", Value: "0", Nonce: "0", Type: "3", AccessList: []model.AccessListEntry{{Address: "0xa", StorageKeys: []string{"0x0"}}}, BlobVersionedHashes: []string{"0xb"}, Input: "0xaa", Data: "0xaa"}, `[{"accessList":[{"address":"0xa","storageKeys":["0x0"]}],"blobVersionedHashes":["0xb"],"data":"0xaa","from":"0xf","gas":"0x5208","gasPrice":"0x1","input":"0xaa","maxFeePerBlobGas":"0x3","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","nonce":"0x0","type":"0x3","value":"0x0"},"latest"]`},
		{"Call", call, CallQuery{StateOverride: map[string]AccountOverride{"0xa": {Balance: "10", Nonce: "0", Code: "0x00", State: map[string]string{}}}}, `[{},"latest",{"0xa":{"balance":"0xa","code":"0x00","nonce":"0x0","state":{}}}]`},
		{"Call", call, CallQuery{BlockOverrides: &BlockOverrides{Number: "16", Time: "32", GasLimit: "21000", FeeRecipient: "0xf", PrevRandao: "0xr", BaseFeePerGas: "1", BlobBaseFee: "2"}}, `[{},"latest",{},{"baseFeePerGas":"0x1","blobBaseFee":"0x2","feeRecipient":"0xf","gasLimit":"0x5208","number":"0x10","prevRandao":"0xr","time":"0x20"}]`},
		{"Call", call, CallQuery{OnBlockQuery: OnBlockQuery{BlockHash: "0xb", RequireCanonical: true}}, `[{},{"blockHash":"0xb","requireCanonical":true}]`},
		{"EstimateGas", estimateGas, EstimateGasQuery{Input: "0xaa", Type: "3", MaxFeePerBlobGas: "3", AccessList: []model.AccessListEntry{}, BlobVersionedHashes: []string{}, StateOverride: map[string]AccountOverride{"0xa": {StateDiff: map[string]string{"0x0": "0x1"}}}}, `[{"accessList":[],"blobVersionedHashes":[],"input":"0xaa","maxFeePerBlobGas":"0x3","type":"0x3"},"latest",{"0xa":{"stateDiff":{"0x0":"0x1"}}}]`},
		{"GetLogs", getLogs, LogsQuery{BlockHash: "0xb", AddressedQuery: AddressedQuery{Address: "0xa"}, Addresses: []string{"0xb"}, TopicFilter: [][]string{nil, {"0xt"}, {"0xx", "0xy"}, nil}}, `[{"address":["0xa","0xb"],"blockHash":"0xb","topics":[null,"0xt",["0xx","0xy"]]}]`},
		{"Subscribe", subscribe, SubscribeQuery{On: SubscriptionLogs, Addresses: []string{"0xa"}, TopicFilter: [][]string{nil, {"0xt"}, nil}}, `["logs",{"address":"0xa","topics":[null,"0xt"]}]`},
		{"Subscribe", subscribe, SubscribeQuery{On: SubscriptionSyncing}, `["syncing"]`},
		{"Subscribe", subscribe, SubscribeQuery{On: SubscriptionNewPendingTransactions, FullTransactions: true}, `["newPendingTransactions",true]`},
	}
}

func TestQueriesEncodeExtendedParameters(t *testing.T) {
	fixtures := partAQueryFixtures(t)
	for index, fixture := range fixtures {
		t.Run(fmt.Sprintf("%s/%d", fixture.name, index), func(t *testing.T) { assertQueryGolden(t, fixture) })
	}
	for _, name := range []string{"GetBalance", "GetCode", "GetStorageAt", "GetTransactionCount", "EstimateGas"} {
		block := OnBlockQuery{BlockHash: "0xb"}
		query := any(AddressedQuery{OnBlockQuery: block, Address: "0xa"})
		params := `["0xa",{"blockHash":"0xb","requireCanonical":false}]`
		switch name {
		case "GetBalance":
			query = BalanceQuery{AddressedQuery: query.(AddressedQuery)}
		case "GetCode":
			query = CodeQuery{AddressedQuery: query.(AddressedQuery)}
		case "GetStorageAt":
			query = GetStorageQuery{AddressedQuery: query.(AddressedQuery), Slot: "0"}
			params = `["0xa","0x0",{"blockHash":"0xb","requireCanonical":false}]`
		case "EstimateGas":
			query = EstimateGasQuery{OnBlockQuery: block}
			params = `[{},{"blockHash":"0xb","requireCanonical":false}]`
		}
		t.Run(name+"/block hash", func(t *testing.T) {
			assertQueryGolden(t, methodFixture{name, "eth_" + lowerFirst(name), query, params})
		})
	}
}

func lowerFirst(value string) string { return strings.ToLower(value[:1]) + value[1:] }

func GetBlockReceiptsFixtures(t *testing.T) []methodFixture {
	t.Helper()
	return []methodFixture{
		{"GetBlockReceipts", getBlockReceipts, BlockQuery{}, `["latest"]`},
		{"GasPrice", gasPrice, nil, `[]`},
		{"MaxPriorityFeePerGas", maxPriorityFeePerGas, nil, `[]`},
		{"BlobBaseFee", blobBaseFee, nil, `[]`},
		{"FeeHistory", feeHistory, FeeHistoryQuery{BlockCount: "10", RewardPercentiles: []float64{0, 50, 100}}, `["0xa","latest",[0,50,100]]`},
		{"NetVersion", netVersion, nil, `[]`},
		{"Syncing", syncing, nil, `[]`},
		{"ClientVersion", clientVersion, nil, `[]`},
	}
}

func TestGetBlockReceiptsQueriesEncodeRequests(t *testing.T) {
	for _, fixture := range GetBlockReceiptsFixtures(t) {
		t.Run(fixture.name, func(t *testing.T) { assertQueryGolden(t, fixture) })
	}
}

func TestFeeAndReceiptQueriesEncodeSelectors(t *testing.T) {
	for _, fixture := range []methodFixture{
		{"GetBlockReceipts", getBlockReceipts, BlockQuery{Hash: "0xb"}, `["0xb"]`},
		{"GetBlockReceipts", getBlockReceipts, BlockQuery{Number: "16"}, `["0x10"]`},
		{"FeeHistory", feeHistory, FeeHistoryQuery{BlockCount: "0x2", NewestBlock: "16"}, `["0x2","0x10",[]]`},
	} {
		t.Run(fixture.name, func(t *testing.T) { assertQueryGolden(t, fixture) })
	}
}

func GetBlockTransactionCountByHashFixtures(t *testing.T) []methodFixture {
	t.Helper()
	return []methodFixture{
		{"GetBlockTransactionCountByHash", getBlockTransactionCountByHash, BlockQuery{Hash: "0xb"}, `["0xb"]`},
		{"GetBlockTransactionCountByNumber", getBlockTransactionCountByNumber, BlockQuery{Number: "16"}, `["0x10"]`},
		{"GetTransactionByBlockHashAndIndex", getTransactionByBlockHashAndIndex, BlockIndexQuery{BlockQuery: BlockQuery{Hash: "0xb"}, Index: "0"}, `["0xb","0x0"]`},
		{"GetTransactionByBlockNumberAndIndex", getTransactionByBlockNumberAndIndex, BlockIndexQuery{BlockQuery: BlockQuery{Number: "16"}, Index: "0"}, `["0x10","0x0"]`},
		{"GetUncleCountByBlockHash", getUncleCountByBlockHash, BlockQuery{Hash: "0xb"}, `["0xb"]`},
		{"GetUncleCountByBlockNumber", getUncleCountByBlockNumber, BlockQuery{Number: "16"}, `["0x10"]`},
		{"GetProof", getProof, ProofQuery{AddressedQuery: AddressedQuery{Address: "0xa"}, StorageKeys: []string{"0x0"}}, `["0xa",["0x0"],"latest"]`},
		{"CreateAccessList", createAccessList, CallQuery{To: "0xa", Input: "0xab", Value: "1"}, `[{"input":"0xab","to":"0xa","value":"0x1"},"latest"]`},
		{"SimulateV1", simulateV1, SimulateV1Query{Payload: json.RawMessage(`{"blockStateCalls":[]}`)}, `[{"blockStateCalls":[]},"latest"]`},
		{"NetListening", netListening, nil, `[]`},
		{"NetPeerCount", netPeerCount, nil, `[]`},
		{"Sha3", sha3, Sha3Query{Data: "0x1234"}, `["0x1234"]`},
	}
}

func TestGetBlockTransactionCountByHashQueriesEncodeRequests(t *testing.T) {
	for _, fixture := range GetBlockTransactionCountByHashFixtures(t) {
		t.Run(fixture.name, func(t *testing.T) { assertQueryGolden(t, fixture) })
	}
}

func TestProofAccessListAndSimulationEncodeBlockHashes(t *testing.T) {
	block := OnBlockQuery{BlockHash: "0xb", RequireCanonical: true}
	for _, fixture := range []methodFixture{
		{"GetProof", getProof, ProofQuery{AddressedQuery: AddressedQuery{OnBlockQuery: block, Address: "0xa"}}, `["0xa",[],{"blockHash":"0xb","requireCanonical":true}]`},
		{"CreateAccessList", createAccessList, CallQuery{OnBlockQuery: block}, `[{},{"blockHash":"0xb","requireCanonical":true}]`},
		{"SimulateV1", simulateV1, SimulateV1Query{OnBlockQuery: block, Payload: json.RawMessage(`{}`)}, `[{},{"blockHash":"0xb","requireCanonical":true}]`},
	} {
		t.Run(fixture.name, func(t *testing.T) { assertQueryGolden(t, fixture) })
	}
}

func NewFilterFixtures(t *testing.T) []methodFixture {
	t.Helper()
	return []methodFixture{
		{"NewFilter", newFilter, LogsQuery{Addresses: []string{"0xa", "0xb"}, TopicFilter: [][]string{nil, {"0xt"}}}, `[{"address":["0xa","0xb"],"topics":[null,"0xt"]}]`},
		{"NewBlockFilter", newBlockFilter, nil, `[]`},
		{"NewPendingTransactionFilter", newPendingTransactionFilter, nil, `[]`},
		{"GetFilterChanges", getFilterChanges, FilterQuery{FilterID: "0x1"}, `["0x1"]`},
		{"GetFilterLogs", getFilterLogs, FilterQuery{FilterID: "0x1"}, `["0x1"]`},
		{"UninstallFilter", uninstallFilter, FilterQuery{FilterID: "0x1"}, `["0x1"]`},
	}
}

func TestNewFilterQueriesEncodeRequests(t *testing.T) {
	for _, fixture := range NewFilterFixtures(t) {
		t.Run(fixture.name, func(t *testing.T) { assertQueryGolden(t, fixture) })
	}
}

func TestExtendedQueriesPreserveEmptyAndWildcardValues(t *testing.T) {
	for _, fixture := range []methodFixture{
		{"Call", call, CallQuery{}, `[{},"latest"]`},
		{"EstimateGas", estimateGas, EstimateGasQuery{}, `[{},"latest"]`},
		{"GetLogs", getLogs, LogsQuery{}, `[{}]`},
		{"GetLogs", getLogs, LogsQuery{TopicFilter: [][]string{nil, nil}}, `[{}]`},
		{"GetLogs", getLogs, LogsQuery{TopicFilter: [][]string{{}, {"0xt"}}}, `[{"topics":[[],"0xt"]}]`},
		{"Subscribe", subscribe, SubscribeQuery{On: SubscriptionNewPendingTransactions}, `["newPendingTransactions"]`},
		{"Call", call, CallQuery{StateOverride: map[string]AccountOverride{}, BlockOverrides: &BlockOverrides{}}, `[{},"latest",{},{}]`},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			assertQueryGolden(t, fixture)
			if fixture.name != "Subscribe" {
				assertHTTPFixture(t, fixture)
			}
		})
	}
}

func TestLegacyEstimateHexAndSubscriptionExtensionsPreserveBytes(t *testing.T) {
	for _, fixture := range []methodFixture{
		{"EstimateGas", estimateGas, EstimateGasQuery{Gas: "0x005208", GasPrice: "0x01", MaxFeePerGas: "0x02", MaxPriorityFeePerGas: "0x01", Nonce: "0x00", Value: "0x00"}, `[{"gas":"0x005208","gasPrice":"0x01","maxFeePerGas":"0x02","maxPriorityFeePerGas":"0x01","nonce":"0x00","value":"0x00"},"latest"]`},
		{"Subscribe", subscribe, SubscribeQuery{On: "nodeExtension", Address: "0xa"}, `["nodeExtension",{"address":"0xa"}]`},
		{"Call", call, CallQuery{AccessList: []model.AccessListEntry{{Address: "0xa"}}}, `[{"accessList":[{"address":"0xa","storageKeys":[]}]},"latest"]`},
	} {
		t.Run(fixture.name, func(t *testing.T) { assertQueryGolden(t, fixture) })
	}
}

func TestFeeHistoryEncodesZeroBlockCount(t *testing.T) {
	assertQueryGolden(t, methodFixture{"FeeHistory", feeHistory, FeeHistoryQuery{BlockCount: "0"}, `["0x0","latest",[]]`})
}
