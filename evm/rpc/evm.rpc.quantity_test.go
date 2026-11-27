package rpc

import (
	"errors"
	"testing"
)

func TestHexQuantityHelpers(t *testing.T) {
	if got := ToHexQuantity(255); got != "0xff" {
		t.Fatalf("ToHexQuantity: %s", got)
	}
	if got := DecimalStringToHexQuantity("255"); got != "0xff" {
		t.Fatalf("DecimalStringToHexQuantity: %s", got)
	}
	if got := DecimalStringToHexQuantityOrDefault("0x10"); got != "0x10" {
		t.Fatalf("DecimalStringToHexQuantityOrDefault existing hex: %s", got)
	}
	if got := DecimalStringToHexQuantityOrDefault("16"); got != "0x10" {
		t.Fatalf("DecimalStringToHexQuantityOrDefault decimal: %s", got)
	}
}

func TestDecimalStringToHexQuantity_Uint256Boundaries(t *testing.T) {
	const (
		maxDecimal      = "115792089237316195423570985008687907853269984665640564039457584007913129639935"
		overflowDecimal = "115792089237316195423570985008687907853269984665640564039457584007913129639936"
		maxHex          = "0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
	)

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "zero", value: "0", want: "0x0"},
		{name: "leading zeros", value: "000255", want: "0xff"},
		{name: "maximum", value: maxDecimal, want: maxHex},
		{name: "overflow", value: overflowDecimal, want: ""},
		{name: "negative", value: "-1", want: ""},
		{name: "empty", value: "", want: ""},
		{name: "malformed", value: "12x", want: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := DecimalStringToHexQuantity(test.value); got != test.want {
				t.Fatalf("DecimalStringToHexQuantity(%q): want %q, got %q", test.value, test.want, got)
			}
		})
	}
}

func TestNormalizeQuantityCanonicalizesUnsignedDecimalAndHex(t *testing.T) {
	for _, test := range []struct{ value, want string }{{"0", "0x0"}, {"16", "0x10"}, {"0x000A", "0xa"}, {"1000000000000000000", "0xde0b6b3a7640000"}} {
		result, err := normalizeQuantity(call, "value", test.value)
		if err != nil || result != test.want {
			t.Fatalf("normalize(%q)=%q,%v; want %q", test.value, result, err, test.want)
		}
	}
	for _, value := range []string{"", "-1", "+1", " 1", "1 ", "0x", "0xzz", "1_000", "0X1"} {
		if _, err := normalizeQuantity(call, "value", value); !errors.Is(err, ErrInvalidQuery) {
			t.Fatalf("normalize(%q) error=%v", value, err)
		}
	}
}
