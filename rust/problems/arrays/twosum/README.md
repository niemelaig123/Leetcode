# Two Sum - Rust

## Problem Description

Given an array of integers `nums` and an integer `target`, return indices of the two numbers such that they add up to `target`.

You may assume that each input would have exactly one solution, and you may not use the same element twice.

## Solution

This implementation uses a HashMap to achieve O(n) time complexity:
- Iterate through the array once
- For each number, calculate its complement (target - num)
- Check if the complement exists in the HashMap
- If found, return the indices
- Otherwise, store the current number and its index

**Time Complexity:** O(n)  
**Space Complexity:** O(n)

## Running the Solution

### Run the main program
```bash
cargo run
```

### Run tests
```bash
cargo test
```

### Run tests with output
```bash
cargo test -- --nocapture
```

### Run a specific test
```bash
cargo test test_basic_case
```

### Build only
```bash
cargo build
```

### Build with optimizations
```bash
cargo build --release
```

## Test Cases

The solution includes 8 comprehensive test cases:
- Basic valid case
- No solution exists
- Multiple solutions exist
- Minimal input (2 elements)
- Negative numbers
- Zero values
- Same element twice
- Large numbers
