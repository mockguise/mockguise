# Static Responses

- **Status**: `In Progress` (Phase 1 — Front 1D)
- **Domain**: Response & Simulation

## Purpose
Return configured HTTP status codes, headers, and static string/JSON/binary bodies, and serve the `/health` endpoint.

## Expected Behavior
- Defaults `response.status` to `200` when omitted (`0`).
- Copies configured `response.headers` onto the HTTP response.
- Writes `response.body` as UTF-8 bytes or decodes `response.bodyBase64` into raw binary bytes.
- Serves `GET /health` with `200 OK` and `{"status":"ok"}`.
- Returns `404 Not Found` JSON (`{"error":"no matching stub found","method":...,"path":...}`) when no stub matches.
- Graceful shutdown on `SIGINT` / `SIGTERM` with `ReadHeaderTimeout` and `IdleTimeout` configured.
