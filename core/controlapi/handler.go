// Package controlapi exposes the local, authenticated core lifecycle API.
package controlapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/thenvo/NeutralNet/core/engine"
	"github.com/thenvo/NeutralNet/core/process"
)

const maxRequestBody = 8 * 1024

type CoreConfig struct {
	Adapter engine.Adapter
	Binary  string
	Config  string
}

type Handler struct {
	manager *process.Manager
	token   string
	cores   map[string]CoreConfig
}

type errorResponse struct {
	Error string `json:"error"`
}

type startRequest struct {
	Core string `json:"core"`
}

func New(manager *process.Manager, token string, cores map[string]CoreConfig) *Handler {
	copied := make(map[string]CoreConfig, len(cores))
	for name, config := range cores {
		copied[name] = config
	}
	return &Handler{manager: manager, token: token, cores: copied}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/core/status", h.authenticate(http.HandlerFunc(h.status)))
	mux.Handle("GET /api/v1/core/version", h.authenticate(http.HandlerFunc(h.version)))
	mux.Handle("POST /api/v1/core/start", h.authenticate(http.HandlerFunc(h.start)))
	mux.Handle("POST /api/v1/core/stop", h.authenticate(http.HandlerFunc(h.stop)))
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
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request must contain one JSON object")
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

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
