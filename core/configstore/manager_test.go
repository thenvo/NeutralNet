package configstore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func acceptConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if strings.Contains(string(data), "invalid") {
		return errors.New("invalid test config")
	}
	return nil
}

func TestSaveCreatesBackupAndRestoreIsReversible(t *testing.T) {
	store, err := New(filepath.Join(t.TempDir(), "configs"))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := store.Save("mihomo", []byte("port: 7890\n"), acceptConfig); err != nil {
		t.Fatalf("save initial config: %v", err)
	}
	backupID, err := store.Save("mihomo", []byte("port: 7891\n"), acceptConfig)
	if err != nil {
		t.Fatalf("save replacement config: %v", err)
	}
	if backupID == "" {
		t.Fatal("expected previous config backup")
	}

	active, err := store.Load("mihomo")
	if err != nil {
		t.Fatal(err)
	}
	if string(active) != "port: 7891\n" {
		t.Fatalf("unexpected active config: %q", active)
	}

	if _, err := store.Restore("mihomo", backupID, acceptConfig); err != nil {
		t.Fatalf("restore previous config: %v", err)
	}
	active, err = store.Load("mihomo")
	if err != nil {
		t.Fatal(err)
	}
	if string(active) != "port: 7890\n" {
		t.Fatalf("unexpected restored config: %q", active)
	}

	backups, err := store.ListBackups("mihomo")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 2 {
		t.Fatalf("expected two backups after reversible restore, got %d", len(backups))
	}
}

func TestSaveRejectsInvalidConfigWithoutReplacingActive(t *testing.T) {
	store, err := New(filepath.Join(t.TempDir(), "configs"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save("sing-box", []byte("valid: true\n"), acceptConfig); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Save("sing-box", []byte("invalid: true\n"), acceptConfig); err == nil {
		t.Fatal("expected invalid config to be rejected")
	}
	active, err := store.Load("sing-box")
	if err != nil {
		t.Fatal(err)
	}
	if string(active) != "valid: true\n" {
		t.Fatalf("active config changed after failed validation: %q", active)
	}
}

func TestRejectsUnsupportedCoreAndBackupTraversal(t *testing.T) {
	store, err := New(filepath.Join(t.TempDir(), "configs"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save("../outside", []byte("x"), acceptConfig); err == nil {
		t.Fatal("expected unsupported core to be rejected")
	}
	if _, err := store.Restore("mihomo", "../outside", acceptConfig); err == nil {
		t.Fatal("expected invalid backup identifier to be rejected")
	}
}

func TestNewRequiresRoot(t *testing.T) {
	if _, err := New(" "); err == nil {
		t.Fatal("expected empty root to be rejected")
	}
}
