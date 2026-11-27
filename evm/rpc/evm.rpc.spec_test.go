package rpc

import (
	"reflect"
	"testing"
)

func TestAPISpec_ParseResponse_StringResult_Unquotes(t *testing.T) {
	result, err := APISpec{}.ParseResponse([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x1"}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "0x1" {
		t.Fatalf("expected 0x1, got %q", result)
	}
}

func TestAPISpec_ParseResponse_ArrayResult_PreservesJSON(t *testing.T) {
	result, err := APISpec{}.ParseResponse([]byte(`{"jsonrpc":"2.0","id":1,"result":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "[]" {
		t.Fatalf("expected [], got %q", result)
	}
}

func TestAPISpec_ParseResponse_BoolResult_PreservesJSON(t *testing.T) {
	result, err := APISpec{}.ParseResponse([]byte(`{"jsonrpc":"2.0","id":1,"result":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "true" {
		t.Fatalf("expected true, got %q", result)
	}
}

func TestAPISpec_ParseResponse_NullResult_ReturnsNil(t *testing.T) {
	result, err := APISpec{}.ParseResponse([]byte(`{"jsonrpc":"2.0","id":1,"result":null}`))
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Fatalf("expected nil, got %q", result)
	}
}

func TestCoreClientMethodsHaveBuildersAndImplementations(t *testing.T) {
	core := reflect.TypeOf((*CoreClient)(nil)).Elem()
	spec := reflect.ValueOf(APISpec{})
	built := make(map[string]bool)
	for index := 0; index < core.NumMethod(); index++ {
		method := core.Method(index)
		if method.Name == "Batch" {
			continue
		}
		name := method.Name
		if name == "UnSubscribe" {
			name = "Unsubscribe"
		}
		builder := spec.MethodByName(name)
		if !builder.IsValid() {
			t.Errorf("missing APISpec.%s", name)
			continue
		}
		for _, client := range []reflect.Type{reflect.TypeOf((*ThinClient)(nil)), reflect.TypeOf((*ProxyClient)(nil))} {
			if _, ok := client.MethodByName(method.Name); !ok {
				t.Errorf("%s lacks %s", client, method.Name)
			}
		}
		output := builder.Call([]reflect.Value{reflect.ValueOf(DefaultQueryParams())})
		if !output[1].IsNil() {
			t.Fatalf("builder %s: %v", name, output[1].Interface())
		}
		request := parseReq(t, output[0].Bytes())
		if built[request.Method] {
			t.Errorf("duplicate builder for %s", request.Method)
		}
		built[request.Method] = true
	}
	supported := make(map[string]bool)
	for _, method := range (APISpec{}).SupportedMethod() {
		if supported[method] {
			t.Errorf("duplicate supported method %s", method)
		}
		supported[method] = true
	}
	if !reflect.DeepEqual(built, supported) {
		t.Fatalf("built methods = %v; supported = %v", built, supported)
	}
	// Also catch a builder added without a CoreClient method or registration.
	queryType := reflect.TypeOf((*QueryParams)(nil))
	for index := 0; index < spec.NumMethod(); index++ {
		method := spec.Type().Method(index)
		if method.Type.NumIn() == 2 && method.Type.In(1) == queryType {
			name := method.Name
			if name == "Unsubscribe" {
				name = "UnSubscribe"
			}
			if _, ok := core.MethodByName(name); !ok {
				t.Errorf("builder %s has no CoreClient method", method.Name)
			}
		}
	}
}
