package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var ValidMessageTypes = map[string]bool{
	"message":                true,
	"broadcast":              true,
	"shutdown_request":       true,
	"shutdown_response":      true,
	"plan_approval_response": true,
}

type MessageBus struct {
	InboxDir string
	mu       sync.Mutex
}

func NewMessageBus(inboxDir string) (*MessageBus, error) {
	if err := os.MkdirAll(inboxDir, 0o755); err != nil {
		return nil, err
	}
	return &MessageBus{InboxDir: inboxDir}, nil
}

func (b *MessageBus) Send(sender, to, content, msgType string, extra map[string]interface{}) string {
	if msgType == "" {
		msgType = "message"
	}
	if !ValidMessageTypes[msgType] {
		return fmt.Sprintf("Error: Invalid type %q", msgType)
	}
	msg := map[string]interface{}{
		"type":      msgType,
		"from":      sender,
		"content":   content,
		"timestamp": float64(time.Now().Unix()),
	}
	for k, v := range extra {
		msg[k] = v
	}
	path := filepath.Join(b.InboxDir, to+".jsonl")
	b.mu.Lock()
	defer b.mu.Unlock()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return "Error: " + err.Error()
	}
	defer f.Close()
	line, _ := json.Marshal(msg)
	if _, err := f.Write(append(line, '\n')); err != nil {
		return "Error: " + err.Error()
	}
	return fmt.Sprintf("Sent %s to %s", msgType, to)
}

func (b *MessageBus) ReadInbox(name string) ([]map[string]interface{}, error) {
	path := filepath.Join(b.InboxDir, name+".jsonl")
	b.mu.Lock()
	defer b.mu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	out := make([]map[string]interface{}, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var msg map[string]interface{}
		if err := json.Unmarshal([]byte(line), &msg); err == nil {
			out = append(out, msg)
		}
	}
	if err := os.WriteFile(path, []byte(""), 0o644); err != nil {
		return nil, err
	}
	return out, nil
}

func (b *MessageBus) Broadcast(sender, content string, teammates []string) string {
	count := 0
	for _, name := range teammates {
		if name == sender {
			continue
		}
		_ = b.Send(sender, name, content, "broadcast", nil)
		count++
	}
	return fmt.Sprintf("Broadcast to %d teammates", count)
}

type TeamMember struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

type TeamConfig struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

type TeamManager struct {
	Dir        string
	ConfigPath string
	Config     TeamConfig
	mu         sync.Mutex
}

func NewTeamManager(teamDir string) (*TeamManager, error) {
	if err := os.MkdirAll(teamDir, 0o755); err != nil {
		return nil, err
	}
	m := &TeamManager{
		Dir:        teamDir,
		ConfigPath: filepath.Join(teamDir, "config.json"),
	}
	if err := m.load(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *TeamManager) load() error {
	data, err := os.ReadFile(m.ConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			m.Config = TeamConfig{TeamName: "default", Members: []TeamMember{}}
			return m.save()
		}
		return err
	}
	if err := json.Unmarshal(data, &m.Config); err != nil {
		return err
	}
	if m.Config.TeamName == "" {
		m.Config.TeamName = "default"
	}
	if m.Config.Members == nil {
		m.Config.Members = []TeamMember{}
	}
	return nil
}

func (m *TeamManager) save() error {
	b, err := json.MarshalIndent(m.Config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.ConfigPath, b, 0o644)
}

func (m *TeamManager) findMemberIndex(name string) int {
	for i, member := range m.Config.Members {
		if member.Name == name {
			return i
		}
	}
	return -1
}

func (m *TeamManager) Spawn(name, role, prompt string, runner func(name, role, prompt string)) (string, error) {
	m.mu.Lock()
	idx := m.findMemberIndex(name)
	if idx >= 0 {
		status := m.Config.Members[idx].Status
		if status != "idle" && status != "shutdown" {
			m.mu.Unlock()
			return "", fmt.Errorf("%q is currently %s", name, status)
		}
		m.Config.Members[idx].Status = "working"
		m.Config.Members[idx].Role = role
	} else {
		m.Config.Members = append(m.Config.Members, TeamMember{
			Name:   name,
			Role:   role,
			Status: "working",
		})
	}
	if err := m.save(); err != nil {
		m.mu.Unlock()
		return "", err
	}
	m.mu.Unlock()

	go runner(name, role, prompt)
	return fmt.Sprintf("Spawned %q (role: %s)", name, role), nil
}

func (m *TeamManager) SetStatus(name, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx := m.findMemberIndex(name)
	if idx < 0 {
		return fmt.Errorf("unknown teammate %q", name)
	}
	m.Config.Members[idx].Status = status
	return m.save()
}

func (m *TeamManager) ListAll() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.Config.Members) == 0 {
		return "No teammates."
	}
	lines := []string{fmt.Sprintf("Team: %s", m.Config.TeamName)}
	for _, member := range m.Config.Members {
		lines = append(lines, fmt.Sprintf("  %s (%s): %s", member.Name, member.Role, member.Status))
	}
	return strings.Join(lines, "\n")
}

func (m *TeamManager) MemberNames() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	names := make([]string, 0, len(m.Config.Members))
	for _, member := range m.Config.Members {
		names = append(names, member.Name)
	}
	return names
}

func (m *TeamManager) TeamName() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Config.TeamName
}
