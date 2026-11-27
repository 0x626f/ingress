package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHttpConnection_Send_ReturnsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"result":"ok"}`))
	}))
	defer srv.Close()

	conn := &HttpConnection{BaseConnection{resource: srv.URL, kind: HTTP}}
	result, err := conn.Send(context.Background(), []byte(`{"id":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != `{"result":"ok"}` {
		t.Errorf("unexpected body: %s", result)
	}
}

func TestHttpConnection_Send_ConnectionRefused(t *testing.T) {
	conn := &HttpConnection{BaseConnection{resource: "http://127.0.0.1:1", kind: HTTP}}
	if _, err := conn.Send(context.Background(), []byte(`{}`)); err == nil {
		t.Error("expected connection error")
	}
}

func TestHttpConnection_Stream_ReturnsNil(t *testing.T) {
	if (&HttpConnection{}).Stream() != nil {
		t.Error("expected nil stream for HTTP connection")
	}
}
