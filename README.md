# NeutralNet

**Your Network. Your Rules. Your Environment.**

NeutralNet is an open-source, cross-platform network privacy and proxy platform. It is designed around a modular control plane, pluggable proxy cores, and explicit, reversible operating-system integration.

> **Status: Developer Preview / early scaffolding.** This repository is the starting point for development. Features described below are goals unless their implementation is present in source code and covered by tests.

## Project goals

- Desktop support for Windows, macOS, and Linux.
- A Qt 6 / QML desktop application.
- A Go control service with a stable, core-independent API.
- A Rust layer for platform and network integration.
- Pluggable Mihomo and sing-box adapters.
- Per-application routing, DNS controls, and network leak diagnostics.
- LocaleGuard policies that preserve the user's OS language, regional formats, and timezone by default.

## Architecture

| Component | Responsibility | Initial implementation status |
| --- | --- | --- |
| NeutralNet Desktop | Qt 6 / QML user interface | Scaffold planned |
| NeutralCore | Go control service and lifecycle orchestration | Initial service scaffold |
| NetworkEngine | Rust platform/network integration | Scaffold planned |
| Core adapters | Mihomo and sing-box integration behind an interface | Interface planned |
| LocaleGuard | Detect and protect locale preferences | Design stage |
| AppRouter | Per-application routing | Design stage |
| NetShield | DNS/IP/IPv6/WebRTC diagnostics | Design stage |
| NeutralConfig | Subscription, node, and routing configuration | Design stage |
| NeutralSDK | Developer APIs | Design stage |

## Repository layout

```text
apps/desktop/       Qt 6 / QML desktop application
cmd/                Executable entry points
core/               Go control-plane packages
engine/             Proxy-core adapter interfaces and implementations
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

- Go 1.23 or newer (the module declares its minimum supported version).
- Rust stable toolchain.
- CMake 3.24 or newer and Qt 6 for the desktop application.
- Git.

Only the Go service is expected to build in the first scaffold. Rust and Qt targets will be brought online incrementally.

## Quick start

```bash
go test ./...
go run ./cmd/neutralnet
```

The service listens on `127.0.0.1:17890` by default. It exposes a basic health endpoint at `GET /healthz`. This initial endpoint is for local development only; do not expose the service to an untrusted network.

## Security principles

- Do not silently modify system proxy, routing, DNS, firewall, or locale settings.
- Require explicit user consent for privileged system changes.
- Provide rollback and recovery paths for changes to operating-system state.
- Bind local control endpoints to loopback by default and add authentication before introducing remote access.
- Never log subscription secrets, credentials, or sensitive configuration values.
- Do not intercept or decrypt HTTPS traffic by default.
- Treat locale preservation as a best-effort policy: application and website behavior may still depend on IP geolocation, account settings, cookies, and application-specific preferences.

## Project status

This project is under active design and early implementation. See [ROADMAP.md](ROADMAP.md) for planned milestones. Do not use this preview as a production VPN, firewall, or endpoint-security product.

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), and [SECURITY.md](SECURITY.md) before contributing.

## License

The project-wide license has not yet been finalized. Third-party components retain their own licenses. See [NOTICE](NOTICE). A license audit is required before publishing a stable release.
