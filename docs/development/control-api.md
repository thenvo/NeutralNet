# Local Control API

The development service exposes core lifecycle operations on loopback. All `/api/v1/core/*` routes require a bearer token configured with `NEUTRALNET_API_TOKEN`.

## Configuration

Set the token and paths to locally installed core binaries and configuration files:

```bash
export NEUTRALNET_API_TOKEN="replace-with-a-long-random-secret"
export NEUTRALNET_MIHOMO_BINARY="/absolute/path/to/mihomo"
export NEUTRALNET_MIHOMO_CONFIG="/absolute/path/to/config.yaml"
export NEUTRALNET_SINGBOX_BINARY="/absolute/path/to/sing-box"
export NEUTRALNET_SINGBOX_CONFIG="/absolute/path/to/config.json"
go run ./cmd/neutralnet
```

The service refuses non-loopback listen addresses. Do not put tokens in source control, shell history, screenshots, or issue reports.

## Endpoints

### Read current core state

`GET /api/v1/core/status`

### Detect an installed core version

`GET /api/v1/core/version?core=mihomo`

The `core` query parameter must name a configured adapter (`mihomo` or `sing-box`). The endpoint executes that adapter's version command with a bounded timeout and returns the detected version string. It does not download or update binaries.

### Start a configured core

`POST /api/v1/core/start`

JSON body:

```json
{"core":"mihomo"}
```

Allowed core names are `mihomo` and `sing-box`. Binary and config paths are controlled by the service environment, not accepted from API callers.

### Stop the active core

`POST /api/v1/core/stop`

## Authentication

Send the header:

`Authorization: Bearer <NEUTRALNET_API_TOKEN>`

The service returns 503 if no token is configured and 401 if the supplied token is invalid.

## Safety and limitations

- The service binds to loopback only.
- Lifecycle routes are authenticated.
- Core paths are configured by the local operator; clients cannot submit arbitrary executable paths.
- The service does not alter system proxy settings, routes, DNS, firewall rules, or TUN interfaces.
- This is an early development API. Token rotation, per-client authorization, audit logging, rate limiting, and remote access are not implemented.
