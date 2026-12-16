package controlapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/thenvo/NeutralNet/core/configmodel"
)

const maxSchemaBody = 1024 * 1024

type renderRequest struct {
	Core  string          `json:"core"`
	Model json.RawMessage `json:"model"`
}

type diffRequest struct {
	Before configmodel.Model `json:"before"`
	After  configmodel.Model `json:"after"`
}

// RegisterSchemaRoutes adds engine-neutral configuration rendering and
// value-free configuration diff endpoints.
func (h *Handler) RegisterSchemaRoutes(mux *http.ServeMux) {
	mux.Handle("POST /api/v1/config/render", h.authenticate(http.HandlerFunc(h.renderSchema)))
	mux.Handle("POST /api/v1/config/diff", h.authenticate(http.HandlerFunc(h.diffSchema)))
}

func (h *Handler) renderSchema(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxSchemaBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request renderRequest
	if err := decodeOne(decoder, &request); err != nil || len(request.Model) == 0 {
		writeError(w, http.StatusBadRequest, "invalid schema render request")
		return
	}
	name, ok := h.configName(w, request.Core)
	if !ok { return }

	var model configmodel.Model
	modelDecoder := json.NewDecoder(bytes.NewReader(request.Model))
	modelDecoder.DisallowUnknownFields()
	if err := decodeOne(modelDecoder, &model); err != nil {
		writeError(w, http.StatusBadRequest, "invalid NeutralNet configuration model")
		return
	}
	if err := model.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	var content []byte
	var err error
	switch name {
	case "mihomo":
		content, err = model.ToMihomo()
	case "sing-box":
		content, err = model.ToSingBox()
	}
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	config := h.cores[name]
	tempDir, err := os.MkdirTemp("", "neutralnet-render-*")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to prepare native validation")
		return
	}
	defer os.RemoveAll(tempDir)
	tempPath := filepath.Join(tempDir, "config.json")
	if err := os.WriteFile(tempPath, content, 0o600); err != nil {
		writeError(w, http.StatusInternalServerError, "unable to prepare native validation")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if err := config.Adapter.Validate(ctx, config.Binary, tempPath); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "native core validation failed: "+err.Error())
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"core": name, "schema_version": model.SchemaVersion,
		"content": string(content), "secrets_included": true,
	})
}

func (h *Handler) diffSchema(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxSchemaBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request diffRequest
	if err := decodeOne(decoder, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid configuration diff request")
		return
	}
	paths, err := configmodel.Diff(request.Before, request.After)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"changed_paths": paths,
		"values_omitted": true,
		"note": strings.TrimSpace("Secret values are never included in diff responses."),
	})
}
