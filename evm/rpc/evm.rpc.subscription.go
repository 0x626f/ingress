package rpc

import (
	"context"
	"fmt"

	"github.com/0x626f/ingress/transport"
)

// Subscribe calls eth_subscribe and registers a local listener channel.
// It is only supported on WebSocket clients. Returns the subscription ID and
// a channel on which push events are delivered until UnSubscribe is called.
func (client *ThinClient) Subscribe(ctx context.Context, query SubscribeQuery) (transport.Subscription, transport.RStream, error) {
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
	if err := requireQueryField(subscribe, "subscription type", query.On); err != nil {
		return nil, err
	}
	params := []any{query.On}
	fields, err := validateLogsQuery(LogsQuery{AddressedQuery: AddressedQuery{Address: query.Address}, Addresses: query.Addresses, Topics: query.Topics, TopicFilter: query.TopicFilter})
	if err != nil {
		return nil, err
	}
	switch query.On {
	case SubscriptionLogs:
		if query.FullTransactions {
			return nil, fmt.Errorf("%s: fullTransactions requires newPendingTransactions: %w", subscribe, ErrInvalidQuery)
		}
		if len(fields) > 0 {
			params = append(params, fields)
		}
	case SubscriptionNewPendingTransactions:
		if len(fields) > 0 {
			return nil, fmt.Errorf("%s: log fields require logs: %w", subscribe, ErrInvalidQuery)
		}
		if query.FullTransactions {
			params = append(params, true)
		}
	case SubscriptionNewHeads, SubscriptionSyncing:
		if len(fields) > 0 || query.FullTransactions {
			return nil, fmt.Errorf("%s: unexpected subscription parameters: %w", subscribe, ErrInvalidQuery)
		}
	default:
		return nil, fmt.Errorf("%s: unknown subscription type: %w", subscribe, ErrInvalidQuery)
	}
	return params, nil
}
