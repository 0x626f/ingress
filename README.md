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
│   ├── connection.go          # Legacy EVM transport API kept for compatibility
│   ├── sequence_generator.go  # Legacy EVM request ID sequencer
│   ├── model/
│   │   ├── evm.model.types.go           # Shared EVM scalar types and decoding
│   │   ├── evm.model.block.go           # Block response and transaction decoding
│   │   ├── evm.model.transaction.go     # Transaction and access list entries
│   │   ├── evm.model.receipt.go         # Transaction receipts and decoding
│   │   ├── evm.model.proof.go           # Account and storage proofs
│   │   ├── evm.model.access.list.go     # Access list results and decoding
│   │   ├── evm.model.fee.go             # Fee history responses and decoding
│   │   ├── evm.model.sync.go            # Sync status responses and decoding
│   │   └── evm.model.log.go             # Event logs and decoding
│   └── rpc/
│       ├── evm.rpc.types.go             # CoreClient, block tags and subscription types
│       ├── evm.rpc.query.go             # Typed query DTOs and positional parameters
│       ├── evm.rpc.config.go            # ClientConfig and defaults
│       ├── evm.rpc.raw.go               # RawClient and HTTP/WS pools
│       ├── evm.rpc.spec.go              # JSON-RPC builders and response framing
│       ├── evm.rpc.thin.go              # Shared ThinClient transport and stream handling
│       ├── evm.rpc.http.go              # Typed request/response methods
│       ├── evm.rpc.subscription.go      # WebSocket subscriptions and listeners
│       ├── evm.rpc.filter.go           # Stateful filter methods and resource affinity
│       ├── evm.rpc.proxy.go             # In-flight coalescing and proxy hooks
│       ├── evm.rpc.validation.go        # Required fields and query validation
│       ├── evm.rpc.quantity.go          # Hex quantity conversion
│       └── evm.rpc.parse.go             # Raw response parsing
├── solana/
│   ├── model/
│   │   └── core.go            # Solana response DTOs only
│   ├── rpc/
│   │   ├── core.go            # Solana CoreClient interface and query DTOs
│   │   ├── http.go            # HTTP RPC methods
│   │   ├── raw.go             # RawClient and context-aware construction
│   │   ├── spec.go            # Solana JSON-RPC request/response spec helpers
│   │   ├── thin.go            # Shared Solana ThinClient code
│   │   ├── utils.go           # Raw parsing and base58 helpers
│   │   └── ws.go              # WebSocket subscriptions
├── jsonrpc/
│   └── spec.go                # Shared JSON-RPC 2.0 helpers
└── transport/
    ├── connection.go          # Shared HTTP/WS transport and connection manager
    └── sequence_generator.go  # Shared JSON-RPC request ID sequencing
```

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

`evm/rpc.CoreClient` covers common Ethereum JSON-RPC methods:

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

Most EVM methods return `([]byte, error)`. Subscription calls use `evm.Subscription` IDs and raw message channels.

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

Solana RPC tests use public live endpoints by default:

```bash
SOLANA_HTTP_URL=https://api.mainnet-beta.solana.com \
SOLANA_WS_URL=wss://api.mainnet-beta.solana.com \
SOLANA_RPC_TEST_DELAY=1s \
SOLANA_RPC_TEST_RETRY_DELAY=5s \
go test ./solana/rpc
```

The Solana defaults are the same as the URLs above. Increase `SOLANA_RPC_TEST_DELAY` or `SOLANA_RPC_TEST_RETRY_DELAY` when a public endpoint rate-limits the test run. Expensive public calls that still return `429` after retries are skipped.

Some EVM integration tests use live public endpoints and may fail when upstream providers return empty data or are unavailable. Prefer focused package checks for routine development, and use provider-specific endpoints for full integration runs.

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
