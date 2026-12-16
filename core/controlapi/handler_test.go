package controlapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/thenvo/NeutralNet/core/process"
)

type fakeAdapter struct{}

func (fakeAdapter) Name() string                                   { return "fake" }
func (fakeAdapter) Validate(context.Context, string, string) error { return nil }
func (fakeAdapter) Command(_ context.Context, _, _ string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=TestControlAPIHelperProcess")
	cmd.Env = append(os.Environ(), "NEUTRALNET_API_HELPER=1")
	return cmd
}

func TestControlAPIHelperProcess(t *testing.T) {
	if os.Getenv("NEUTRALNET_API_HELPER") != "1" {
		return
	}
	for {
		time.Sleep(time.Second)
	}
}

func newTestServer(t *testing.T) (*httptest.Server, *process.Manager, string) {
	t.Helper()
	configPath := filepath.Join(t.TempDir(), "core.yaml")
	if err := os.WriteFile(configPath, []byte("test: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	token := "test-token-123"
	manager := process.NewManager(nil)
	handler := New(manager, token, map[string]CoreConfig{
		"fake": {Adapter: fakeAdapter{}, Binary: "test-binary", Config: configPath},
	})
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	return httptest.NewServer(mux), manager, token
}

func TestStatusRequiresBearerToken(t *testing.T) {
	server, _, _ := newTestServer(t)
	defer server.Close()

	response, err := http.Get(server.URL + "/api/v1/core/status")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.StatusCode)
	}
}

func TestStartStatusAndStop(t *testing.T) {
	server, manager, token := newTestServer(t)
	defer server.Close()

	request, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/core/start", strings.NewReader(`{"core":"fake"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusAccepted {
		response.Body.Close()
		t.Fatalf("expected 202, got %d", response.StatusCode)
	}
	response.Body.Close()

	state := manager.State()
	if state.Status != "running" || state.PID == 0 {
		t.Fatalf("unexpected state: %+v", state)
	}

	stopRequest, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/core/stop", nil)
	stopRequest.Header.Set("Authorization", "Bearer "+token)
	stopResponse, err := http.DefaultClient.Do(stopRequest)
	if err != nil {
		t.Fatal(err)
	}
	defer stopResponse.Body.Close()
	if stopResponse.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", stopResponse.StatusCode)
	}
	if manager.State().Status != "stopped" {
		t.Fatalf("expected stopped state, got %+v", manager.State())
	}
}

func TestStartRejectsUnknownCore(t *testing.T) {
	server, _, token := newTestServer(t)
	defer server.Close()
	request, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/core/start", strings.NewReader(`{"core":"unknown"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.StatusCode)
	}
}

func TestVersionReturnsNotImplementedForAdapterWithoutCapability(t *testing.T) {
	server, _, token := newTestServer(t)
	defer server.Close()

	request, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/core/version?core=fake", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", response.StatusCode)
	}
}
