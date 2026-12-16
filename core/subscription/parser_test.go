package subscription

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestParseURIList(t *testing.T) {
	payload := "vless://123e4567-e89b-12d3-a456-426614174000@example.com:443?security=tls&sni=edge.example#edge\ntrojan://secret@example.net:8443#secure"
	nodes, err := Parse(payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 2 || nodes[0].Protocol != "vless" || nodes[0].ServerPort != 443 || !nodes[0].TLS {
		t.Fatalf("unexpected parsed nodes: %+v", nodes)
	}
	if nodes[1].Password != "secret" || nodes[1].Name != "secure" {
		t.Fatalf("unexpected Trojan node: %+v", nodes[1])
	}
}

func TestParseBase64Subscription(t *testing.T) {
	raw := "ss://YWVzLTI1Ni1nY206cGFzcw==@proxy.example.com:8388#primary"
	payload := base64.StdEncoding.EncodeToString([]byte(raw))
	nodes, err := Parse(payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 || nodes[0].Protocol != "shadowsocks" || nodes[0].Method != "aes-256-gcm" {
		t.Fatalf("unexpected nodes: %+v", nodes)
	}
}

func TestParseLegacyShadowsocksURI(t *testing.T) {
	nodes, err := Parse("ss://aes-128-gcm:secret@proxy.example.com:8388#legacy")
	if err != nil {
		t.Fatal(err)
	}
	if nodes[0].Method != "aes-128-gcm" || nodes[0].Password != "secret" {
		t.Fatalf("unexpected node: %+v", nodes[0])
	}
}

func TestParseRejectsUnsupportedAndMalformedLines(t *testing.T) {
	if _, err := Parse("ftp://example.com:21"); err == nil {
		t.Fatal("expected unsupported scheme error")
	}
	if _, err := Parse("vless://uuid@example.com:notaport"); err == nil {
		t.Fatal("expected invalid port error")
	}
}

func TestParseVMess(t *testing.T) {
	value := `{"ps":"vmess-node","add":"vmess.example.com","port":"443","id":"uuid","tls":"tls","sni":"sni.example.com"}`
	raw := "vmess://" + base64.StdEncoding.EncodeToString([]byte(value)) + "#vmess-node"
	nodes, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if nodes[0].Protocol != "vmess" || nodes[0].UUID != "uuid" || !nodes[0].TLS {
		t.Fatalf("unexpected VMess node: %+v", nodes[0])
	}
}

func TestParseErrorsDoNotEchoCredentials(t *testing.T) {
	_, err := Parse("trojan://highly-sensitive-password@example.com")
	if err == nil {
		t.Fatal("expected malformed URI error")
	}
	if strings.Contains(err.Error(), "highly-sensitive-password") {
		t.Fatal("parser error exposed subscription credentials")
	}
}
