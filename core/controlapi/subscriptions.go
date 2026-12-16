package controlapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/thenvo/NeutralNet/core/node"
	"github.com/thenvo/NeutralNet/core/subscription"
)

type subscriptionRequest struct {
	Content string `json:"content"`
}

// RegisterNodeRoutes enables subscription parsing and node inventory APIs.
func (h *Handler) RegisterNodeRoutes(mux *http.ServeMux, manager *node.Manager) {
	mux.Handle("POST /api/v1/subscriptions/import", h.authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxConfigBody)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var request subscriptionRequest
		if err := decodeOne(decoder, &request); err != nil || strings.TrimSpace(request.Content) == "" {
			writeError(w, http.StatusBadRequest, "invalid subscription payload")
			return
		}
		nodes, err := subscription.Parse(request.Content)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		records := manager.Import(nodes)
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{
			"imported":              len(records),
			"nodes":                 records,
			"credentials_persisted": false,
		})
	})))
	mux.Handle("GET /api/v1/nodes", h.authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{"nodes": manager.List()})
	})))
	mux.Handle("POST /api/v1/nodes/check", h.authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		results := manager.CheckAll(ctx)
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{
			"checked_at": time.Now().UTC(),
			"check_type": "tcp_reachability",
			"note":       "TCP reachability does not verify proxy authentication, TLS negotiation, or end-to-end proxy usability.",
			"nodes":      results,
		})
	})))
}
