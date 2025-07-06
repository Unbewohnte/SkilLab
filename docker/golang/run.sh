#!/bin/bash
set -e

# Generate unique module name
MODULE="user_code_$(date +%s)"

# Create Go module
go mod init $MODULE

# Build the code
go build -o user_code code.go

# Run tests from tests.json
jq -c '.[]' tests.json | while read test; do
    input=$(echo $test | jq -r '.Input')
    expected=$(echo $test | jq -r '.ExpectedOutput')
    
    # Execute and measure performance
    result=$(timeout 5s /usr/bin/time -f '{"time_ms": %e * 1000, "mem_kb": %M}' -o time.json ./user_code <<< "$input" 2>&1)
    
    # Parse timing data
    time_ms=$(jq -r '.time_ms' time.json | awk '{printf "%.0f", $1}')
    mem_kb=$(jq -r '.mem_kb' time.json)
    
    # Compare results
    if [ "$result" = "$expected" ]; then
        passed=true
    else
        passed=false
    fi

    # Output test result
    jq -n \
        --arg id "$(echo $test | jq -r '.ID')" \
        --arg input "$input" \
        --arg expected "$expected" \
        --arg actual "$result" \
        --argjson passed $passed \
        --argjson time_ms $time_ms \
        --argjson mem_kb $mem_kb \
        '{testCaseId: $id, input: $input, expected: $expected, actual: $actual, passed: $passed, executionTime: $time_ms, memoryUsage: $mem_kb}'
done | jq -s . > results.json