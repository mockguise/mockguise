# Mapping Validation CLI

- **Status**: `Planned` (Phase 1 — Front 1B)
- **Domain**: Filesystem Mapping

## Purpose
Validate YAML mapping directories offline (e.g., in CI pipelines) without starting the HTTP server.

## Planned CLI Usage
```bash
mockguise validate --mappings-dir ./mappings
```

## Expected Behavior
- Exits `0` if all YAML files are valid.
- Exits non-zero with file path, line/field context, and clear error messages on invalid mappings.
