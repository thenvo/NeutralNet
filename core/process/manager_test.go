package process

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type testAdapter struct{}

func (testAdapter) Name() string                                   { return "test-core" }
func (testAdapter) Validate(context.Context, string, string) error { return nil }
func (testAdapter) Command(_ context.Context, _, _ string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=TestHelperProcess", "--", "sleep")
	cmd.Env = append(os.Environ(), "NEUTRALNET_HELPER=1")
	return cmd
}

type invalidConfigAdapter struct{}

func (invalidConfigAdapter) Name() string { return "invalid-core" }
func (invalidConfigAdapter) Validate(context.Context, string, string) error {
	return errors.New("invalid test configuration")
}
func (invalidConfigAdapter) Command(context.Context, string, string) *exec.Cmd {
	return nil
}

func TestHelperProcess(t *testing.T) {
	if os.Getenv("NEUTRALNET_HELPER") != "1" {
		return
	}
	if runtime.GOOS == "windows" {
		for {
			time.Sleep(time.Second)
		}
	}
	for {
		time.Sleep(time.Second)
	}
}

func TestManagerStartAndStop(t *testing.T) {
	config := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(config, []byte("mixed-port: 7890\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	manager := NewManager(nil)
	if err := manager.Start(context.Background(), testAdapter{}, "test-binary", config); err != nil {
		t.Fatalf("start: %v", err)
	}
	if got := manager.State(); got.Status != "running" || got.PID == 0 {
		t.Fatalf("unexpected running state: %+v", got)
	}
	if err := manager.Start(context.Background(), testAdapter{}, "test-binary", config); err == nil {
		t.Fatal("expected duplicate start to fail")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := manager.Stop(ctx); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if got := manager.State(); got.Status != "stopped" {
		t.Fatalf("unexpected stopped state: %+v", got)
	}
}

func TestManagerRejectsEmptyConfig(t *testing.T) {
	config := filepath.Join(t.TempDir(), "empty.yaml")
	if err := os.WriteFile(config, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	manager := NewManager(nil)
	if err := manager.Start(context.Background(), testAdapter{}, "test-binary", config); err == nil {
		t.Fatal("expected empty config to be rejected")
	}
}

func TestManagerRecordsValidationFailure(t *testing.T) {
	config := filepath.Join(t.TempDir(), "invalid.yaml")
	if err := os.WriteFile(config, []byte("invalid: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	manager := NewManager(nil)
	err := manager.Start(context.Background(), invalidConfigAdapter{}, "test-binary", config)
	if err == nil {
		t.Fatal("expected validation to fail")
	}

	state := manager.State()
	if state.Status != "failed" {
		t.Fatalf("expected failed state, got %+v", state)
	}
	if state.LastError == "" {
		t.Fatalf("expected startup error to be retained, got %+v", state)
	}
}
