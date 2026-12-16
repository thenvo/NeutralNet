package mihomo

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func (Adapter) Version(ctx context.Context, binaryPath string) (string, error) {
	if strings.TrimSpace(binaryPath) == "" {
		return "", fmt.Errorf("mihomo binary path is required")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, binaryPath, "-v").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("query mihomo version: %w: %s", err, strings.TrimSpace(string(output)))
	}
	version := strings.TrimSpace(string(output))
	if version == "" {
		return "", fmt.Errorf("mihomo returned an empty version")
	}
	return version, nil
}
