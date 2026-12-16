// Package controlapi exposes the local, authenticated core and configuration API.
package controlapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/thenvo/NeutralNet/core/configstore"
	"github.com/thenvo/NeutralNet/core/engine"
	"github.com/thenvo/NeutralNet/core/process"
)

const (
	maxRequestBody = 8 * 1024
	maxConfigBody  = 1024 * 1024
)

type CoreConfig struct {
	Adapter engine.Adapter
	Binary  string
	Config  string
}

type Handler struct {
	manager     *process.Manager
	token       string
	cores       map[string]CoreConfig
	configStore *configstore.Manager
}

type errorResponse struct {
	Error string `json:"error"`
}

type startRequest struct {
	Core string `json:"core"`
}

type configRequest struct {
	Core    string `json:"core"`
	Content string `json:"content"`
}

type restoreRequest struct {
	Core     string `json:"core"`
	BackupID string `json:"backup_id"`
}

func New(manager *process.Manager, token string, cores map[string]CoreConfig) *Handler {
	copied := make(map[string]CoreConfig, len(cores))
	for name, config := range cores {
		copied[name] = config
	}
	return &Handler{manager: manager, token: token, cores: copied}
}

// SetConfigStore enables configuration management routes. The store must use
// an application-owned directory that is not writable by untrusted users.
func (h *Handler) SetConfigStore(store *configstore.Manager) {
	h.configStore = store
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/core/status", h.authenticate(http.HandlerFunc(h.status)))
	mux.Handle("GET /api/v1/core/version", h.authenticate(http.HandlerFunc(h.version)))
	mux.Handle("POST /api/v1/core/start", h.authenticate(http.HandlerFunc(h.start)))
	mux.Handle("POST /api/v1/core/stop", h.authenticate(http.HandlerFunc(h.stop)))
	mux.Handle("GET /api/v1/config", h.authenticate(http.HandlerFunc(h.getConfig)))
	mux.Handle("PUT /api/v1/config", h.authenticate(http.HandlerFunc(h.putConfig)))
	mux.Handle("POST /api/v1/config/validate", h.authenticate(http.HandlerFunc(h.validateConfig)))
	mux.Handle("GET /api/v1/config/backups", h.authenticate(http.HandlerFunc(h.listConfigBackups)))
	mux.Handle("POST /api/v1/config/restore", h.authenticate(http.HandlerFunc(h.restoreConfig)))
}

func (h *Handler) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.token == "" {
			writeError(w, http.StatusServiceUnavailable, "control API token is not configured")
			return
		}
		header := r.Header.Get("Authorization")
		provided, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || len(provided) != len(h.token) || subtle.ConstantTimeCompare([]byte(provided), []byte(h.token)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "valid bearer token required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) status(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.manager.State())
}

func (h *Handler) version(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("core"))
	config, ok := h.cores[name]
	if !ok || config.Adapter == nil || config.Binary == "" {
		writeError(w, http.StatusBadRequest, "requested core is not configured")
		return
	}
	provider, ok := config.Adapter.(engine.VersionProvider)
	if !ok {
		writeError(w, http.StatusNotImplemented, "version detection is not supported by this adapter")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()
	version, err := provider.Version(ctx, config.Binary)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"core": name, "version": version})
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request startRequest
	if err := decodeOne(decoder, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	name := strings.TrimSpace(request.Core)
	config, ok := h.cores[name]
	if !ok || config.Adapter == nil || config.Binary == "" || config.Config == "" {
		writeError(w, http.StatusBadRequest, "requested core is not configured")
		return
	}
	if err := h.manager.Start(r.Context(), config.Adapter, config.Binary, config.Config); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, h.manager.State())
}

