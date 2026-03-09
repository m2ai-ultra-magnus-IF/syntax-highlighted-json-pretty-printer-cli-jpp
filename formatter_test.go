package main

import (
	"strings"
	"testing"
)

func TestFormatter_Format(t *testing.T) {
	tests := []struct {
		name     string
		config   Config
		input    interface{}
		contains []string // strings that should be in output
	}{
		{
			name:   "simple object",
			config: Config{IndentSize: 2, NoColor: true},
			input:  map[string]interface{}{"key": "value"},
			contains: []string{
				`"key"`,
				`"value"`,
				`{`,
				`}`,
			},
		},
		{
			name:   "simple array",
			config: Config{IndentSize: 2, NoColor: true},
			input:  []interface{}{"first", "second"},
			contains: []string{
				`"first"`,
				`"second"`,
				`[`,
				`]`,
			},
		},
		{
			name:   "nested object",
			config: Config{IndentSize: 2, NoColor: true},
			input: map[string]interface{}{
				"outer": map[string]interface{}{
					"inner": "value",
				},
			},
			contains: []string{
				`"outer"`,
				`"inner"`,
				`"value"`,
			},
		},
		{
			name:   "all value types",
			config: Config{IndentSize: 2, NoColor: true},
			input: map[string]interface{}{
				"string":  "text",
				"number":  42.0,
				"boolean": true,
				"null":    nil,
			},
			contains: []string{
				`"string"`,
				`"text"`,
				`"number"`,
				`42`,
				`"boolean"`,
				`true`,
				`"null"`,
				`null`,
			},
		},
		{
			name:   "compact mode",
			config: Config{Compact: true, NoColor: true},
			input: map[string]interface{}{
				"key": "value",
			},
			contains: []string{
				`{"key":"value"}`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatter := NewFormatter(tt.config)
			highlighter := NewHighlighter(tt.config.NoColor)

			result, err := formatter.Format(tt.input, highlighter)
			if err != nil {
				t.Errorf("Format() error = %v", err)
				return
			}

			for _, expected := range tt.contains {
				if !strings.Contains(result, expected) {
					t.Errorf("Format() output missing expected string: %q\nGot: %s", expected, result)
				}
			}
		})
	}
}

func TestFormatter_FormatWithSortKeys(t *testing.T) {
	config := Config{
		IndentSize: 2,
		NoColor:    true,
		SortKeys:   true,
	}

	input := map[string]interface{}{
		"zebra":  1.0,
		"apple":  2.0,
		"banana": 3.0,
	}

	formatter := NewFormatter(config)
	highlighter := NewHighlighter(config.NoColor)

	result, err := formatter.Format(input, highlighter)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	// Check that keys appear in sorted order
	applePos := strings.Index(result, `"apple"`)
	bananaPos := strings.Index(result, `"banana"`)
	zebraPos := strings.Index(result, `"zebra"`)

	if applePos == -1 || bananaPos == -1 || zebraPos == -1 {
		t.Fatalf("Format() missing keys in output: %s", result)
	}

	if !(applePos < bananaPos && bananaPos < zebraPos) {
		t.Errorf("Format() keys not sorted: apple@%d, banana@%d, zebra@%d\nOutput: %s",
			applePos, bananaPos, zebraPos, result)
	}
}

func TestFormatter_IndentSize(t *testing.T) {
	tests := []struct {
		name       string
		indentSize int
		input      interface{}
		wantIndent string
	}{
		{
			name:       "2-space indent",
			indentSize: 2,
			input:      map[string]interface{}{"key": "value"},
			wantIndent: "  ", // 2 spaces
		},
		{
			name:       "4-space indent",
			indentSize: 4,
			input:      map[string]interface{}{"key": "value"},
			wantIndent: "    ", // 4 spaces
		},
		{
			name:       "0-space indent",
			indentSize: 0,
			input:      map[string]interface{}{"key": "value"},
			wantIndent: "", // no indent
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config{
				IndentSize: tt.indentSize,
				NoColor:    true,
			}

			formatter := NewFormatter(config)
			highlighter := NewHighlighter(config.NoColor)

			result, err := formatter.Format(tt.input, highlighter)
			if err != nil {
				t.Errorf("Format() error = %v", err)
				return
			}

			// Check that proper indentation exists (if indent > 0)
			if tt.indentSize > 0 {
				if !strings.Contains(result, tt.wantIndent) {
					t.Errorf("Format() does not contain expected indent spaces\nGot: %q", result)
				}
			}
		})
	}
}

