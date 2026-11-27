package transport

import (
	"bytes"
	"context"
	"io"
	"net/http"
)

// HttpConnection implements Connection over HTTP/HTTPS.
// Each Send call opens a new HTTP request.
type HttpConnection struct {
	BaseConnection
}

func newHttpConnection(params ConnectionParams) *HttpConnection {
	return &HttpConnection{
		BaseConnection: BaseConnection{
			resource:                params.Resource,
			kind:                    HTTP,
			timeout:                 params.Timeout,
			keepAlivePeriod:         params.KeepAlivePeriod,
			keepAliveMessageFunctor: params.KeepAliveMessage,
		},
	}
}

// Send posts payload as a JSON-RPC request and returns the raw response body.
func (connection *HttpConnection) Send(ctx context.Context, payload []byte) (result []byte, err error) {
	if ctx == nil {
		ctx = context.Background()
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, connection.resource, bytes.NewBuffer(payload))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := connection.client().Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if result, err = io.ReadAll(response.Body); err != nil {
		return nil, err
	}
	return
}

func (connection *HttpConnection) client() *http.Client {
	return &http.Client{
		Timeout: connection.timeout,
	}
}

// Stream always returns nil for HTTP connections; responses are returned by Send.
func (connection *HttpConnection) Stream() <-chan Message {
	return nil
}