func (h *Handler) stop(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if err := h.manager.Stop(ctx); err != nil {
		writeError(w, http.StatusGatewayTimeout, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, h.manager.State())
}

func (h *Handler) getConfig(w http.ResponseWriter, r *http.Request) {
	if !h.requireConfigStore(w) {
		return
	}
	name, ok := h.configName(w, r.URL.Query().Get("core"))
	if !ok {
		return
	}
	content, err := h.configStore.Load(name)
	if err != nil {
		writeError(w, http.StatusNotFound, "active config not found")
		return
	}
	// Configs may contain credentials. This endpoint is authenticated and
	// intentionally returns the raw content only to the local API client.
	writeJSON(w, http.StatusOK, map[string]string{"core": name, "content": string(content)})
}

func (h *Handler) putConfig(w http.ResponseWriter, r *http.Request) {
	request, ok := h.decodeConfigRequest(w, r)
	if !ok {
		return
	}
	name, ok := h.configName(w, request.Core)
	if !ok {
		return
	}
	validator, ok := h.validator(w, name)
	if !ok {
		return
	}
	backupID, err := h.configStore.Save(name, []byte(request.Content), validator)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"core": name, "backup_id": backupID, "status": "saved"})
}

func (h *Handler) validateConfig(w http.ResponseWriter, r *http.Request) {
	request, ok := h.decodeConfigRequest(w, r)
	if !ok {
		return
	}
	name, ok := h.configName(w, request.Core)
	if !ok {
		return
	}
	validator, ok := h.validator(w, name)
	if !ok {
		return
	}
	// Validate via the native core validator without changing active files.
	tempDir, err := os.MkdirTemp("", "neutralnet-config-validate-*")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to prepare config validation")
		return
	}
	defer os.RemoveAll(tempDir)
	tempPath := filepath.Join(tempDir, "config.yaml")
	if err := os.WriteFile(tempPath, []byte(request.Content), 0o600); err != nil {
		writeError(w, http.StatusInternalServerError, "unable to prepare config validation")
		return
	}
	if err := validator(tempPath); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"core": name, "status": "valid"})
}

func (h *Handler) listConfigBackups(w http.ResponseWriter, r *http.Request) {
	if !h.requireConfigStore(w) {
		return
	}
	name, ok := h.configName(w, r.URL.Query().Get("core"))
	if !ok {
		return
	}
	backups, err := h.configStore.ListBackups(name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to list config backups")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"core": name, "backups": backups})
}

func (h *Handler) restoreConfig(w http.ResponseWriter, r *http.Request) {
	if !h.requireConfigStore(w) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request restoreRequest
	if err := decodeOne(decoder, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	name, ok := h.configName(w, request.Core)
	if !ok {
		return
	}
	validator, ok := h.validator(w, name)
	if !ok {
		return
	}
	backupID := strings.TrimSpace(request.BackupID)
	if backupID == "" {
		writeError(w, http.StatusBadRequest, "backup_id is required")
		return
	}
	newBackupID, err := h.configStore.Restore(name, backupID, validator)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"core": name, "backup_id": newBackupID, "status": "restored"})
}

func (h *Handler) decodeConfigRequest(w http.ResponseWriter, r *http.Request) (configRequest, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxConfigBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request configRequest
	if err := decodeOne(decoder, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return request, false
	}
	if request.Content == "" {
		writeError(w, http.StatusBadRequest, "config content is required")
		return request, false
	}
	return request, true
}

func (h *Handler) requireConfigStore(w http.ResponseWriter) bool {
	if h.configStore == nil {
		writeError(w, http.StatusServiceUnavailable, "configuration storage is not configured")
		return false
	}
	return true
}

func (h *Handler) configName(w http.ResponseWriter, requested string) (string, bool) {
	name := strings.TrimSpace(requested)
	config, ok := h.cores[name]
	if !ok || config.Adapter == nil || config.Binary == "" {
		writeError(w, http.StatusBadRequest, "requested core is not configured")
		return "", false
	}
	if name != "mihomo" && name != "sing-box" {
		writeError(w, http.StatusBadRequest, "unsupported core name")
		return "", false
	}
	return name, true
}

func (h *Handler) validator(w http.ResponseWriter, name string) (configstore.Validator, bool) {
	config, ok := h.cores[name]
	if !ok || config.Adapter == nil || config.Binary == "" {
		writeError(w, http.StatusBadRequest, "requested core is not configured")
		return nil, false
	}
	return func(path string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return config.Adapter.Validate(ctx, config.Binary, path)
	}, true
}

func decodeOne(decoder *json.Decoder, destination any) error {
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request must contain exactly one JSON value")
	}
	return nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
