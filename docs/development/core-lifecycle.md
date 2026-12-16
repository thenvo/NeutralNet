# Proxy Core Lifecycle

## Scope

The Go control plane owns process lifecycle orchestration. Core-specific command-line details stay inside adapters that implement `core/engine.Adapter`.

## Adapter contract

Each adapter provides:

- `Name()` — stable core identifier.
- `Validate(ctx, binaryPath, configPath)` — invoke the core's native configuration checker.
- `Command(ctx, binaryPath, configPath)` — construct the foreground run command.

Current command conventions:

| Core | Validation | Run |
| --- | --- | --- |
| Mihomo | `mihomo -t -f <config>` | `mihomo -f <config>` |
| sing-box | `sing-box check -c <config>` | `sing-box run -c <config>` |

CLI flags can vary by upstream release. Keep adapter behavior covered by integration tests against the exact core versions selected for each release.

## Manager behavior

`core/process.Manager` currently:

1. Rejects missing, non-regular, or empty config files.
2. Prevents two core processes from being started concurrently.
3. Runs the adapter's native config validation before process launch.
4. Starts the real foreground process and captures stdout/stderr through the configured writer.
5. Tracks core name, PID, start/exit timestamps, and unexpected exit errors.
6. Preserves validation and launch failures in the reported state.
7. Marks unexpected process exits as `failed` and retains the process error.
8. Requests graceful shutdown with an interrupt and force-kills the process if the caller's stop context expires.

A failed process is no longer considered active, so an operator can attempt a new start after reviewing the failure. Automatic restart is not enabled.

The manager does not modify system proxy settings, routes, DNS, firewall rules, or TUN interfaces.

## Local HTTP API

The manager is wired to the authenticated loopback API. See [Control API](control-api.md) for setup and endpoint details.

- `GET /api/v1/core/status`
- `GET /api/v1/core/version`
- `POST /api/v1/core/start`
- `POST /api/v1/core/stop`

The API selects only preconfigured core binaries and config paths; callers cannot submit executable paths. A bearer token is mandatory.

## Current limitations

- Core binaries must be installed and supplied by the operator. Download, signature verification, and version pinning are not implemented.
- Native validation and startup have not yet been tested against pinned Mihomo and sing-box release binaries in CI.
- The current manager allows one active core process at a time.
- Automatic crash recovery, restart backoff, log retention/rotation, structured log parsing, token rotation, audit logging, and rate limiting are not implemented.
- Cross-platform integration tests with actual proxy cores remain required before a public beta.

## Tests

Run:

```bash
go test -race ./...
```

The process manager and API tests use helper subprocesses and do not require proxy-core binaries or change host networking.
