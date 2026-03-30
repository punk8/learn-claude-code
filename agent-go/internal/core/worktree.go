package core

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type EventBus struct {
	Path string
}

func NewEventBus(path string) (*EventBus, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.WriteFile(path, []byte(""), 0o644); err != nil {
			return nil, err
		}
	}
	return &EventBus{Path: path}, nil
}

func (b *EventBus) Emit(event string, task map[string]interface{}, worktree map[string]interface{}, errText string) {
	payload := map[string]interface{}{
		"event":    event,
		"ts":       float64(time.Now().Unix()),
		"task":     mapOrEmpty(task),
		"worktree": mapOrEmpty(worktree),
	}
	if strings.TrimSpace(errText) != "" {
		payload["error"] = errText
	}
	f, err := os.OpenFile(b.Path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	line, _ := json.Marshal(payload)
	_, _ = f.Write(append(line, '\n'))
}

func (b *EventBus) ListRecent(limit int) string {
	if limit <= 0 {
		limit = 20
	}
	if limit > 200 {
		limit = 200
	}
	data, err := os.ReadFile(b.Path)
	if err != nil {
		return "[]"
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	items := make([]interface{}, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var item interface{}
		if err := json.Unmarshal([]byte(line), &item); err == nil {
			items = append(items, item)
		}
	}
	out, _ := json.MarshalIndent(items, "", "  ")
	return string(out)
}

type WorktreeEntry struct {
	Name      string  `json:"name"`
	Path      string  `json:"path"`
	Branch    string  `json:"branch"`
	TaskID    *int    `json:"task_id,omitempty"`
	Status    string  `json:"status"`
	CreatedAt float64 `json:"created_at,omitempty"`
	RemovedAt float64 `json:"removed_at,omitempty"`
	KeptAt    float64 `json:"kept_at,omitempty"`
}

type worktreeIndex struct {
	Worktrees []WorktreeEntry `json:"worktrees"`
}

type WorktreeManager struct {
	RepoRoot     string
	Dir          string
	IndexPath    string
	Tasks        *TaskManager
	Events       *EventBus
	GitAvailable bool
}

func DetectRepoRoot(cwd string) string {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		return cwd
	}
	root := strings.TrimSpace(string(out))
	if root == "" {
		return cwd
	}
	return root
}

func NewWorktreeManager(repoRoot string, tasks *TaskManager, events *EventBus) (*WorktreeManager, error) {
	dir := filepath.Join(repoRoot, ".worktrees")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	indexPath := filepath.Join(dir, "index.json")
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		b, _ := json.MarshalIndent(worktreeIndex{Worktrees: []WorktreeEntry{}}, "", "  ")
		if err := os.WriteFile(indexPath, b, 0o644); err != nil {
			return nil, err
		}
	}
	m := &WorktreeManager{
		RepoRoot:  repoRoot,
		Dir:       dir,
		IndexPath: indexPath,
		Tasks:     tasks,
		Events:    events,
	}
	m.GitAvailable = m.isGitRepo()
	return m, nil
}

func (m *WorktreeManager) isGitRepo() bool {
	cmd := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	cmd.Dir = m.RepoRoot
	return cmd.Run() == nil
}

func (m *WorktreeManager) runGit(args ...string) (string, error) {
	if !m.GitAvailable {
		return "", fmt.Errorf("not in a git repository. worktree tools require git")
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = m.RepoRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		text := strings.TrimSpace(string(out))
		if text == "" {
			text = err.Error()
		}
		return "", fmt.Errorf(text)
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		text = "(no output)"
	}
	return text, nil
}

func (m *WorktreeManager) loadIndex() (worktreeIndex, error) {
	data, err := os.ReadFile(m.IndexPath)
	if err != nil {
		return worktreeIndex{}, err
	}
	var idx worktreeIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return worktreeIndex{}, err
	}
	if idx.Worktrees == nil {
		idx.Worktrees = []WorktreeEntry{}
	}
	return idx, nil
}

func (m *WorktreeManager) saveIndex(idx worktreeIndex) error {
	b, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.IndexPath, b, 0o644)
}

func (m *WorktreeManager) find(name string) (*WorktreeEntry, int, error) {
	idx, err := m.loadIndex()
	if err != nil {
		return nil, -1, err
	}
	for i, wt := range idx.Worktrees {
		if wt.Name == name {
			return &wt, i, nil
		}
	}
	return nil, -1, nil
}

func (m *WorktreeManager) validateName(name string) error {
	ok, _ := regexp.MatchString(`^[A-Za-z0-9._-]{1,40}$`, name)
	if !ok {
		return fmt.Errorf("invalid worktree name. use 1-40 chars: letters, numbers, ., _, -")
	}
	return nil
}

func (m *WorktreeManager) Create(name string, taskID *int, baseRef string) (string, error) {
	if err := m.validateName(name); err != nil {
		return "", err
	}
	if baseRef == "" {
		baseRef = "HEAD"
	}
	if existing, _, err := m.find(name); err != nil {
		return "", err
	} else if existing != nil {
		return "", fmt.Errorf("worktree %q already exists in index", name)
	}
	if taskID != nil && !m.Tasks.Exists(*taskID) {
		return "", fmt.Errorf("task %d not found", *taskID)
	}

	path := filepath.Join(m.Dir, name)
	branch := "wt/" + name
	m.Events.Emit("worktree.create.before", taskMap(taskID), map[string]interface{}{"name": name, "base_ref": baseRef}, "")
	if _, err := m.runGit("worktree", "add", "-b", branch, path, baseRef); err != nil {
		m.Events.Emit("worktree.create.failed", taskMap(taskID), map[string]interface{}{"name": name}, err.Error())
		return "", err
	}

	entry := WorktreeEntry{
		Name:      name,
		Path:      path,
		Branch:    branch,
		TaskID:    taskID,
		Status:    "active",
		CreatedAt: float64(time.Now().Unix()),
	}

	idx, err := m.loadIndex()
	if err != nil {
		return "", err
	}
	idx.Worktrees = append(idx.Worktrees, entry)
	if err := m.saveIndex(idx); err != nil {
		return "", err
	}
	if taskID != nil {
		_, _ = m.Tasks.BindWorktree(*taskID, name, "")
	}
	m.Events.Emit("worktree.create.after", taskMap(taskID), map[string]interface{}{
		"name":   name,
		"path":   path,
		"branch": branch,
		"status": "active",
	}, "")
	b, _ := json.MarshalIndent(entry, "", "  ")
	return string(b), nil
}

