# Local Control API

The development service exposes core lifecycle and configuration operations on loopback. Every /api/v1/* route requires a bearer token configured with NEUTRALNET_API_TOKEN.

## Configuration

Set the token and paths to locally installed core binaries and optional initial configuration files:

    export NEUTRALNET_API_TOKEN="replace-with-a-long-random-secret"
    export NEUTRALNET_MIHOMO_BINARY="/absolute/path/to/mihomo"
    export NEUTRALNET_MIHOMO_CONFIG="/absolute/path/to/config.yaml"
    export NEUTRALNET_SINGBOX_BINARY="/absolute/path/to/sing-box"
    export NEUTRALNET_SINGBOX_CONFIG="/absolute/path/to/config.json"
    # Optional; defaults to the OS user config directory under NeutralNet/configs.
    export NEUTRALNET_CONFIG_DIR="/absolute/path/to/neutralnet-configs"
    go run ./cmd/neutralnet

On first startup, an optional source config is copied into managed storage only after native validation. The process manager subsequently uses the managed active config path. If no initial config is supplied, create one through the config API before starting that core.

The service refuses non-loopback listen addresses. Do not put tokens in source control, shell history, screenshots, or issue reports.

## Core endpoints

- GET /api/v1/core/status — read current core state.
- GET /api/v1/core/version?core=mihomo — detect an installed core version.
- POST /api/v1/core/start — start a configured core, with JSON body {"core":"mihomo"}.
- POST /api/v1/core/stop — stop the active core.

Allowed core names are mihomo and sing-box. Binary and managed config paths are controlled by the service, not accepted from API callers.

## Configuration endpoints

All config endpoints accept only configured core names. Config writes and validation are limited to 1 MiB request bodies.

### Read active config

GET /api/v1/config?core=mihomo

Returns JSON containing core and content. Config content is returned verbatim and may contain proxy credentials or subscription secrets. Treat the response as sensitive.

### Validate without saving

POST /api/v1/config/validate

JSON body:

    {"core":"mihomo","content":"mixed-port: 7890"}

Runs the configured core's native validator against a temporary owner-only file. It does not replace the active config.

### Save active config

PUT /api/v1/config

Uses the same JSON body as validation. The candidate is validated before activation. If an active config exists, it is retained as a timestamped backup.

### List backups

GET /api/v1/config/backups?core=mihomo

Returns backup identifiers, timestamps, and sizes.

### Restore a backup

POST /api/v1/config/restore

JSON body:

    {"core":"mihomo","backup_id":"20261216T120000.000000000Z"}

The backup is validated before activation. The previously active config is retained as another backup, so restore is reversible.

## Authentication

Send the header:

    Authorization: Bearer <NEUTRALNET_API_TOKEN>

The service returns 503 if no token is configured and 401 if the supplied token is invalid.

## Safety and limitations

- The service binds to loopback only; loopback is not treated as a substitute for authentication.
- Core executable paths are configured by the local operator; clients cannot submit arbitrary executable paths.
- Managed config files and backups may contain secrets and are stored as local plaintext with restrictive file permissions. Protect the OS account and config directory.
- The API does not log config content. Clients should not log raw request/response bodies either.
- Saving a config does not hot-reload a running core. Stop and start the core to apply the new file.
- Backup retention, cross-process locking, crash-recovery journaling, token rotation, per-client authorization, audit logging, and rate limiting are not implemented.
- The service does not alter system proxy settings, routes, DNS, firewall rules, or TUN interfaces.
