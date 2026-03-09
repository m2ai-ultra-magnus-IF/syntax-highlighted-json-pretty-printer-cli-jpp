# jpp Usage Guide

Comprehensive usage documentation for the jpp JSON Pretty Printer.

## Table of Contents

- [Basic Usage](#basic-usage)
- [Command-Line Options](#command-line-options)
- [Input Methods](#input-methods)
- [Output Formatting](#output-formatting)
- [Syntax Highlighting](#syntax-highlighting)
- [Advanced Examples](#advanced-examples)
- [Common Workflows](#common-workflows)
- [Troubleshooting](#troubleshooting)

## Basic Usage

### Quick Start

```bash
# From stdin
echo '{"name":"Alice","age":30}' | jpp

# From file
jpp data.json

# Get help
jpp --help

# Check version
jpp --version
```

### First Steps

1. **Install jpp** (see README.md for installation instructions)
2. **Create a test JSON file**:
   ```bash
   echo '{"users":[{"name":"Alice","age":30},{"name":"Bob","age":25}]}' > test.json
   ```
3. **Format it**:
   ```bash
   jpp test.json
   ```

## Command-Line Options

### `-indent N`

Set the number of spaces for indentation (0-16, default: 2).

```bash
# Default 2-space indentation
jpp data.json

# 4-space indentation
jpp -indent 4 data.json

# No indentation (still pretty-printed with newlines)
jpp -indent 0 data.json

# Tab-like indentation
jpp -indent 8 data.json
```

**Output comparison:**

```json
// -indent 2 (default)
{
  "name": "Alice",
  "age": 30
}

// -indent 4
{
    "name": "Alice",
    "age": 30
}
```

### `-compact`

Remove all whitespace and newlines for minimal JSON size.

```bash
# Minify JSON
jpp -compact data.json

# Minify and save to file
jpp -compact data.json > minified.json
```

**Output:**

```json
{"name":"Alice","age":30}
```

**Use cases:**
- Reducing file size for transmission
- API payloads
- Embedded JSON in configuration files
- Comparing JSON content (hash generation)

### `-sort-keys`

Sort object keys alphabetically for consistent output.

```bash
# Sort keys
jpp -sort-keys data.json

# Useful for version control
jpp -sort-keys config.json > config.formatted.json
```

**Before:**
```json
{
  "zebra": 1,
  "apple": 2,
  "banana": 3
}
```

**After:**
```json
{
  "apple": 2,
  "banana": 3,
  "zebra": 1
}
```

**Use cases:**
- Deterministic output for version control
- Comparing JSON files with diff
- Canonical JSON representation
- Configuration file normalization

### `-no-color`

Disable syntax highlighting (useful for piping to files or non-TTY output).

```bash
# Without colors
jpp -no-color data.json

# Save to file without ANSI codes
jpp -no-color data.json > formatted.json
```

**Note:** Colors are automatically disabled when output is not a TTY.

## Input Methods

### 1. Standard Input (stdin)

```bash
# From echo
echo '{"key":"value"}' | jpp

# From heredoc
jpp <<EOF
{
  "name": "Alice",
  "age": 30
}
EOF

# From command output
curl -s https://api.example.com/data | jpp

# From another program
cat data.json | jpp
```

### 2. File Input

```bash
# Single file argument
jpp data.json

# With path
jpp /path/to/data.json

# With relative path
jpp ./config/settings.json
```

### 3. Process Substitution

```bash
# Compare two JSON files
diff <(jpp -sort-keys file1.json) <(jpp -sort-keys file2.json)

# Use output in another command
grep "specific_key" <(jpp data.json)
```

## Output Formatting

### Pretty Printing

Default behavior formats JSON with proper indentation and newlines:

```json
{
  "person": {
    "name": "Alice",
    "age": 30,
    "hobbies": [
      "reading",
      "hiking",
      "coding"
    ]
  }
}
```

### Arrays

Arrays are formatted with one element per line:

```json
[
  "first",
  "second",
  "third"
]
```

### Nested Structures

Deep nesting is preserved with proper indentation:

```json
{
  "level1": {
    "level2": {
      "level3": {
        "value": "deep"
      }
    }
  }
}
```

**Note:** Maximum nesting depth is 1000 levels.

## Syntax Highlighting

### Color Scheme

| Element | Color | Example |
|---------|-------|---------|
| Object keys | Blue | `"name"` |
| String values | Green | `"Alice"` |
| Numbers | Yellow | `42`, `3.14` |
| Booleans/null | Red | `true`, `false`, `null` |
| Structural | White | `{`, `}`, `[`, `]`, `:`, `,` |

### Example

```json
{
  "name": "Alice",        // key in blue, value in green
  "age": 30,              // key in blue, value in yellow
  "active": true,         // key in blue, value in red
  "account": null         // key in blue, value in red
}
```

### Disabling Colors

Colors are automatically disabled when:
- Output is not a TTY (e.g., piped to a file)
- The `-no-color` flag is used
- The `NO_COLOR` environment variable is set

```bash
# Force no colors
NO_COLOR=1 jpp data.json

# Or use flag
jpp -no-color data.json
```

## Advanced Examples

### 1. API Response Formatting

```bash
# Format API response
curl -s https://api.github.com/users/octocat | jpp

# With authentication
curl -s -H "Authorization: Bearer $TOKEN" \
  https://api.example.com/data | jpp

# POST request with formatted response
curl -s -X POST https://api.example.com/data \
  -H "Content-Type: application/json" \
  -d '{"key":"value"}' | jpp
```

### 2. JSON Validation

```bash
# Validate JSON syntax
if jpp data.json > /dev/null 2>&1; then
  echo "Valid JSON"
else
  echo "Invalid JSON"
fi

# One-liner validation
cat data.json | jpp > /dev/null && echo "Valid" || echo "Invalid"
```

### 3. JSON Minification

```bash
# Minify all JSON files in directory
for file in *.json; do
  jpp -compact "$file" > "minified/${file}"
done

# Minify with progress
find . -name "*.json" -exec sh -c \
  'jpp -compact "$1" > "${1%.json}.min.json"' _ {} \;
```

### 4. Configuration Normalization

```bash
# Normalize config file (sort keys, standard indentation)
jpp -indent 2 -sort-keys config.json > config.normalized.json

# Batch normalize
for file in configs/*.json; do
  jpp -indent 4 -sort-keys "$file" > "$file.tmp" && mv "$file.tmp" "$file"
done
```

### 5. Diff-Friendly JSON

```bash
# Create diff-friendly versions
jpp -sort-keys old.json > old.formatted.json
jpp -sort-keys new.json > new.formatted.json
diff old.formatted.json new.formatted.json

# Or use process substitution
diff <(jpp -sort-keys old.json) <(jpp -sort-keys new.json)
```

### 6. JSON Extraction with grep

```bash
# Format and search
jpp data.json | grep "search_term"

# Extract specific fields
jpp data.json | grep -A 2 "user_id"

# Count occurrences
jpp data.json | grep -c "email"
```

### 7. Pipeline Integration

```bash
# Docker inspect output
docker inspect container_name | jpp

# AWS CLI output
aws ec2 describe-instances | jpp

# kubectl get output
kubectl get pod my-pod -o json | jpp

# Package.json formatting
npm list --json | jpp
```

## Common Workflows

### Workflow 1: API Development

```bash
# Test API endpoint and save response
curl -s https://api.example.com/users/1 | jpp | tee user.json

# Format response with custom indentation
curl -s https://api.example.com/data | jpp -indent 4 > response.json
```

### Workflow 2: Configuration Management

```bash
# Normalize team config files
jpp -indent 2 -sort-keys config.json > config.json.tmp
mv config.json.tmp config.json

# Validate before commit
git diff --name-only | grep '\.json$' | xargs -I {} jpp {} > /dev/null
```

### Workflow 3: Log Analysis

```bash
# Format JSON logs
tail -f app.log | while read line; do
  echo "$line" | jpp 2>/dev/null || echo "$line"
done

# Extract and format JSON from logs
grep '{' application.log | jpp
```

### Workflow 4: Testing

```bash
# Compare test output
jpp -sort-keys expected.json > expected.formatted.json
jpp -sort-keys actual.json > actual.formatted.json
diff expected.formatted.json actual.formatted.json
```

### Workflow 5: Data Processing

```bash
# Convert compact JSON to readable format
cat compact.json | jpp > readable.json

# Batch process JSON files
find ./data -name "*.json" | while read file; do
  jpp -indent 4 "$file" > "${file}.formatted"
done
```

## Troubleshooting

### Error: "Invalid JSON syntax"

**Cause:** The input is not valid JSON.

**Solution:**
1. Validate the JSON structure
2. Check for missing quotes, commas, or brackets
3. Use a JSON validator to identify the exact error location

```bash
# jpp will show detailed error messages
jpp invalid.json
# Error: Invalid JSON syntax at position 42: unexpected token '}'
```

### Error: "File not found"

**Cause:** The specified file does not exist or is not readable.

**Solution:**
1. Check the file path
2. Verify file permissions
3. Ensure the file exists

```bash
ls -la data.json
jpp data.json
```

### Error: "Nesting depth exceeds maximum"

**Cause:** JSON structure is nested deeper than 1000 levels.

**Solution:**
1. Review the JSON structure
2. Consider flattening deeply nested objects
3. This is typically a data modeling issue

### Issue: Colors not showing

**Cause:** Output is not a TTY or colors are disabled.

**Solution:**
1. Ensure you're viewing output in a terminal
2. Check if `NO_COLOR` environment variable is set
3. Remove `-no-color` flag if present

```bash
# Force color output (if terminal supports it)
jpp data.json | less -R

# Check environment
echo $NO_COLOR
```

### Issue: Indentation not applied

**Cause:** Using `-compact` flag or `-indent 0`.

**Solution:**
1. Remove `-compact` flag
2. Use `-indent 2` or higher

```bash
# Not compact
jpp -indent 2 data.json
```

### Issue: Output encoding problems

**Cause:** Input file has non-UTF-8 encoding.

**Solution:**
jpp automatically detects UTF-8, UTF-16 LE, and UTF-16 BE with BOM.
For other encodings:

```bash
# Convert to UTF-8 first
iconv -f ISO-8859-1 -t UTF-8 input.json | jpp
```

## Performance Tips

1. **Large files**: jpp handles large JSON files efficiently, but very large files (>100MB) may take time to parse
2. **Compact mode**: Use `-compact` for fastest processing
3. **Piping**: When piping large amounts of data, consider buffering or chunking
4. **Color overhead**: Use `-no-color` when processing large files for slightly better performance

## Integration Examples

### Shell Scripts

```bash
#!/bin/bash
# validate_json.sh - Validate JSON files

for file in "$@"; do
  if jpp "$file" > /dev/null 2>&1; then
    echo "✓ $file"
  else
    echo "✗ $file"
    exit 1
  fi
done
```

### Git Hooks

```bash
#!/bin/bash
# pre-commit hook - Validate JSON files

for file in $(git diff --cached --name-only | grep '\.json$'); do
  jpp "$file" > /dev/null || exit 1
done
```

### Makefiles

```makefile
format-json:
	find . -name "*.json" -exec jpp -indent 2 -sort-keys {} \; > /dev/null

validate-json:
	find . -name "*.json" -exec jpp {} \; > /dev/null
```

## See Also

- [README.md](../README.md) - Installation and quick start
- [jpp.1](jpp.1) - Man page
- [jq](https://stedolan.github.io/jq/) - Command-line JSON processor with querying capabilities
