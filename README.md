# jpp - Syntax-Highlighted JSON Pretty Printer

A fast, beautiful command-line JSON formatter with syntax highlighting.

## Overview
`jpp` accepts JSON input from stdin or a file, and outputs a human-readable, syntax-highlighted version to the terminal.

## Features
- Syntax highlighting (blue keys, green strings, yellow numbers, red booleans/null)
- Configurable indentation (-indent flag, default 2 spaces)
- Compact mode (-compact flag)
- Sort keys (-sort-keys flag)
- Disable colors (-no-color flag)
- Automatic encoding detection (UTF-8, UTF-16)
- Works with stdin and file input
- Unix pipeline compatible
- Cross-platform (Linux, macOS, Windows)
- High performance with large JSON files

## Tech Stack
- Go 1.19+
- github.com/fatih/color (terminal colors)
- encoding/json (stdlib)
- flag (stdlib)

## Installation

### Quick Install (Linux/macOS)

Using the installation script:
```bash
# Make the script executable
chmod +x install.sh

# Run the installer (may require sudo for system-wide install)
./install.sh
```

The script will:
- Detect your operating system and architecture
- Build from source if Go is available
- Install to `/usr/local/bin/jpp`

### Manual Installation

#### From Source
```bash
# Clone or download the repository
git clone https://github.com/yourusername/jpp.git
cd jpp

# Build the binary
go build -o jpp .

# (Optional) Install to /usr/local/bin
sudo cp jpp /usr/local/bin/
```

#### Using Make
```bash
# Build for current platform
make build

# Build for all platforms (Linux, macOS, Windows)
make build-all

# Install to /usr/local/bin (requires sudo)
make install

# Run tests
make test

# Run benchmarks
make bench

# Clean build artifacts
make clean
```

### Pre-built Binaries

Pre-built binaries are available for multiple platforms:

- **Linux**: `dist/jpp-linux-amd64`, `dist/jpp-linux-arm64`
- **macOS**: `dist/jpp-darwin-amd64`, `dist/jpp-darwin-arm64`
- **Windows**: `dist/jpp-windows-amd64.exe`

Download the appropriate binary for your platform and place it in your PATH.

## Platform Support

| Platform | Architecture | Status |
|----------|--------------|--------|
| Linux | amd64 | ✓ Supported |
| Linux | arm64 | ✓ Supported |
| macOS | amd64 (Intel) | ✓ Supported |
| macOS | arm64 (Apple Silicon) | ✓ Supported |
| Windows | amd64 | ✓ Supported |

## Usage

### Basic Examples
```bash
# From stdin
echo '{"key": "value"}' | jpp

# From file
jpp data.json

# With options
jpp -indent 4 -sort-keys data.json
jpp -compact data.json
jpp -no-color data.json

# View help
jpp --help

# Check version
jpp --version
```

### Command-Line Options

| Option | Description | Default |
|--------|-------------|---------|
| `-indent N` | Number of spaces for indentation (0-16) | 2 |
| `-compact` | Output compact JSON (no whitespace) | false |
| `-sort-keys` | Sort object keys alphabetically | false |
| `-no-color` | Disable syntax highlighting | false |
| `-version` | Show version information | - |
| `-help` | Show help message | - |

### Advanced Usage

```bash
# Format API response
curl -s https://api.example.com/data | jpp

# Validate JSON
jpp data.json > /dev/null && echo "Valid JSON"

# Minify JSON
jpp -compact data.json > minified.json

# Normalize JSON for version control
jpp -indent 2 -sort-keys config.json > config.json.tmp
mv config.json.tmp config.json

# Compare JSON files
diff <(jpp -sort-keys file1.json) <(jpp -sort-keys file2.json)
```

## Building

### Build for Current Platform
```bash
go build -o jpp .
```

### Build for All Platforms
```bash
# Using make
make build-all

# Manual builds
GOOS=linux GOARCH=amd64 go build -o dist/jpp-linux-amd64 .
GOOS=darwin GOARCH=arm64 go build -o dist/jpp-darwin-arm64 .
GOOS=windows GOARCH=amd64 go build -o dist/jpp-windows-amd64.exe .
```

### Running via init.sh
```bash
./init.sh
```

This script will:
- Initialize Go module if needed
- Install dependencies
- Build the binary

## Testing

### Run Tests
```bash
# All tests
go test ./...

# Verbose output
go test ./... -v

# With coverage
go test ./... -cover

# Using make
make test
```

### Run Benchmarks
```bash
# All benchmarks
go test ./... -bench=. -benchmem

# Using make
make bench
```

### Performance Testing
```bash
# Run comprehensive performance tests
cd scripts
./perf_test.sh
```

The performance test script:
- Generates large JSON test files (100, 1000, 5000 items)
- Tests various options (default, compact, sort-keys, etc.)
- Reports execution time and file sizes
- Creates test data in `scripts/perf_test_data/`

## Documentation

- **[Usage Guide](docs/usage.md)** - Comprehensive usage examples and workflows
- **[Man Page](docs/jpp.1)** - Unix man page documentation
  - View with: `man docs/jpp.1`
  - Install to system: `sudo cp docs/jpp.1 /usr/local/share/man/man1/`

## Uninstallation

```bash
# Using make
make uninstall

# Manual removal
sudo rm /usr/local/bin/jpp
```

## Development

### Project Structure
```
jpp/
├── main.go           # Entry point and CLI
├── input.go          # Input reading and encoding detection
├── parser.go         # JSON parsing
├── formatter.go      # JSON formatting logic
├── highlighter.go    # Syntax highlighting
├── config.go         # Configuration
├── errors.go         # Error types
├── main_test.go      # Main tests
├── formatter_test.go # Formatter tests
├── Makefile          # Build automation
├── install.sh        # Installation script
├── init.sh           # Quick build script
├── docs/
│   ├── usage.md      # Comprehensive usage guide
│   └── jpp.1         # Man page
└── scripts/
    └── perf_test.sh  # Performance testing
```

### Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run tests: `go test ./...`
6. Submit a pull request

## License

MIT License - see LICENSE file for details

## Related Projects

- [jq](https://stedolan.github.io/jq/) - Command-line JSON processor with querying
- [fx](https://github.com/antonmedv/fx) - Terminal JSON viewer
- [gron](https://github.com/tomnomnom/gron) - Make JSON greppable
