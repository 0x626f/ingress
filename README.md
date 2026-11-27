<div align="center">
    <pre style="background: none;">
 █████ ██████   █████   █████████  ███████████   ██████████  █████████   █████████ 
░░███ ░░██████ ░░███   ███░░░░░███░░███░░░░░███ ░░███░░░░░█ ███░░░░░███ ███░░░░░███
 ░███  ░███░███ ░███  ███     ░░░  ░███    ░███  ░███  █ ░ ░███    ░░░ ░███    ░░░ 
 ░███  ░███░░███░███ ░███          ░██████████   ░██████   ░░█████████ ░░█████████ 
 ░███  ░███ ░░██████ ░███    █████ ░███░░░░░███  ░███░░█    ░░░░░░░░███ ░░░░░░░░███
 ░███  ░███  ░░█████ ░░███  ░░███  ░███    ░███  ░███ ░   █ ███    ░███ ███    ░███
 █████ █████  ░░█████ ░░█████████  █████   █████ ██████████░░█████████ ░░█████████ 
░░░░░ ░░░░░    ░░░░░   ░░░░░░░░░  ░░░░░   ░░░░░ ░░░░░░░░░░  ░░░░░░░░░   ░░░░░░░░░  
    </pre>
</div>

<div align="center">
    <h3>Ingress - Multi chain light RPC</h3>
</div>

`ingress` is a Go library for JSON-RPC connectivity to EVM-compatible chains and Solana. It provides thin clients, HTTP/WebSocket connection pooling, shared transport primitives, and typed response DTOs while keeping decoding decisions at the application boundary.

## Design

- **Thin RPC clients**: most RPC methods return raw result bytes so callers can choose their own decoding strategy.
- **HTTP and WebSocket transports**: endpoint URLs are split into transport-specific connection pools and exposed through `HTTP()` and `WS()` clients.
- **Shared connection layer**: EVM and Solana clients use the top-level `transport` package for connection managers, request ID sequencing, timeouts, and keep-alive mechanics.
- **Typed DTO packages**: `evm/model` and `solana/model` describe response shapes. Solana models are DTO-only; application code unmarshals into them.
- **Subscription support**: EVM supports `eth_subscribe`; Solana supports the standard WebSocket subscription methods.

## Package Layout

