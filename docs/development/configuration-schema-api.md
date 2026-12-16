# NeutralNet Configuration Schema API

All endpoints require the local API bearer token. Requests and responses containing
rendered configurations may include credentials. Clients must keep them in memory
only where possible and must not log or persist API response bodies.

## Render a shared model

`POST /api/v1/config/render`

```json
{
  "core": "mihomo",
  "model": {
    "schema_version": 1,
    "mixed_port": 7890,
    "listen": "127.0.0.1",
    "outbounds": [
      {"tag":"local","type":"direct"}
    ],
    "final_outbound": "local"
  }
}
```

The service validates the shared schema, renders the selected engine format, then
runs the installed native core validator before returning it. The response includes
`secrets_included: true`; it is sensitive and marked `Cache-Control: no-store`.
Rendering does not save or activate the configuration.

## Compare models

`POST /api/v1/config/diff`

Provide `before` and `after` NeutralNet models. The response contains changed JSON
paths only, never old/new values. Secret changes are therefore detectable by path
without disclosing credential material.

## Redaction

Use `configmodel.Model.Redacted()` for diagnostic copies. It masks UUIDs,
usernames, and passwords and does not mutate the source model. A redacted model is
not executable and must never replace the stored configuration.

## Compatibility boundaries

Schema version 1 is a deliberately limited common subset. It does not provide
lossless import/export for arbitrary native Mihomo or sing-box configurations.
Unsupported engine-specific features must be preserved outside the shared model or
remain in native configuration files; do not silently discard them during migration.
