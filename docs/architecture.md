# Architecture

**mockguise** is structured around **Ports & Adapters (Hexagonal Architecture)** to enforce SOLID principles, enable parallel feature development, and keep the runtime small enough for a `FROM scratch` Docker image.

## High-Level Design

```text
                  +---------------------------+
                  |      CLI (cmd/mockguise)  |
                  +-------------+-------------+
                                |
          +---------------------+---------------------+
          |                                           |
          v                                           v
+-------------------+                       +-------------------+
| Filesystem Loader |                       |   HTTP Server     |
| (YAML directories)|                       |  & Embedded Web   |
+---------+---------+                       +---------+---------+
          |                                           |
          |          +---------------------+          |
          +--------->|   internal/core     |<---------+
                     | (Domain & Ports)    |
                     +----------+----------+
                                |
       +------------+-----------+-----------+------------+
       |            |                       |            |
       v            v                       v            v
+----------+  +-----------+          +-----------+ +-----------+
| storage  |  |  matcher  |          | response  | |   proxy   |
| (memory) |  |  engine   |          |  builder  | | & record  |
+----------+  +-----------+          +-----------+ +-----------+
```

## Package Boundaries

| Package | Responsibility | Allowed Dependencies |
| :--- | :--- | :--- |
| `internal/core` | Domain models (`Stub`, `Request`, `Response`, `JournalEntry`) and Ports (interfaces). | Go stdlib only. |
| `internal/filesystem` | Recursive YAML directory scanning, parsing, and static validation. | `internal/core`, YAML parser. |
| `internal/storage` | Thread-safe in-memory stub store and request journal. | `internal/core`. |
| `internal/matcher` | Request matching strategies (method, path, headers, query, body) and priority scoring. | `internal/core`. |
| `internal/response` | Response rendering, templating, latency simulation, and fault injection. | `internal/core`. |
| `internal/admin` | REST Admin API (`/__admin/...`) for runtime stub and journal management. | `internal/core`. |
| `internal/proxy` | Upstream forwarding and traffic recording to YAML stubs. | `internal/core`. |
| `internal/server` | HTTP/HTTPS listener, request dispatcher, graceful shutdown, and embedded Web UI. | `internal/core` + adapters. |
| `web/` | React + TypeScript UI compiled into `web/dist` and embedded via `//go:embed`. | Standard frontend deps. |

## Container Strategy (`FROM scratch`)

1. **Stage 1 (Node)**: Builds `web/` into static assets (`web/dist`).
2. **Stage 2 (Go)**: Compiles `cmd/mockguise` with `CGO_ENABLED=0` embedding `web/dist`.
3. **Stage 3 (`scratch`)**: Copies only CA certificates, timezone data (if needed), and the static `mockguise` binary.
