# Python Solutions

Algorithm and data structure solutions implemented in Python.

## Setup

Install dependencies from this directory:
```bash
pip install -r requirements.txt
```

## Running Solutions

### Run all tests
```bash
pytest
```

### Run tests with coverage
```bash
pytest --cov=problems --cov-report=term-missing
```

### Run tests for a specific category
```bash
pytest problems/arrays/
```

### Run a specific problem's tests
```bash
pytest problems/arrays/twosum/test_solution.py -v
```

### Run a specific solution directly
```bash
python problems/arrays/twosum/solution.py
```

## Project Structure

```
python/
├── requirements.txt       # Python dependencies
├── pytest.ini            # Pytest configuration
└── problems/
    ├── arrays/
    ├── trees/
    ├── graphs/
    └── ...
```

Each problem directory contains:
- `solution.py` - Solution implementation with built-in tests
- `test_solution.py` - Pytest test suite (when available)

## Requirements

- Python 3.7+
- pytest 7.4.0+
- pytest-cov 4.1.0+

## Common Commands

```bash
# Install dependencies
pip install -r requirements.txt

# Run all tests
pytest

# Run with verbose output
pytest -v

# Run with coverage report
pytest --cov=problems --cov-report=html

# Run specific test file
pytest problems/arrays/twosum/test_solution.py

# Run and show print statements
pytest -s
```
