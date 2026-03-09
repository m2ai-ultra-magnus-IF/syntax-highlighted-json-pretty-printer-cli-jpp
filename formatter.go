package main

import (
	"fmt"
	"sort"
	"strings"
)

const maxDepth = 1000

// Formatter handles JSON pretty-printing
type Formatter struct {
	config Config
}

// NewFormatter creates a new Formatter with the given config
func NewFormatter(config Config) *Formatter {
	return &Formatter{config: config}
}

// Format formats a parsed JSON value into a string with highlighting
func (f *Formatter) Format(value interface{}, h *Highlighter) (string, error) {
	var sb strings.Builder
	if err := f.writeValue(&sb, value, 0, h); err != nil {
		return "", err
	}
	return sb.String(), nil
}

func (f *Formatter) indent(depth int) string {
	if f.config.Compact {
		return ""
	}
	return strings.Repeat(" ", f.config.IndentSize*depth)
}

func (f *Formatter) newline() string {
	if f.config.Compact {
		return ""
	}
	return "\n"
}

func (f *Formatter) space() string {
	if f.config.Compact {
		return ""
	}
	return " "
}

func (f *Formatter) writeValue(sb *strings.Builder, value interface{}, depth int, h *Highlighter) error {
	if depth > maxDepth {
		return &JPPError{Message: fmt.Sprintf("Error: JSON nesting depth exceeds maximum allowed (%d levels)", maxDepth)}
	}
	switch v := value.(type) {
	case map[string]interface{}:
		return f.writeObject(sb, v, depth, h)
	case []interface{}:
		return f.writeArray(sb, v, depth, h)
	case string:
		sb.WriteString(h.String(`"` + escapeString(v) + `"`))
	case float64:
		sb.WriteString(h.Number(formatNumber(v)))
	case bool:
		if v {
			sb.WriteString(h.BoolNull("true"))
		} else {
			sb.WriteString(h.BoolNull("false"))
		}
	case nil:
		sb.WriteString(h.BoolNull("null"))
	}
	return nil
}

func (f *Formatter) writeObject(sb *strings.Builder, obj map[string]interface{}, depth int, h *Highlighter) error {
	sb.WriteString(h.Structural("{"))
	if len(obj) == 0 {
		sb.WriteString(h.Structural("}"))
		return nil
	}
	sb.WriteString(f.newline())

	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	if f.config.SortKeys {
		sort.Strings(keys)
	}

	for i, key := range keys {
		sb.WriteString(f.indent(depth + 1))
		sb.WriteString(h.Key(`"` + escapeString(key) + `"`))
		sb.WriteString(h.Structural(":"))
		sb.WriteString(f.space())
		if err := f.writeValue(sb, obj[key], depth+1, h); err != nil {
			return err
		}
		if i < len(keys)-1 {
			sb.WriteString(h.Structural(","))
		}
		sb.WriteString(f.newline())
	}

	sb.WriteString(f.indent(depth))
	sb.WriteString(h.Structural("}"))
	return nil
}

func (f *Formatter) writeArray(sb *strings.Builder, arr []interface{}, depth int, h *Highlighter) error {
	sb.WriteString(h.Structural("["))
	if len(arr) == 0 {
		sb.WriteString(h.Structural("]"))
		return nil
	}
	sb.WriteString(f.newline())

	for i, item := range arr {
		sb.WriteString(f.indent(depth + 1))
		if err := f.writeValue(sb, item, depth+1, h); err != nil {
			return err
		}
		if i < len(arr)-1 {
			sb.WriteString(h.Structural(","))
		}
		sb.WriteString(f.newline())
	}

	sb.WriteString(f.indent(depth))
	sb.WriteString(h.Structural("]"))
	return nil
}

// escapeString escapes special characters in JSON strings per RFC 8259
func escapeString(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch {
		case r == '"':
			sb.WriteString(`\"`)
		case r == '\\':
			sb.WriteString(`\\`)
		case r == '\n':
			sb.WriteString(`\n`)
		case r == '\r':
			sb.WriteString(`\r`)
		case r == '\t':
			sb.WriteString(`\t`)
		case r == '\b':
			sb.WriteString(`\b`)
		case r == '\f':
			sb.WriteString(`\f`)
		case r < 0x20:
			// Control characters U+0000-U+001F
			sb.WriteString(fmt.Sprintf(`\u%04x`, r))
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// formatNumber formats a float64 as a JSON number
func formatNumber(f float64) string {
	if f == float64(int64(f)) {
		return fmt.Sprintf("%.0f", f)
	}
	return fmt.Sprintf("%g", f)
}
