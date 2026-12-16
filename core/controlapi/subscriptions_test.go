package controlapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/thenvo/NeutralNet/core/node"
	"github.com/thenvo/NeutralNet/core/process"
)

func TestSubscriptionImportAndNodeInventoryDoNotExposeCredentials(t *testing.T) {
	handler := New(process.NewManager(nil), "node-token", map[string]CoreConfig{})
	nodeManager := node.NewManager(time.Second)
	mux := http.NewServeMux()
	handler.RegisterNodeRoutes(mux, nodeManager)
	server := httptest.NewServer(mux)
	defer server.Close()

	body := `{"content":"trojan://top-secret-password@proxy.example.com:443#edge"}`
	request, err := http.NewRequest(http.MethodPost, server.URL+"/api/v1/subscriptions/import", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer node-token")
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var imported map[string]any
	if err := json.NewDecoder(response.Body).Decode(&imported); err != nil {
		response.Body.Close()
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("import expected 200, got %d: %v", response.StatusCode, imported)
	}
	encoded, _ := json.Marshal(imported)
	if strings.Contains(string(encoded), "top-secret-password") {
		t.Fatal("subscription credentials leaked in import response")
	}
	if imported["credentials_persisted"] != false {
		t.Fatal("API must disclose that credentials are not persisted")
	}

	listRequest, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/nodes", nil)
	listRequest.Header.Set("Authorization", "Bearer node-token")
	listResponse, err := http.DefaultClient.Do(listRequest)
	if err != nil {
		t.Fatal(err)
	}
	defer listResponse.Body.Close()
	if listResponse.StatusCode != http.StatusOK {
		t.Fatalf("node list expected 200, got %d", listResponse.StatusCode)
	}
}
