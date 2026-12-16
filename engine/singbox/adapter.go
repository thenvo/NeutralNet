// Package singbox integrates the sing-box proxy core.
package singbox

import (
	"context"
	"fmt"
	"os/exec"

	coreengine "github.com/thenvo/NeutralNet/core/engine"
)

// Adapter implements the NeutralNet contract for sing-box.
type Adapter struct{}

var _ coreengine.Adapter = Adapter{}

func (Adapter) Name() string { return "sing-box" }

func (Adapter) Validate(ctx context.Context, binaryPath, configPath string) error {
	cmd := exec.CommandContext(ctx, binaryPath, "check", "-c", configPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sing-box config validation failed: %w: %s", err, string(output))
	}
	return nil
}

func (Adapter) Command(_ context.Context, binaryPath, configPath string) *exec.Cmd {
	return exec.Command(binaryPath, "run", "-c", configPath)
}
