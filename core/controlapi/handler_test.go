package controlapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/thenvo/NeutralNet/core/configstore"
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


func TestConfigAPIValidateSaveListAndRestore(t *testing.T) {
	configRoot := filepath.Join(t.TempDir(), "config-store")
	store, err := configstore.New(configRoot)
	if err != nil {
		t.Fatal(err)
	}
	manager := process.NewManager(nil)
	handler := New(manager, "test-token-123", map[string]CoreConfig{
		"mihomo": {Adapter: fakeAdapter{}, Binary: "test-binary"},
	})
	handler.SetConfigStore(store)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	doRequest := func(method, path, body string) *http.Response {
		t.Helper()
		request, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Authorization", "Bearer test-token-123")
		request.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		return response
	}

	validate := doRequest(http.MethodPost, "/api/v1/config/validate", `{"core":"mihomo","content":"port: 7890\\n"}`)
	if validate.StatusCode != http.StatusOK {
		validate.Body.Close()
		t.Fatalf("validate expected 200, got %d", validate.StatusCode)
	}
	validate.Body.Close()

	first := doRequest(http.MethodPut, "/api/v1/config", `{"core":"mihomo","content":"port: 7890\\n"}`)
	if first.StatusCode != http.StatusOK {
		first.Body.Close()
		t.Fatalf("first save expected 200, got %d", first.StatusCode)
	}
	first.Body.Close()

	second := doRequest(http.MethodPut, "/api/v1/config", `{"core":"mihomo","content":"port: 7891\\n"}`)
	var saved struct {
		BackupID string `json:"backup_id"`
	}
	if err := json.NewDecoder(second.Body).Decode(&saved); err != nil {
		second.Body.Close()
		t.Fatal(err)
	}
	second.Body.Close()
	if second.StatusCode != http.StatusOK || saved.BackupID == "" {
		t.Fatalf("second save failed or did not create backup: status=%d backup=%q", second.StatusCode, saved.BackupID)
	}

	list := doRequest(http.MethodGet, "/api/v1/config/backups?core=mihomo", "")
	if list.StatusCode != http.StatusOK {
		list.Body.Close()
		t.Fatalf("backup list expected 200, got %d", list.StatusCode)
	}
	list.Body.Close()

	restoreBody, _ := json.Marshal(map[string]string{"core": "mihomo", "backup_id": saved.BackupID})
	restore := doRequest(http.MethodPost, "/api/v1/config/restore", string(restoreBody))
	if restore.StatusCode != http.StatusOK {
		restore.Body.Close()
		t.Fatalf("restore expected 200, got %d", restore.StatusCode)
	}
	restore.Body.Close()

	active, err := store.Load("mihomo")
	if err != nil {
		t.Fatal(err)
	}
	if string(active) != "port: 7890\\n" {
		t.Fatalf("unexpected restored config: %q", active)
	}

	get := doRequest(http.MethodGet, "/api/v1/config?core=mihomo", "")
	if get.StatusCode != http.StatusOK {
		get.Body.Close()
		t.Fatalf("get config expected 200, got %d", get.StatusCode)
	}
	get.Body.Close()
}

func TestConfigAPIRequiresAuthentication(t *testing.T) {
	store, err := configstore.New(filepath.Join(t.TempDir(), "configs"))
	if err != nil {
		t.Fatal(err)
	}
	handler := New(process.NewManager(nil), "expected-token", map[string]CoreConfig{})
	handler.SetConfigStore(store)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	response, err := http.Get(server.URL + "/api/v1/config/backups?core=mihomo")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.StatusCode)
	}
}
