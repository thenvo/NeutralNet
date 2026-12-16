// Package process manages the lifecycle of external proxy-core processes.
package process

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/thenvo/NeutralNet/core/engine"
)

const defaultStopTimeout = 5 * time.Second

// State is a point-in-time view of the managed core process.
type State struct {
	Core      string     `json:"core"`
	Status    string     `json:"status"`
	PID       int        `json:"pid,omitempty"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	ExitedAt  *time.Time `json:"exited_at,omitempty"`
	LastError string     `json:"last_error,omitempty"`
}

type managedProcess struct {
	cmd      *exec.Cmd
	done     chan struct{}
	stopping bool
}

// Manager permits one active proxy core at a time. It does not modify OS network settings.
type Manager struct {
	mu       sync.RWMutex
	current  *managedProcess
	starting bool
	state    State
	logs     io.Writer
}

func NewManager(logs io.Writer) *Manager {
	if logs == nil {
		logs = io.Discard
	}
	return &Manager{logs: &lockedWriter{mu: &sync.Mutex{}, w: logs}, state: State{Status: "stopped"}}
}

// Start validates the config using the selected core, then starts its real process.
func (m *Manager) Start(ctx context.Context, adapter engine.Adapter, binaryPath, configPath string) error {
	if adapter == nil {
		return errors.New("core adapter is required")
	}
	if binaryPath == "" {
		return errors.New("core binary path is required")
	}
	if err := validateConfigFile(configPath); err != nil {
		return err
	}

	m.mu.Lock()
	if m.current != nil || m.starting {
		m.mu.Unlock()
		return errors.New("a proxy core is already running or starting")
	}
	m.starting = true
	m.state = State{Core: adapter.Name(), Status: "starting"}
	m.mu.Unlock()

	started := false
	defer func() {
		if !started {
			m.mu.Lock()
			m.starting = false
			if m.current == nil {
				m.state = State{Core: adapter.Name(), Status: "stopped"}
			}
			m.mu.Unlock()
		}
	}()

	if err := adapter.Validate(ctx, binaryPath, configPath); err != nil {
		return fmt.Errorf("validate %s config: %w", adapter.Name(), err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	cmd := adapter.Command(ctx, binaryPath, configPath)
	if cmd == nil {
		return errors.New("core adapter returned an empty command")
	}
	cmd.Stdout = m.logs
	cmd.Stderr = m.logs
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", adapter.Name(), err)
	}

	now := time.Now().UTC()
	p := &managedProcess{cmd: cmd, done: make(chan struct{})}
	m.mu.Lock()
	m.current = p
	m.starting = false
	m.state = State{Core: adapter.Name(), Status: "running", PID: cmd.Process.Pid, StartedAt: &now}
	m.mu.Unlock()
	started = true

	go m.wait(p, adapter.Name())
	return nil
}

// Stop asks the process to exit, then force-kills it if the context expires.
func (m *Manager) Stop(ctx context.Context) error {
	m.mu.Lock()
	p := m.current
	if p == nil {
		m.mu.Unlock()
		return nil
	}
	p.stopping = true
	m.mu.Unlock()

	select {
	case <-p.done:
		return nil
	default:
	}
	if err := p.cmd.Process.Signal(os.Interrupt); err != nil {
		if killErr := p.cmd.Process.Kill(); killErr != nil && !errors.Is(killErr, os.ErrProcessDone) {
			return fmt.Errorf("signal and kill core process: %w", killErr)
		}
	}

	select {
	case <-p.done:
		return nil
	case <-ctx.Done():
		if err := p.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			return fmt.Errorf("force-stop core process: %w", err)
		}
		<-p.done
		return ctx.Err()
	}
}

// StopWithTimeout is a convenience wrapper for callers that need a bounded shutdown.
func (m *Manager) StopWithTimeout() error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultStopTimeout)
	defer cancel()
	return m.Stop(ctx)
}

func (m *Manager) State() State {
	m.mu.RLock()
	defer m.mu.RUnlock()
	state := m.state
	return state
}

func (m *Manager) wait(p *managedProcess, coreName string) {
	err := p.cmd.Wait()
	now := time.Now().UTC()
	m.mu.Lock()
	if m.current == p {
		m.current = nil
	}
	m.state.Status = "stopped"
	m.state.Core = coreName
	m.state.PID = 0
	m.state.ExitedAt = &now
	if err != nil && !p.stopping {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			m.state.Status = "failed"
			m.state.LastError = exitErr.Error()
		} else {
			m.state.LastError = err.Error()
		}
	}
	m.mu.Unlock()
	close(p.done)
}

func validateConfigFile(path string) error {
	if path == "" {
		return errors.New("config path is required")
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("read config file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("config path must be a regular file")
	}
	if info.Size() == 0 {
		return errors.New("config file is empty")
	}
	return nil
}

type lockedWriter struct {
	mu *sync.Mutex
	w  io.Writer
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.w.Write(p)
}
