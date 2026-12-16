// Package configmodel defines NeutralNet's engine-neutral proxy configuration.
package configmodel

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
)

const SchemaVersion = 1

type Model struct {
	SchemaVersion int         `json:"schema_version"`
	Name          string      `json:"name,omitempty"`
	LogLevel      string      `json:"log_level,omitempty"`
	MixedPort     int         `json:"mixed_port,omitempty"`
	Listen        string      `json:"listen,omitempty"`
	AllowLAN      bool        `json:"allow_lan,omitempty"`
	Outbounds     []Outbound  `json:"outbounds"`
	Rules         []RouteRule `json:"rules,omitempty"`
	FinalOutbound string       `json:"final_outbound"`
}

type Outbound struct {
	Tag        string `json:"tag"`
	Type       string `json:"type"`
	Server     string `json:"server,omitempty"`
	ServerPort int    `json:"server_port,omitempty"`
	UUID       string `json:"uuid,omitempty"`
	Method     string `json:"method,omitempty"`
	Password   string `json:"password,omitempty"`
	Username   string `json:"username,omitempty"`
	TLS        *TLS   `json:"tls,omitempty"`
}

type TLS struct {
	Enabled    bool   `json:"enabled"`
	ServerName string `json:"server_name,omitempty"`
	Insecure   bool   `json:"insecure,omitempty"`
}

type RouteRule struct {
	DomainSuffix []string `json:"domain_suffix,omitempty"`
	IPCIDR       []string `json:"ip_cidr,omitempty"`
	Outbound     string   `json:"outbound"`
}

func (m Model) Validate() error {
	if m.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported config schema version %d", m.SchemaVersion)
	}
	if m.MixedPort != 0 && (m.MixedPort < 1 || m.MixedPort > 65535) {
		return errors.New("mixed_port must be between 1 and 65535")
	}
	if m.Listen != "" && net.ParseIP(m.Listen) == nil && m.Listen != "localhost" {
		return errors.New("listen must be an IP address or localhost")
	}
	if m.LogLevel != "" {
		switch strings.ToLower(m.LogLevel) {
		case "trace", "debug", "info", "warn", "warning", "error", "fatal", "panic":
		default:
			return fmt.Errorf("unsupported log level %q", m.LogLevel)
		}
	}
	tags := make(map[string]struct{}, len(m.Outbounds))
	for _, outbound := range m.Outbounds {
		if strings.TrimSpace(outbound.Tag) == "" {
			return errors.New("outbound tag is required")
		}
		if _, exists := tags[outbound.Tag]; exists {
			return fmt.Errorf("duplicate outbound tag %q", outbound.Tag)
		}
		tags[outbound.Tag] = struct{}{}
		switch outbound.Type {
		case "direct", "block":
			if outbound.Server != "" || outbound.ServerPort != 0 {
				return fmt.Errorf("%s outbound must not define a server", outbound.Type)
			}
		case "http", "socks":
			if err := validateServer(outbound); err != nil {
				return err
			}
		case "shadowsocks":
			if err := validateServer(outbound); err != nil {
				return err
			}
			if outbound.Method == "" || outbound.Password == "" {
				return fmt.Errorf("shadowsocks outbound %q requires method and password", outbound.Tag)
			}
		case "vmess", "vless":
			if err := validateServer(outbound); err != nil {
				return err
			}
			if outbound.UUID == "" {
				return fmt.Errorf("%s outbound %q requires uuid", outbound.Type, outbound.Tag)
			}
		case "trojan":
			if err := validateServer(outbound); err != nil {
				return err
			}
			if outbound.Password == "" {
				return fmt.Errorf("trojan outbound %q requires password", outbound.Tag)
			}
		default:
			return fmt.Errorf("unsupported outbound type %q", outbound.Type)
		}
	}
	if len(m.Outbounds) == 0 {
		return errors.New("at least one outbound is required")
	}
	if !containsTag(tags, m.FinalOutbound) {
		return fmt.Errorf("final_outbound %q does not exist", m.FinalOutbound)
	}
	for i, rule := range m.Rules {
		if strings.TrimSpace(rule.Outbound) == "" || !containsTag(tags, rule.Outbound) {
			return fmt.Errorf("rule %d references unknown outbound %q", i, rule.Outbound)
		}
		if len(rule.DomainSuffix) == 0 && len(rule.IPCIDR) == 0 {
			return fmt.Errorf("rule %d must contain a domain_suffix or ip_cidr matcher", i)
		}
		for _, cidr := range rule.IPCIDR {
			if _, _, err := net.ParseCIDR(cidr); err != nil {
				return fmt.Errorf("rule %d contains invalid CIDR %q", i, cidr)
			}
		}
	}
	return nil
}

func validateServer(outbound Outbound) error {
	if strings.TrimSpace(outbound.Server) == "" {
		return fmt.Errorf("outbound %q requires server", outbound.Tag)
	}
	if outbound.ServerPort < 1 || outbound.ServerPort > 65535 {
		return fmt.Errorf("outbound %q server_port must be between 1 and 65535", outbound.Tag)
	}
	return nil
}

func containsTag(tags map[string]struct{}, tag string) bool {
	_, ok := tags[tag]
	return ok
}

