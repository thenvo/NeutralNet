// Package subscription parses common proxy subscription payloads into NeutralNet nodes.
package subscription

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

const maxNodes = 500

type Node struct {
	Name       string
	Protocol   string
	Server     string
	ServerPort int
	Username   string
	Password   string
	UUID       string
	Method     string
	TLS        bool
	ServerName string
}

func Parse(payload string) ([]Node, error) {
	decoded, err := decodePayload(strings.TrimSpace(payload))
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(decoded, "\r\n", "\n"), "\n")
	nodes := make([]Node, 0, len(lines))
	for lineNo, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if len(nodes) >= maxNodes {
			return nil, fmt.Errorf("subscription exceeds the %d-node limit", maxNodes)
		}
		var node Node
		var parseErr error
		switch {
		case strings.HasPrefix(line, "ss://"):
			node, parseErr = parseShadowsocks(line)
		case strings.HasPrefix(line, "vmess://"):
			node, parseErr = parseVMess(line)
		case strings.HasPrefix(line, "vless://"):
			node, parseErr = parseUserInfoURI(line, "vless")
		case strings.HasPrefix(line, "trojan://"):
			node, parseErr = parseUserInfoURI(line, "trojan")
		case strings.HasPrefix(line, "socks://"), strings.HasPrefix(line, "socks5://"):
			node, parseErr = parseUserInfoURI(line, "socks")
		case strings.HasPrefix(line, "http://"), strings.HasPrefix(line, "https://"):
			node, parseErr = parseUserInfoURI(line, "http")
		default:
			parseErr = errors.New("unsupported subscription URI scheme")
		}
		if parseErr != nil {
			return nil, fmt.Errorf("subscription line %d: %w", lineNo+1, parseErr)
		}
		if node.Name == "" {
			node.Name = fmt.Sprintf("%s-%d", node.Protocol, len(nodes)+1)
		}
		nodes = append(nodes, node)
	}
	if len(nodes) == 0 {
		return nil, errors.New("subscription contains no supported nodes")
	}
	return nodes, nil
}

func decodePayload(input string) (string, error) {
	if input == "" {
		return "", errors.New("subscription payload is empty")
	}
	if strings.Contains(input, "://") {
		return input, nil
	}
	compact := strings.Join(strings.Fields(input), "")
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		decoded, err := enc.DecodeString(compact)
		if err == nil && strings.Contains(string(decoded), "://") {
			return string(decoded), nil
		}
	}
	return "", errors.New("subscription payload is neither a URI list nor supported base64 content")
}

func parseShadowsocks(raw string) (Node, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return Node{}, errors.New("invalid Shadowsocks URI")
	}
	var method, password, hostport string
	if u.User == nil {
		return Node{}, errors.New("Shadowsocks URI requires user information")
	}
	if plainPassword, ok := u.User.Password(); ok {
		method, password, hostport = u.User.Username(), plainPassword, u.Host
	} else {
		decoded, decodeErr := decodeBase64Part(u.User.Username())
		if decodeErr != nil {
			return Node{}, errors.New("invalid Shadowsocks user information")
		}
		userInfo, embeddedHost, found := strings.Cut(decoded, "@")
		if found {
			hostport = embeddedHost
		} else {
			hostport = u.Host
		}
		method, password, found = strings.Cut(userInfo, ":")
		if !found {
			return Node{}, errors.New("Shadowsocks user information must contain method and password")
		}
	}
	host, port, err := splitHostPort(hostport)
	if err != nil {
		return Node{}, err
	}
	name, _ := url.QueryUnescape(u.Fragment)
	return Node{Name: name, Protocol: "shadowsocks", Server: host, ServerPort: port, Method: method, Password: password}, nil
}

func parseVMess(raw string) (Node, error) {
	encoded := strings.TrimPrefix(raw, "vmess://")
	if fragment := strings.IndexByte(encoded, '#'); fragment >= 0 {
		encoded = encoded[:fragment]
	}
	decoded, err := decodeBase64Part(encoded)
	if err != nil {
		return Node{}, errors.New("invalid VMess base64 payload")
	}
	var value struct {
		Name    string      `json:"ps"`
		Address string      `json:"add"`
		Port    json.Number `json:"port"`
		ID      string      `json:"id"`
		TLS     string      `json:"tls"`
		SNI     string      `json:"sni"`
		Host    string      `json:"host"`
	}
	decoder := json.NewDecoder(strings.NewReader(decoded))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return Node{}, errors.New("invalid VMess JSON payload")
	}
	port, err := strconv.Atoi(value.Port.String())
	if err != nil || port < 1 || port > 65535 || strings.TrimSpace(value.Address) == "" || value.ID == "" {
		return Node{}, errors.New("VMess payload requires add, valid port, and id")
	}
	return Node{Name: value.Name, Protocol: "vmess", Server: value.Address, ServerPort: port, UUID: value.ID, TLS: strings.EqualFold(value.TLS, "tls"), ServerName: firstNonEmpty(value.SNI, value.Host)}, nil
}

func parseUserInfoURI(raw, protocol string) (Node, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return Node{}, errors.New("invalid proxy URI")
	}
	host, port, err := splitHostPort(u.Host)
	if err != nil {
		return Node{}, err
	}
	node := Node{Protocol: protocol, Server: host, ServerPort: port}
	if u.User != nil {
		node.Username = u.User.Username()
		node.Password, _ = u.User.Password()
		if protocol == "vless" {
			node.UUID = node.Username
		}
	}
	query := u.Query()
	node.TLS = u.Scheme == "https" || strings.EqualFold(query.Get("security"), "tls") || strings.EqualFold(query.Get("security"), "reality") || strings.EqualFold(query.Get("tls"), "true")
	node.ServerName = firstNonEmpty(query.Get("sni"), query.Get("servername"))
	if protocol == "trojan" {
		node.Password = node.Username
		node.Username = ""
	}
	if protocol == "vless" && node.UUID == "" {
		return Node{}, errors.New("VLESS URI requires a UUID")
	}
	if protocol == "trojan" && node.Password == "" {
		return Node{}, errors.New("Trojan URI requires a password")
	}
	name, _ := url.QueryUnescape(u.Fragment)
	node.Name = name
	return node, nil
}

func splitHostPort(value string) (string, int, error) {
	host, portText, err := net.SplitHostPort(value)
	if err != nil {
		return "", 0, errors.New("URI must contain a valid host and port")
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return "", 0, errors.New("URI contains an invalid port")
	}
	return host, port, nil
}

func decodeBase64Part(value string) (string, error) {
	value = strings.TrimRight(value, "/")
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		decoded, err := enc.DecodeString(value)
		if err == nil {
			return string(decoded), nil
		}
	}
	return "", errors.New("invalid base64")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
