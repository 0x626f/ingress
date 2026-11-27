package rpc

import (
	"fmt"
)

func requireQueryField(method, field, value string) error {
	if value == "" {
		return fmt.Errorf("%s: %s is required", method, field)
	}
	return nil
}

func addOptionalString(fields map[string]string, field, value string) {
	if value != "" {
		fields[field] = value
	}
}

func addOptionalQuantity(fields map[string]string, method, field, value string) error {
	if value == "" {
		return nil
	}

	quantity := stringToHexOrDefault(value)
	if quantity == "" {
		return fmt.Errorf("%s: %s must be a decimal or 0x-prefixed quantity", method, field)
	}
	fields[field] = quantity
	return nil
}