func TestFormatter_MaxDepth(t *testing.T) {
	config := Config{IndentSize: 2, NoColor: true}

	// Create deeply nested structure exceeding maxDepth (1000)
	var createDeepNest func(depth int) interface{}
	createDeepNest = func(depth int) interface{} {
		if depth > 1001 {
			return "leaf"
		}
		return map[string]interface{}{
			"nested": createDeepNest(depth + 1),
		}
	}

	input := createDeepNest(0)

	formatter := NewFormatter(config)
	highlighter := NewHighlighter(config.NoColor)

	_, err := formatter.Format(input, highlighter)
	if err == nil {
		t.Error("Format() expected error for exceeding max depth, got nil")
	}

	if err != nil && !strings.Contains(err.Error(), "nesting depth") {
		t.Errorf("Format() expected depth error, got: %v", err)
	}
}

func TestFormatter_EmptyStructures(t *testing.T) {
	tests := []struct {
		name   string
		input  interface{}
		expect string
	}{
		{
			name:   "empty object",
			input:  map[string]interface{}{},
			expect: "{}",
		},
		{
			name:   "empty array",
			input:  []interface{}{},
			expect: "[]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config{IndentSize: 2, NoColor: true}
			formatter := NewFormatter(config)
			highlighter := NewHighlighter(config.NoColor)

			result, err := formatter.Format(tt.input, highlighter)
			if err != nil {
				t.Errorf("Format() error = %v", err)
				return
			}

			if !strings.Contains(result, tt.expect) {
				t.Errorf("Format() = %q, want to contain %q", result, tt.expect)
			}
		})
	}
}

func TestEscapeString(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "no escaping needed",
			input: "hello",
			want:  "hello",
		},
		{
			name:  "double quote",
			input: `say "hello"`,
			want:  `say \"hello\"`,
		},
		{
			name:  "backslash",
			input: `path\to\file`,
			want:  `path\\to\\file`,
		},
		{
			name:  "newline",
			input: "line1\nline2",
			want:  `line1\nline2`,
		},
		{
			name:  "tab",
			input: "col1\tcol2",
			want:  `col1\tcol2`,
		},
		{
			name:  "carriage return",
			input: "text\rmore",
			want:  `text\rmore`,
		},
		{
			name:  "multiple escapes",
			input: "\n\t\r",
			want:  `\n\t\r`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := escapeString(tt.input)
			if got != tt.want {
				t.Errorf("escapeString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		name  string
		input float64
		want  string
	}{
		{
			name:  "integer",
			input: 42.0,
			want:  "42",
		},
		{
			name:  "negative integer",
			input: -10.0,
			want:  "-10",
		},
		{
			name:  "float",
			input: 3.14,
			want:  "3.14",
		},
		{
			name:  "zero",
			input: 0.0,
			want:  "0",
		},
		{
			name:  "large number",
			input: 1000000.0,
			want:  "1e+06",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatNumber(tt.input)
			if got != tt.want {
				t.Errorf("formatNumber() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatter_ComplexNestedStructure(t *testing.T) {
	config := Config{IndentSize: 2, NoColor: true}

	input := map[string]interface{}{
		"users": []interface{}{
			map[string]interface{}{
				"id":   1.0,
				"name": "Alice",
				"profile": map[string]interface{}{
					"age":   30.0,
					"email": "alice@example.com",
				},
			},
			map[string]interface{}{
				"id":   2.0,
				"name": "Bob",
				"profile": map[string]interface{}{
					"age":   25.0,
					"email": "bob@example.com",
				},
			},
		},
		"meta": map[string]interface{}{
			"total": 2.0,
			"page":  1.0,
		},
	}

	formatter := NewFormatter(config)
	highlighter := NewHighlighter(config.NoColor)

	result, err := formatter.Format(input, highlighter)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	expectedParts := []string{
		`"users"`,
		`"id"`,
		`"name"`,
		`"Alice"`,
		`"Bob"`,
		`"profile"`,
		`"age"`,
		`"email"`,
		`"meta"`,
		`"total"`,
		`"page"`,
	}

	for _, part := range expectedParts {
		if !strings.Contains(result, part) {
			t.Errorf("Format() missing expected part: %q\nOutput: %s", part, result)
		}
	}
}

func BenchmarkFormatter_SmallObject(b *testing.B) {
	config := Config{IndentSize: 2, NoColor: true}
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(config.NoColor)

	input := map[string]interface{}{
		"name": "test",
		"age":  30.0,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = formatter.Format(input, highlighter)
	}
}

func BenchmarkFormatter_LargeObject(b *testing.B) {
	config := Config{IndentSize: 2, NoColor: true}
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(config.NoColor)

	// Create a large object with 100 keys
	input := make(map[string]interface{})
	for i := 0; i < 100; i++ {
		input[string(rune('a'+i%26))+string(i)] = map[string]interface{}{
			"value": float64(i),
			"name":  "item" + string(rune('0'+i%10)),
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = formatter.Format(input, highlighter)
	}
}

func BenchmarkFormatter_CompactMode(b *testing.B) {
	config := Config{Compact: true, NoColor: true}
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(config.NoColor)

	input := map[string]interface{}{
		"name":  "test",
		"age":   30.0,
		"email": "test@example.com",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = formatter.Format(input, highlighter)
	}
}
