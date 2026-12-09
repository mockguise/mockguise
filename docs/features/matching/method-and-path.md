# Method & Path Matching

- **Status**: `Planned` (Phase 1 — Front 1C)
- **Domain**: Request Matching

## Purpose
Match incoming HTTP requests against stub definitions by HTTP method and URL path.

## Planned Match Modes
- **Exact**: `/api/v1/users`
- **Prefix**: `/api/v1/*`
- **Regex**: `^/api/v1/users/[0-9]+$`
