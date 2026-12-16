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

The initial Go service exposes only a development health endpoint. Proxy process management, desktop UI, Rust networking, and the modules above are not implemented in this scaffold yet.
