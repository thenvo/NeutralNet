// Package configstore provides atomic, versioned storage for proxy-core configs.
package configstore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Validator func(path string) error

type Backup struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Size      int64     `json:"size"`
}

type Manager struct {
	root string
	now  func() time.Time
}

func New(root string) (*Manager, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errors.New("config storage root is required")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve config storage root: %w", err)
	}
	if err := os.MkdirAll(abs, 0o700); err != nil {
		return nil, fmt.Errorf("create config storage root: %w", err)
	}
	return &Manager{root: abs, now: time.Now}, nil
}

// Save validates a temporary file before replacing the active config.
func (m *Manager) Save(core string, content []byte, validate Validator) (string, error) {
	dir, err := m.coreDir(core)
	if err != nil {
		return "", err
	}
	if len(content) == 0 {
		return "", errors.New("config content must not be empty")
	}
	if validate == nil {
		return "", errors.New("config validator is required")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create core config directory: %w", err)
	}

	temp, err := writeTemp(dir, content)
	if err != nil {
		return "", err
	}
	defer os.Remove(temp)
	if err := validate(temp); err != nil {
		return "", fmt.Errorf("config validation failed: %w", err)
	}
	return m.commit(core, temp)
}

func (m *Manager) Load(core string) ([]byte, error) {
	path, err := m.configPath(core)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read active config: %w", err)
	}
	return content, nil
}

func (m *Manager) ListBackups(core string) ([]Backup, error) {
	dir, err := m.backupDir(core)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []Backup{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list config backups: %w", err)
	}
	backups := make([]Backup, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".bak") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("inspect config backup: %w", err)
		}
		backups = append(backups, Backup{
			ID:        strings.TrimSuffix(entry.Name(), ".bak"),
			CreatedAt: info.ModTime(),
			Size:      info.Size(),
		})
	}
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})
	return backups, nil
}

// Restore validates a backup before making it active and preserves the current config.
func (m *Manager) Restore(core, backupID string, validate Validator) (string, error) {
	if validate == nil {
		return "", errors.New("config validator is required")
	}
	if backupID == "" || strings.ContainsAny(backupID, "/\\") || strings.Contains(backupID, "..") {
		return "", errors.New("invalid backup identifier")
	}
	backupPath, err := m.backupDir(core)
	if err != nil {
		return "", err
	}
	content, err := os.ReadFile(filepath.Join(backupPath, backupID+".bak"))
	if err != nil {
		return "", fmt.Errorf("read config backup: %w", err)
	}
	dir, err := m.coreDir(core)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create core config directory: %w", err)
	}
	temp, err := writeTemp(dir, content)
	if err != nil {
		return "", err
	}
	defer os.Remove(temp)
	if err := validate(temp); err != nil {
		return "", fmt.Errorf("backup config validation failed: %w", err)
	}
	return m.commit(core, temp)
}

func (m *Manager) commit(core, temp string) (string, error) {
	active, err := m.configPath(core)
	if err != nil {
		return "", err
	}
	backupDir, err := m.backupDir(core)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return "", fmt.Errorf("create backup directory: %w", err)
	}

	backupID := m.now().UTC().Format("20060102T150405.000000000Z")
	backup := filepath.Join(backupDir, backupID+".bak")
	hadActive := false
	if _, err := os.Stat(active); err == nil {
		if err := os.Rename(active, backup); err != nil {
			return "", fmt.Errorf("backup active config: %w", err)
		}
		hadActive = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect active config: %w", err)
	}
	if err := os.Rename(temp, active); err != nil {
		if hadActive {
			if restoreErr := os.Rename(backup, active); restoreErr != nil {
				return "", fmt.Errorf("activate config: %v; restore previous config: %w", err, restoreErr)
			}
		}
		return "", fmt.Errorf("activate config: %w", err)
	}
	if !hadActive {
		return "", nil
	}
	return backupID, nil
}

func writeTemp(dir string, content []byte) (string, error) {
	file, err := os.CreateTemp(dir, ".neutralnet-config-*")
	if err != nil {
		return "", fmt.Errorf("create temporary config: %w", err)
	}
	name := file.Name()
	if err := file.Chmod(0o600); err != nil {
		file.Close()
		os.Remove(name)
		return "", fmt.Errorf("secure temporary config: %w", err)
	}
	if _, err := file.Write(content); err != nil {
		file.Close()
		os.Remove(name)
		return "", fmt.Errorf("write temporary config: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		os.Remove(name)
		return "", fmt.Errorf("sync temporary config: %w", err)
	}
	if err := file.Close(); err != nil {
		os.Remove(name)
		return "", fmt.Errorf("close temporary config: %w", err)
	}
	return name, nil
}

func (m *Manager) coreDir(core string) (string, error) {
	switch core {
	case "mihomo", "sing-box":
		return filepath.Join(m.root, core), nil
	default:
		return "", errors.New("unsupported core name")
	}
}

func (m *Manager) configPath(core string) (string, error) {
	dir, err := m.coreDir(core)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

func (m *Manager) backupDir(core string) (string, error) {
	dir, err := m.coreDir(core)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "backups"), nil
}


// ActivePath returns the managed config path for a supported core.
func (m *Manager) ActivePath(core string) (string, error) {
	return m.configPath(core)
}
