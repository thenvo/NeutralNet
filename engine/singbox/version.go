package singbox

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func (Adapter) Version(ctx context.Context, binaryPath string) (string, error) {
	if strings.TrimSpace(binaryPath) == "" {
		return "", fmt.Errorf("sing-box binary path is required")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, binaryPath, "version").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("query sing-box version: %w: %s", err, strings.TrimSpace(string(output)))
	}
	version := strings.TrimSpace(string(output))
	if version == "" {
		return "", fmt.Errorf("sing-box returned an empty version")
	}
	return version, nil
}
