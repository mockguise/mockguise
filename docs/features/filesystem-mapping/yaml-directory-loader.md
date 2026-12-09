# YAML Directory Loader

- **Status**: `Planned` (Phase 1 — Front 1B)
- **Domain**: Filesystem Mapping

## Purpose
Recursively load stub definitions from `.yaml` / `.yml` files in a configured directory (`--mappings-dir`) before starting the HTTP server.

## Expected Behavior
- Supports multiple stub definitions per file or one stub per file.
- Deterministic load order (lexicographical path order) with explicit `priority` support.
- Fails fast on startup if any YAML file has syntax or schema errors.

## Planned YAML Example
```yaml
name: get-user
priority: 1
request:
  method: GET
  path: /api/users/123
response:
  status: 200
  headers:
    Content-Type: application/json
  body: |
    {"id": 123, "name": "Alice"}
```
