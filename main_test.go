package main

import (
	"testing"
)

func TestParseJSON_ValidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"simple object", `{"key": "value"}`},
		{"array", `[1, 2, 3]`},
		{"nested", `{"a": {"b": "c"}}`},
		{"null", `null`},
		{"boolean", `true`},
		{"number", `42`},
		{"empty object", `{}`},
		{"empty array", `[]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseJSON([]byte(tt.input))
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if result == nil && tt.input != "null" {
				t.Error("expected non-nil result")
			}
		})
	}
}

func TestParseJSON_InvalidInput(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expectErr bool
	}{
		{"invalid json", `{invalid}`, true},
		{"truncated", `{"key":`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseJSON([]byte(tt.input))
			if tt.expectErr && err == nil {
				t.Error("expected error for invalid JSON")
			}
		})
	}
}

func TestFormatter_BasicFormatting(t *testing.T) {
	config := DefaultConfig()
	f := NewFormatter(config)
	h := NewHighlighter(true) // no color for testing

	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{"null value", nil, "null"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"number int", float64(42), "42"},
		{"number float", float64(3.14), "3.14"},
		{"string", "hello", `"hello"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := f.Format(tt.input, h)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestFormatter_Compact(t *testing.T) {
	config := DefaultConfig()
	config.Compact = true
	f := NewFormatter(config)
	h := NewHighlighter(true)

	input := map[string]interface{}{
		"key": "value",
	}
	result, err := f.Format(input, h)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, c := range result {
		if c == '\n' {
			t.Error("compact mode should not have newlines")
		}
	}
}

func TestFormatter_SortKeys(t *testing.T) {
	config := DefaultConfig()
	config.SortKeys = true
	f := NewFormatter(config)
	h := NewHighlighter(true)

	input := map[string]interface{}{
		"z": 1,
		"a": 2,
		"m": 3,
	}
	result, err := f.Format(input, h)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	aIdx := -1
	mIdx := -1
	zIdx := -1
	for i, c := range result {
		if aIdx == -1 && c == 'a' {
			aIdx = i
		}
		if mIdx == -1 && c == 'm' {
			mIdx = i
		}
		if zIdx == -1 && c == 'z' {
			zIdx = i
		}
	}
	if !(aIdx < mIdx && mIdx < zIdx) {
		t.Errorf("keys not sorted: a=%d, m=%d, z=%d in:\n%s", aIdx, mIdx, zIdx, result)
	}
}

func TestFormatter_MaxDepth(t *testing.T) {
	config := DefaultConfig()
	f := NewFormatter(config)
	h := NewHighlighter(true)

	// Create deeply nested structure
	var nested interface{} = "leaf"
	for i := 0; i < maxDepth+10; i++ {
		nested = map[string]interface{}{"n": nested}
	}
	_, err := f.Format(nested, h)
	if err == nil {
		t.Error("expected error for deeply nested JSON")
	}
}

func TestEncodingDetection(t *testing.T) {
	// UTF-8 BOM
	input := []byte{0xEF, 0xBB, 0xBF, '{', '}'}
	result, err := detectAndConvertEncoding(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(result) != "{}" {
		t.Errorf("expected '{}', got %q", string(result))
	}
}

func TestEscapeString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`hello`, `hello`},
		{`say "hi"`, `say \"hi\"`},
		{"line\nbreak", `line\nbreak`},
		{"tab\there", `tab\there`},
		{"\b\f", `\b\f`},
		{"\x00\x01", `\u0000\u0001`},
	}

	for _, tt := range tests {
		result := escapeString(tt.input)
		if result != tt.expected {
			t.Errorf("escapeString(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestInputSizeLimit(t *testing.T) {
	// Verify maxInputSize constant is defined and reasonable
	if maxInputSize != 100*1024*1024 {
		t.Errorf("expected maxInputSize to be 100MB, got %d", maxInputSize)
	}
}

func TestIndentValidation(t *testing.T) {
	// Test that formatNumber works
	tests := []struct {
		input    float64
		expected string
	}{
		{42, "42"},
		{3.14, "3.14"},
		{0, "0"},
		{-1, "-1"},
	}
	for _, tt := range tests {
		result := formatNumber(tt.input)
		if result != tt.expected {
			t.Errorf("formatNumber(%v) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
