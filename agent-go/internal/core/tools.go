package core

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const maxToolOutput = 50000

type FileTools struct {
	WorkDir string
}

func NewFileTools(workDir string) *FileTools {
	return &FileTools{WorkDir: workDir}
}

func (t *FileTools) SafePath(rel string) (string, error) {
	base, err := filepath.Abs(t.WorkDir)
	if err != nil {
		return "", err
	}
	target := filepath.Join(base, rel)
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	relPath, err := filepath.Rel(base, absTarget)
	if err != nil {
		return "", err
	}
	if relPath == ".." || strings.HasPrefix(relPath, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes workspace: %s", rel)
	}
	return absTarget, nil
}

func trimOutput(s string) string {
	if s == "" {
		return "(no output)"
	}
	if len(s) > maxToolOutput {
		return s[:maxToolOutput]
	}
	return s
}

func (t *FileTools) RunBash(command string) string {
	dangerous := []string{"rm -rf /", "sudo", "shutdown", "reboot", "> /dev/"}
	for _, d := range dangerous {
		if strings.Contains(command, d) {
			return "Error: Dangerous command blocked"
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/zsh", "-lc", command)
	cmd.Dir = t.WorkDir
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return "Error: Timeout (120s)"
	}
	if err != nil && len(out) == 0 {
		return trimOutput(fmt.Sprintf("Error: %v", err))
	}
	return trimOutput(strings.TrimSpace(string(out)))
}

func (t *FileTools) RunRead(path string, limit int) string {
	safe, err := t.SafePath(path)
	if err != nil {
		return "Error: " + err.Error()
	}
	data, err := os.ReadFile(safe)
	if err != nil {
		return "Error: " + err.Error()
	}
	lines := strings.Split(string(data), "\n")
	if limit > 0 && len(lines) > limit {
		lines = append(lines[:limit], fmt.Sprintf("... (%d more lines)", len(lines)-limit))
	}
	return trimOutput(strings.Join(lines, "\n"))
}

func (t *FileTools) RunWrite(path, content string) string {
	safe, err := t.SafePath(path)
	if err != nil {
		return "Error: " + err.Error()
	}
	if err := os.MkdirAll(filepath.Dir(safe), 0o755); err != nil {
		return "Error: " + err.Error()
	}
	if err := os.WriteFile(safe, []byte(content), 0o644); err != nil {
		return "Error: " + err.Error()
	}
	return fmt.Sprintf("Wrote %d bytes to %s", len(content), path)
}

func (t *FileTools) RunEdit(path, oldText, newText string) string {
	safe, err := t.SafePath(path)
	if err != nil {
		return "Error: " + err.Error()
	}
	data, err := os.ReadFile(safe)
	if err != nil {
		return "Error: " + err.Error()
	}
	content := string(data)
	idx := strings.Index(content, oldText)
	if idx < 0 {
		return fmt.Sprintf("Error: Text not found in %s", path)
	}
	updated := content[:idx] + newText + content[idx+len(oldText):]
	if err := os.WriteFile(safe, []byte(updated), 0o644); err != nil {
		return "Error: " + err.Error()
	}
	return fmt.Sprintf("Edited %s", path)
}
