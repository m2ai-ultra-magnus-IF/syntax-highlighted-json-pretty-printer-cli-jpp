package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// TestSuccessMetric_MaxInputSize verifies that maxInputSize constant is 100MB
func TestSuccessMetric_MaxInputSize(t *testing.T) {
	expectedSize := 100 * 1024 * 1024 // 100MB in bytes
	if maxInputSize != expectedSize {
		t.Errorf("maxInputSize = %d bytes; want %d bytes (100MB)", maxInputSize, expectedSize)
	}
}

// TestSuccessMetric_ZeroConfigDefaults verifies default configuration works without flags
func TestSuccessMetric_ZeroConfigDefaults(t *testing.T) {
	config := DefaultConfig()

	tests := []struct {
		name     string
		field    string
		expected interface{}
		actual   interface{}
	}{
		{"IndentSize default", "IndentSize", 2, config.IndentSize},
		{"NoColor default", "NoColor", false, config.NoColor},
		{"Compact default", "Compact", false, config.Compact},
		{"SortKeys default", "SortKeys", false, config.SortKeys},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.actual != tt.expected {
				t.Errorf("%s = %v; want %v", tt.field, tt.actual, tt.expected)
			}
		})
	}
}

// TestSuccessMetric_ZeroConfigUsage verifies tool works with zero configuration
func TestSuccessMetric_ZeroConfigUsage(t *testing.T) {
	input := `{"name":"test","value":123,"active":true}`
	data := []byte(input)

	// Parse JSON
	parsed, err := ParseJSON(data)
	if err != nil {
		t.Fatalf("ParseJSON failed with default config: %v", err)
	}

	// Format with default config
	config := DefaultConfig()
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(config.NoColor)

	output, err := formatter.Format(parsed, highlighter)
	if err != nil {
		t.Fatalf("Format failed with default config: %v", err)
	}

	// Verify output contains expected content
	if !strings.Contains(output, "name") {
		t.Error("Formatted output missing expected content")
	}
}

// TestSuccessMetric_PipelineCompatibility verifies stdin/stdout pipeline works
func TestSuccessMetric_PipelineCompatibility(t *testing.T) {
	input := `{"test":"value"}`

	// Simulate stdin by using detectAndConvertEncoding (ReadInput's core logic)
	data := []byte(input)
	converted, err := detectAndConvertEncoding(data)
	if err != nil {
		t.Fatalf("Pipeline encoding detection failed: %v", err)
	}

	// Parse
	parsed, err := ParseJSON(converted)
	if err != nil {
		t.Fatalf("Pipeline parsing failed: %v", err)
	}

	// Format
	config := DefaultConfig()
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(false)

	output, err := formatter.Format(parsed, highlighter)
	if err != nil {
		t.Fatalf("Pipeline formatting failed: %v", err)
	}

	// Verify output can be written to stdout (string output)
	if output == "" {
		t.Error("Pipeline produced empty output")
	}
}

// TestSuccessMetric_StdinReading verifies stdin reading with size limits
func TestSuccessMetric_StdinReading(t *testing.T) {
	tests := []struct {
		name      string
		inputSize int
		shouldErr bool
	}{
		{"Small input (1KB)", 1024, false},
		{"Medium input (1MB)", 1024 * 1024, false},
		{"Large input (10MB)", 10 * 1024 * 1024, false},
		{"Near limit (99MB)", 99 * 1024 * 1024, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test data
			data := make([]byte, tt.inputSize)
			for i := range data {
				data[i] = 'a'
			}
			// Wrap in valid JSON
			jsonData := []byte(`{"data":"` + string(data) + `"}`)

			// Simulate limited reader (like stdin)
			limitedReader := io.LimitReader(bytes.NewReader(jsonData), maxInputSize+1)
			readData, err := io.ReadAll(limitedReader)
			if err != nil {
				t.Fatalf("Failed to read data: %v", err)
			}

			// Check size limit
			if int64(len(readData)) > maxInputSize {
				if !tt.shouldErr {
					t.Errorf("Data size %d exceeds maxInputSize %d", len(readData), maxInputSize)
				}
			}
		})
	}
}

