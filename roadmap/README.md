# Roadmap

This document tracks all implementation phases, parallel work fronts, and current status.

> **Rule**: Every work front starts by opening a Draft PR referencing its phase and front ID.

## Status Legend
- `Planned` — Scoped, ready to be picked up via Draft PR.
- `In Progress` — Active PR open.
- `Done` — Merged to `main` with >= 90% coverage, passing lint, and updated docs.

---

## Phase 0 — Foundation & Guardrails (`In Progress` -> Initial Setup)
- [x] Repository structure (`cmd/`, `internal/`, `web/`, `docs/`, `roadmap/`)
- [x] `AGENTS.md` (SOLID, PR-first, >= 90% coverage, modular docs)
- [x] `.golangci.yml` (Detekt-style lint + `depguard` for `internal/core`)
- [x] `web/` TypeScript strict + ESLint + Vitest >= 90% config
- [x] `Dockerfile` (`FROM scratch` multi-stage) & `Makefile`
- [x] GitHub Actions CI + PR Template

## Phase 1 — MVP Core & Filesystem Mapping (`Done`)
> **Prerequisite for Phase 2 (Admin API)**: Filesystem mapping must be complete first.

| Front | Scope | Parallelizable? | Status |
| :--- | :--- | :--- | :--- |
| **1A** | `internal/core` domain & ports + `internal/storage` thread-safe in-memory store | Yes (first) | `Done` |
| **1B** | `internal/filesystem` recursive YAML directory loader + `validate` CLI | Yes (after 1A ports) | `Done` |
| **1C** | `internal/matcher` (method, exact/prefix/regex path, headers, query) | Yes (after 1A ports) | `Done` |
| **1D** | `internal/response` static builder + `internal/server` HTTP server & `/health` | Yes (after 1A ports) | `Done` |

## v0.1.0 — Dynamic Responses & Stateful Scenarios (`In Progress`)
> Prioritized before Phase 2 so YAML-driven mocks cover dynamic payloads, pagination, and WireMock-style state transitions.

| Front | Scope | Parallelizable? | Status |
| :--- | :--- | :--- | :--- |
| **4B** | Dynamic Response Templating (`template: true`, request vars, `jsonPath`, `uuid`, `now`, `seq`, pagination) | Yes | `In Progress` |
| **5A** | Stateful Scenarios (WireMock-style `name`, `requiredState`, `newState`, `Started` default) | After 4B or parallel | `Planned` |

## Phase 2 — Admin API & Observability (`Planned`)
> Depends on Phase 1.

| Front | Scope | Parallelizable? | Status |
| :--- | :--- | :--- | :--- |
| **2A** | `internal/admin` REST API (`/__admin/mappings`, `/__admin/reset`) | Yes | `Planned` |
| **2B** | Request Journal & Verification (`/__admin/requests`, unmatched requests) | Yes | `Planned` |
| **2C** | Filesystem Hot-Reload (watcher for YAML directories) | Yes | `Planned` |

## Phase 3 — Web UI (`Planned`)
> Can run in parallel as soon as the Phase 2 Admin API contract is defined.

| Front | Scope | Parallelizable? | Status |
| :--- | :--- | :--- | :--- |
| **3A** | React + TS app shell, Admin API client, embedded serving in Go (`//go:embed`) | Yes | `Planned` |
| **3B** | Stubs list, YAML/JSON editor, and live test runner | Yes | `Planned` |
| **3C** | Live Request Journal inspector & unmatched traffic viewer | Yes | `Planned` |

## Phase 4 — Advanced Matching & Dynamic Responses (`Planned`)

| Front | Scope | Parallelizable? | Status |
| :--- | :--- | :--- | :--- |
| **4A** | Body matchers (`equalToJson`, `matchesJsonPath`, `contains`, regex, XML/XPath) | Yes | `Planned` |
| **4B** | Dynamic Response Templating (promoted to `v0.1.0`) | Yes | `In Progress` |
| **4C** | Latency simulation (fixed, random/lognormal) & Fault injection | Yes | `Planned` |

## Phase 5 — Stateful Mocks, Proxy & Ecosystem (`Planned`)

| Front | Scope | Parallelizable? | Status |
| :--- | :--- | :--- | :--- |
| **5A** | Stateful Scenarios (promoted to `v0.1.0`) | Yes | `Planned` |
| **5B** | Proxy mode & Record/Playback to YAML files | Yes | `Planned` |
| **5C** | Async Webhooks / Callbacks | Yes | `Planned` |
| **5D** | Multi-arch GHCR releases (`amd64`/`arm64`) & GitHub Pages docs site | Yes | `Planned` |
