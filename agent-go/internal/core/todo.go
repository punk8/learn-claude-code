package core

import (
	"fmt"
	"strings"
)

type TodoStatus string

const (
	TodoPending    TodoStatus = "pending"
	TodoInProgress TodoStatus = "in_progress"
	TodoCompleted  TodoStatus = "completed"
)

type TodoItem struct {
	ID     string
	Text   string
	Status TodoStatus
}

type TodoManager struct {
	Items []TodoItem
}

func (m *TodoManager) Update(items []TodoItem) (string, error) {
	if len(items) > 20 {
		return "", fmt.Errorf("max 20 todos allowed")
	}
	validated := make([]TodoItem, 0, len(items))
	inProgressCount := 0
	for i, item := range items {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			id = fmt.Sprintf("%d", i+1)
		}
		text := strings.TrimSpace(item.Text)
		if text == "" {
			return "", fmt.Errorf("item %s: text required", id)
		}
		status := TodoStatus(strings.TrimSpace(string(item.Status)))
		if status == "" {
			status = TodoPending
		}
		switch status {
		case TodoPending, TodoInProgress, TodoCompleted:
		default:
			return "", fmt.Errorf("item %s: invalid status %q", id, status)
		}
		if status == TodoInProgress {
			inProgressCount++
		}
		validated = append(validated, TodoItem{
			ID:     id,
			Text:   text,
			Status: status,
		})
	}
	if inProgressCount > 1 {
		return "", fmt.Errorf("only one task can be in_progress at a time")
	}
	m.Items = validated
	return m.Render(), nil
}

func (m *TodoManager) Render() string {
	if len(m.Items) == 0 {
		return "No todos."
	}
	lines := make([]string, 0, len(m.Items)+1)
	done := 0
	for _, item := range m.Items {
		marker := "[ ]"
		switch item.Status {
		case TodoInProgress:
			marker = "[>]"
		case TodoCompleted:
			marker = "[x]"
			done++
		}
		lines = append(lines, fmt.Sprintf("%s #%s: %s", marker, item.ID, item.Text))
	}
	lines = append(lines, fmt.Sprintf("\n(%d/%d completed)", done, len(m.Items)))
	return strings.Join(lines, "\n")
}

func ParseTodoItems(input map[string]interface{}) ([]TodoItem, error) {
	raw, ok := input["items"]
	if !ok {
		return nil, fmt.Errorf("items is required")
	}
	rawItems, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("items must be an array")
	}
	items := make([]TodoItem, 0, len(rawItems))
	for i, entry := range rawItems {
		obj, ok := entry.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("items[%d] must be an object", i)
		}
		items = append(items, TodoItem{
			ID:     OptionalString(obj, "id", fmt.Sprintf("%d", i+1)),
			Text:   OptionalString(obj, "text", ""),
			Status: TodoStatus(OptionalString(obj, "status", string(TodoPending))),
		})
	}
	return items, nil
}
