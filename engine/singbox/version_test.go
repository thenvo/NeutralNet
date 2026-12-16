package singbox

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell-script fixture is Unix-specific")
	}
	dir := t.TempDir()
	binary := filepath.Join(dir, "sing-box-version")
	script := "#!/bin/sh\nprintf 'sing-box version test-build\\n'\n"
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := (Adapter{}).Version(context.Background(), binary)
	if err != nil {
		t.Fatal(err)
	}
	if got != "sing-box version test-build" {
		t.Fatalf("unexpected version: %q", got)
	}
}
