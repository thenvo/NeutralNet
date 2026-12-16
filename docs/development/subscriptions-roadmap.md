# 0.3.0 subscription and node inventory

- [x] Parse common Shadowsocks, VMess, VLESS, Trojan, SOCKS, HTTP, and HTTPS proxy URI forms.
- [x] Accept newline-delimited URI lists and base64-wrapped subscription text.
- [x] Enforce request and node-count limits; reject malformed/unsupported entries.
- [x] Add authenticated subscription import and node inventory endpoints.
- [x] Keep imported credentials in memory only and omit them from API responses.
- [x] Add bounded TCP endpoint reachability checks with explicit diagnostic scope.
- [ ] Add OS credential-vault integration before persisting credentials.
- [ ] Add subscription URL refresh with SSRF defenses, redirect policy, and size limits.
- [ ] Add robust vendor-specific parsing and explicit unsupported-feature reporting.
- [ ] Add authenticated proxy-protocol checks and end-to-end tunnel diagnostics.
- [ ] Add node inventory persistence for non-secret metadata and stable identifiers.
- [ ] Add refresh scheduling, update diff, and user-controlled subscription lifecycle.
