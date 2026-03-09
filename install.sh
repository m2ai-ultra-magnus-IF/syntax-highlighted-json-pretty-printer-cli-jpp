#!/bin/bash
# jpp Installation Script
# Installs jpp JSON Pretty Printer to /usr/local/bin

set -e

BINARY_NAME="jpp"
INSTALL_DIR="/usr/local/bin"
VERSION="1.0.0"

# Validate version format
if ! echo "$VERSION" | grep -qE '^[0-9]+\.[0-9]+\.[0-9]+$'; then
    echo "Error: Invalid version format"
    exit 1
fi

# Color output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "jpp - JSON Pretty Printer v${VERSION} - Installation Script"
echo "============================================================"
echo ""

# Detect OS
OS="$(uname -s)"
ARCH="$(uname -m)"

case "${OS}" in
    Linux*)     OS_TYPE="linux";;
    Darwin*)    OS_TYPE="darwin";;
    *)
        echo -e "${RED}Error: Unsupported operating system: ${OS}${NC}"
        exit 1
        ;;
esac

# Convert arch to Go architecture naming
case "${ARCH}" in
    x86_64|amd64)   ARCH_TYPE="amd64";;
    arm64|aarch64)  ARCH_TYPE="arm64";;
    *)
        echo -e "${YELLOW}Warning: Unknown architecture ${ARCH}, defaulting to amd64${NC}"
        ARCH_TYPE="amd64"
        ;;
esac

echo "Detected platform: ${OS_TYPE}-${ARCH_TYPE}"
echo ""

# Check if Go is installed
if command -v go &> /dev/null; then
    GO_VERSION=$(go version | awk '{print $3}')
    echo -e "${GREEN}Go detected: ${GO_VERSION}${NC}"
    BUILD_FROM_SOURCE=true
else
    echo -e "${YELLOW}Go not found. Checking for pre-built binary...${NC}"
    BUILD_FROM_SOURCE=false
fi

# Function to build from source
build_from_source() {
    echo ""
    echo "Building from source..."

    # Check if go.mod exists
    if [ ! -f "go.mod" ]; then
        echo "Initializing Go module..."
        go mod init jpp
        go get github.com/fatih/color
        go mod tidy
    fi

    # Build the binary
    echo "Compiling jpp..."
    go build -ldflags="-s -w -X main.version=${VERSION}" -o ${BINARY_NAME} .

    if [ $? -ne 0 ]; then
        echo -e "${RED}Error: Build failed${NC}"
        exit 1
    fi

    echo -e "${GREEN}Build successful!${NC}"
}

# Function to check for pre-built binary
use_prebuilt_binary() {
    BINARY_PATH="dist/${BINARY_NAME}-${OS_TYPE}-${ARCH_TYPE}"

    if [ "${OS_TYPE}" = "windows" ]; then
        BINARY_PATH="${BINARY_PATH}.exe"
    fi

    if [ -f "${BINARY_PATH}" ]; then
        echo -e "${GREEN}Found pre-built binary: ${BINARY_PATH}${NC}"
        cp "${BINARY_PATH}" "${BINARY_NAME}"
        return 0
    else
        echo -e "${RED}Error: No pre-built binary found for ${OS_TYPE}-${ARCH_TYPE}${NC}"
        echo "Please install Go and run this script again to build from source."
        exit 1
    fi
}

# Build or use pre-built binary
if [ "${BUILD_FROM_SOURCE}" = true ]; then
    build_from_source
else
    use_prebuilt_binary
fi

# Check if binary exists
if [ ! -f "${BINARY_NAME}" ]; then
    echo -e "${RED}Error: Binary not found${NC}"
    exit 1
fi

# Test the binary
echo ""
echo "Testing binary..."
./${BINARY_NAME} --version
if [ $? -ne 0 ]; then
    echo -e "${RED}Error: Binary test failed${NC}"
    exit 1
fi

# Install the binary
echo ""
echo "Installing ${BINARY_NAME} to ${INSTALL_DIR}..."

# Check if we need sudo
if [ -w "${INSTALL_DIR}" ]; then
    cp "${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
else
    echo "Administrator privileges required for installation..."
    sudo cp "${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
fi

if [ $? -ne 0 ]; then
    echo -e "${RED}Error: Installation failed${NC}"
    exit 1
fi

# Install man page if available
if [ -f "docs/jpp.1" ]; then
    MAN_DIR="/usr/local/share/man/man1"
    sudo mkdir -p "$MAN_DIR"
    sudo cp "docs/jpp.1" "$MAN_DIR/jpp.1"
    echo "Man page installed. Run 'man jpp' to view."
fi

# Verify installation
if command -v ${BINARY_NAME} &> /dev/null; then
    echo -e "${GREEN}Installation successful!${NC}"
    echo ""
    echo "jpp has been installed to ${INSTALL_DIR}/${BINARY_NAME}"
    echo ""
    echo "Usage examples:"
    echo "  echo '{\"key\": \"value\"}' | jpp"
    echo "  jpp data.json"
    echo "  jpp -indent 4 -sort-keys data.json"
    echo ""
    echo "Run 'jpp --help' for more information."
else
    echo -e "${YELLOW}Warning: ${BINARY_NAME} installed but not found in PATH${NC}"
    echo "You may need to add ${INSTALL_DIR} to your PATH"
fi

echo ""
echo -e "${GREEN}Installation complete!${NC}"
