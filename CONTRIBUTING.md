# Contributing to pqx

Thank you for your interest in contributing to pqx! This document outlines the guidelines for contributing.

## Ways to Contribute

- **Report bugs** — Found an issue? Open a GitHub issue with a clear description
- **Suggest features** — Have an idea? Share it via a GitHub issue
- **Submit code** — Fix bugs or add features via pull requests
- **Improve documentation** — Fix typos, add examples, or improve clarity
- **Test** — Test on different Parquet files and platforms

## Development Setup

```bash
# Clone the repository
git clone https://github.com/Jetiaime/pqx.git
cd pqx

# Install dependencies
go mod download

# Run tests
go test -race -cover ./...

# Lint the code
golangci-lint run ./...

# Build the binary
go build -o bin/pqx ./cmd/pqx
```

## Code Style

- Follow Go idioms and conventions
- Use `gofmt` and `go vet` before submitting
- Run `golangci-lint` to catch common issues
- Write tests for new functionality

## Pull Request Process

1. **Fork** the repository
2. **Create** a feature branch (`git checkout -b feature/amazing-feature`)
3. **Make** your changes with tests
4. **Ensure** all tests pass and linting is clean
5. **Commit** with clear commit messages
6. **Push** to your fork
7. **Open** a Pull Request against `main`

### PR Requirements

- Pass all tests (`go test ./...`)
- Pass linting (`golangci-lint run ./...`)
- Include tests for new functionality
- Update documentation if needed

## Commit Messages

Use clear, descriptive commit messages:

```
feat: add --rg filter for row group selection

Add support for filtering by row group index using the --rg flag.
This helps users inspect specific row groups in large files.
```

Types:
- `feat:` — New feature
- `fix:` — Bug fix
- `docs:` — Documentation
- `refactor:` — Code refactoring
- `test:` — Tests
- `chore:` — Maintenance

## Issue Template

When opening an issue, please include:

- **Description**: Clear explanation of the issue
- **Steps to Reproduce**: How to trigger the bug
- **Expected Behavior**: What should happen
- **Actual Behavior**: What actually happens
- **Environment**: OS, Go version, pqx version
- **Parquet File**: If relevant, share a sample file or details

## License

By contributing to pqx, you agree that your contributions will be licensed under the MIT License.