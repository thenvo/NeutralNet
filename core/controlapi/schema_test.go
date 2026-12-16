package controlapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/thenvo/NeutralNet/core/process"
)

func TestSchemaRenderAndDiffEndpoints(t *testing.T) {
	handler := New(process.NewManager(nil), "schema-token", map[string]CoreConfig{
		"mihomo": {Adapter: fakeAdapter{}, Binary: "fake-core"},
	})
	mux := http.NewServeMux()
	handler.RegisterSchemaRoutes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	do := func(path, body string) *http.Response {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer schema-token")
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	model := `{"schema_version":1,"outbounds":[{"tag":"local","type":"direct"}],"final_outbound":"local"}`
	render := do("/api/v1/config/render", `{"core":"mihomo","model":`+model+`}`)
	if render.StatusCode != http.StatusOK {
		render.Body.Close()
		t.Fatalf("render expected 200, got %d", render.StatusCode)
	}
	var rendered map[string]any
	if err := json.NewDecoder(render.Body).Decode(&rendered); err != nil {
		render.Body.Close()
		t.Fatal(err)
	}
	render.Body.Close()
	if rendered["secrets_included"] != true {
		t.Fatal("render response must disclose that credentials may be included")
	}

	diff := do("/api/v1/config/diff", `{"before":`+model+`,"after":{"schema_version":1,"mixed_port":7890,"outbounds":[{"tag":"local","type":"direct"}],"final_outbound":"local"}}`)
	if diff.StatusCode != http.StatusOK {
		diff.Body.Close()
		t.Fatalf("diff expected 200, got %d", diff.StatusCode)
	}
	var result map[string]any
	if err := json.NewDecoder(diff.Body).Decode(&result); err != nil {
		diff.Body.Close()
		t.Fatal(err)
	}
	diff.Body.Close()
	if result["values_omitted"] != true {
		t.Fatal("diff must omit values")
	}
}
