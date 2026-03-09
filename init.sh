#!/bin/bash
set -e

echo "Building jpp..."
cd "$(dirname "$0")"

# Initialize Go module if not exists
if [ ! -f go.mod ]; then
  go mod init jpp
  go get github.com/fatih/color
  go mod tidy
fi

# Build the binary
go build -o jpp .

echo "Build successful! Binary: ./jpp"
echo ""
echo "Usage examples:"
echo "  echo '{\"key\": \"value\"}' | ./jpp"
echo "  ./jpp data.json"
echo "  ./jpp -help"
