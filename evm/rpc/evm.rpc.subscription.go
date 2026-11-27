package rpc

import (
	"context"
	"fmt"

	"github.com/0x626f/ingress/transport"
)

// Subscribe calls eth_subscribe and registers a local listener channel.
// It is only supported on WebSocket clients. Returns the subscription ID and
// a channel on which push events are delivered until UnSubscribe is called.
func (client *ThinClient) Subscribe(
	ctx context.Context,
	query SubscribeQuery,
) (transport.Subscription, transport.RStream, error) {
	if client.kind != transport.WS {
		return "", nil, fmt.Errorf("%s rpc doesn't support subscribe method", client.kind)
	}
	if err := requireQueryField(subscribe, "subscription type", query.On); err != nil {
		return "", nil, err
	}

	params, err := subscriptionParams(query)
	if err != nil {
		return "", nil, err
	}
	subscription, stream, err := client.handle(ctx, APISpec{}.Subscribe, QueryWithId(query.Id, params...))

	if err != nil || subscription == nil {
		return "", nil, err
	}

	listener := make(transport.RWStream, client.subscriptionStreamSize)

	client.mu.Lock()
	if _, ok := client.subscriptions[stream]; !ok {
		client.subscriptions[stream] = make(map[string]struct{})
	}
	client.subscriptions[stream][string(subscription)] = struct{}{}
	client.listeners[string(subscription)] = listener
	client.mu.Unlock()

	return string(subscription), listener, nil
}

// UnSubscribe calls eth_unsubscribe and tears down the local listener.
// It is only supported on WebSocket clients.
func (client *ThinClient) UnSubscribe(ctx context.Context, query UnSubscribeQuery) ([]byte, error) {
	if client.kind != transport.WS {
		return nil, fmt.Errorf("%s rpc doesn't support subscribe method", client.kind)
	}
	if err := requireQueryField(unsubscribe, "subscription ID", query.Subscription); err != nil {
		return nil, err
	}

	result, err := omitStream(client.handle(ctx,
		APISpec{}.Unsubscribe,
		QueryWithId(
			query.Id,
			query.Subscription,
		),
	))
	if err == nil {
		client.removeSubscription(query.Subscription)
	}
	return result, err
}

func subscriptionParams(query SubscribeQuery) ([]any, error) {
	fields, err := validateSubscribeQuery(query)
	if err != nil {
		return nil, err
	}
	params := []any{query.On}
	switch query.On {
	case SubscriptionNewPendingTransactions:
		if query.FullTransactions {
			params = append(params, true)
		}
	case SubscriptionNewHeads, SubscriptionSyncing:
	default:
		if len(fields) > 0 {
			params = append(params, fields)
		}
	}
	return params, nil
}
