// Package mihomo integrates the Mihomo proxy core.
package mihomo

import (
	"context"
	"fmt"
	"os/exec"

	coreengine "github.com/thenvo/NeutralNet/core/engine"
)

// Adapter implements the NeutralNet contract for Mihomo.
type Adapter struct{}

var _ coreengine.Adapter = Adapter{}

func (Adapter) Name() string { return "mihomo" }

func (Adapter) Validate(ctx context.Context, binaryPath, configPath string) error {
	cmd := exec.CommandContext(ctx, binaryPath, "-t", "-f", configPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mihomo config validation failed: %w: %s", err, string(output))
	}
	return nil
}

func (Adapter) Command(_ context.Context, binaryPath, configPath string) *exec.Cmd {
	return exec.Command(binaryPath, "-f", configPath)
}
