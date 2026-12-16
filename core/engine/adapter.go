// Package engine defines the contract implemented by proxy-core adapters.
package engine

import (
	"context"
	"os/exec"
)

// Adapter isolates core-specific command-line behavior from the control plane.
type Adapter interface {
	Name() string
	Validate(ctx context.Context, binaryPath, configPath string) error
	Command(ctx context.Context, binaryPath, configPath string) *exec.Cmd
}
