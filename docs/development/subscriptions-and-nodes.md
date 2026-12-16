# Subscription Import and Node Health API

All endpoints require the local API bearer token. The subscription import endpoint
accepts pasted content; it does not fetch arbitrary remote URLs.

## Supported URI formats

The parser currently supports common forms of:

- Shadowsocks (`ss://`, SIP002 userinfo and legacy method/password form)
- VMess (`vmess://` base64 JSON)
- VLESS (`vless://`)
- Trojan (`trojan://`)
- SOCKS5 (`socks5://` and `socks://`)
- HTTP and HTTPS proxy URIs

A subscription may be a newline-delimited URI list or base64-encoded text containing
that list. Imports are limited to 500 nodes and 1 MiB per request. Unsupported or
malformed lines reject the import rather than silently dropping entries.

## Import pasted subscription content

`POST /api/v1/subscriptions/import`

```json
{
  "content": "trojan://REDACTED@proxy.example.com:443#edge"
}
```

The service parses the content and replaces the in-memory node inventory atomically.
The response contains public node metadata only. Credentials are held in process
memory and are not written to disk; they are lost when the service exits or the
inventory is replaced. The API response includes `credentials_persisted: false`.

## List nodes

`GET /api/v1/nodes`

Returns node identity, protocol, endpoint, TLS metadata, and the latest TCP health
result. It never returns usernames, passwords, UUIDs, or Shadowsocks methods.

## Run TCP reachability checks

`POST /api/v1/nodes/check`

The checker attempts a bounded TCP connection to each imported endpoint. This is
only a reachability signal. It does not validate proxy credentials, complete a TLS
handshake, establish a proxy tunnel, or measure application-level throughput.
The response identifies the check type explicitly.

## Security and current limitations

- The service does not download subscription URLs, avoiding arbitrary outbound URL
  fetching and SSRF exposure in this milestone.
- Credentials are not persisted. OS keychain-backed encrypted storage is a later
  milestone; do not assume credentials survive service restart.
- Import replaces the current in-memory inventory; subscription refresh scheduling
  and incremental updates are not implemented yet.
- TCP health checks are sequential and bounded by a per-endpoint timeout.
- The parser handles common URI subsets, not every vendor-specific extension,
  transport, plugin, Reality, or obfuscation option. Unsupported syntax must not be
  treated as a successfully imported equivalent.
