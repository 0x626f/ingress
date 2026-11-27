package rpc

import (
	"testing"

	"github.com/0x626f/ingress/solana/model"
)

func TestParseRawValue_Object(t *testing.T) {
	type payload struct {
		Slot model.Slot `json:"slot"`
	}

	result, err := ParseRawValue[payload](model.RawResult(`{"slot":42}`))
	if err != nil {
		t.Fatalf("ParseRawValue: %v", err)
	}
	if result.Slot != 42 {
		t.Fatalf("expected slot 42, got %d", result.Slot)
	}
}

func TestParseRawNumber_Uint64(t *testing.T) {
	result, err := ParseRawNumber[uint64](model.RawResult(`18446744073709551615`))
	if err != nil {
		t.Fatalf("ParseRawNumber: %v", err)
	}
	if result != ^uint64(0) {
		t.Fatalf("unexpected result: %d", result)
	}
}

func TestParseRawNumber_Int64(t *testing.T) {
	result, err := ParseRawNumber[int64](model.RawResult(`-42`))
	if err != nil {
		t.Fatalf("ParseRawNumber: %v", err)
	}
	if result != -42 {
		t.Fatalf("unexpected result: %d", result)
	}
}

func TestParseRawNumber_Float64(t *testing.T) {
	result, err := ParseRawNumber[float64](model.RawResult(`1.25`))
	if err != nil {
		t.Fatalf("ParseRawNumber: %v", err)
	}
	if result != 1.25 {
		t.Fatalf("unexpected result: %f", result)
	}
}

func TestParseRawStringAndBool(t *testing.T) {
	text, err := ParseRawString(model.RawResult(`"ok"`))
	if err != nil {
		t.Fatalf("ParseRawString: %v", err)
	}
	if text != "ok" {
		t.Fatalf("unexpected string: %s", text)
	}

	value, err := ParseRawBool(model.RawResult(`true`))
	if err != nil {
		t.Fatalf("ParseRawBool: %v", err)
	}
	if !value {
		t.Fatal("expected true")
	}
}
