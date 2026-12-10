# Mapping Validation CLI

- **Status**: `In Progress` (Phase 1 — Front 1B)
- **Domain**: Filesystem Mapping

## Purpose
Validate YAML mapping directories offline (e.g., in CI pipelines) without starting the HTTP server.

## Planned CLI Usage
```bash
mockguise validate --mappings-dir ./mappings
```

## Expected Behavior
- Exits `0` if all YAML files in `--mappings-dir` are valid.
- Exits `1` printing formatted errors (`file:line (field): message`) for:
  - YAML syntax errors or unknown fields (`KnownFields(true)`).
  - Mutually exclusive path matchers (`path`, `pathPrefix`, `pathRegex`).
  - Invalid regex patterns in `pathRegex` or header/query `regex` matchers.
  - Invalid `response.status` (must be `0` or `100..599`).
  - Mutually exclusive `response.body` and `response.bodyBase64`, or invalid base64 payload.
