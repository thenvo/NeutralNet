# Architecture Overview

## Design boundaries

NeutralNet separates user interface, control-plane orchestration, proxy-core integration, and operating-system networking.

- **Desktop:** Qt 6 / QML presents status, configuration, diagnostics, and consent prompts.
- **NeutralCore:** Go owns configuration validation, API orchestration, core lifecycle, and health monitoring.
- **NetworkEngine:** Rust owns platform-specific networking operations behind narrow interfaces.
- **Core adapters:** Mihomo and sing-box are isolated behind a stable adapter contract. The control plane must not depend on private implementation details of either core.
- **Modules:** LocaleGuard, AppRouter, NetShield, DNS management, and browser management are independently testable capabilities.

## Safety invariants

1. No privileged system change without explicit user consent.
2. Every system change must have a recovery or rollback strategy.
3. Local APIs bind to loopback by default and must gain authentication before remote exposure.
4. Configuration and logs must not leak credentials or subscription secrets.
5. LocaleGuard observes and protects preferences; it does not silently rewrite OS locale or timezone.
6. Proxy node geography must not automatically mutate OS language, regional formats, or timezone.

## Locale behavior limitations

Applications and websites may choose language using IP geolocation, account region, cookies, or internal settings. NeutralNet can configure supported applications and report observed behavior, but cannot guarantee that every third-party application or website will retain a chosen language.

## Current implementation

The Go code includes a core adapter contract, Mihomo and sing-box CLI adapters, and a process manager that checks config-file presence and size, invokes native core validation, starts/stops a real child process, captures stdout/stderr, and tracks PID and exit state. Lifecycle operations are currently library-level only and are not exposed through the HTTP API.

The manager currently supports one active core process. Actual integration against pinned upstream core binaries remains pending. The HTTP service exposes only a development health endpoint. Desktop UI, Rust networking, and the remaining modules are not implemented yet.
