# Method & Path Matching

- **Status**: `In Progress` (Phase 1 — Front 1C)
- **Domain**: Request Matching

## Purpose
Match incoming HTTP requests against stub definitions by HTTP method and URL path, resolving ties deterministically.

## Planned Match Modes
- **Method**: Case-insensitive HTTP method match (`""` or `"*"` matches any method).
- **Exact**: `path: /api/v1/users` — exact URL path equality.
- **Prefix**: `pathPrefix: /api/v1/*` (strips trailing `*`) — prefix match via `strings.HasPrefix`.
- **Regex**: `pathRegex: ^/api/v1/users/[0-9]+$` — Go `regexp` match.

## Priority & Tie-Breaking
1. Highest `stub.Priority` wins (default `0`).
2. Specificity score breaks ties:
   - Non-wildcard method: `+10`
   - `exact` path: `+30`, `prefix` path: `+20`, `regex` path: `+10`
   - `+2` per header matcher and `+2` per query matcher
3. Lowest `stub.LoadOrder` breaks any remaining tie deterministically.