func (m *WorktreeManager) ListAll() (string, error) {
	idx, err := m.loadIndex()
	if err != nil {
		return "", err
	}
	if len(idx.Worktrees) == 0 {
		return "No worktrees in index.", nil
	}
	lines := make([]string, 0, len(idx.Worktrees))
	for _, wt := range idx.Worktrees {
		suffix := ""
		if wt.TaskID != nil {
			suffix = fmt.Sprintf(" task=%d", *wt.TaskID)
		}
		lines = append(lines, fmt.Sprintf("[%s] %s -> %s (%s)%s", wt.Status, wt.Name, wt.Path, wt.Branch, suffix))
	}
	return strings.Join(lines, "\n"), nil
}

func (m *WorktreeManager) Status(name string) (string, error) {
	wt, _, err := m.find(name)
	if err != nil {
		return "", err
	}
	if wt == nil {
		return "", fmt.Errorf("unknown worktree %q", name)
	}
	if _, err := os.Stat(wt.Path); err != nil {
		return "", fmt.Errorf("worktree path missing: %s", wt.Path)
	}
	cmd := exec.Command("git", "status", "--short", "--branch")
	cmd.Dir = wt.Path
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return "Clean worktree", nil
	}
	return text, nil
}

func (m *WorktreeManager) Run(name, command string) (string, error) {
	dangerous := []string{"rm -rf /", "sudo", "shutdown", "reboot", "> /dev/"}
	for _, d := range dangerous {
		if strings.Contains(command, d) {
			return "Error: Dangerous command blocked", nil
		}
	}
	wt, _, err := m.find(name)
	if err != nil {
		return "", err
	}
	if wt == nil {
		return "", fmt.Errorf("unknown worktree %q", name)
	}
	cmd := exec.Command("/bin/zsh", "-lc", command)
	cmd.Dir = wt.Path
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return "", err
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		text = "(no output)"
	}
	if len(text) > 50000 {
		text = text[:50000]
	}
	return text, nil
}

func (m *WorktreeManager) Remove(name string, force, completeTask bool) (string, error) {
	idx, err := m.loadIndex()
	if err != nil {
		return "", err
	}
	targetIdx := -1
	var wt WorktreeEntry
	for i, item := range idx.Worktrees {
		if item.Name == name {
			targetIdx = i
			wt = item
			break
		}
	}
	if targetIdx < 0 {
		return "", fmt.Errorf("unknown worktree %q", name)
	}
	m.Events.Emit("worktree.remove.before", taskMap(wt.TaskID), map[string]interface{}{"name": name, "path": wt.Path}, "")

	args := []string{"worktree", "remove"}
	if force {
		args = append(args, "--force")
	}
	args = append(args, wt.Path)
	if _, err := m.runGit(args...); err != nil {
		m.Events.Emit("worktree.remove.failed", taskMap(wt.TaskID), map[string]interface{}{"name": name}, err.Error())
		return "", err
	}

	if completeTask && wt.TaskID != nil {
		_, _ = m.Tasks.Update(*wt.TaskID, "completed", nil, nil, nil)
		_, _ = m.Tasks.UnbindWorktree(*wt.TaskID)
	}

	idx.Worktrees[targetIdx].Status = "removed"
	idx.Worktrees[targetIdx].RemovedAt = float64(time.Now().Unix())
	if err := m.saveIndex(idx); err != nil {
		return "", err
	}
	m.Events.Emit("worktree.remove.after", taskMap(wt.TaskID), map[string]interface{}{
		"name":   name,
		"path":   wt.Path,
		"status": "removed",
	}, "")
	return fmt.Sprintf("Removed worktree %q", name), nil
}

func (m *WorktreeManager) Keep(name string) (string, error) {
	idx, err := m.loadIndex()
	if err != nil {
		return "", err
	}
	targetIdx := -1
	for i, item := range idx.Worktrees {
		if item.Name == name {
			targetIdx = i
			break
		}
	}
	if targetIdx < 0 {
		return "", fmt.Errorf("unknown worktree %q", name)
	}
	idx.Worktrees[targetIdx].Status = "kept"
	idx.Worktrees[targetIdx].KeptAt = float64(time.Now().Unix())
	if err := m.saveIndex(idx); err != nil {
		return "", err
	}
	entry := idx.Worktrees[targetIdx]
	m.Events.Emit("worktree.keep", taskMap(entry.TaskID), map[string]interface{}{
		"name":   entry.Name,
		"path":   entry.Path,
		"status": "kept",
	}, "")
	b, _ := json.MarshalIndent(entry, "", "  ")
	return string(b), nil
}

func mapOrEmpty(m map[string]interface{}) map[string]interface{} {
	if m == nil {
		return map[string]interface{}{}
	}
	return m
}

func taskMap(taskID *int) map[string]interface{} {
	if taskID == nil {
		return map[string]interface{}{}
	}
	return map[string]interface{}{"id": *taskID}
}
