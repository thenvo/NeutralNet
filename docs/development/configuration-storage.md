# Configuration Storage

## Scope

The configuration store persists one active YAML-compatible config file per supported core:

- Mihomo: <root>/mihomo/config.yaml
- sing-box: <root>/sing-box/config.yaml

Previous active versions are retained under each core's backups/ directory. The root defaults to the operating system's user config directory under NeutralNet/configs; set NEUTRALNET_CONFIG_DIR to override it.

## Save workflow

1. Reject unknown core identifiers and empty configuration content.
2. Create a temporary file in the target core directory with owner-only permissions.
3. Flush the temporary file to disk.
4. Run the configured core's native validator against that temporary file.
5. If validation fails, remove the temporary file and leave the active config untouched.
6. Rename the current config to a timestamped backup.
7. Atomically rename the validated temporary file into the active config path.
8. If activation fails, attempt to restore the previous config.

## Restore workflow

Restore accepts only a backup identifier returned by the store. It reads the backup, writes a temporary candidate, validates it, and then activates it through the same backup-and-replace path. The current active config is retained as a new backup, making restore reversible.

## Startup migration

On first startup, if an operator supplies NEUTRALNET_MIHOMO_CONFIG or NEUTRALNET_SINGBOX_CONFIG, the service reads that file, validates it using the configured core binary, and seeds managed storage. The process manager then uses the managed active path. If no source file is supplied, the managed path is created when the user first saves a config through the API.

## API integration

The authenticated loopback API exposes read, validate, save, backup-list, and restore operations. Config write and validation request bodies are limited to 1 MiB. Only configured Mihomo and sing-box cores are accepted.

## Security and limitations

- Temporary configuration files are created with owner-only permissions.
- Validation is mandatory for writes, restores, and initial migration.
- The store does not parse YAML/JSON itself; it relies on the selected core's native validator.
- Config files and backups may contain subscription credentials or proxy secrets. The API returns raw config only to an authenticated local client; treat it as sensitive.
- Backups are local plaintext files. Protect the storage directory with OS account permissions and consider encrypted storage where the threat model requires it.
- Retention limits, backup pruning, cross-process locking, and crash-recovery journaling are not implemented yet.
- Saving a config does not hot-reload a running core. Restart the core to apply changes.
- Atomic rename behavior depends on the filesystem. Temporary files and active files are kept on the same filesystem.

## Tests

    go test -race ./...
