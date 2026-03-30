package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Task struct {
	ID          int     `json:"id"`
	Subject     string  `json:"subject"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	BlockedBy   []int   `json:"blockedBy,omitempty"`
	Owner       string  `json:"owner,omitempty"`
	Worktree    string  `json:"worktree,omitempty"`
	CreatedAt   float64 `json:"created_at,omitempty"`
	UpdatedAt   float64 `json:"updated_at,omitempty"`
}

type TaskManager struct {
	Dir    string
	nextID int
	mu     sync.Mutex
}

func NewTaskManager(dir string) (*TaskManager, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	maxID := 0
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "task_") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		idPart := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "task_"), ".json")
		id, err := strconv.Atoi(idPart)
		if err != nil {
			continue
		}
		if id > maxID {
			maxID = id
		}
	}
	return &TaskManager{Dir: dir, nextID: maxID + 1}, nil
}

func (m *TaskManager) taskPath(taskID int) string {
	return filepath.Join(m.Dir, fmt.Sprintf("task_%d.json", taskID))
}

func (m *TaskManager) Exists(taskID int) bool {
	_, err := os.Stat(m.taskPath(taskID))
	return err == nil
}

func (m *TaskManager) load(taskID int) (Task, error) {
	data, err := os.ReadFile(m.taskPath(taskID))
	if err != nil {
		if os.IsNotExist(err) {
			return Task{}, fmt.Errorf("task %d not found", taskID)
		}
		return Task{}, err
	}
	var task Task
	if err := json.Unmarshal(data, &task); err != nil {
		return Task{}, err
	}
	return task, nil
}

func (m *TaskManager) save(task Task) error {
	task.UpdatedAt = float64(time.Now().Unix())
	if task.CreatedAt == 0 {
		task.CreatedAt = task.UpdatedAt
	}
	b, err := json.MarshalIndent(task, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.taskPath(task.ID), b, 0o644)
}

func (m *TaskManager) Create(subject, description string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	task := Task{
		ID:          m.nextID,
		Subject:     strings.TrimSpace(subject),
		Description: description,
		Status:      "pending",
		BlockedBy:   []int{},
		Owner:       "",
		Worktree:    "",
		CreatedAt:   float64(time.Now().Unix()),
		UpdatedAt:   float64(time.Now().Unix()),
	}
	if task.Subject == "" {
		return "", fmt.Errorf("subject is required")
	}
	if err := m.save(task); err != nil {
		return "", err
	}
	m.nextID++
	b, _ := json.MarshalIndent(task, "", "  ")
	return string(b), nil
}

func (m *TaskManager) Get(taskID int) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	task, err := m.load(taskID)
	if err != nil {
		return "", err
	}
	b, _ := json.MarshalIndent(task, "", "  ")
	return string(b), nil
}

func validTaskStatus(status string) bool {
	switch status {
	case "pending", "in_progress", "completed":
		return true
	default:
		return false
	}
}

func uniqInts(values []int) []int {
	set := map[int]bool{}
	out := make([]int, 0, len(values))
	for _, v := range values {
		if !set[v] {
			set[v] = true
			out = append(out, v)
		}
	}
	sort.Ints(out)
	return out
}

func removeInts(values []int, removes []int) []int {
	removeSet := map[int]bool{}
	for _, v := range removes {
		removeSet[v] = true
	}
	out := make([]int, 0, len(values))
	for _, v := range values {
		if !removeSet[v] {
			out = append(out, v)
		}
	}
	return out
}

func (m *TaskManager) clearDependency(completedID int) error {
	entries, err := os.ReadDir(m.Dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "task_") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		idPart := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "task_"), ".json")
		id, err := strconv.Atoi(idPart)
		if err != nil || id == completedID {
			continue
		}
		task, err := m.load(id)
		if err != nil {
			continue
		}
		oldLen := len(task.BlockedBy)
		task.BlockedBy = removeInts(task.BlockedBy, []int{completedID})
		if len(task.BlockedBy) != oldLen {
			if err := m.save(task); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *TaskManager) Update(taskID int, status string, owner *string, addBlockedBy, removeBlockedBy []int) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	task, err := m.load(taskID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(status) != "" {
		if !validTaskStatus(status) {
			return "", fmt.Errorf("invalid status: %s", status)
		}
		task.Status = status
	}
	if owner != nil {
		task.Owner = *owner
	}
	if len(addBlockedBy) > 0 {
		task.BlockedBy = uniqInts(append(task.BlockedBy, addBlockedBy...))
	}
	if len(removeBlockedBy) > 0 {
		task.BlockedBy = removeInts(task.BlockedBy, removeBlockedBy)
	}
	if err := m.save(task); err != nil {
		return "", err
	}
	if task.Status == "completed" {
		_ = m.clearDependency(taskID)
	}
	b, _ := json.MarshalIndent(task, "", "  ")
	return string(b), nil
}

func (m *TaskManager) BindWorktree(taskID int, worktree string, owner string) (string, error) {
	own := owner
	var ownerPtr *string = &own
	res, err := m.Update(taskID, "in_progress", ownerPtr, nil, nil)
	if err != nil {
		return "", err
	}
	var task Task
	if err := json.Unmarshal([]byte(res), &task); err != nil {
		return "", err
	}
	task.Worktree = worktree
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.save(task); err != nil {
		return "", err
	}
	b, _ := json.MarshalIndent(task, "", "  ")
	return string(b), nil
}

func (m *TaskManager) UnbindWorktree(taskID int) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	task, err := m.load(taskID)
	if err != nil {
		return "", err
	}
	task.Worktree = ""
	if err := m.save(task); err != nil {
		return "", err
	}
	b, _ := json.MarshalIndent(task, "", "  ")
	return string(b), nil
}

func (m *TaskManager) ListAll() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entries, err := os.ReadDir(m.Dir)
	if err != nil {
		return "", err
	}
	ids := make([]int, 0)
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "task_") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		idPart := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "task_"), ".json")
		id, err := strconv.Atoi(idPart)
		if err == nil {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	if len(ids) == 0 {
		return "No tasks.", nil
	}
	lines := make([]string, 0, len(ids))
	for _, id := range ids {
		t, err := m.load(id)
		if err != nil {
			continue
		}
		marker := "[?]"
		switch t.Status {
		case "pending":
			marker = "[ ]"
		case "in_progress":
			marker = "[>]"
		case "completed":
			marker = "[x]"
		}
		blocked := ""
		if len(t.BlockedBy) > 0 {
			blocked = fmt.Sprintf(" (blocked by: %v)", t.BlockedBy)
		}
		owner := ""
		if t.Owner != "" {
			owner = " @" + t.Owner
		}
		worktree := ""
		if t.Worktree != "" {
			worktree = " wt=" + t.Worktree
		}
		lines = append(lines, fmt.Sprintf("%s #%d: %s%s%s%s", marker, t.ID, t.Subject, blocked, owner, worktree))
	}
	return strings.Join(lines, "\n"), nil
}

func (m *TaskManager) Claim(taskID int, owner string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	task, err := m.load(taskID)
	if err != nil {
		return "", err
	}
	if task.Owner != "" {
		return "", fmt.Errorf("task %d has already been claimed by %s", taskID, task.Owner)
	}
	if task.Status != "pending" {
		return "", fmt.Errorf("task %d cannot be claimed because status is %q", taskID, task.Status)
	}
	if len(task.BlockedBy) > 0 {
		return "", fmt.Errorf("task %d is blocked by other tasks", taskID)
	}
	task.Owner = owner
	task.Status = "in_progress"
	if err := m.save(task); err != nil {
		return "", err
	}
	return fmt.Sprintf("Claimed task #%d for %s", taskID, owner), nil
}

func (m *TaskManager) ScanUnclaimed() ([]Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entries, err := os.ReadDir(m.Dir)
	if err != nil {
		return nil, err
	}
	ids := make([]int, 0)
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "task_") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		idPart := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "task_"), ".json")
		id, err := strconv.Atoi(idPart)
		if err == nil {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	out := make([]Task, 0)
	for _, id := range ids {
		t, err := m.load(id)
		if err != nil {
			continue
		}
		if t.Status == "pending" && t.Owner == "" && len(t.BlockedBy) == 0 {
			out = append(out, t)
		}
	}
	return out, nil
}

func ParseIntSlice(input map[string]interface{}, key string) []int {
	v, ok := input[key]
	if !ok {
		return nil
	}
	raw, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]int, 0, len(raw))
	for _, item := range raw {
		switch t := item.(type) {
		case float64:
			out = append(out, int(t))
		case int:
			out = append(out, t)
		}
	}
	return out
}
