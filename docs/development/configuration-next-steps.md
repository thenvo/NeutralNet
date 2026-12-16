# Configuration model security and API

- [x] Add schema-level credential redaction for diagnostic copies.
- [x] Add value-free configuration diff paths.
- [x] Add authenticated schema-to-core rendering endpoint with native validation.
- [ ] Add encrypted credential storage backed by an OS keychain/credential vault.
- [ ] Add native configuration importers with explicit unsupported-field reporting.
- [ ] Add schema migration framework when a second schema version is defined.
- [ ] Add verified hot reload/restart transaction per pinned core version.
- [ ] Add backup retention and crash-recovery journaling.

Hot reload is intentionally not claimed as complete: Mihomo and sing-box expose
different reload mechanisms and guarantees. NeutralNet must implement and test
each adapter against pinned core versions before enabling live reload.
