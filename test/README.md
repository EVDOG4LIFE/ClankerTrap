# Test Structure

## Directory Layout

```
test/
├── unit/          # Unit tests for individual components
├── integration/   # Integration tests across multiple components  
├── helpers/       # Shared test utilities and mocks
└── testdata/      # Test fixtures and data files
```

## Running Tests

```bash
# Unit tests
go test ./test/unit/...

# Integration tests  
go test ./test/integration/...

# All tests
go test ./test/...
```
