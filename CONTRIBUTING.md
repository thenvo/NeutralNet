# Contributing

Thanks for your interest in NeutralNet.

## Before opening a pull request
1. Search existing issues and pull requests.
2. For substantial changes, open an issue to discuss the design first.
3. Keep changes focused and include tests where practical.
4. Update documentation when behavior or interfaces change.
5. Never include credentials, subscription URLs, private keys, or personal data.

## Development checks

```bash
gofmt -w ./cmd ./core
go vet ./...
go test ./...
```

Rust and Qt checks will be added as those components become buildable.

## Commit messages

Use clear, scoped messages, for example:

- `feat(core): add core lifecycle manager`
- `fix(locale): avoid changing system timezone`
- `docs(architecture): clarify adapter boundaries`

Developer Certificate of Origin sign-off is proposed for future contribution policy; it is not yet enforced by automation.
