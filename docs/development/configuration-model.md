# NeutralNet Configuration Model

## Scope

The first engine-neutral schema is defined in `core/configmodel`. It is intentionally a conservative common subset rather than a promise that every Mihomo and sing-box feature is interchangeable.

Schema version: `1`.

Supported outbound types:

- `direct` and `block`
- `http` and `socks`
- `shadowsocks`
- `vmess`
- `vless`
- `trojan`

Supported shared fields include endpoint address and port, credentials, Shadowsocks method, UUID, basic TLS settings, mixed inbound port/listen address, log level, domain-suffix rules, CIDR rules, and final outbound.

## Rendering

- `Model.ToMihomo()` renders Mihomo-compatible JSON. JSON is a YAML subset, but the result must still be checked by the installed Mihomo binary before activation.
- `Model.ToSingBox()` renders sing-box JSON.
- Built-in NeutralNet outbound types `direct` and `block` map to Mihomo's `DIRECT` and `REJECT` targets.
- NeutralNet `socks` maps to Mihomo's `socks5` proxy type and remains `socks` for sing-box.

## Validation and limitations

- Unknown schema versions, protocols, duplicate tags, missing references, invalid ports, and invalid CIDRs are rejected.
- The model does not yet represent protocol-specific transports, Reality, multiplexing, sniffing, DNS policy, TUN inbounds, selectors, URL tests, provider subscriptions, or every engine-specific option.
- TLS options are deliberately limited to enabled, server name, and insecure verification behavior.
- Rendering does not establish that a config is accepted by a particular installed core version. Always run the native core validator before saving or starting.
- Do not silently add fields to the common schema when their semantics differ between engines. Add explicit capability checks or engine-specific extensions in a versioned design.

## Tests

Run `go test -race ./core/configmodel`.
