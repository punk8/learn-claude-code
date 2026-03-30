package core

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type BackgroundTask struct {
	Status  string
	Result  string
	Command string
}

type BackgroundNotification struct {
	TaskID  string
	Status  string
	Command string
	Result  string
}

type BackgroundManager struct {
	WorkDir        string
	mu             sync.Mutex
	sequence       int
	tasks          map[string]BackgroundTask
	notifications  []BackgroundNotification
	timeoutSeconds int
}

func NewBackgroundManager(workDir string) *BackgroundManager {
	return &BackgroundManager{
		WorkDir:        workDir,
		tasks:          map[string]BackgroundTask{},
		notifications:  []BackgroundNotification{},
		timeoutSeconds: 300,
	}
}

func (m *BackgroundManager) nextID() string {
	m.sequence++
	return fmt.Sprintf("bg-%03d", m.sequence)
}

func (m *BackgroundManager) Run(command string) string {
	m.mu.Lock()
	taskID := m.nextID()
	m.tasks[taskID] = BackgroundTask{
		Status:  "running",
		Command: command,
	}
	m.mu.Unlock()

	go m.execute(taskID, command)
	return fmt.Sprintf("Background task %s started: %s", taskID, trim(command, 80))
}

func (m *BackgroundManager) execute(taskID, command string) {
	dangerous := []string{"rm -rf /", "sudo", "shutdown", "reboot", "> /dev/"}
	for _, d := range dangerous {
		if strings.Contains(command, d) {
			m.finalize(taskID, "error", "Error: Dangerous command blocked", command)
			return
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(m.timeoutSeconds)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/zsh", "-lc", command)
	cmd.Dir = m.WorkDir
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		m.finalize(taskID, "timeout", "Error: Timeout (300s)", command)
		return
	}

	output := strings.TrimSpace(string(out))
	if output == "" && err != nil {
		output = "Error: " + err.Error()
	}
	if output == "" {
		output = "(no output)"
	}
	if len(output) > 50000 {
		output = output[:50000]
	}
	m.finalize(taskID, "completed", output, command)
}

func (m *BackgroundManager) finalize(taskID, status, result, command string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	task := m.tasks[taskID]
	task.Status = status
	task.Result = result
	task.Command = command
	m.tasks[taskID] = task
	m.notifications = append(m.notifications, BackgroundNotification{
		TaskID:  taskID,
		Status:  status,
		Command: trim(command, 80),
		Result:  trim(result, 500),
	})
}

func (m *BackgroundManager) Check(taskID string) string {
	m.mu.Lock()
	defer m.mu.Unlock()

	if strings.TrimSpace(taskID) != "" {
		task, ok := m.tasks[taskID]
		if !ok {
			return fmt.Sprintf("Error: Unknown task %s", taskID)
		}
		result := task.Result
		if result == "" {
			result = "(running)"
		}
		return fmt.Sprintf("[%s] %s\n%s", task.Status, trim(task.Command, 60), result)
	}

	if len(m.tasks) == 0 {
		return "No background tasks."
	}
	lines := make([]string, 0, len(m.tasks))
	for id, task := range m.tasks {
		lines = append(lines, fmt.Sprintf("%s: [%s] %s", id, task.Status, trim(task.Command, 60)))
	}
	return strings.Join(lines, "\n")
}

func (m *BackgroundManager) DrainNotifications() []BackgroundNotification {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := append([]BackgroundNotification{}, m.notifications...)
	m.notifications = m.notifications[:0]
	return out
}

func trim(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	return s[:max]
}
