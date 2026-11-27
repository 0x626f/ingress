package rpc

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
)

type proxyTestContextKey string

func TestProxyKey_SerializesMethodAndQuery(t *testing.T) {
	key := proxyKey("GetBalance", BalanceQuery{AddressedQuery: AddressedQuery{Address: "0xabc"}})
	want := `{"method":"GetBalance","query":{"Id":0,"BlockTag":"","Address":"0xabc"}}`
	if key != want {
		t.Fatalf("unexpected proxy key:\nwant: %s\n got: %s", want, key)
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

	result, err := proxy.bytes(nil, "ChainId", nil, func(ctx context.Context) ([]byte, error) {
		if ctx != factoryCtx {
			t.Fatal("proxied call did not receive factory context")
		}
		return []byte("ok"), nil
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
	query := BalanceQuery{AddressedQuery: AddressedQuery{Address: "0xabc"}}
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
			if string(result.([]byte)) != "ok" {
				t.Fatalf("unexpected postprocess result: %v", result)
			}
			if err != nil {
				t.Fatalf("unexpected postprocess error: %v", err)
			}
			order = append(order, "post")
			return nil
		},
	})

	result, err := proxy.bytes(ctx, "GetBalance", query, func(ctx context.Context) ([]byte, error) {
		order = append(order, "call")
		return []byte("ok"), nil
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

	result, err := proxy.bytes(context.Background(), "ChainId", nil, func(ctx context.Context) ([]byte, error) {
		called.Store(true)
		return []byte("ok"), nil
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

	result, err := proxy.bytes(context.Background(), "ChainId", nil, func(ctx context.Context) ([]byte, error) {
		return []byte("ok"), nil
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
	release, started := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	var workersDone sync.WaitGroup
	operation := func(ctx context.Context) ([]byte, error) {
		calls.Add(1)
		close(started)
		<-release
		return []byte("ok"), nil
	}
	run := func(ctx context.Context) {
		defer workersDone.Done()
		result, err := proxy.bytes(ctx, "ChainId", nil, operation)
		if err != nil || string(result) != "ok" {
			t.Errorf("result=%s, error=%v", result, err)
		}
	}
	workersDone.Add(1)
	go run(context.Background())
	<-started
	waiters := make([]*observedWaitContext, workers-1)
	for index := range waiters {
		waiters[index] = &observedWaitContext{Context: context.Background(), waiting: make(chan struct{})}
		workersDone.Add(1)
		go run(waiters[index])
	}
	for _, waiter := range waiters {
		<-waiter.waiting
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("calls=%d; want 1", got)
	}
	close(release)
	workersDone.Wait()
}

func TestProxyBatchCoalescesElementsAndRunsHooksPerInput(t *testing.T) {
	var batches, pre, post atomic.Int32
	underlying := &batchFixtureClient{batch: func(ctx context.Context, calls []BatchCall) ([]BatchResult, error) {
		batches.Add(1)
		if len(calls) != 2 || calls[0].Method != chainId || calls[1].Method != gasPrice {
			t.Errorf("outgoing=%+v", calls)
		}
		return []BatchResult{{Result: []byte("chain")}, {Result: []byte("gas")}}, nil
	}}
	proxy := NewProxyClient(ProxyClientOptions{Client: underlying, InflightCache: true,
		PreprocessHook: func(ctx context.Context, method string, query any) error {
			pre.Add(1)
			if method != "ChainId" && method != "GasPrice" {
				t.Errorf("method=%s", method)
			}
			return nil
		},
		PostProcessHook: func(ctx context.Context, method string, query, result any, err error) error { post.Add(1); return nil },
	})
	results, err := proxy.Batch(context.Background(), []BatchCall{{Method: chainId}, {Method: chainId}, {Method: gasPrice}})
	if err != nil || batches.Load() != 1 || pre.Load() != 3 || post.Load() != 3 {
		t.Fatalf("results=%+v, error=%v, calls=%d, hooks=%d/%d", results, err, batches.Load(), pre.Load(), post.Load())
	}
	results[0].Result[0] = 'X'
	if string(results[1].Result) != "chain" {
		t.Fatal("coalesced elements share mutable result bytes")
	}
}

func TestProxyBatchJoinsConcurrentSingleCall(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var singles, batches atomic.Int32
	underlying := &batchFixtureClient{
		chainID: func(context.Context) ([]byte, error) {
			singles.Add(1)
			close(started)
			<-release
			return []byte("chain"), nil
		},
		batch: func(ctx context.Context, calls []BatchCall) ([]BatchResult, error) {
			batches.Add(1)
			if len(calls) != 1 || calls[0].Method != gasPrice {
				t.Errorf("outgoing=%+v", calls)
			}
			return []BatchResult{{Result: []byte("gas")}}, nil
		},
	}
	proxy := NewProxyClient(ProxyClientOptions{Client: underlying, InflightCache: true})
	singleDone := make(chan error, 1)
	go func() {
		result, err := proxy.ChainId(context.Background())
		if err == nil && string(result) != "chain" {
			err = fmt.Errorf("single result=%s", result)
		}
		singleDone <- err
	}()
	<-started
	waiter := &observedWaitContext{Context: context.Background(), waiting: make(chan struct{})}
	batchDone := make(chan error, 1)
	go func() {
		results, err := proxy.Batch(waiter, []BatchCall{{Method: chainId}, {Method: gasPrice}})
		if err == nil && (string(results[0].Result) != "chain" || string(results[1].Result) != "gas") {
			err = fmt.Errorf("batch results=%+v", results)
		}
		batchDone <- err
	}()
	<-waiter.waiting
	close(release)
	if err := <-singleDone; err != nil {
		t.Fatal(err)
	}
	if err := <-batchDone; err != nil {
		t.Fatal(err)
	}
	if singles.Load() != 1 || batches.Load() != 1 {
		t.Fatalf("singles=%d batches=%d", singles.Load(), batches.Load())
	}
}

func TestProxySingleCallJoinsConcurrentBatch(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var singles, batches atomic.Int32
	underlying := &batchFixtureClient{
		chainID: func(context.Context) ([]byte, error) { singles.Add(1); return nil, errors.New("unexpected single") },
		batch: func(ctx context.Context, calls []BatchCall) ([]BatchResult, error) {
			batches.Add(1)
			close(started)
			<-release
			return []BatchResult{{Result: []byte("chain")}}, nil
		},
	}
	proxy := NewProxyClient(ProxyClientOptions{Client: underlying, InflightCache: true})
	batchDone := make(chan error, 1)
	go func() { _, err := proxy.Batch(context.Background(), []BatchCall{{Method: chainId}}); batchDone <- err }()
	<-started
	waiter := &observedWaitContext{Context: context.Background(), waiting: make(chan struct{})}
	singleDone := make(chan error, 1)
	go func() {
		result, err := proxy.ChainId(waiter)
		if err == nil && string(result) != "chain" {
			err = fmt.Errorf("result=%s", result)
		}
		singleDone <- err
	}()
	<-waiter.waiting
	close(release)
	if err := <-singleDone; err != nil {
		t.Fatal(err)
	}
	if err := <-batchDone; err != nil {
		t.Fatal(err)
	}
	if singles.Load() != 0 || batches.Load() != 1 {
		t.Fatalf("singles=%d batches=%d", singles.Load(), batches.Load())
	}
}

func TestProxyBatchHookErrorsArePerElementAndValidationPrecedesIO(t *testing.T) {
	preErr, postErr, nodeErr := errors.New("pre"), errors.New("post"), errors.New("node")
	var batches, post atomic.Int32
	underlying := &batchFixtureClient{batch: func(ctx context.Context, calls []BatchCall) ([]BatchResult, error) {
		batches.Add(1)
		if len(calls) != 2 {
			t.Errorf("outgoing=%+v", calls)
		}
		return []BatchResult{{Result: []byte("ok")}, {Err: nodeErr}}, nil
	}}
	proxy := NewProxyClient(ProxyClientOptions{Client: underlying,
		PreprocessHook: func(ctx context.Context, method string, query any) error {
			if method == "GasPrice" {
				return preErr
			}
			return nil
		},
		PostProcessHook: func(ctx context.Context, method string, query, result any, err error) error {
			post.Add(1)
			return postErr
		},
	})
	results, err := proxy.Batch(nil, []BatchCall{{Method: gasPrice}, {Method: chainId}, {Method: netVersion}})
	if err != nil || !errors.Is(results[0].Err, preErr) || !errors.Is(results[1].Err, postErr) || !errors.Is(results[2].Err, nodeErr) || post.Load() != 2 {
		t.Fatalf("results=%+v, error=%v, post=%d", results, err, post.Load())
	}
	if _, err := proxy.Batch(nil, []BatchCall{{Method: chainId}, {Method: "unsupported"}}); !errors.Is(err, ErrInvalidQuery) || batches.Load() != 1 {
		t.Fatalf("error=%v, batches=%d", err, batches.Load())
	}
}

func TestProxyBatchPublishesTransportFailureToSingleWaiters(t *testing.T) {
	transportErr := errors.New("transport")
	started, release := make(chan struct{}), make(chan struct{})
	proxy := NewProxyClient(ProxyClientOptions{InflightCache: true, Client: &batchFixtureClient{
		batch: func(context.Context, []BatchCall) ([]BatchResult, error) {
			close(started)
			<-release
			return nil, transportErr
		},
		chainID: func(context.Context) ([]byte, error) { return nil, errors.New("unexpected single") },
	}})
	batchDone := make(chan error, 1)
	go func() { _, err := proxy.Batch(nil, []BatchCall{{Method: chainId}}); batchDone <- err }()
	<-started
	waiter := &observedWaitContext{Context: context.Background(), waiting: make(chan struct{})}
	singleDone := make(chan error, 1)
	go func() { _, err := proxy.ChainId(waiter); singleDone <- err }()
	<-waiter.waiting
	close(release)
	if err := <-batchDone; !errors.Is(err, transportErr) {
		t.Fatalf("batch error=%v", err)
	}
	if err := <-singleDone; !errors.Is(err, transportErr) {
		t.Fatalf("single error=%v", err)
	}
}

func TestProxyCanceledWaiterDoesNotCancelOwner(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	proxy := NewProxyClient(ProxyClientOptions{InflightCache: true, Client: &batchFixtureClient{
		chainID: func(context.Context) ([]byte, error) { close(started); <-release; return []byte("ok"), nil },
	}})
	ownerDone := make(chan error, 1)
	go func() { _, err := proxy.ChainId(nil); ownerDone <- err }()
	<-started
	ctx, cancel := context.WithCancel(context.Background())
	waiter := &observedWaitContext{Context: ctx, waiting: make(chan struct{})}
	waiterDone := make(chan error, 1)
	go func() {
		results, err := proxy.Batch(waiter, []BatchCall{{Method: chainId}})
		if err == nil {
			err = results[0].Err
		}
		waiterDone <- err
	}()
	<-waiter.waiting
	cancel()
	if err := <-waiterDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("waiter error=%v", err)
	}
	close(release)
	if err := <-ownerDone; err != nil {
		t.Fatalf("owner error=%v", err)
	}
}

func TestProxyEveryMethodRunsNamedHooks(t *testing.T) {
	for _, fixture := range allMethodFixtures(t) {
		t.Run(fixture.name, func(t *testing.T) {
			var underlying CoreClient = withHTTP(t, okHTTP(t))
			if fixture.name == "Subscribe" || fixture.name == "UnSubscribe" {
				mock := okWS(t)
				t.Cleanup(func() { close(mock.events) })
				underlying = withWS(t, mock)
			}
			var pre, post int
			proxy := NewProxyClient(ProxyClientOptions{Client: underlying,
				PreprocessHook: func(ctx context.Context, method string, query any) error {
					pre++
					if method != fixture.name || !reflect.DeepEqual(query, fixture.query) {
						t.Errorf("pre=%s, %+v; want %s, %+v", method, query, fixture.name, fixture.query)
					}
					return nil
				},
				PostProcessHook: func(ctx context.Context, method string, query, result any, err error) error {
					post++
					if method != fixture.name {
						t.Errorf("post method=%s; want %s", method, fixture.name)
					}
					return nil
				},
			})
			if _, err := invokeMethodFixture(t, proxy, fixture); err != nil {
				t.Fatal(err)
			}
			if pre != 1 || post != 1 {
				t.Fatalf("hooks=%d/%d", pre, post)
			}
		})
	}
}
