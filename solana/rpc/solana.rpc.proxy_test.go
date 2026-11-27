package rpc

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/0x626f/ingress/solana/model"
	"golang.org/x/sync/singleflight"
)

type proxyTestContextKey string

func TestProxyKey_SerializesMethodAndQuery(t *testing.T) {
	key := proxyKey("GetBalance", proxyParams("pubkey", []any{map[string]string{"commitment": "confirmed"}}))
	want := `{"method":"GetBalance","query":["pubkey",[{"commitment":"confirmed"}]]}`
	if key != want {
		t.Fatalf("unexpected proxy key:\nwant: %s\n got: %s", want, key)
	}
}

func TestProxyKey_GetBlockProductionUsesNestedCompatibilityRange(t *testing.T) {
	first := proxyKey("GetBlockProduction", GetBlockProductionQuery{FirstSlot: 10, LastSlot: 20})
	second := proxyKey("GetBlockProduction", GetBlockProductionQuery{FirstSlot: 11, LastSlot: 20})
	want := `{"method":"GetBlockProduction","query":{"range":{"firstSlot":10,"lastSlot":20}}}`
	if first != want {
		t.Fatalf("unexpected proxy key:\nwant: %s\n got: %s", want, first)
	}
	if first == second {
		t.Fatal("distinct legacy block production ranges produced the same proxy key")
	}
}

func TestProxyClient_ContextFactoryUsedForNilContext(t *testing.T) {
	factoryCtx := context.WithValue(context.Background(), proxyTestContextKey("source"), "factory")

	proxy := NewProxyClient(ProxyClientOptions{
		Client: &ThinClient{},
		ContextFactory: func() context.Context {
			return factoryCtx
		},
		PreprocessHook: func(ctx context.Context, method string, query any) error {
			if ctx != factoryCtx {
				t.Fatal("preprocess did not receive factory context")
			}
			return nil
		},
		PostProcessHook: func(ctx context.Context, method string, query any, result any, err error) error {
			if ctx != factoryCtx {
				t.Fatal("postprocess did not receive factory context")
			}
			return nil
		},
	})

	result, err := proxy.raw(nil, "GetHealth", nil, func(ctx context.Context) (model.RawResult, error) {
		if ctx != factoryCtx {
			t.Fatal("proxied call did not receive factory context")
		}
		return model.RawResult("ok"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "ok" {
		t.Fatalf("unexpected result: %s", result)
	}
}

func TestProxyClient_HooksWrapCall(t *testing.T) {
	ctx := context.Background()
	query := proxyParams("pubkey")
	var order []string

	proxy := NewProxyClient(ProxyClientOptions{
		Client: &ThinClient{},
		PreprocessHook: func(gotCtx context.Context, method string, gotQuery any) error {
			if gotCtx != ctx {
				t.Fatal("preprocess received unexpected context")
			}
			if method != "GetBalance" {
				t.Fatalf("unexpected preprocess method: %s", method)
			}
			if !reflect.DeepEqual(gotQuery, query) {
				t.Fatalf("unexpected preprocess query: %#v", gotQuery)
			}
			order = append(order, "pre")
			return nil
		},
		PostProcessHook: func(gotCtx context.Context, method string, gotQuery any, result any, err error) error {
			if gotCtx != ctx {
				t.Fatal("postprocess received unexpected context")
			}
			if method != "GetBalance" {
				t.Fatalf("unexpected postprocess method: %s", method)
			}
			if !reflect.DeepEqual(gotQuery, query) {
				t.Fatalf("unexpected postprocess query: %#v", gotQuery)
			}
			if string(result.(model.RawResult)) != "ok" {
				t.Fatalf("unexpected postprocess result: %v", result)
			}
			if err != nil {
				t.Fatalf("unexpected postprocess error: %v", err)
			}
			order = append(order, "post")
			return nil
		},
	})

	result, err := proxy.raw(ctx, "GetBalance", query, func(ctx context.Context) (model.RawResult, error) {
		order = append(order, "call")
		return model.RawResult("ok"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "ok" {
		t.Fatalf("unexpected result: %s", result)
	}
	if !reflect.DeepEqual(order, []string{"pre", "call", "post"}) {
		t.Fatalf("unexpected hook order: %v", order)
	}
}

func TestProxyClient_PreprocessErrorSkipsCallAndPostprocess(t *testing.T) {
	preErr := errors.New("pre")
	var called atomic.Bool

	proxy := NewProxyClient(ProxyClientOptions{
		Client: &ThinClient{},
		PreprocessHook: func(context.Context, string, any) error {
			return preErr
		},
		PostProcessHook: func(context.Context, string, any, any, error) error {
			t.Fatal("postprocess should not run")
			return nil
		},
	})

	result, err := proxy.raw(context.Background(), "GetHealth", nil, func(ctx context.Context) (model.RawResult, error) {
		called.Store(true)
		return model.RawResult("ok"), nil
	})
	if !errors.Is(err, preErr) {
		t.Fatalf("expected preprocess error, got %v", err)
	}
	if result != nil {
		t.Fatalf("expected nil result, got %s", result)
	}
	if called.Load() {
		t.Fatal("proxied call should not run")
	}
}

func TestProxyClient_PostprocessErrorOverridesSuccessfulCall(t *testing.T) {
	postErr := errors.New("post")
	proxy := NewProxyClient(ProxyClientOptions{
		Client: &ThinClient{},
		PostProcessHook: func(context.Context, string, any, any, error) error {
			return postErr
		},
	})

	result, err := proxy.raw(context.Background(), "GetHealth", nil, func(ctx context.Context) (model.RawResult, error) {
		return model.RawResult("ok"), nil
	})
	if !errors.Is(err, postErr) {
		t.Fatalf("expected postprocess error, got %v", err)
	}
	if string(result) != "ok" {
		t.Fatalf("unexpected result: %s", result)
	}
}

func TestProxyClient_InflightCacheCoalescesIdenticalCalls(t *testing.T) {
	const workers = 8
	proxy := NewProxyClient(ProxyClientOptions{Client: &ThinClient{}, InflightCache: true})
	release := make(chan struct{})
	started := make(chan struct{})
	finished := make(chan struct{})
	var calls atomic.Int32

	go func() {
		defer close(finished)
		result, err := proxy.raw(context.Background(), "GetHealth", nil, func(context.Context) (model.RawResult, error) {
			calls.Add(1)
			close(started)
			<-release
			return model.RawResult("ok"), nil
		})
		if err != nil || string(result) != "ok" {
			t.Errorf("result=%s, error=%v; want ok, nil", result, err)
		}
	}()
	<-started

	// DoChan registers each waiter synchronously while the proxy's call is held.
	// This makes overlap explicit without depending on goroutine scheduling.
	waiters := make([]<-chan singleflight.Result, workers-1)
	for index := range waiters {
		waiters[index] = proxy.inflight.DoChan(proxyKey("GetHealth", nil), func() (any, error) {
			calls.Add(1)
			return model.RawResult("duplicate"), nil
		})
	}
	close(release)
	<-finished
	for _, waiter := range waiters {
		result := <-waiter
		value, ok := result.Val.(model.RawResult)
		if !ok || string(value) != "ok" || result.Err != nil || !result.Shared {
			t.Errorf("result=%+v; want shared ok result without error", result)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("calls=%d; want 1", got)
	}
}
