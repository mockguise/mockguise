# Getting Started

> **Status**: Phase 0 (Foundation). The server binary and Docker image will be available once Phase 1 is complete.

## Prerequisites (Local Development)

- **Go**: `1.24+`
- **golangci-lint**: `v1.64+` (or compatible with `.golangci.yml`)
- **Node.js**: `22 LTS` + `npm` (for `web/`)
- **Docker**: for building and verifying the `FROM scratch` image

## Local Verification Commands

```bash
# Run all Go and Web checks (format, lint, typecheck, tests, 90% coverage gate)
make check

# Run only Go checks
make go-check

# Run only Web checks
make web-check

# Build the FROM scratch Docker image
make docker-build
```

## Planned Runtime Usage

```bash
# Serve stubs from a YAML directory
mockguise serve --mappings-dir ./mappings --port 8080

# Validate YAML mappings in CI before running tests
mockguise validate --mappings-dir ./mappings
```
