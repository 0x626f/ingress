package rpc

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/holiman/uint256"
)

func getOrDefault(def, value string) string {
	if value != "" {
		return value
	}
	return def
}

func getFirstOrDefault(def string, values ...string) string {
	if len(values) > 0 {
		return values[0]
	}
	return def
}

func toHex(n uint64) string {
	return "0x" + strconv.FormatUint(n, 16)
}

func fromHex(s string) (uint64, error) {
	s = strings.TrimPrefix(s, "0x")
	return strconv.ParseUint(s, 16, 64)
}

func stringToHex(s string) string {
	var n uint256.Int
	if err := n.SetFromDecimal(s); err != nil {
		return ""
	}
	return n.Hex()
}

func stringToHexOrDefault(s string) string {
	if strings.HasPrefix(s, "0x") {
		return s
	}
	return stringToHex(s)
}

// ToHexQuantity converts a uint64 to an EVM 0x-prefixed hex quantity.
func ToHexQuantity(value uint64) string {
	return toHex(value)
}

// DecimalStringToHexQuantity converts a decimal string to an EVM 0x-prefixed
// hex quantity. It returns an empty string when the decimal input is invalid
// or exceeds the EVM uint256 range.
func DecimalStringToHexQuantity(value string) string {
	return stringToHex(value)
}

// DecimalStringToHexQuantityOrDefault returns value unchanged when it already
// has a 0x prefix, otherwise it converts the decimal string to a hex quantity.
func DecimalStringToHexQuantityOrDefault(value string) string {
	return stringToHexOrDefault(value)
}

// normalizeQuantity accepts unsigned decimal or hex and emits a canonical quantity.
func normalizeQuantity(method, field, value string) (string, error) {
	base := 10
	digits := value
	if strings.HasPrefix(value, "0x") {
		base, digits = 16, value[2:]
	}
	if digits == "" || strings.ContainsAny(digits, "+- \t\r\n_") {
		return "", invalidQueryError{fmt.Sprintf("%s: %s must be a decimal or 0x-prefixed quantity", method, field)}
	}
	number, ok := new(big.Int).SetString(digits, base)
	if !ok || number.Sign() < 0 {
		return "", invalidQueryError{fmt.Sprintf("%s: %s must be a decimal or 0x-prefixed quantity", method, field)}
	}
	return "0x" + number.Text(16), nil
}
