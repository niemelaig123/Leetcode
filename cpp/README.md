# C++ Solutions

Algorithm and data structure solutions implemented in C++17.

## Requirements

- C++ compiler with C++17 support (g++, clang++, or MSVC)
- CMake 3.14+ (recommended) or Make
- GoogleTest (automatically fetched by CMake)

## Building and Running (CMake - Recommended)

### Build all solutions
```bash
mkdir build && cd build
cmake ..
cmake --build .
```

### Run all tests
```bash
ctest
```

### Run a specific solution
```bash
./arrays_twosum
```

### Clean build
```bash
rm -rf build
```

## Building Individual Solutions (Make)

Each problem directory contains a Makefile for standalone building:

```bash
cd problems/arrays/twosum
make test
```

### Makefile Targets
- `make` or `make all` - Compile the solution
- `make test` - Compile and run tests
- `make clean` - Remove compiled files
- `make debug` - Compile with debug symbols
- `make rebuild` - Clean and rebuild

## Project Structure

```
cpp/
├── CMakeLists.txt        # Main build configuration
└── problems/
    ├── arrays/
    │   └── twosum/
    │       ├── solution.cpp
    │       └── Makefile
    ├── trees/
    ├── graphs/
    └── ...
```

## Common Commands

```bash
# Build all solutions with CMake
mkdir build && cd build
cmake ..
make

# Run all tests
ctest

# Build with debug symbols
cmake -DCMAKE_BUILD_TYPE=Debug ..
make

# Build specific target
make arrays_twosum

# Clean and rebuild
rm -rf build
mkdir build && cd build
cmake ..
make
```

## Adding New Solutions

When adding a new solution, update `CMakeLists.txt`:
```cmake
add_solution(category problem_name)
```
