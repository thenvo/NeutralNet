// Package node manages imported proxy nodes and bounded TCP reachability checks.
package node

import (
	"context"
	"errors"
	"net"
	"sort"
	"sync"
	"time"

	"github.com/thenvo/NeutralNet/core/subscription"
)

type Record struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Protocol    string    `json:"protocol"`
	Server      string    `json:"server"`
	ServerPort  int       `json:"server_port"`
	TLS         bool      `json:"tls"`
	ServerName  string    `json:"server_name,omitempty"`
	Reachable   *bool     `json:"reachable,omitempty"`
	LatencyMS   int64     `json:"latency_ms,omitempty"`
	CheckedAt   time.Time `json:"checked_at,omitempty"`
	LastError   string    `json:"last_error,omitempty"`
	credentials subscription.Node
}

type Manager struct {
	mu sync.RWMutex
	nodes map[string]Record
	dialer *net.Dialer
	now func() time.Time
}

func NewManager(timeout time.Duration) *Manager {
	if timeout <= 0 { timeout = 3 * time.Second }
	return &Manager{nodes: make(map[string]Record), dialer: &net.Dialer{Timeout: timeout}, now: time.Now}
}

// Import replaces the in-memory inventory atomically. Credentials are never
// included in returned records or serialized by the public API.
func (m *Manager) Import(nodes []subscription.Node) []Record {
	next := make(map[string]Record, len(nodes))
	records := make([]Record, 0, len(nodes))
	for i, item := range nodes {
		id := makeID(item, i)
		record := Record{
			ID: id, Name: item.Name, Protocol: item.Protocol, Server: item.Server,
			ServerPort: item.ServerPort, TLS: item.TLS, ServerName: item.ServerName,
			credentials: item,
		}
		next[id] = record
		records = append(records, publicRecord(record))
	}
	m.mu.Lock()
	m.nodes = next
	m.mu.Unlock()
	return records
}

func (m *Manager) List() []Record {
	m.mu.RLock()
	defer m.mu.RUnlock()
	records := make([]Record, 0, len(m.nodes))
	for _, record := range m.nodes { records = append(records, publicRecord(record)) }
	sort.Slice(records, func(i, j int) bool { return records[i].Name < records[j].Name })
	return records
}

func (m *Manager) CheckAll(ctx context.Context) []Record {
	m.mu.RLock()
	snapshot := make([]Record, 0, len(m.nodes))
	for _, record := range m.nodes { snapshot = append(snapshot, record) }
	m.mu.RUnlock()

	results := make([]Record, 0, len(snapshot))
	for _, record := range snapshot {
		started := m.now()
		address := net.JoinHostPort(record.Server, intToString(record.ServerPort))
		dialCtx, cancel := context.WithTimeout(ctx, m.dialer.Timeout)
		conn, err := m.dialer.DialContext(dialCtx, "tcp", address)
		cancel()
		checked := m.now()
		reachable := err == nil
		if conn != nil { _ = conn.Close() }
		record.Reachable = &reachable
		record.CheckedAt = checked
		if err == nil {
			record.LatencyMS = checked.Sub(started).Milliseconds()
			record.LastError = ""
		} else {
			record.LatencyMS = 0
			record.LastError = "TCP connection failed"
		}
		results = append(results, record)
	}
	m.mu.Lock()
	for _, result := range results {
		if current, ok := m.nodes[result.ID]; ok {
			current.Reachable = result.Reachable
			current.LatencyMS = result.LatencyMS
			current.CheckedAt = result.CheckedAt
			current.LastError = result.LastError
			m.nodes[result.ID] = current
		}
	}
	m.mu.Unlock()
	public := make([]Record, 0, len(results))
	for _, result := range results { public = append(public, publicRecord(result)) }
	sort.Slice(public, func(i, j int) bool { return public[i].Name < public[j].Name })
	return public
}

func publicRecord(record Record) Record {
	record.credentials = subscription.Node{}
	return record
}

func makeID(item subscription.Node, index int) string {
	// IDs intentionally avoid embedding server credentials.
	return item.Protocol + "-" + item.Server + "-" + intToString(item.ServerPort) + "-" + intToString(index)
}

func intToString(value int) string {
	if value == 0 { return "0" }
	var buf [20]byte
	i := len(buf)
	for value > 0 { i--; buf[i] = byte('0' + value%10); value /= 10 }
	return string(buf[i:])
}

var ErrNoNodes = errors.New("node inventory is empty")
