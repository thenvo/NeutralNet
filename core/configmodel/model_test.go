package configmodel

import (
	"encoding/json"
	"strings"
	"testing"
)

func sampleModel() Model {
	return Model{
		SchemaVersion: SchemaVersion,
		MixedPort:     7890,
		Listen:        "127.0.0.1",
		Outbounds: []Outbound{
			{Tag: "proxy-a", Type: "vless", Server: "edge.example.com", ServerPort: 443, UUID: "00000000-0000-4000-8000-000000000000", TLS: &TLS{Enabled: true, ServerName: "edge.example.com"}},
			{Tag: "direct", Type: "direct"},
		},
		Rules:         []RouteRule{{DomainSuffix: []string{"example.org"}, Outbound: "proxy-a"}},
		FinalOutbound: "direct",
	}
}

func TestValidateAndRenderBothCores(t *testing.T) {
	model := sampleModel()
	mihomo, err := model.ToMihomo()
	if err != nil {
		t.Fatal(err)
	}
	singbox, err := model.ToSingBox()
	if err != nil {
		t.Fatal(err)
	}
	var mihomoConfig map[string]any
	if err := json.Unmarshal(mihomo, &mihomoConfig); err != nil {
		t.Fatalf("Mihomo JSON should be valid: %v", err)
	}
	var singboxConfig map[string]any
	if err := json.Unmarshal(singbox, &singboxConfig); err != nil {
		t.Fatalf("sing-box JSON should be valid: %v", err)
	}
	if mihomoConfig["mode"] != "rule" {
		t.Fatalf("unexpected Mihomo mode: %#v", mihomoConfig["mode"])
	}
	if singboxConfig["route"] == nil || singboxConfig["outbounds"] == nil {
		t.Fatal("sing-box route and outbounds must be rendered")
	}
}

func TestValidateRejectsUnsupportedAndInvalidReferences(t *testing.T) {
	model := sampleModel()
	model.Outbounds[0].Type = "unknown-protocol"
	if err := model.Validate(); err == nil {
		t.Fatal("expected unsupported protocol to be rejected")
	}

	model = sampleModel()
	model.FinalOutbound = "missing"
	if err := model.Validate(); err == nil {
		t.Fatal("expected missing final outbound to be rejected")
	}

	model = sampleModel()
	model.Rules[0].IPCIDR = []string{"not-a-cidr"}
	if err := model.Validate(); err == nil {
		t.Fatal("expected invalid CIDR to be rejected")
	}
}

func TestMihomoMapsSocksAndRuleTargets(t *testing.T) {
	model := sampleModel()
	model.Outbounds = append(model.Outbounds, Outbound{Tag: "local", Type: "direct"})
	model.Rules = append(model.Rules, RouteRule{DomainSuffix: []string{"local.test"}, Outbound: "local"})
	model.Outbounds = append(model.Outbounds, Outbound{Tag: "socks-proxy", Type: "socks", Server: "127.0.0.1", ServerPort: 1080})
	output, err := model.ToMihomo()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(output), "DOMAIN-SUFFIX,local.test,DIRECT") {
		t.Fatalf("expected direct rule target mapping, got %s", output)
	}
	if !strings.Contains(string(output), "socks5") {
		t.Fatalf("expected socks to map to Mihomo socks5, got %s", output)
	}
}

func TestMihomoDirectAndBlockUseBuiltInTargets(t *testing.T) {
	model := sampleModel()
	model.Outbounds = append(model.Outbounds, Outbound{Tag: "blocked", Type: "block"})
	model.FinalOutbound = "blocked"
	output, err := model.ToMihomo()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(output), "MATCH,REJECT") {
		t.Fatalf("expected built-in reject target, got %s", output)
	}
}
