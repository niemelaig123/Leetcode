# Rust Solutions

Algorithm and data structure solutions implemented in Rust.

## Requirements

- Rust 1.70+ (install via [rustup](https://rustup.rs/))
- Cargo (comes with Rust)

## Building and Running (Cargo Workspace)

### Build all solutions
```bash
cargo build
```

### Build with optimizations
```bash
cargo build --release
```

### Run all tests
```bash
cargo test
```

### Run tests with output
```bash
cargo test -- --nocapture
```

### Run tests for a specific problem
```bash
cargo test --package twosum
```

### Run a specific solution
```bash
cargo run --package twosum
```

## Running Individual Solutions

Navigate to a problem directory and use cargo:

```bash
cd problems/arrays/twosum
cargo test
cargo run
```

## Project Structure

```
rust/
├── Cargo.toml            # Workspace configuration
└── problems/
    ├── arrays/
    │   └── twosum/
    │       ├── Cargo.toml
    │       ├── src/
    │       │   ├── lib.rs    # Solution + tests
    │       │   └── main.rs   # Executable demo
    ├── trees/
    ├── graphs/
    └── ...
```

## Common Commands

```bash
# Build all solutions
cargo build

# Build with optimizations
cargo build --release

# Run all tests
cargo test

# Run tests with output visible
cargo test -- --nocapture

# Run specific test
cargo test test_basic_case

# Run tests for specific package
cargo test --package twosum

# Run a solution
cargo run --package twosum

# Check code without building
cargo check

# Format code
cargo fmt

# Run clippy linter
cargo clippy

# Clean build artifacts
cargo clean
```

## Adding New Solutions

1. Create the problem directory structure:
```bash
cargo new --lib problems/arrays/newproblem
```

2. Add to workspace in root `Cargo.toml`:
```toml
members = [
    "problems/arrays/twosum",
    "problems/arrays/newproblem",
]
```

3. Add a `main.rs` if you want an executable demo

## Testing Features

- Unit tests with `#[test]` attribute
- Integration tests in `tests/` directory (optional)
- Benchmark tests with `#[bench]` (nightly Rust)
- Documentation tests in doc comments