```text
github.com/0x626f/ingress
├── evm/
│   ├── model/
│   │   ├── evm.model.access.list.go  # List response types and decoding
│   │   ├── evm.model.block.go  # Block response types and decoding
│   │   ├── evm.model.fee.go  # Fee response types and decoding
│   │   ├── evm.model.log.go  # Log response types and decoding
│   │   ├── evm.model.proof.go  # Proof response types and decoding
│   │   ├── evm.model.receipt.go  # Receipt response types and decoding
│   │   ├── evm.model.sync.go  # Sync response types and decoding
│   │   ├── evm.model.transaction.go  # Transaction response types and decoding
│   │   └── evm.model.types.go  # Shared contracts, scalar types and constants
│   ├── rpc/
│   │   ├── evm.rpc.batch.go  # Typed batches and response ordering
│   │   ├── evm.rpc.config.go  # Configuration contracts
│   │   ├── evm.rpc.filter.go  # Stateful filters and resource affinity
│   │   ├── evm.rpc.http.go  # HTTP RPC operations
│   │   ├── evm.rpc.parse.go  # Raw result parsing
│   │   ├── evm.rpc.proxy.go  # Request coalescing and proxy hooks
│   │   ├── evm.rpc.quantity.go  # Hex quantity conversion
│   │   ├── evm.rpc.query.go  # Query types and serialization
│   │   ├── evm.rpc.raw.go  # Client construction and transport pools
│   │   ├── evm.rpc.spec.go  # JSON-RPC request and response framing
│   │   ├── evm.rpc.subscription.go  # Subscription methods and event types
│   │   ├── evm.rpc.thin.go  # Shared request and stream handling
│   │   ├── evm.rpc.types.go  # Shared contracts, scalar types and constants
│   │   └── evm.rpc.validation.go  # Boundary validation
│   ├── evm.config.go  # Configuration contracts
│   ├── evm.connection.go  # Base connection and transport construction
│   ├── evm.http.go  # HTTP RPC operations
│   ├── evm.pool.go  # Connection pooling and failover
│   ├── evm.sequence.go  # Concurrent request ID sequencing
│   ├── evm.types.go  # Shared contracts, scalar types and constants
│   └── evm.ws.go  # WebSocket transport and lifecycle
├── jsonrpc/
│   ├── jsonrpc.encoding.go  # Binary and JSON encoding
│   ├── jsonrpc.parse.go  # Raw result parsing
│   └── jsonrpc.spec.go  # JSON-RPC request and response framing
├── solana/
│   ├── model/
│   │   ├── solana.model.account.go  # Account response types and decoding
│   │   ├── solana.model.block.go  # Block response types and decoding
│   │   ├── solana.model.cluster.go  # Cluster response types and decoding
│   │   ├── solana.model.epoch.go  # Epoch response types and decoding
│   │   ├── solana.model.fee.go  # Fee response types and decoding
│   │   ├── solana.model.inflation.go  # Inflation response types and decoding
│   │   ├── solana.model.subscription.go  # Subscription methods and event types
│   │   ├── solana.model.supply.go  # Supply response types and decoding
│   │   ├── solana.model.token.go  # Token response types and decoding
│   │   ├── solana.model.transaction.go  # Transaction response types and decoding
│   │   ├── solana.model.types.go  # Shared contracts, scalar types and constants
│   │   └── solana.model.vote.go  # Vote response types and decoding
│   └── rpc/
│       ├── solana.rpc.config.go  # Configuration contracts
│       ├── solana.rpc.encoding.go  # Binary and JSON encoding
│       ├── solana.rpc.http.go  # HTTP RPC operations
│       ├── solana.rpc.parse.go  # Raw result parsing
│       ├── solana.rpc.proxy.go  # Request coalescing and proxy hooks
│       ├── solana.rpc.query.go  # Query types and serialization
│       ├── solana.rpc.raw.go  # Client construction and transport pools
│       ├── solana.rpc.spec.go  # JSON-RPC request and response framing
│       ├── solana.rpc.subscription.go  # Subscription methods and event types
│       ├── solana.rpc.thin.go  # Shared request and stream handling
│       ├── solana.rpc.types.go  # Shared contracts, scalar types and constants
│       └── solana.rpc.validation.go  # Boundary validation
├── transport/
│   ├── transport.config.go  # Configuration contracts
│   ├── transport.connection.go  # Base connection and transport construction
│   ├── transport.http.go  # HTTP RPC operations
│   ├── transport.pool.go  # Connection pooling and failover
│   ├── transport.sequence.go  # Concurrent request ID sequencing
│   ├── transport.types.go  # Shared contracts, scalar types and constants
│   └── transport.ws.go  # WebSocket transport and lifecycle
└── ingress.platform.go  # Platform configuration and setup
```

Tests mirror their production filenames. Shared harnesses live in `*.fixtures_test.go`;
live RPC suites use `*.integration_test.go` and require the documented integration
environment variables.

## Installation

```bash
go get github.com/0x626f/ingress
```

Requires Go 1.24+. Dependencies are intentionally small: `gobwas/ws` for WebSocket transport and `github.com/mr-tron/base58` for Solana base58 utilities.

## EVM Quick Start

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/0x626f/ingress"
	"github.com/0x626f/ingress/evm/model"
	"github.com/0x626f/ingress/evm/rpc"
)

