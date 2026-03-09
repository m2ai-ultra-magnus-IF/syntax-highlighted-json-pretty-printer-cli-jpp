#!/bin/bash
# Performance testing script for jpp
# Generates large JSON files and measures processing speed

set -e

# Check for required dependencies
command -v bc >/dev/null 2>&1 || { echo "Error: bc is required but not installed."; exit 1; }

# Configuration
BINARY="../jpp"
TEST_DIR="./perf_test_data"
OUTPUT_DIR="./perf_test_output"

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "=========================================="
echo "jpp Performance Testing Suite"
echo "=========================================="
echo ""

# Check if binary exists
if [ ! -f "$BINARY" ]; then
    echo -e "${RED}Error: jpp binary not found at $BINARY${NC}"
    echo "Please build the binary first: go build -o jpp ."
    exit 1
fi

# Create test directories
mkdir -p "$TEST_DIR"
mkdir -p "$OUTPUT_DIR"

# Function to generate large JSON file with nested structures
generate_json() {
    local filename=$1
    local num_items=$2
    local filepath="$TEST_DIR/$filename"

    echo -e "${BLUE}Generating $filename with $num_items items...${NC}"

    cat > "$filepath" <<EOF
{
  "metadata": {
    "generated": "$(date -Iseconds)",
    "items": $num_items,
    "version": "1.0"
  },
  "users": [
EOF

    # Generate user entries
    for i in $(seq 1 $num_items); do
        cat >> "$filepath" <<EOF
    {
      "id": $i,
      "username": "user_$i",
      "email": "user_$i@example.com",
      "profile": {
        "firstName": "FirstName$i",
        "lastName": "LastName$i",
        "age": $((20 + i % 60)),
        "country": "Country$((i % 50))",
        "city": "City$((i % 100))"
      },
      "preferences": {
        "theme": "$([ $((i % 2)) -eq 0 ] && echo 'dark' || echo 'light')",
        "language": "$([ $((i % 3)) -eq 0 ] && echo 'en' || echo 'es')",
        "notifications": {
          "email": $([ $((i % 2)) -eq 0 ] && echo 'true' || echo 'false'),
          "push": $([ $((i % 3)) -eq 0 ] && echo 'true' || echo 'false'),
          "sms": $([ $((i % 4)) -eq 0 ] && echo 'true' || echo 'false')
        }
      },
      "activity": {
        "lastLogin": "2026-03-$(printf '%02d' $((1 + i % 28)))T12:00:00Z",
        "loginCount": $((i * 10)),
        "points": $((i * 100)),
        "level": $((1 + i % 10))
      },
      "metadata": {
        "created": "2024-01-01T00:00:00Z",
        "updated": "2026-03-09T00:00:00Z",
        "tags": ["tag1", "tag2", "tag3"],
        "verified": $([ $((i % 5)) -eq 0 ] && echo 'true' || echo 'false'),
        "premium": $([ $((i % 10)) -eq 0 ] && echo 'true' || echo 'false')
      }
    }$([ $i -lt $num_items ] && echo ',' || echo '')
EOF
    done

    cat >> "$filepath" <<EOF
  ],
  "statistics": {
    "totalUsers": $num_items,
    "activeUsers": $((num_items / 2)),
    "premiumUsers": $((num_items / 10)),
    "verifiedUsers": $((num_items / 5))
  }
}
EOF

    # Get file size
    local size=$(ls -lh "$filepath" | awk '{print $5}')
    echo -e "${GREEN}Generated: $filepath ($size)${NC}"
}

# Function to run performance test
run_perf_test() {
    local input_file=$1
    local test_name=$2
    local options=$3

    echo ""
    echo -e "${YELLOW}Running: $test_name${NC}"
    echo "Input: $input_file"
    echo "Options: $options"

    local input_path="$TEST_DIR/$input_file"
    local output_path="$OUTPUT_DIR/${input_file%.json}_output.json"

    if [ ! -f "$input_path" ]; then
        echo -e "${RED}Error: Input file not found: $input_path${NC}"
        return 1
    fi

    # Get input file size
    local input_size=$(ls -lh "$input_path" | awk '{print $5}')
    echo "File size: $input_size"

    # Run with time measurement
    echo "Processing..."
    local start=$(date +%s.%N)

    if $BINARY $options "$input_path" > "$output_path" 2>/dev/null; then
        local end=$(date +%s.%N)
        local duration=$(echo "$end - $start" | bc)

        # Get output size
        local output_size=$(ls -lh "$output_path" | awk '{print $5}')

        echo -e "${GREEN}✓ Success${NC}"
        printf "Execution time: %.3f seconds\n" $duration
        echo "Output size: $output_size"
    else
        echo -e "${RED}✗ Failed${NC}"
        return 1
    fi
}

# Generate test files
echo "Step 1: Generating test JSON files"
echo "-----------------------------------"
generate_json "small.json" 100
generate_json "medium.json" 1000
generate_json "large.json" 5000

echo ""
echo "Step 2: Running performance tests"
echo "-----------------------------------"

# Test 1: Small file with default settings
run_perf_test "small.json" "Small file (default)" ""

# Test 2: Medium file with default settings
run_perf_test "medium.json" "Medium file (default)" ""

# Test 3: Large file with default settings
run_perf_test "large.json" "Large file (default)" ""

# Test 4: Large file with compact mode
run_perf_test "large.json" "Large file (compact)" "-compact"

# Test 5: Large file with sorted keys
run_perf_test "large.json" "Large file (sort-keys)" "-sort-keys"

# Test 6: Large file with no color
run_perf_test "large.json" "Large file (no-color)" "-no-color"

# Test 7: Large file with custom indentation
run_perf_test "large.json" "Large file (indent=4)" "-indent 4"

# Test 8: Large file with all options
run_perf_test "large.json" "Large file (all options)" "-indent 4 -sort-keys -no-color"

echo ""
echo "=========================================="
echo "Performance Test Summary"
echo "=========================================="
echo ""

# Display file sizes
echo "Generated test files:"
ls -lh "$TEST_DIR"/*.json | awk '{print "  " $9 " - " $5}'

echo ""
echo "Output files:"
ls -lh "$OUTPUT_DIR"/*.json 2>/dev/null | awk '{print "  " $9 " - " $5}' || echo "  No output files generated"

echo ""
echo -e "${GREEN}Performance testing complete!${NC}"
echo ""
echo "Test data location: $TEST_DIR"
echo "Output location: $OUTPUT_DIR"
echo ""
echo "To clean up test data:"
echo "  rm -rf $TEST_DIR $OUTPUT_DIR"
