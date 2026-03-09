package main

import (
	"encoding/json"
)

// ParseJSON parses JSON bytes into an interface{} value
func ParseJSON(data []byte) (interface{}, error) {
	var result interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, FormatJSONError(err, data)
	}
	return result, nil
}
