package rpc

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/0x626f/ingress/transport"
)

// NewFilter calls eth_newFilter.
func (client *ThinClient) NewFilter(ctx context.Context, query LogsQuery) ([]byte, error) {
	fields, err := validateLogsQuery(query)
	if err != nil {
		return nil, err
	}
	return client.createFilter(ctx, APISpec{}.NewFilter, QueryWithId(query.Id, fields))
}

// NewBlockFilter calls eth_newBlockFilter.
func (client *ThinClient) NewBlockFilter(ctx context.Context) ([]byte, error) {
	return client.createFilter(ctx, APISpec{}.NewBlockFilter, QueryWithId(0))
}

// NewPendingTransactionFilter calls eth_newPendingTransactionFilter.
func (client *ThinClient) NewPendingTransactionFilter(ctx context.Context) ([]byte, error) {
	return client.createFilter(ctx, APISpec{}.NewPendingTransactionFilter, QueryWithId(0))
}

// GetFilterChanges calls eth_getFilterChanges.
func (client *ThinClient) GetFilterChanges(ctx context.Context, query FilterQuery) ([]byte, error) {
	return client.filterCall(ctx, getFilterChanges, APISpec{}.GetFilterChanges, query)
}

// GetFilterLogs calls eth_getFilterLogs.
func (client *ThinClient) GetFilterLogs(ctx context.Context, query FilterQuery) ([]byte, error) {
	return client.filterCall(ctx, getFilterLogs, APISpec{}.GetFilterLogs, query)
}

// UninstallFilter calls eth_uninstallFilter.
func (client *ThinClient) UninstallFilter(ctx context.Context, query FilterQuery) ([]byte, error) {
	return client.filterCall(ctx, uninstallFilter, APISpec{}.UninstallFilter, query)
}

// filterRoutes is shared by clients obtained from one RawClient transport pool.
type filterRoutes struct {
	mu          sync.Mutex
	connections map[string]transport.Connection
}

func (client *ThinClient) filterConnection(id string) transport.Connection {
	client.filters.mu.Lock()
	defer client.filters.mu.Unlock()
	return client.filters.connections[id]
}

func (client *ThinClient) removeFilter(id string) {
	client.filters.mu.Lock()
	delete(client.filters.connections, id)
	client.filters.mu.Unlock()
}

func (client *ThinClient) createFilter(ctx context.Context, builder func(*QueryParams) ([]byte, error), params *QueryParams) ([]byte, error) {
	result, _, connection, err := client.handleOn(ctx, builder, params, nil)
	if err == nil && len(result) > 0 {
		client.filters.mu.Lock()
		client.filters.connections[string(result)] = connection
		client.filters.mu.Unlock()
	}
	return result, err
}

func (client *ThinClient) filterCall(ctx context.Context, method string, builder func(*QueryParams) ([]byte, error), query FilterQuery) ([]byte, error) {
	if err := requireQueryField(method, "filter id", query.FilterID); err != nil {
		return nil, err
	}
	result, _, _, err := client.handleOn(ctx, builder, QueryWithId(query.Id, query.FilterID), client.filterConnection(query.FilterID))
	if method == uninstallFilter || filterNotFound(err) {
		client.removeFilter(query.FilterID)
	}
	return result, err
}

func filterNotFound(err error) bool {
	var nodeError *APIError
	if !errors.As(err, &nodeError) {
		return false
	}
	message := strings.ToLower(nodeError.Message)
	return strings.Contains(message, "filter") && (strings.Contains(message, "not found") || strings.Contains(message, "does not exist") || strings.Contains(message, "unknown filter") || strings.Contains(message, "not exist"))
}
