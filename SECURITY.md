# Security Policy

## Reporting a vulnerability

Please do not publish exploitable vulnerability details in a public issue. Until a dedicated private reporting process is configured, contact the repository owner through GitHub's private vulnerability reporting feature if it is enabled.

Include the affected version or commit, impact, reproduction steps, and any relevant logs after removing secrets and personal information.

## Security principles

- Local control APIs bind to loopback by default.
- Remote control must require authentication and authorization.
- Privileged network changes require explicit consent.
- System changes must have a documented rollback path.
- Secrets must be redacted from logs and diagnostics.
- HTTPS interception is not enabled by default.
- Release artifacts should be signed and accompanied by checksums and an SBOM.

This repository is an early developer preview and is not yet suitable for production security-critical use.
