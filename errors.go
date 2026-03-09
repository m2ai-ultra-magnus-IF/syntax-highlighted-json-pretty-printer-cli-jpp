package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// JPPError represents a user-friendly error
type JPPError struct {
	Message string
}

func (e *JPPError) Error() string {
	return e.Message
}

// FormatJSONError creates a user-friendly error from a JSON parsing error
func FormatJSONError(err error, input []byte) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if msg == "unexpected end of JSON input" {
		return &JPPError{Message: "Error: Unexpected end of JSON input - the input may be truncated or empty"}
	}

	if syntaxErr, ok := err.(*json.SyntaxError); ok {
		line, col := getLineCol(input, syntaxErr.Offset)
		detail := extractSyntaxMsg(err.Error())
		return &JPPError{
			Message: fmt.Sprintf("Error: Invalid JSON at line %d, column %d: %s", line, col, detail),
		}
	}

	return &JPPError{Message: fmt.Sprintf("Error: Failed to parse JSON: %v", err)}
}

// getLineCol converts a byte offset to line/column numbers
func getLineCol(input []byte, offset int64) (int, int) {
	if offset <= 0 || int(offset) > len(input) {
		return 1, 1
	}
	line := 1
	col := 1
	for i := int64(0); i < offset && i < int64(len(input)); i++ {
		if input[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

func extractSyntaxMsg(msg string) string {
	if idx := strings.LastIndex(msg, ": "); idx != -1 {
		return msg[idx+2:]
	}
	return msg
}

// ErrEmptyInput is returned when input is empty
var ErrEmptyInput = &JPPError{Message: "Error: No input provided. Use 'jpp <file>' or pipe JSON via stdin.\nRun 'jpp -help' for usage information."}
