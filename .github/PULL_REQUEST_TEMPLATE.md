## Scope & Roadmap Reference
- **Phase / Front**: <!-- e.g. Phase 1 - Front 1B (YAML Directory Loader) -->
- **Summary**: <!-- Short description of what this PR delivers -->

## Parallelization / Boundaries
- **Touched packages / directories**: <!-- e.g. internal/filesystem, docs/features/filesystem-mapping/ -->
- **Depends on**: <!-- None, or PR #... -->

## Checklist
- [ ] Follows SOLID & `internal/core` dependency rules (`AGENTS.md`)
- [ ] Go coverage >= 90% with `-race` (`make coverage`) — *if Go code changed*
- [ ] `golangci-lint run ./...` passes with 0 issues — *if Go code changed*
- [ ] Web typecheck, lint & coverage >= 90% (`make web-check`) — *if `web/` changed*
- [ ] Living docs updated (`docs/features/<domain>/<feature>.md` + `docs/features/README.md`)
- [ ] `roadmap/README.md` status updated