// ToMihomo renders the supported common subset as JSON, which is also valid YAML.
func (m Model) ToMihomo() ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	proxies := make([]map[string]any, 0, len(m.Outbounds))
	for _, outbound := range m.Outbounds {
		if outbound.Type == "direct" || outbound.Type == "block" {
			continue
		}
		proxyType := outbound.Type
		if proxyType == "socks" {
			proxyType = "socks5"
		}
		proxy := map[string]any{
			"name": outbound.Tag, "type": proxyType,
			"server": outbound.Server, "port": outbound.ServerPort,
		}
		switch outbound.Type {
		case "http", "socks":
			if outbound.Username != "" {
				proxy["username"] = outbound.Username
			}
			if outbound.Password != "" {
				proxy["password"] = outbound.Password
			}
		case "shadowsocks":
			proxy["cipher"] = outbound.Method
			proxy["password"] = outbound.Password
		case "vmess", "vless":
			proxy["uuid"] = outbound.UUID
		case "trojan":
			proxy["password"] = outbound.Password
		}
		if outbound.TLS != nil && outbound.TLS.Enabled {
			proxy["tls"] = true
			if outbound.TLS.ServerName != "" {
				proxy["servername"] = outbound.TLS.ServerName
			}
			if outbound.TLS.Insecure {
				proxy["skip-cert-verify"] = true
			}
		}
		proxies = append(proxies, proxy)
	}
	rules := make([]string, 0, len(m.Rules)+1)
	for _, rule := range m.Rules {
		for _, domain := range rule.DomainSuffix {
			rules = append(rules, "DOMAIN-SUFFIX,"+domain+","+mihomoTarget(m, rule.Outbound))
		}
		for _, cidr := range rule.IPCIDR {
			rules = append(rules, "IP-CIDR,"+cidr+","+mihomoTarget(m, rule.Outbound)+",no-resolve")
		}
	}
	rules = append(rules, "MATCH,"+mihomoTarget(m, m.FinalOutbound))
	config := map[string]any{
		"mixed-port": m.MixedPort,
		"allow-lan":  m.AllowLAN,
		"mode":       "rule",
		"proxies":    proxies,
		"rules":      rules,
	}
	if m.Listen != "" {
		config["bind-address"] = m.Listen
	}
	if m.LogLevel != "" {
		config["log-level"] = strings.ToLower(m.LogLevel)
	}
	return json.MarshalIndent(config, "", "  ")
}

// ToSingBox renders the supported common subset as a sing-box JSON config.
func (m Model) ToSingBox() ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	outbounds := make([]map[string]any, 0, len(m.Outbounds))
	for _, outbound := range m.Outbounds {
		item := map[string]any{"type": outbound.Type, "tag": outbound.Tag}
		switch outbound.Type {
		case "http", "socks":
			item["server"] = outbound.Server
			item["server_port"] = outbound.ServerPort
			if outbound.Username != "" {
				item["username"] = outbound.Username
			}
			if outbound.Password != "" {
				item["password"] = outbound.Password
			}
		case "shadowsocks":
			item["server"] = outbound.Server
			item["server_port"] = outbound.ServerPort
			item["method"] = outbound.Method
			item["password"] = outbound.Password
		case "vmess", "vless":
			item["server"] = outbound.Server
			item["server_port"] = outbound.ServerPort
			item["uuid"] = outbound.UUID
		case "trojan":
			item["server"] = outbound.Server
			item["server_port"] = outbound.ServerPort
			item["password"] = outbound.Password
		}
		if outbound.TLS != nil && outbound.TLS.Enabled {
			tls := map[string]any{"enabled": true}
			if outbound.TLS.ServerName != "" {
				tls["server_name"] = outbound.TLS.ServerName
			}
			if outbound.TLS.Insecure {
				tls["insecure"] = true
			}
			item["tls"] = tls
		}
		outbounds = append(outbounds, item)
	}
	routeRules := make([]map[string]any, 0, len(m.Rules))
	for _, rule := range m.Rules {
		item := map[string]any{"outbound": rule.Outbound}
		if len(rule.DomainSuffix) > 0 {
			item["domain_suffix"] = rule.DomainSuffix
		}
		if len(rule.IPCIDR) > 0 {
			item["ip_cidr"] = rule.IPCIDR
		}
		routeRules = append(routeRules, item)
	}
	config := map[string]any{
		"log":       map[string]any{"level": normalizeLogLevel(m.LogLevel)},
		"inbounds":  []map[string]any{},
		"outbounds": outbounds,
		"route":     map[string]any{"rules": routeRules, "final": m.FinalOutbound},
	}
	if m.MixedPort > 0 {
		listen := m.Listen
		if listen == "" {
			listen = "127.0.0.1"
		}
		config["inbounds"] = []map[string]any{{
			"type": "mixed", "tag": "neutralnet-in", "listen": listen, "listen_port": m.MixedPort,
		}}
	}
	return json.MarshalIndent(config, "", "  ")
}

func normalizeLogLevel(level string) string {
	switch strings.ToLower(level) {
	case "warning":
		return "warn"
	case "":
		return "info"
	default:
		return strings.ToLower(level)
	}
}

// mihomoTarget maps NeutralNet's built-in outbound types to Mihomo keywords.
func mihomoTarget(m Model, tag string) string {
	for _, outbound := range m.Outbounds {
		if outbound.Tag != tag {
			continue
		}
		switch outbound.Type {
		case "direct":
			return "DIRECT"
		case "block":
			return "REJECT"
		default:
			return tag
		}
	}
	return tag
}