func main() {
	if err := ingress.SetupEVM(&ingress.EVMPlatformConfig{
		ClientConfig: rpc.ClientConfig{
			Resources: []string{
				"https://eth-mainnet.example.com",
				"wss://eth-mainnet.example.com/ws",
			},
			RequestTimeout: 10 * time.Second,
		},
		RPCProxyEnabled:  true,
		RPCInflightCache: true,
	}); err != nil {
		panic(err)
	}

	http := ingress.EVM.HTTP()

	chainID, err := http.ChainId(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println("chain:", model.DecodeHex(chainID))

	blockRaw, err := http.GetBlockByNumber(context.Background(), rpc.BlockQuery{
		FullTransactions: true,
	})
	if err != nil {
		panic(err)
	}
	block, err := model.DecodeBlock(blockRaw)
	if err != nil {
		panic(err)
	}
	txs, err := block.TxObjects()
	if err != nil {
		panic(err)
	}
	fmt.Println("transactions:", len(txs))
}
```

## Solana Quick Start

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/0x626f/ingress"
	"github.com/0x626f/ingress/solana/model"
	"github.com/0x626f/ingress/solana/rpc"
)

func main() {
	if err := ingress.SetupSolana(&ingress.SolanaPlatformConfig{
		ClientConfig: rpc.ClientConfig{
			Resources: []string{
				"https://api.mainnet-beta.solana.com",
				"wss://api.mainnet-beta.solana.com",
			},
			RequestTimeout: 10 * time.Second,
		},
		RPCProxyEnabled:  true,
		RPCInflightCache: true,
	}); err != nil {
		panic(err)
	}

	http := ingress.Solana.HTTP()

	epochRaw, err := http.GetEpochInfo(context.Background(), rpc.GetEpochInfoQuery{
		Commitment: model.FinalizedCommitment,
	})
	if err != nil {
		panic(err)
	}

	var epoch model.EpochInfo
	if err := json.Unmarshal(epochRaw, &epoch); err != nil {
		panic(err)
	}
	fmt.Println("epoch:", epoch.Epoch)

	blockhashRaw, err := http.GetLatestBlockhash(context.Background(), rpc.GetLatestBlockhashQuery{
		Commitment: model.FinalizedCommitment,
	})
	if err != nil {
		panic(err)
	}

	var blockhash model.LatestBlockhash
	if err := json.Unmarshal(blockhashRaw, &blockhash); err != nil {
		panic(err)
	}
	fmt.Println("blockhash:", blockhash.Value.Blockhash)
}
```

## Configuration

For application-level setup, use the root `ingress` package. It stores configured
platforms in `ingress.EVM` and `ingress.Solana`, and exposes `HTTP()`, `WS()`,
and `RawClient()` accessors.

```go
import (
	"context"
	"time"

	"github.com/0x626f/ingress"
	evmrpc "github.com/0x626f/ingress/evm/rpc"
)

err := ingress.SetupEVM(&ingress.EVMPlatformConfig{
	ClientConfig: evmrpc.ClientConfig{
		Resources: []string{"https://...", "wss://..."},
		RequestTimeout: 5 * time.Second,
	},
	RPCProxyEnabled:    true,
	RPCInflightCache:   true,
	RPCContextFactory:  func() context.Context { return context.Background() },
	RPCPreprocessHook:  nil,
	RPCPostProcessHook: nil,
})
```

```go
import (
	"context"
	"time"

	"github.com/0x626f/ingress"
	solanarpc "github.com/0x626f/ingress/solana/rpc"
)

err := ingress.SetupSolana(&ingress.SolanaPlatformConfig{
	ClientConfig: solanarpc.ClientConfig{
		Resources: []string{"https://...", "wss://..."},
		RequestTimeout: 5 * time.Second,
	},
	RPCProxyEnabled:    true,
	RPCInflightCache:   true,
	RPCContextFactory:  func() context.Context { return context.Background() },
	RPCPreprocessHook:  nil,
	RPCPostProcessHook: nil,
})
```

The platform config embeds the underlying RPC `ClientConfig`. Both EVM and
Solana RPC packages expose the same core client fields:

```go
rpc.NewRawClient(&rpc.ClientConfig{
	// Endpoint URLs. Mix http/https and ws/wss; each is routed to the right pool.
	Resources: []string{"https://...", "wss://..."},

	// Return an error for invalid or unsupported resource URLs.
	ErrorOnInvalidResource: true,

	// Per-request deadline. Zero means no deadline.
	RequestTimeout: 5 * time.Second,

	// WebSocket keep-alive interval. Zero uses the default behavior.
	KeepAlivePeriod: 30 * time.Second,

	// Buffer depth for subscription event channels.
	SubscriptionStreamSize: 64,
})
```

Solana also provides `NewRawClientWithContext(ctx, config)` so subscriptions can be tied to an application context.

## EVM RPC Surface

`evm/rpc.CoreClient` supports the following typed Ethereum JSON-RPC methods:

| Go method | JSON-RPC method |
| --- | --- |
| `ChainId()` | `eth_chainId` |
| `BlockNumber()` | `eth_blockNumber` |
| `GetBalance(BalanceQuery)` | `eth_getBalance` |
| `GetCode(CodeQuery)` | `eth_getCode` |
| `GetStorageAt(GetStorageQuery)` | `eth_getStorageAt` |
| `Call(CallQuery)` | `eth_call` |
| `EstimateGas(EstimateGasQuery)` | `eth_estimateGas` |
| `SendRawTransaction(TransactionQuery)` | `eth_sendRawTransaction` |
| `GetTransactionByHash(TransactionQuery)` | `eth_getTransactionByHash` |
| `GetTransactionReceipt(TransactionQuery)` | `eth_getTransactionReceipt` |
| `GetTransactionCount(AddressedQuery)` | `eth_getTransactionCount` |
| `GetBlockByNumber(BlockQuery)` | `eth_getBlockByNumber` |
| `GetBlockByHash(BlockQuery)` | `eth_getBlockByHash` |
| `GetLogs(LogsQuery)` | `eth_getLogs` |
| `GetBlockReceipts(BlockQuery)` | `eth_getBlockReceipts` |
| `GasPrice()` | `eth_gasPrice` |
| `MaxPriorityFeePerGas()` | `eth_maxPriorityFeePerGas` |
| `BlobBaseFee()` | `eth_blobBaseFee` |
| `FeeHistory(FeeHistoryQuery)` | `eth_feeHistory` |
| `NetVersion()` | `net_version` |
| `Syncing()` | `eth_syncing` |
| `ClientVersion()` | `web3_clientVersion` |
| `GetBlockTransactionCountByHash(BlockQuery)` | `eth_getBlockTransactionCountByHash` |
| `GetBlockTransactionCountByNumber(BlockQuery)` | `eth_getBlockTransactionCountByNumber` |
| `GetTransactionByBlockHashAndIndex(BlockIndexQuery)` | `eth_getTransactionByBlockHashAndIndex` |
| `GetTransactionByBlockNumberAndIndex(BlockIndexQuery)` | `eth_getTransactionByBlockNumberAndIndex` |
| `GetUncleCountByBlockHash(BlockQuery)` | `eth_getUncleCountByBlockHash` |
| `GetUncleCountByBlockNumber(BlockQuery)` | `eth_getUncleCountByBlockNumber` |
| `GetProof(ProofQuery)` | `eth_getProof` |
| `CreateAccessList(CallQuery)` | `eth_createAccessList` |
| `SimulateV1(SimulateV1Query)` | `eth_simulateV1` |
| `NetListening()` | `net_listening` |
| `NetPeerCount()` | `net_peerCount` |
| `Sha3(Sha3Query)` | `web3_sha3` |
| `NewFilter(LogsQuery)` | `eth_newFilter` |
| `NewBlockFilter()` | `eth_newBlockFilter` |
| `NewPendingTransactionFilter()` | `eth_newPendingTransactionFilter` |
| `GetFilterChanges(FilterQuery)` | `eth_getFilterChanges` |
| `GetFilterLogs(FilterQuery)` | `eth_getFilterLogs` |
| `UninstallFilter(FilterQuery)` | `eth_uninstallFilter` |
| `Batch([]BatchCall)` | HTTP JSON-RPC batch array |
| `Subscribe(SubscribeQuery)` | `eth_subscribe` |
| `UnSubscribe(UnSubscribeQuery)` | `eth_unsubscribe` |

Queries support EIP-1898 block-hash selectors, transaction access lists and blob
fee fields, state overrides, and `eth_call` block overrides. Decimal transaction
quantities are normalized to hex. Logs support block hashes, multiple addresses,
and positional wildcard/OR topics. Conflicting selectors and overrides fail before
I/O. `newPendingTransactions` accepts `FullTransactions`, a widely supported node
extension; `syncing` subscriptions use no extra parameters.

Filters retain their creating connection across pool failover and across `HTTP()`
accessors on the same raw client. Unknown IDs use the default connection. Uninstall
and node “filter not found” errors remove affinity; node errors remain unchanged.

Most EVM methods return `([]byte, error)`. Subscription calls return
`transport.Subscription` IDs and raw message channels. There is no generic EVM
raw-call escape hatch. The [Ethereum JSON-RPC reference](https://ethereum.org/en/developers/docs/apis/json-rpc/)
and [Geth object reference](https://geth.ethereum.org/docs/interacting-with-geth/rpc/objects)
describe the protocol and call/override shapes.

`BatchCall.Method` is a supported wire name and `Query` is its query struct value.
Parameterless methods accept nil or `IdentifiedQuery`. The whole batch is validated
before I/O. Replies return in input order; node errors and missing IDs populate
individual `BatchResult.Err` fields. Transport failures and non-array replies fail
the batch. Empty input returns an empty result without sending a request.
Subscriptions, unsubscription, and filter-creating calls are refused in batches.
Filter-ID calls retain their node affinity, splitting into per-connection batches
when necessary. `ProxyClient.Batch` coalesces duplicate elements and concurrent
single calls when `InflightCache` is enabled. Hooks run per input element, using
the same Go method names as single-call hooks (for example `GetBalance`). A failed
preprocess hook skips that element and its postprocess hook.

```go
results, err := raw.HTTP().Batch(ctx, []rpc.BatchCall{
    {Method: "eth_chainId"},
    {Method: "eth_getBalance", Query: rpc.BalanceQuery{
        AddressedQuery: rpc.AddressedQuery{Address: address},
    }},
})
```

The following methods are intentionally unsupported:

| JSON-RPC methods | Reason |
| --- | --- |
| `eth_accounts`, `eth_sign`, `eth_signTransaction`, `eth_sendTransaction`, `eth_coinbase` | Node-managed accounts or keys |
| `eth_mining`, `eth_hashrate`, `eth_protocolVersion` | Obsolete mining or protocol API |
| `debug_*`, `trace_*`, `txpool_*` | Non-standard node-specific namespaces |

## Solana RPC Surface

`solana/rpc.CoreClient` includes account, token, block, epoch, validator, inflation, transaction, and subscription methods. Most methods accept typed query structs and return `model.RawResult`, which can be unmarshaled into `solana/model` DTOs or application-specific structs.

Examples of covered RPC methods:

```text
getAccountInfo, getBalance, getMultipleAccounts, getProgramAccounts
getTokenAccountBalance, getTokenAccountsByOwner, getTokenSupply
getLatestBlockhash, getSignaturesForAddress, getSignatureStatuses
getTransaction, getTransactionCount, simulateTransaction, sendTransaction
getBlock, getBlocks, getBlockHeight, getBlockProduction, getBlockTime
getEpochInfo, getEpochSchedule, getLeaderSchedule, getSlot, getSlotLeaders
getClusterNodes, getVoteAccounts, getInflationRate, getSupply
accountSubscribe, blockSubscribe, logsSubscribe, programSubscribe
rootSubscribe, signatureSubscribe, slotSubscribe, slotsUpdatesSubscribe, voteSubscribe
```

Some Solana convenience methods return parsed values directly:

- `GetSlot(GetSlotQuery)` returns `model.Slot`.
- `GetSlotLeaders(GetSlotLeadersQuery)` returns `model.SlotLeaders`.
- `GetConfirmedSlots(GetConfirmedSlotsQuery)` returns `model.ConfirmedSlots`.
- `SimulateTransaction(SimulateTransactionQuery)` returns only an error.
- `SubscribeSlot()` returns a channel of slot events.

Solana query structs expose configurable request properties directly in one object:

```go
balanceRaw, err := http.GetBalance(context.Background(), rpc.GetBalanceQuery{
	Pubkey:         "11111111111111111111111111111111",
	Commitment:     model.ConfirmedCommitment,
	MinContextSlot: 123,
})
```

## Models and Decoding

EVM keeps small model-side helpers because the EVM client strips quoted scalar values from JSON-RPC results:

```go
hex := model.DecodeHex(raw)
block, err := model.DecodeBlock(raw)
tx, err := model.DecodeTransaction(raw)
receipt, err := model.DecodeReceipt(raw)
logs, err := model.DecodeLogs(raw)
```

Solana `model` is DTO-only. Decode in application code:

```go
var balance model.Balance
err := json.Unmarshal(raw, &balance)
```

Use `json.RawMessage` fields when Solana response shape depends on encoding, transaction version, or parsed instruction configuration.

## Utility Helpers

Both RPC packages include small developer utilities for application-side parsing:

```go
value, err := rpc.ParseRawValue[model.Balance](raw)
number, err := rpc.ParseRawNumber[uint64](raw)
text, err := rpc.ParseRawString(raw)
ok, err := rpc.ParseRawBool(raw)
```

EVM also exposes hex quantity helpers for request values:

```go
gas := rpc.ToHexQuantity(21000)
value := rpc.DecimalStringToHexQuantity("1000000000000000000")
```

Solana exposes base58 helpers backed by `github.com/mr-tron/base58`:

```go
encoded := rpc.EncodeBase58(pubkeyBytes)
decoded, err := rpc.DecodeBase58(encoded)
tuple := rpc.NewBase58EncodedValue(pubkeyBytes) // ["...", "base58"]
```

## WebSocket Subscriptions

EVM:

```go
ws := raw.WS()

id, stream, err := ws.Subscribe(rpc.SubscribeQuery{On: rpc.SubscriptionNewHeads})
if err != nil {
	panic(err)
}
defer ws.UnSubscribe(rpc.UnSubscribeQuery{Subscription: id})

for msg := range stream {
	fmt.Println(string(msg))
}
```

Solana:

```go
ws := raw.WS()

sub, err := ws.LogsSubscribe(context.Background(), rpc.LogsSubscribeQuery{
	Filter: rpc.LogsSubscribeFilter{Kind: rpc.LogsSubscribeAll},
})
if err != nil {
	panic(err)
}
defer sub.Unsubscribe()

for event := range sub.Events {
	if event.Error != nil {
		panic(event.Error)
	}
	fmt.Println(string(event.Data))
}
```

## Development

```bash
go build ./...
go fmt ./...
go vet ./...
```

Focused package checks:

```bash
go test ./evm ./evm/rpc ./evm/model ./jsonrpc
go test ./solana/model ./solana/rpc
```

Unit tests run offline. Solana live tests require `INGRESS_SOLANA_INTEGRATION=1`:

```bash
INGRESS_SOLANA_INTEGRATION=1 \
SOLANA_HTTP_URL=https://api.mainnet-beta.solana.com \
SOLANA_WS_URL=wss://api.mainnet-beta.solana.com \
SOLANA_RPC_TEST_DELAY=1s \
SOLANA_RPC_TEST_RETRY_DELAY=5s \
go test ./solana/rpc
```

The Solana defaults are the same as the URLs above. Increase `SOLANA_RPC_TEST_DELAY` or `SOLANA_RPC_TEST_RETRY_DELAY` when a public endpoint rate-limits the test run. Expensive public calls that still return `429` after retries are skipped.

EVM live tests require `INGRESS_EVM_INTEGRATION=1`:

```bash
INGRESS_EVM_INTEGRATION=1 CHAINS_ENABLED=1 go test ./evm/rpc -run TestIntegration -v
```

`CHAINS_ENABLED` remains a comma-separated chain-ID list. Each chain still accepts
`<PREFIX>_HTTP_URL`, `_WS_URL`, `_ADDRESS`, `_CONTRACT`, `_TX_HASH`, and `_BLOCK_HASH`
overrides. Without the integration variables, live tests skip. Unsupported new
methods skip individually with the chain and method name.

## Status

- EVM HTTP and WebSocket JSON-RPC client: implemented.
- EVM model DTOs and helper decoders: implemented.
- Solana HTTP JSON-RPC client: implemented.
- Solana WebSocket subscriptions: implemented.
- Solana model DTOs: implemented.
- Shared top-level transport package: implemented.
- Solana base58 utilities: implemented.
- Well-known address registry, ABI helpers, and Multicall support: not currently present in this repository.

## v0.3.0 migration (proposed)

Adding methods to `evm/rpc.CoreClient` breaks external implementers. Update test
fakes and adapters (including Operator’s `pkg/surfer` fakes) with these methods:

- `GetBlockReceipts`
- `GasPrice`
- `MaxPriorityFeePerGas`
- `BlobBaseFee`
- `FeeHistory`
- `NetVersion`
- `Syncing`
- `ClientVersion`
- `GetBlockTransactionCountByHash`
- `GetBlockTransactionCountByNumber`
- `GetTransactionByBlockHashAndIndex`
- `GetTransactionByBlockNumberAndIndex`
- `GetUncleCountByBlockHash`
- `GetUncleCountByBlockNumber`
- `GetProof`
- `CreateAccessList`
- `SimulateV1`
- `NetListening`
- `NetPeerCount`
- `Sha3`
- `NewFilter`
- `NewBlockFilter`
- `NewPendingTransactionFilter`
- `GetFilterChanges`
- `GetFilterLogs`
- `UninstallFilter`
- `Batch`

Existing method signatures and import paths are unchanged. Query fields are
additive, and v0.2.2 request encodings are pinned by compatibility goldens.
File renames only organize source; consumers keep the same imports.

The proposed release is **v0.3.0**. Its changelog covers complete call/estimate
objects and overrides, EIP-1898 selectors, EIP-234 and positional log filters,
subscription extensions, the new methods listed above, stateful filter routing,
HTTP batches with per-element proxy coalescing, response DTOs, and offline test
coverage. No tag or release is published by this change.
