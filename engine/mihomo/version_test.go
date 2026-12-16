package mihomo

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestVersion(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "mihomo-version")
	script := "#!/bin/sh\nprintf 'Mihomo version test-build\\n'\n"
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := (Adapter{}).Version(context.Background(), binary)
	if err != nil {
		t.Fatal(err)
	}
	if got != "Mihomo version test-build" {
		t.Fatalf("unexpected version: %q", got)
	}
}
