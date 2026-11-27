package rpc

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/0x626f/ingress/transport"
)

// ThinClient implements CoreClient for a single transport kind (HTTP or WS).
// For WebSocket it maintains per-request pending channels and routes incoming
// messages to the correct caller. Obtain a ThinClient via RawClient.HTTP or Client.WS.
type ThinClient struct {
	kind      transport.Protocol
	manager   *transport.ConnectionManager
	sequencer *transport.SequenceGenerator
	filters   *filterRoutes

	mu      sync.Mutex
	streams map[transport.RStream]map[uint]struct{} // manager stream to request id map
	pending map[uint]transport.RWStream             // request id to response channel

	subscriptionStreamSize int
	subscriptions          map[transport.RStream]map[string]struct{} // stream to subscriptions
	listeners              map[string]transport.RWStream             // subscription to listener
}

func newThinClient(
	kind transport.Protocol,
	manager *transport.ConnectionManager,
	sequencer *transport.SequenceGenerator,
	subStreamSize int,
) *ThinClient {
	if subStreamSize == 0 {
		subStreamSize = 64
	}

	client := &ThinClient{
		kind:      kind,
		manager:   manager,
		sequencer: sequencer,
		filters:   &filterRoutes{connections: make(map[string]transport.Connection)},
	}

	if kind == transport.WS {
		client.pending = make(map[uint]transport.RWStream)
		client.streams = make(map[transport.RStream]map[uint]struct{})
		client.subscriptionStreamSize = subStreamSize
		client.subscriptions = make(map[transport.RStream]map[string]struct{})
		client.listeners = make(map[string]transport.RWStream)
	}

	return client
}

func (client *ThinClient) preProcess(params *QueryParams) {
	params.Id = client.sequencer.Next()

	if client.kind == transport.HTTP {
		return
	}

	client.mu.Lock()
	client.pending[params.Id] = make(chan transport.Message, 2) // set size 2 to avoid sync on proxy side
	client.mu.Unlock()
}

func (client *ThinClient) postProcess(
	ctx context.Context,
	stream transport.RStream,
	timeout time.Duration,
	params *QueryParams,
	result []byte,
	failed bool,
) []byte {
	if ctx == nil {
		ctx = context.Background()
	}

	if client.kind == transport.HTTP {
		return result
	}

	client.mu.Lock()
	if failed {
		delete(client.pending, params.Id)
		client.mu.Unlock()
		return nil
	}

	if _, ok := client.streams[stream]; !ok {
		client.streams[stream] = make(map[uint]struct{})
		go client.listen(stream)
	}
	client.streams[stream][params.Id] = struct{}{}

	channel := client.pending[params.Id]
	client.mu.Unlock()

	var timer <-chan time.Time
	if timeout > 0 {
		timer = time.After(timeout)
	}

	for {
		select {
		case msg, ok := <-channel:
			if !ok {
				return nil
			}
			return msg
		case <-timer:
			client.rejectListener(stream, params.Id)
			return nil
		case <-ctx.Done():
			client.rejectListener(stream, params.Id)
			return nil
		}
	}
}

func (client *ThinClient) listen(stream transport.RStream) {
	for {
		select {
		case message, ok := <-stream:
			if !ok {
				client.clearStream(stream)
				return
			}
			client.respond(stream, message)
		}
	}
}

func (client *ThinClient) clearStream(stream transport.RStream) {
	client.mu.Lock()
	defer client.mu.Unlock()

	pending := client.streams[stream]
	for id := range pending {
		close(client.pending[id])
	}
	clear(pending)

	subscriptions := client.subscriptions[stream]
	for subscription, _ := range subscriptions {
		close(client.listeners[subscription])
	}
	clear(subscriptions)
}

func (client *ThinClient) rejectListener(stream transport.RStream, id uint) {
	client.mu.Lock()
	defer client.mu.Unlock()

	if pending, ok := client.streams[stream]; ok {
		delete(pending, id)
	}

	if active, ok := client.pending[id]; ok {
		close(active)
		delete(client.pending, id)
	}
}

func (client *ThinClient) rejectSubscription(stream transport.RStream, id string) {
	client.mu.Lock()
	defer client.mu.Unlock()

	if subscriptions, ok := client.subscriptions[stream]; ok {
		delete(subscriptions, id)
	}

	if active, ok := client.listeners[id]; ok {
		close(active)
		delete(client.listeners, id)
	}
}

func (client *ThinClient) removeSubscription(id string) {
	client.mu.Lock()
	defer client.mu.Unlock()

	for stream, subscriptions := range client.subscriptions {
		if _, ok := subscriptions[id]; ok {
			delete(subscriptions, id)
			if len(subscriptions) == 0 {
				delete(client.subscriptions, stream)
			}
			break
		}
	}

	if active, ok := client.listeners[id]; ok {
		close(active)
		delete(client.listeners, id)
	}
}

func sendSubscriptionMessage(stream transport.RWStream, data transport.Message) {
	defer func() {
		_ = recover()
	}()
	stream <- data
}

func (client *ThinClient) respond(source transport.RStream, message transport.Message) {
	messageId, err := APISpec{}.ParseMessageId(message)
	if err != nil {
		return
	}

	client.mu.Lock()

	if messageId.ID != 0 {
		delete(client.streams[source], messageId.ID)
		if stream, ok := client.pending[messageId.ID]; ok {
			stream <- message
			delete(client.pending, messageId.ID)
		}
		client.mu.Unlock()
	} else if messageId.Subscription != "" {
		stream, ok := client.listeners[messageId.Subscription]
		client.mu.Unlock()
		if !ok {
			return
		}

		data, err := APISpec{}.ParseSubscriptionResponse(message)
		if err != nil {
			client.rejectSubscription(source, messageId.Subscription)
			return
		}

		sendSubscriptionMessage(stream, data)
		return
	} else {
		client.mu.Unlock()
	}
}

func (client *ThinClient) handle(
	ctx context.Context,
	call func(*QueryParams) ([]byte, error),
	params *QueryParams,
) ([]byte, transport.RStream, error) {
	result, stream, _, err := client.handleOn(ctx, call, params, nil)
	return result, stream, err
}

func (client *ThinClient) handleOn(
	ctx context.Context,
	call func(*QueryParams) ([]byte, error),
	params *QueryParams,
	connection transport.Connection,
) (result []byte, stream transport.RStream, selected transport.Connection, err error) {
	if ctx == nil {
		ctx = context.Background()
	}

	if client.manager == nil {
		return nil, nil, selected, fmt.Errorf("no %s connection manager configured", client.kind)
	}

	client.preProcess(params)

	payload, err := call(params)
	if err != nil {
		return nil, nil, selected, err
	}

	var timeout time.Duration

	if result, stream, timeout, selected, err = client.manager.SendWithConnection(ctx, payload, connection); err != nil {
		_ = client.postProcess(ctx, stream, timeout, params, nil, true)
		return nil, nil, selected, err
	}

	result = client.postProcess(ctx, stream, timeout, params, result, false)
	if err := ctx.Err(); err != nil {
		return nil, stream, selected, err
	}

	result, err = APISpec{}.ParseResponse(result)
	if err != nil {
		return nil, nil, selected, err
	}
	return result, stream, selected, err
}

func omitStream(result []byte, stream transport.RStream, err error) ([]byte, error) {
	_ = stream
	return result, err
}
