# AGENTS.md — Project Rules & Engineering Standards

This file defines the mandatory rules for all human contributors and AI agents working on **mockguise**.

---

## 1. Workflow: PR-First & Parallel Execution

1. **Branch from `main`, PR to `main`, and open a Draft PR first**:
   - Every task or feature branch MUST be created from `main` and every PR MUST target `main` (never chain PRs into other feature branches).
   - Start by opening a **Draft PR** describing the scope, affected packages, and target roadmap item.
   - This keeps work visible and enables parallel contributions across independent fronts without stepping on each other's toes.
2. **Keep PRs focused and small**:
   - One PR = one vertical slice or one well-defined interface/adapter front.
3. **Living Documentation is mandatory (in the feature's own PR/MR)**:
   - Every PR that implements, changes, or removes a feature MUST update its documentation **before being marked ready or merged**:
     - Update the corresponding feature doc under `docs/features/<domain>/<feature>.md`: set **Status** to `Done` (or `In Progress` while still a Draft PR), replace any `Planned` headings/placeholders with the actual implemented behavior, YAML schema, CLI/API usage, and edge cases.
     - Update the status in `docs/features/README.md` (`Planned` -> `In Progress` -> `Done`) so the index never stays `Planned` after a feature PR is merged.
     - Update `docs/architecture.md` if package boundaries, interfaces, or data flows change.
     - Update `roadmap/README.md` status (`Planned` -> `In Progress` -> `Done`).
4. **Mark PRs to delete the branch on merge**:
   - Every PR MUST be configured/merged to delete the source branch automatically on merge (GitHub's "Delete branch on merge" / `gh pr merge --delete-branch`).

---

## 2. Architecture & SOLID Principles

We follow **Ports & Adapters (Hexagonal Architecture)** so fronts can be developed and tested in parallel:

- **S — Single Responsibility**: Keep packages, structs, functions, and React components small and focused on one reason to change.
- **O — Open/Closed**: New matchers, response transformers, or storage backends must be added by implementing interfaces from `internal/core`, not by adding `switch`/`if-else` chains across existing code.
- **L — Liskov Substitution**: All implementations of a `core` interface must honor the same contract and edge-case semantics (including thread-safety).
- **I — Interface Segregation**: Prefer small, consumer-focused interfaces (`StubReader`, `StubWriter`, `RequestMatcher`, `ResponseBuilder`) over monolithic interfaces.
- **D — Dependency Inversion**:
  - `internal/core` **MUST NOT** import any infrastructure package (`internal/storage`, `internal/filesystem`, `internal/server`, `internal/admin`, `internal/proxy`, HTTP frameworks, YAML parsers, etc.).
  - This is enforced automatically by `depguard` in `.golangci.yml`.

---

## 3. Go Backend Standards

- **Coverage**: Minimum **90.0%** statement coverage across Go packages, run with `-race`.
- **Lint & Checkstyle**: Must pass `golangci-lint run` with zero warnings (configured in `.golangci.yml` with Detekt-like strictness: cognitive complexity, function length, line length, error wrapping, `revive`, `gosec`, `depguard`).
- **Concurrency**: All shared in-memory stores and journals must be safe for concurrent access (`sync.RWMutex` or atomic operations) and verified with `go test -race`.
- **Static Binary**: Must compile with `CGO_ENABLED=0` for `FROM scratch` Docker containers.

---

## 4. Web UI Standards (`web/`)

- **Stack**: TypeScript (strict mode) + React + Vite + Vitest.
- **Modular Structure**: Organize code by feature (`web/src/features/<feature>/`), never dumping unrelated components or state into shared monoliths.
- **Static Checks & Lint**: Must pass `tsc --noEmit` and ESLint with zero errors or warnings.
- **Coverage**: Minimum **90.0%** test coverage (lines, branches, functions, statements) enforced by Vitest.
- **UX**: Keep the main workspace clean and focused on active mocking/debugging tasks; rarely changed preferences belong in a dedicated settings modal/view.
- **Single-Binary Delivery**: Production assets in `web/dist` are embedded into the Go binary (`//go:embed`) so Docker remains `FROM scratch`.

---

## 5. Documentation Rules (`docs/features/`)

- **Never put multiple features in the same file.**
- `docs/features/README.md` is strictly an **index** linking to individual feature files.
- Each feature lives in its own file under a domain folder (e.g., `docs/features/filesystem-mapping/yaml-loader.md`), containing:
  - Status (`Planned` / `In Progress` / `Done`)
  - Purpose & Behavior
  - YAML configuration example
  - Admin API / CLI usage (when applicable)
  - Edge cases & limitations

---

## 6. Commit & Code Hygiene

- Prefer [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`).
- Never commit secrets, local artifacts, or `coverage.out` / `node_modules`.
- Run `make check` before marking any PR ready for review.