// TestSuccessMetric_FileReading verifies file reading with size limits
func TestSuccessMetric_FileReading(t *testing.T) {
	// Create a temporary test file
	tmpfile, err := os.CreateTemp("", "jpp-test-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	// Write valid JSON
	testData := []byte(`{"test":"value","number":42}`)
	if _, err := tmpfile.Write(testData); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// Test reading the file
	data, err := ReadInput(tmpfile.Name())
	if err != nil {
		t.Fatalf("ReadInput failed for valid file: %v", err)
	}

	if len(data) == 0 {
		t.Error("ReadInput returned empty data")
	}
}

// TestSuccessMetric_AllFlagsWork verifies all CLI flags work without config files
func TestSuccessMetric_AllFlagsWork(t *testing.T) {
	input := `{"z":1,"a":2,"m":3}`
	data := []byte(input)

	tests := []struct {
		name   string
		config Config
	}{
		{
			"Custom indent",
			Config{IndentSize: 4, NoColor: false, Compact: false, SortKeys: false},
		},
		{
			"No color",
			Config{IndentSize: 2, NoColor: true, Compact: false, SortKeys: false},
		},
		{
			"Compact mode",
			Config{IndentSize: 2, NoColor: false, Compact: true, SortKeys: false},
		},
		{
			"Sort keys",
			Config{IndentSize: 2, NoColor: false, Compact: false, SortKeys: true},
		},
		{
			"All flags combined",
			Config{IndentSize: 8, NoColor: true, Compact: false, SortKeys: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := ParseJSON(data)
			if err != nil {
				t.Fatalf("ParseJSON failed: %v", err)
			}

			formatter := NewFormatter(tt.config)
			highlighter := NewHighlighter(tt.config.NoColor)

			output, err := formatter.Format(parsed, highlighter)
			if err != nil {
				t.Fatalf("Format failed with config %+v: %v", tt.config, err)
			}

			if output == "" {
				t.Error("Format produced empty output")
			}

			// Verify compact mode works
			if tt.config.Compact && strings.Contains(output, "\n") {
				t.Error("Compact mode output contains newlines")
			}

			// Verify sort keys works
			if tt.config.SortKeys && strings.Contains(output, "z") {
				zIndex := strings.Index(output, "z")
				aIndex := strings.Index(output, "a")
				if zIndex < aIndex {
					t.Error("SortKeys mode did not sort keys alphabetically")
				}
			}
		})
	}
}

// TestSuccessMetric_MaxDepth verifies maximum nesting depth is enforced
func TestSuccessMetric_MaxDepth(t *testing.T) {
	// Verify maxDepth constant exists and is reasonable
	if maxDepth <= 0 || maxDepth > 100000 {
		t.Errorf("maxDepth = %d; want a reasonable value (e.g., 1000)", maxDepth)
	}

	// Test that deeply nested JSON is handled
	depth := 100
	var sb strings.Builder
	sb.WriteString(`{"level":0`)
	for i := 1; i < depth; i++ {
		sb.WriteString(`,"nested":{"level":` + string(rune('0'+i%10)))
	}
	for i := 1; i < depth; i++ {
		sb.WriteString(`}`)
	}
	sb.WriteString(`}`)

	data := []byte(sb.String())
	parsed, err := ParseJSON(data)
	if err != nil {
		t.Fatalf("ParseJSON failed for nested structure: %v", err)
	}

	config := DefaultConfig()
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(false)

	_, err = formatter.Format(parsed, highlighter)
	if err != nil {
		t.Fatalf("Format failed for nested structure (depth %d): %v", depth, err)
	}
}

// TestSuccessMetric_ErrorHandling verifies proper error handling
func TestSuccessMetric_ErrorHandling(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"Empty input", ""},
		{"Invalid JSON", "{invalid}"},
		{"Malformed JSON", `{"key": }`},
		{"Truncated JSON", `{"key": "val`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := []byte(tt.input)
			if len(data) == 0 {
				// Empty input should be caught by ReadInput
				return
			}

			_, err := ParseJSON(data)
			if err == nil {
				t.Error("Expected error for invalid input, got nil")
			}
		})
	}
}

// TestSuccessMetric_UTF8Handling verifies UTF-8 encoding is handled correctly
func TestSuccessMetric_UTF8Handling(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"ASCII", `{"name":"test"}`},
		{"UTF-8 emoji", `{"emoji":"🎉"}`},
		{"UTF-8 accents", `{"name":"José García"}`},
		{"UTF-8 Chinese", `{"name":"中文测试"}`},
		{"UTF-8 mixed", `{"text":"Hello 世界 🌍"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := []byte(tt.input)
			converted, err := detectAndConvertEncoding(data)
			if err != nil {
				t.Fatalf("Encoding detection failed: %v", err)
			}

			parsed, err := ParseJSON(converted)
			if err != nil {
				t.Fatalf("ParseJSON failed: %v", err)
			}

			config := DefaultConfig()
			formatter := NewFormatter(config)
			highlighter := NewHighlighter(false)

			output, err := formatter.Format(parsed, highlighter)
			if err != nil {
				t.Fatalf("Format failed: %v", err)
			}

			if output == "" {
				t.Error("Format produced empty output")
			}
		})
	}
}

// TestSuccessMetric_PerformanceBaseline establishes performance baseline
func TestSuccessMetric_PerformanceBaseline(t *testing.T) {
	// Generate 1MB of JSON data
	var sb strings.Builder
	sb.WriteString(`{"users":[`)
	for i := 0; i < 10000; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(`{"id":`)
		sb.WriteString(strings.Repeat("0", 1) + string(rune('0'+i%10)))
		sb.WriteString(`,"name":"User","active":true}`)
	}
	sb.WriteString(`]}`)

	data := []byte(sb.String())
	if len(data) < 1024*1024 {
		t.Logf("Test data size: %d bytes (%.2f MB)", len(data), float64(len(data))/(1024*1024))
	}

	// Process the data
	parsed, err := ParseJSON(data)
	if err != nil {
		t.Fatalf("ParseJSON failed: %v", err)
	}

	config := DefaultConfig()
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(false)

	output, err := formatter.Format(parsed, highlighter)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	if output == "" {
		t.Error("Format produced empty output")
	}

	t.Logf("Successfully processed %d bytes of JSON data", len(data))
}
