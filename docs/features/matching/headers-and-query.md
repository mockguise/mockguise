# Headers & Query Matching

- **Status**: `In Progress` (Phase 1 — Front 1C)
- **Domain**: Request Matching

## Purpose
Match incoming requests by HTTP headers and URL query parameters.

## Match Operators
Each header or query matcher supports:
- `exact` (also available as a plain YAML string shorthand, e.g. `Accept: application/json`)
- `contains`
- `regex`
- `absent: true` (matches only when the key is not present in the request)

## Behavior & Edge Cases
- Header names are matched case-insensitively.
- Query parameter names are matched case-sensitively.
- Multi-value headers/query parameters match if any value satisfies `exact`, `contains`, or `regex`.
