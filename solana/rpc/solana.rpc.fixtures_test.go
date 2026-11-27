package rpc

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0x626f/ingress/jsonrpc"
	"github.com/0x626f/ingress/solana/model"
)

const (
	defaultPublicHTTPURL       = "https://api.mainnet-beta.solana.com"
	defaultPublicWSURL         = "wss://api.mainnet-beta.solana.com"
	defaultPublicRPCDelay      = time.Second
	defaultPublicRPCRetryDelay = 5 * time.Second
	defaultPublicRPCRetries    = 3

	systemProgramID = "11111111111111111111111111111111"
	wrappedSOLMint  = "So11111111111111111111111111111111111111112"
)

var publicRPCTestThrottle = struct {
	sync.Mutex
	last time.Time
}{}

func publicHTTPURL() string {
	if value := os.Getenv("SOLANA_HTTP_URL"); value != "" {
		return value
	}
	return defaultPublicHTTPURL
}

func publicWSURL() string {
	if value := os.Getenv("SOLANA_WS_URL"); value != "" {
		return value
	}
	return defaultPublicWSURL
}

func publicRPCDelay() time.Duration {
	if value := os.Getenv("SOLANA_RPC_TEST_DELAY"); value != "" {
		delay, err := time.ParseDuration(value)
		if err == nil {
			return delay
		}
	}
	return defaultPublicRPCDelay
}

func publicRPCRetryDelay() time.Duration {
	if value := os.Getenv("SOLANA_RPC_TEST_RETRY_DELAY"); value != "" {
		delay, err := time.ParseDuration(value)
		if err == nil {
			return delay
		}
	}
	return defaultPublicRPCRetryDelay
}

func isPublicRPCRateLimit(err error) bool {
	return err != nil && strings.Contains(err.Error(), "429")
}

func retryPublicRPCCall[T any](t *testing.T, name string, call func() (T, error)) (T, error) {
	t.Helper()

	var result T
	var err error
	for attempt := 1; attempt <= defaultPublicRPCRetries; attempt++ {
		throttlePublicRPC(t)
		result, err = call()
		if !isPublicRPCRateLimit(err) {
			return result, err
		}
		if attempt < defaultPublicRPCRetries {
			time.Sleep(publicRPCRetryDelay())
		}
	}

	t.Skipf("%s rate limited by public RPC endpoint after retries: %v", name, err)
	return result, err
}

func throttlePublicRPC(t *testing.T) {
	t.Helper()
	delay := publicRPCDelay()
	if delay <= 0 {
		return
	}

	publicRPCTestThrottle.Lock()
	defer publicRPCTestThrottle.Unlock()

	now := time.Now()
	if wait := publicRPCTestThrottle.last.Sub(now); wait > 0 {
		time.Sleep(wait)
	}
	publicRPCTestThrottle.last = time.Now().Add(delay)
}

func newPublicHTTPClient(t *testing.T) *Client {
	t.Helper()
	if os.Getenv("INGRESS_SOLANA_INTEGRATION") != "1" {
		t.Skip("set INGRESS_SOLANA_INTEGRATION=1 to run live Solana tests")
	}
	raw, err := NewRawClient(&ClientConfig{
		Resources:              []string{publicHTTPURL()},
		ErrorOnInvalidResource: true,
		RequestTimeout:         20 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewRawClient: %v", err)
	}
	return raw.HTTP()
}

func newPublicWSClient(t *testing.T, ctx context.Context) *Client {
	t.Helper()
	if os.Getenv("INGRESS_SOLANA_INTEGRATION") != "1" {
		t.Skip("set INGRESS_SOLANA_INTEGRATION=1 to run live Solana tests")
	}
	raw, err := NewRawClientWithContext(ctx, &ClientConfig{
		Resources:              []string{publicWSURL()},
		ErrorOnInvalidResource: true,
		RequestTimeout:         20 * time.Second,
		SubscriptionStreamSize: 8,
	})
	if err != nil {
		t.Fatalf("NewRawClientWithContext: %v", err)
	}
	return raw.WS()
}

func requireRaw(t *testing.T, name string, values ...any) model.RawResult {
	t.Helper()
	if len(values) != 2 {
		t.Fatalf("%s: expected raw result and error, got %d values", name, len(values))
	}
	raw, ok := values[0].(model.RawResult)
	if !ok {
		t.Fatalf("%s: expected model.RawResult, got %T", name, values[0])
	}
	err, ok := values[1].(error)
	if values[1] != nil && !ok {
		t.Fatalf("%s: expected error, got %T", name, values[1])
	}
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if len(raw) == 0 {
		t.Fatalf("%s returned empty result", name)
	}
	return raw
}

func requireRawCall(t *testing.T, name string, call func() (model.RawResult, error)) model.RawResult {
	t.Helper()
	raw, err := retryPublicRPCCall(t, name, call)
	return requireRaw(t, name, raw, err)
}

func requirePublicRawCall(t *testing.T, name string, call func() (model.RawResult, error)) model.RawResult {
	t.Helper()
	raw, err := retryPublicRPCCall(t, name, call)
	return requireRaw(t, name, raw, err)
}

func requirePublicSlotCall(t *testing.T, name string, call func() (model.Slot, error)) model.Slot {
	t.Helper()
	slot, err := retryPublicRPCCall(t, name, call)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if slot == 0 {
		t.Fatalf("%s returned zero", name)
	}
	return slot
}

func requirePublicSlotLeadersCall(t *testing.T, name string, call func() (model.SlotLeaders, error)) model.SlotLeaders {
	t.Helper()
	leaders, err := retryPublicRPCCall(t, name, call)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if len(leaders) == 0 {
		t.Fatalf("%s returned no leaders", name)
	}
	return leaders
}

func requirePublicConfirmedSlotsCall(t *testing.T, name string, call func() (model.ConfirmedSlots, error)) model.ConfirmedSlots {
	t.Helper()
	slots, err := retryPublicRPCCall(t, name, call)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if len(slots) == 0 {
		t.Fatalf("%s returned no slots", name)
	}
	return slots
}

func requestParams(t *testing.T, payload []byte) []jsonrpc.RawMessage {
	t.Helper()
	var request struct {
		Params []jsonrpc.RawMessage `json:"params"`
	}
	if err := jsonrpc.Unmarshal(payload, &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	return request.Params
}

func mustBuildMethodCall(t *testing.T, method string, params *QueryParams) string {
	t.Helper()
	payload, err := APISpec{}.BuildMethodCall(method, params)
	if err != nil {
		t.Fatalf("BuildMethodCall: %v", err)
	}
	return string(payload)
}
