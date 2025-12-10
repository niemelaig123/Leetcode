# Java Solutions

Algorithm and data structure solutions implemented in Java 11+.

## Requirements

- Java 11 or higher
- Maven 3.6+ (recommended)
- JUnit 5 (managed by Maven)

## Building and Running (Maven - Recommended)

### Build the project
```bash
mvn compile
```

### Run all tests
```bash
mvn test
```

### Run tests for a specific class
```bash
mvn test -Dtest=TwoSumTest
```

### Clean and rebuild
```bash
mvn clean compile
```

### Package the project
```bash
mvn package
```

## Running Individual Solutions

### With Maven
```bash
mvn exec:java -Dexec.mainClass="arrays.twosum.Solution"
```

### Manual compilation
```bash
cd problems/arrays/twosum
javac Solution.java
java -ea Solution
```

**Note:** The `-ea` flag enables assertions for built-in tests.

## Project Structure

```
java/
├── pom.xml               # Maven configuration
└── problems/
    ├── arrays/
    │   └── twosum/
    │       ├── Solution.java
    │       └── SolutionTest.java
    ├── trees/
    ├── graphs/
    └── ...
```

## Common Commands

```bash
# Compile all Java files
mvn compile

# Run all tests
mvn test

# Run specific test class
mvn test -Dtest=arrays.twosum.SolutionTest

# Run with verbose output
mvn test -X

# Clean build artifacts
mvn clean

# Generate test report
mvn surefire-report:report
