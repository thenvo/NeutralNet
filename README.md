# NeutralNet

**Your Network. Your Rules. Your Environment.**

NeutralNet is an open-source, cross-platform network privacy and proxy platform. It is designed around a modular control plane, pluggable proxy cores, and explicit, reversible operating-system integration.

> **Status: Developer Preview / early scaffolding.** Features described below are goals unless their implementation is present in source code and covered by tests.

## Project goals

- Desktop support for Windows, macOS, and Linux.
- A Qt 6 / QML desktop application.
- A Go control service with a stable, core-independent API.
- A Rust layer for platform and network integration.
- Pluggable Mihomo and sing-box adapters.
- Per-application routing, DNS controls, and network leak diagnostics.
- LocaleGuard policies that preserve the user's OS language, regional formats, and timezone by default.

## Architecture

| Component | Responsibility | Current implementation status |
| --- | --- | --- |
| NeutralNet Desktop | Qt 6 / QML user interface | Planned |
| NeutralCore | Go control service and lifecycle orchestration | Health endpoint and process manager package |
| NetworkEngine | Rust platform/network integration | Planned |
| Core adapters | Mihomo and sing-box CLI adapters | Initial adapters implemented; real-binary integration pending |
| LocaleGuard | Detect and protect locale preferences | Design stage |
| AppRouter | Per-application routing | Design stage |
| NetShield | DNS/IP/IPv6/WebRTC diagnostics | Design stage |
| NeutralConfig | Subscription, node, and routing configuration | Design stage |
| NeutralSDK | Developer APIs | Design stage |

## Repository layout

```text
apps/desktop/       Qt 6 / QML desktop application
cmd/                Executable entry points
core/               Go control-plane packages and process manager
engine/             Mihomo and sing-box adapters
modules/            LocaleGuard, AppRouter, NetShield, DNS and browser modules
platform/           OS-specific integration
network/            Rust network integration crate
api/                API contracts and schemas
configs/            Example and default configuration
docs/               Architecture, development, security and user guides
tests/              Integration, end-to-end and compatibility tests
.github/workflows/  Continuous integration
```

## Development prerequisites

- Go 1.23 or newer.
- Rust stable toolchain.
- CMake 3.24 or newer and Qt 6 for the desktop application.
- Git.

The Go control plane currently builds independently. Rust and Qt targets will be brought online incrementally.

## Quick start

```bash
go test ./...
go run ./cmd/neutralnet
```

The service listens on `127.0.0.1:17890` by default and exposes `GET /healthz`. This endpoint is for local development only; do not expose the service to an untrusted network.

The Go control plane includes an authenticated loopback API for core lifecycle, managed configuration storage, schema rendering, and value-free configuration diffs. Configure `NEUTRALNET_API_TOKEN` and the selected core binary paths before using it. Schema rendering runs the selected native core validator before returning output; rendered configs may contain credentials. See [Control API](docs/development/control-api.md), [Configuration Model](docs/development/configuration-model.md), and [Schema API](docs/development/configuration-schema-api.md).

## Security principles

- Do not silently modify system proxy, routing, DNS, firewall, or locale settings.
- Require explicit user consent for privileged system changes.
- Provide rollback and recovery paths for changes to operating-system state.
- Bind local control endpoints to loopback by default and add authentication before introducing remote access.
- Never log subscription secrets, credentials, or sensitive configuration values.
- Do not intercept or decrypt HTTPS traffic by default.
- Treat locale preservation as a best-effort policy: application and website behavior may still depend on IP geolocation, account settings, cookies, and application-specific preferences.

## Project status

This project is under active design and early implementation. See [ROADMAP.md](ROADMAP.md). The current manager supports one active core process at a time. Integration against pinned Mihomo and sing-box binaries, token rotation/audit controls, desktop UI, and Rust networking remain future work.

Do not use this preview as a production VPN, firewall, or endpoint-security product.

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), and [SECURITY.md](SECURITY.md) before contributing.

## License

The project-wide license has not yet been finalized. Third-party components retain their own licenses. See [NOTICE](NOTICE). A license audit is required before publishing a stable release.


Subscription import and node health APIs are documented in [Subscriptions and Nodes](docs/development/subscriptions-and-nodes.md).
