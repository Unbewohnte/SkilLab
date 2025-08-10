#!/bin/bash
set -e

# TRUNCATION FIX
MAX_LENGTH=10000
truncate_string() {
    local str="$1"
    local len=${#str}
    if [ $len -gt $MAX_LENGTH ]; then
        printf "%s... (truncated)" "${str:0:$MAX_LENGTH}"
    else
        printf "%s" "$str"
    fi
}

# Generate unique module name
MODULE="user_code_$(date +%s)"

# Create Go module
go mod init $MODULE

# Build the code
go build -o user_code code.go

# Write test case files
for file in "${FILES[@]}"; do
    echo "$file" > "${file##*/}"
done

# Initialize results array
results=()

# Process each test case
while read -r test; do
    # Extract test case data
    input=$(jq -r '.Input' <<< "$test")
    expected=$(jq -r '.ExpectedOutput' <<< "$test")
    id=$(jq -r '.ID' <<< "$test")
    
    # Create temporary files
    time_file=$(mktemp)
    output_file=$(mktemp)
    
    # Execute with timeout and capture output
    timeout 5s /usr/bin/time -f "%e %M" -o "$time_file" ./user_code <<< "$input" > "$output_file" 2>&1 || true
    
    # Get program output
    result=$(cat "$output_file")
    
    # Parse timing data
    read time_sec mem_kb < "$time_file"
    time_ms=$(awk -v t="$time_sec" 'BEGIN {printf "%.0f", t * 1000}')
    
    # TRUNCATE HUGE STRINGS HERE
    input_safe=$(truncate_string "$input")
    expected_safe=$(truncate_string "$expected")
    actual_safe=$(truncate_string "$result")
    
    # Cleanup temporary files
    rm -f "$time_file" "$output_file"
    
    # Determine test result (using FULL strings for comparison)
    if [ "$result" = "$expected" ]; then
        passed=true
    else
        passed=false
    fi

    # Create JSON result with TRUNCATED strings
    test_result=$(jq -n \
        --arg id "$id" \
        --arg input "$input_safe" \
        --arg expected "$expected_safe" \
        --arg actual "$actual_safe" \
        --argjson passed "$passed" \
        --argjson time_ms "$time_ms" \
        --argjson mem_kb "$mem_kb" \
        '{
            testCaseId: $id,
            input: $input,
            expected: $expected,
            actual: $actual,
            passed: $passed,
            executionTime: $time_ms,
            memoryUsage: $mem_kb
        }')
    
    # Add to results array
    results+=("$test_result")
done < <(jq -c '.[]' tests.json)

# Output all results as proper JSON array
if [ ${#results[@]} -gt 0 ]; then
    printf '%s\n' "${results[@]}" | jq -s . > results.json
else
    echo '[]' > results.json
fi