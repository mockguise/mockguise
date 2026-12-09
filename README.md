# mockguise

**mockguise** is a lightweight, language-agnostic HTTP/API mock server written in Go, designed to run as a tiny `FROM scratch` Docker container and configured via YAML files or its REST Admin API.

Inspired by WireMock's richest mocking capabilities without requiring a JVM or language-specific SDKs.

## Why mockguise?

- **Tiny footprint**: Static Go binary running in `FROM scratch` (~few MBs, instant startup).
- **Language-agnostic**: Any stack (Go, Node, Python, Java, Rust, .NET, etc.) interacts via HTTP/REST or YAML files.
- **Filesystem-first & API-driven**: Version your stubs in YAML directories or manage them dynamically via `/__admin` API and Web UI.
- **WireMock-inspired features**: Advanced request matching, dynamic response templating, latency & fault injection, stateful scenarios, and proxy record/playback.

## Documentation

- [Getting Started](docs/getting-started.md)
- [Architecture](docs/architecture.md)
- [Supported Features Index](docs/features/README.md)
- [Roadmap](roadmap/README.md)
- [Project Rules & AI/Contributor Guidelines](AGENTS.md)

## Quick Preview (Planned CLI & Docker)

```bash
docker run --rm -p 8080:8080 \
  -v $(pwd)/mappings:/mappings:ro \
  ghcr.io/mockguise/mockguise:latest serve --mappings-dir /mappings
```

## Contributing

1. Open a **Draft PR** first defining the scope and referencing the target feature/roadmap item.
2. Follow all rules in [AGENTS.md](AGENTS.md) (SOLID, >= 90% test coverage, lint/static checks, living docs).
3. Update the relevant files under [`docs/features/`](docs/features/README.md) and [`roadmap/README.md`](roadmap/README.md) before marking the PR ready for review.

## License

[MIT](LICENSE)
