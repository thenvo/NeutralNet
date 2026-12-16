# Roadmap

This roadmap describes intentions, not completed functionality. Milestones may change as implementation and testing progress.

## 0.1.0 — Developer Preview
- [x] Establish repository structure and project principles.
- [x] Add a minimal Go HTTP service and health endpoint.
- [ ] Add architecture decision records.
- [ ] Add baseline CI and dependency/license scanning.

## 0.2.0 — Core lifecycle
- [x] Define a stable proxy-core adapter interface.
- [x] Add Mihomo and sing-box CLI adapters.
- [x] Implement real process start, stop, PID/status tracking, and output capture.
- [x] Invoke native core configuration validation before process launch.
- [x] Add process-manager tests using a controlled helper subprocess.
- [ ] Add integration tests against pinned Mihomo and sing-box binaries.
- [x] Expose lifecycle operations through an authenticated loopback API.
- [ ] Add process supervision, crash-restart policy, and log rotation.
- [x] Detect installed Mihomo and sing-box versions through bounded CLI calls.
- [x] Expose core version detection through the authenticated local API.

## 0.2.2 — Configuration foundation
- [x] Add atomic active-config storage for Mihomo and sing-box.
- [x] Validate candidate configs before replacing active files.
- [x] Create timestamped backups before replacement.
- [x] Restore a backup through validation and a reversible replacement.
- [x] Add tests for invalid config rejection, backup, restore, and path validation.
- [x] Expose authenticated config read/write/validate/backup/restore API routes.
- [x] Route core process startup through managed config paths and migrate validated initial configs.
- [x] Add the first versioned engine-neutral config schema and basic Mihomo/sing-box renderers.
- [x] Add diagnostic-copy redaction for UUIDs, usernames, and passwords.
- [x] Add value-free model diff paths and authenticated render/diff API routes.
- [ ] Add encrypted credential storage backed by an OS credential vault.
- [ ] Add backup retention and crash-recovery behavior.

## 0.3.0 — Configuration and subscriptions
- [x] Add common proxy subscription URI parsing with request and node-count limits.
- [x] Add authenticated in-memory node inventory APIs with credential redaction.
- [x] Add bounded TCP reachability checks with explicit diagnostic limitations.
- [ ] Add OS credential-vault integration and safe subscription URL refresh.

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
