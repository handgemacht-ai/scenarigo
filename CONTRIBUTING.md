# Contributing to scenarigo

## Prerequisites

- Go 1.22+
- Docker (for pgxstore integration tests)
- make

## Development

```bash
# Run all tests
make test

# Run linter
make lint

# Run go vet
make vet

# Run examples
make examples

# Tidy modules
make tidy
```

## Pre-commit hooks

```bash
pip install pre-commit
pre-commit install
```

## Pull Request Guidelines

- One feature per PR
- Tests required for all new functionality
- All tests must pass with `-race`
- `go vet ./...` must report no issues
- Keep exported symbols documented with godoc comments
