package rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/0x626f/ingress/jsonrpc"
	"github.com/0x626f/ingress/transport"
)

// BatchCall describes one supported JSON-RPC method and its typed query value.
// Parameterless methods accept nil or IdentifiedQuery. Subscriptions and filter
// creation are unavailable in a batch because they require connection affinity.
type BatchCall struct {
	Method string
	Query  any
}

// BatchResult contains a raw result or an element's error, in input order.
type BatchResult struct {
	Result []byte
	Err    error
}

type batchRequest struct {
	call    BatchCall
	name    string
	builder func(*QueryParams) ([]byte, error)
	params  *QueryParams
}

type batchGroup struct {
	connection transport.Connection
	indexes    []int
	frames     []json.RawMessage
}

// Batch calls typed methods over HTTP and matches responses by assigned id.
// A transport failure or malformed batch reply fails the whole operation.
func (client *ThinClient) Batch(ctx context.Context, calls []BatchCall) ([]BatchResult, error) {
	results := make([]BatchResult, len(calls))
	if len(calls) == 0 {
		return results, nil
	}
	if client.kind != transport.HTTP {
		return nil, fmt.Errorf("evm rpc: batch requires HTTP: %w", ErrInvalidQuery)
	}
	requests, err := validateBatch(calls)
	if err != nil {
		return nil, err
	}
	if client.manager == nil {
		return nil, fmt.Errorf("evm rpc: no HTTP connection manager configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	groups := make([]*batchGroup, 0)
	byConnection := make(map[transport.Connection]*batchGroup)
	for index, request := range requests {
		request.params.Id = client.sequencer.Next()
		frame, err := request.builder(request.params)
		if err != nil {
			return nil, err
		}
		var connection transport.Connection
		if query, ok := request.call.Query.(FilterQuery); ok {
			connection = client.filterConnection(query.FilterID)
		}
		group := byConnection[connection]
		if group == nil {
			group = &batchGroup{connection: connection}
			groups = append(groups, group)
			byConnection[connection] = group
		}
		group.indexes = append(group.indexes, index)
		group.frames = append(group.frames, frame)
	}
	for _, group := range groups {
		payload, err := jsonrpc.Marshal(group.frames)
		if err != nil {
			return nil, err
		}
		response, _, _, _, err := client.manager.SendWithConnection(ctx, payload, group.connection)
		if err == nil {
			err = parseBatchResponse(response, group.indexes, requests, results)
		}
		for _, index := range group.indexes {
			if query, ok := requests[index].call.Query.(FilterQuery); ok {
				if requests[index].call.Method == uninstallFilter || filterNotFound(results[index].Err) {
					client.removeFilter(query.FilterID)
				}
			}
		}
		if err != nil {
			return nil, err
		}
	}
	return results, nil
}

func parseBatchResponse(response []byte, indexes []int, requests []batchRequest, results []BatchResult) error {
	response = bytes.TrimSpace(response)
	if len(response) == 0 || response[0] != '[' {
		return fmt.Errorf("%w: expected an array", ErrInvalidBatchResponse)
	}
	var frames []json.RawMessage
	if err := jsonrpc.Unmarshal(response, &frames); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidBatchResponse, err)
	}
	byID := make(map[uint]int, len(indexes))
	for _, index := range indexes {
		byID[requests[index].params.Id] = index
		results[index].Err = fmt.Errorf("%w: id %d", ErrMissingBatchResponse, requests[index].params.Id)
	}
	seen := make(map[uint]bool, len(frames))
	for _, frame := range frames {
		identity, err := (APISpec{}).ParseMessageId(frame)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidBatchResponse, err)
		}
		index, ok := byID[identity.ID]
		if !ok {
			continue
		}
		if seen[identity.ID] {
			results[index] = BatchResult{Err: fmt.Errorf("%w: duplicate id %d", ErrInvalidBatchResponse, identity.ID)}
			continue
		}
		seen[identity.ID] = true
		result, err := (APISpec{}).ParseResponse(frame)
		results[index] = BatchResult{Result: result, Err: err}
	}
	return nil
}
