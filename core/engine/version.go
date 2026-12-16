package engine

import "context"

// VersionProvider is an optional capability implemented by adapters that can
// query the version of their configured executable.
type VersionProvider interface {
	Version(ctx context.Context, binaryPath string) (string, error)
}
