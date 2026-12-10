# YAML Directory Loader

- **Status**: `In Progress` (Phase 1 — Front 1B)
- **Domain**: Filesystem Mapping

## Purpose
Recursively load stub definitions from `.yaml` / `.yml` files in a configured directory (`--mappings-dir`) before starting the HTTP server.

## Expected Behavior
- Recursively walks `--mappings-dir` in deterministic lexicographical path order, filtering `.yaml` and `.yml` files.
- Supports one stub per file, multi-document YAML (`---`), or a `stubs:` array wrapper in a single file.
- Uses strict YAML decoding (`KnownFields(true)`) so unknown keys fail fast on startup with file path and line context.
- Generates deterministic `ID` (`<rel-path>#<index>`) when omitted, and records `Source` and monotonic `LoadOrder`.
- `priority` uses higher-integer-wins semantics (default `0`).

## Planned YAML Example
```yaml
name: get-user
priority: 10
request:
  method: GET # optional, defaults to "*"
  path: /api/users/123 # or pathPrefix / pathRegex (mutually exclusive)
  headers:
    Accept: application/json # shorthand for exact
    X-Debug:
      absent: true
  query:
    role:
      contains: admin
response:
  status: 200 # optional, defaults to 200
  headers:
    Content-Type: application/json
  body: |
    {"id": 123, "name": "Alice"}
```

## Edge Cases & Limitations
- `path`, `pathPrefix`, and `pathRegex` are mutually exclusive; specifying more than one fails validation.
- `response.body` and `response.bodyBase64` are mutually exclusive.
- Empty directories load zero stubs without error.
