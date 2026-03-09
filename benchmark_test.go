package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// generateTestJSON creates JSON of varying sizes for benchmarking
func generateTestJSON(numItems int) []byte {
	var sb strings.Builder
	sb.WriteString(`{"users":[`)
	for i := 0; i < numItems; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, `{"id":%d,"name":"User%d","email":"user%d@example.com","active":true,"score":%.2f}`,
			i, i, i, float64(i)*3.14)
	}
	sb.WriteString(`]}`)
	return []byte(sb.String())
}

// BenchmarkFormatterSmall benchmarks formatting small JSON (< 1KB)
func BenchmarkFormatterSmall(b *testing.B) {
	data := generateTestJSON(10)
	parsed, err := ParseJSON(data)
	if err != nil {
		b.Fatal(err)
	}

	config := DefaultConfig()
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(false)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFormatterMedium benchmarks formatting medium JSON (~100KB)
func BenchmarkFormatterMedium(b *testing.B) {
	data := generateTestJSON(1000)
	parsed, err := ParseJSON(data)
	if err != nil {
		b.Fatal(err)
	}

	config := DefaultConfig()
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(false)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFormatterLarge benchmarks formatting large JSON (~1MB)
func BenchmarkFormatterLarge(b *testing.B) {
	data := generateTestJSON(10000)
	parsed, err := ParseJSON(data)
	if err != nil {
		b.Fatal(err)
	}

	config := DefaultConfig()
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(false)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFormatterWithColor benchmarks formatting with syntax highlighting
func BenchmarkFormatterWithColor(b *testing.B) {
	data := generateTestJSON(1000)
	parsed, err := ParseJSON(data)
	if err != nil {
		b.Fatal(err)
	}

	config := DefaultConfig()
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(false) // Colors enabled

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFormatterNoColor benchmarks formatting without syntax highlighting
func BenchmarkFormatterNoColor(b *testing.B) {
	data := generateTestJSON(1000)
	parsed, err := ParseJSON(data)
	if err != nil {
		b.Fatal(err)
	}

	config := DefaultConfig()
	config.NoColor = true
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(true) // Colors disabled

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFormatterCompact benchmarks compact mode formatting
func BenchmarkFormatterCompact(b *testing.B) {
	data := generateTestJSON(1000)
	parsed, err := ParseJSON(data)
	if err != nil {
		b.Fatal(err)
	}

	config := DefaultConfig()
	config.Compact = true
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(false)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFormatterSortKeys benchmarks formatting with sorted keys
func BenchmarkFormatterSortKeys(b *testing.B) {
	data := generateTestJSON(1000)
	parsed, err := ParseJSON(data)
	if err != nil {
		b.Fatal(err)
	}

	config := DefaultConfig()
	config.SortKeys = true
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(false)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkParseJSON benchmarks JSON parsing
func BenchmarkParseJSON(b *testing.B) {
	data := generateTestJSON(1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseJSON(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkReadInputStdin benchmarks reading from stdin simulation
func BenchmarkReadInputStdin(b *testing.B) {
	// This benchmarks the ReadInput function with varying sizes
	data := generateTestJSON(1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate encoding detection
		_, err := detectAndConvertEncoding(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkEndToEndSmall benchmarks complete processing pipeline for small files
func BenchmarkEndToEndSmall(b *testing.B) {
	data := generateTestJSON(10)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parsed, err := ParseJSON(data)
		if err != nil {
			b.Fatal(err)
		}

		config := DefaultConfig()
		formatter := NewFormatter(config)
		highlighter := NewHighlighter(false)

		_, err = formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkEndToEndMedium benchmarks complete processing pipeline for medium files
func BenchmarkEndToEndMedium(b *testing.B) {
	data := generateTestJSON(1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parsed, err := ParseJSON(data)
		if err != nil {
			b.Fatal(err)
		}

		config := DefaultConfig()
		formatter := NewFormatter(config)
		highlighter := NewHighlighter(false)

		_, err = formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkEndToEndLarge benchmarks complete processing pipeline for large files
func BenchmarkEndToEndLarge(b *testing.B) {
	data := generateTestJSON(10000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parsed, err := ParseJSON(data)
		if err != nil {
			b.Fatal(err)
		}

		config := DefaultConfig()
		formatter := NewFormatter(config)
		highlighter := NewHighlighter(false)

		_, err = formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkMemoryAllocation benchmarks memory allocation patterns
func BenchmarkMemoryAllocation(b *testing.B) {
	data := generateTestJSON(500)
	parsed, err := ParseJSON(data)
	if err != nil {
		b.Fatal(err)
	}

	config := DefaultConfig()
	formatter := NewFormatter(config)
	highlighter := NewHighlighter(false)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var buf bytes.Buffer
		output, err := formatter.Format(parsed, highlighter)
		if err != nil {
			b.Fatal(err)
		}
		buf.WriteString(output)
	}
}
