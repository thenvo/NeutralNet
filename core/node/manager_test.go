package node

import (
	"context"
	"testing"
	"time"

	"github.com/thenvo/NeutralNet/core/subscription"
)

func TestImportNeverExposesCredentials(t *testing.T) {
	manager := NewManager(time.Second)
	records := manager.Import([]subscription.Node{{
		Name: "private", Protocol: "trojan", Server: "127.0.0.1", ServerPort: 443,
		Password: "secret-password",
	}})
	if len(records) != 1 {
		t.Fatalf("expected one node, got %d", len(records))
	}
	if records[0].Name != "private" {
		t.Fatalf("unexpected node: %+v", records[0])
	}
	if records[0].LastError == "secret-password" {
		t.Fatal("credential leaked into public record")
	}
	listed := manager.List()
	if len(listed) != 1 || listed[0].Name != "private" {
		t.Fatalf("unexpected list: %+v", listed)
	}
}

func TestCheckAllReportsTCPReachability(t *testing.T) {
	manager := NewManager(time.Second)
	manager.Import([]subscription.Node{{
		Name: "local-test", Protocol: "socks", Server: "127.0.0.1", ServerPort: 1,
	}})
	results := manager.CheckAll(context.Background())
	if len(results) != 1 || results[0].Reachable == nil {
		t.Fatalf("expected reachability result: %+v", results)
	}
	if results[0].LastError != "" && results[0].LastError != "TCP connection failed" {
		t.Fatalf("unexpected diagnostic: %+v", results[0])
	}
}
