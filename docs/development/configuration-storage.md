# Configuration Storage

## Scope

The configuration store persists one active YAML config per supported core:

- Mihomo: `<root>/mihomo/config.yaml`
- sing-box: `<root>/sing-box/config.yaml`

Previous active versions are retained under each core's `backups/` directory.

## Save workflow

1. Reject unknown core identifiers and empty configuration content.
2. Create a temporary file in the target core directory with owner-only permissions.
3. Flush the temporary file to disk.
4. Run the caller-supplied native validator against that temporary file.
5. If validation fails, remove the temporary file and leave the active config untouched.
6. Rename the current config to a timestamped backup.
7. Atomically rename the validated temporary file into the active config path.
8. If activation fails, attempt to restore the previous config.

## Restore workflow

Restore accepts only a backup identifier returned by the store. It reads the backup, writes a temporary candidate, validates it, and then activates it through the same backup-and-replace path. The current active config is retained as a new backup, making restore reversible.

## API integration status

The storage package is implemented but is not yet exposed through the HTTP API. The next step is to wire it to the configured Mihomo and sing-box adapters, add authenticated config read/write/backup/restore routes, and enforce request size limits and strict core allowlists.

## Security and limitations

- The storage package accepts only the core identifiers `mihomo` and `sing-box`.
- Temporary configuration files are created with owner-only permissions.
- Validation is mandatory for writes and restores.
- This package does not parse YAML/JSON itself; it relies on the selected core's native validator.
- Config files may contain subscription credentials or proxy secrets. API responses and logs must redact secrets; do not log raw config content.
- Backups are local plaintext files. Protect the storage directory with OS account permissions and consider encrypted storage where the threat model requires it.
- Retention limits, backup pruning, cross-process locking, and crash-recovery journaling are not implemented yet.
- Atomic rename behavior depends on the filesystem. Keep temporary files and active files on the same filesystem, as this implementation does.

## Tests

Run:

```bash
go test -race ./...
```
