package evm

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ConnectionManager holds a pool of connections of the same kind and routes
// outgoing requests to the first healthy one.
type ConnectionManager struct {
	mu          sync.Mutex
	connections []Connection
	active      int
}

// AddConnection appends conn to the pool and returns the manager for chaining.
func (manager *ConnectionManager) AddConnection(conn Connection) *ConnectionManager {
	manager.connections = append(manager.connections, conn)
	return manager
}

// Send dispatches data to the first available connection in the pool.
// It returns the raw response bytes (HTTP only), the connection's event stream
// (WebSocket only), the configured timeout, and any transport error.
func (manager *ConnectionManager) Send(ctx context.Context, data []byte) (result []byte, stream RStream, timeout time.Duration, err error) {
	if ctx == nil {
		ctx = context.Background()
	}

	manager.mu.Lock()
	defer manager.mu.Unlock()

	if len(manager.connections) == 0 {
		err = fmt.Errorf("no connections available")
		return
	}

	for index := manager.active; index < len(manager.connections); index++ {
		manager.active = index

		result, err = manager.connections[index].Send(ctx, data)
		if err == nil {
			stream = manager.connections[index].Stream()
			timeout = manager.connections[index].Timeout()
			return
		}
	}
	if err == nil {
		err = fmt.Errorf("no connections available")
	}
	return
}
