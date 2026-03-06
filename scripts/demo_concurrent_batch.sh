#!/bin/bash

# Concurrent Batch Processing Demo
# This script demonstrates the performance improvements from concurrent batch processing

echo "=== Concurrent Batch Processing Demo ==="
echo ""
echo "This demo shows how concurrent batch processing improves embedding performance."
echo ""

# Function to calculate batches and rounds
calculate_performance() {
    local name=$1
    local total=$2
    local batch_size=$3
    local concurrency=$4

    local num_batches=$(( (total + batch_size - 1) / batch_size ))
    local rounds=$(( (num_batches + concurrency - 1) / concurrency ))

    echo "--- $name ---"
    echo "Total texts: $total"
    echo "Batch size: $batch_size"
    echo "Max concurrency: $concurrency"
    echo "Number of batches: $num_batches"
    echo "Concurrent rounds: $rounds"
    echo ""
}

# Demonstrate different scenarios
calculate_performance "Small Project (200 chunks)" 200 100 5
calculate_performance "Medium Project (500 chunks)" 500 100 5
calculate_performance "Large Project (1000 chunks)" 1000 100 5
calculate_performance "trpc-go Repository (1000 chunks)" 1000 100 5

echo "=== Performance Comparison ==="
echo ""

# Function to compare sequential vs concurrent
compare_performance() {
    local scenario=$1
    local total=$2
    local batch_size=$3
    local concurrency=$4

    # Estimate: ~8 seconds per 100 texts
    local sequential_time=$(( (total * 8) / 100 ))

    local num_batches=$(( (total + batch_size - 1) / batch_size ))
    local rounds=$(( (num_batches + concurrency - 1) / concurrency ))
    local concurrent_time=$(( rounds * 8 ))

    local speedup=$(echo "scale=1; $sequential_time / $concurrent_time" | bc)

    echo "Scenario: $scenario"
    echo "  Sequential (batch_size=$total, concurrency=1): ~${sequential_time}s"
    echo "  Concurrent (batch_size=$batch_size, concurrency=$concurrency): ~${concurrent_time}s"
    echo "  Speedup: ${speedup}x"
    echo ""
}

compare_performance "500 chunks" 500 100 5
compare_performance "1000 chunks" 1000 100 5

echo "=== Key Benefits ==="
echo ""
echo "✓ 3-5x faster embedding for large projects"
echo "✓ Automatic batching (no code changes needed)"
echo "✓ Configurable batch size and concurrency"
echo "✓ Thread-safe concurrent processing"
echo "✓ Backward compatible with existing code"
echo ""
echo "=== Configuration ==="
echo ""
echo "Edit configs/embedder.yaml to tune performance:"
echo ""
echo "batch_config:"
echo "  openai:"
echo "    batch_size: 100        # Texts per batch"
echo "    max_concurrency: 5     # Concurrent API calls"
echo ""
echo "Adjust based on your API rate limits and performance needs."
