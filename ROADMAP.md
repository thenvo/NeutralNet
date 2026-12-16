# Roadmap

This roadmap describes intentions, not completed functionality. Milestones may change as implementation and testing progress.

## 0.1.0 — Developer Preview
- [x] Establish repository structure and project principles.
- [x] Add a minimal Go HTTP service and health endpoint.
- [ ] Add architecture decision records.
- [ ] Add baseline CI and dependency/license scanning.

## 0.2.0 — Core lifecycle
- [ ] Define a stable proxy-core adapter interface.
- [ ] Implement process start, stop, status, logs, and graceful cleanup.
- [ ] Validate generated configurations before launching a core.
- [ ] Add integration tests using controlled test processes.

## 0.3.0 — Configuration and subscriptions
- [ ] Define versioned configuration schemas.
- [ ] Add subscription parsing with secret redaction.
- [ ] Add node inventory and health checks.

## 0.4.0 — LocaleGuard and browser policies
- [ ] Detect OS display language, regional formats, and timezone.
- [ ] Report locale drift without silently changing system settings.
- [ ] Add supported per-browser policy integrations.

## 0.5.0 — Network integration
- [ ] Add explicit-consent system proxy integration.
- [ ] Design DNS and TUN integration for each supported OS.
- [ ] Provide rollback and recovery behavior.

## 0.6.0 — Diagnostics and security
- [ ] Add DNS, IP, IPv6, and WebRTC diagnostic workflows.
- [ ] Add threat modeling, security review, and SBOM generation.

## 0.8.0 — Public beta
- [ ] Complete cross-platform compatibility testing.
- [ ] Publish installation and recovery documentation.

## 0.9.0 — Release candidate
- [ ] Feature freeze and regression testing.
- [ ] Review third-party licenses and release signing.

## 1.0.0 — Stable
- [ ] Ship only after security, compatibility, and documentation gates pass.
