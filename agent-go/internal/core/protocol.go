package core

import (
	"fmt"
	"strings"
)

type Message struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type ToolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

type ContentBlock struct {
	Type  string                 `json:"type"`
	Text  string                 `json:"text,omitempty"`
	ID    string                 `json:"id,omitempty"`
	Name  string                 `json:"name,omitempty"`
	Input map[string]interface{} `json:"input,omitempty"`
}

type MessageResponse struct {
	ID         string         `json:"id"`
	Content    []ContentBlock `json:"content"`
	StopReason string         `json:"stop_reason"`
}

func BlocksToMessageContent(blocks []ContentBlock) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(blocks))
	for _, b := range blocks {
		part := map[string]interface{}{"type": b.Type}
		if b.Text != "" {
			part["text"] = b.Text
		}
		if b.ID != "" {
			part["id"] = b.ID
		}
		if b.Name != "" {
			part["name"] = b.Name
		}
		if len(b.Input) > 0 {
			part["input"] = b.Input
		}
		out = append(out, part)
	}
	return out
}

func ToolResultBlock(toolUseID, content string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "tool_result",
		"tool_use_id": toolUseID,
		"content":     content,
	}
}

func TextBlock(text string) map[string]interface{} {
	return map[string]interface{}{
		"type": "text",
		"text": text,
	}
}

func ResponseText(resp *MessageResponse) string {
	if resp == nil {
		return ""
	}
	var parts []string
	for _, b := range resp.Content {
		if b.Type == "text" && strings.TrimSpace(b.Text) != "" {
			parts = append(parts, b.Text)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n"))
}

func MustString(input map[string]interface{}, key string) (string, error) {
	if input == nil {
		return "", fmt.Errorf("missing input")
	}
	v, ok := input[key]
	if !ok {
		return "", fmt.Errorf("missing key %q", key)
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("key %q must be string", key)
	}
	return s, nil
}

func OptionalString(input map[string]interface{}, key, fallback string) string {
	if input == nil {
		return fallback
	}
	v, ok := input[key]
	if !ok {
		return fallback
	}
	s, ok := v.(string)
	if !ok || strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func OptionalInt(input map[string]interface{}, key string, fallback int) int {
	if input == nil {
		return fallback
	}
	v, ok := input[key]
	if !ok {
		return fallback
	}
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	default:
		return fallback
	}
}

func MustInt(input map[string]interface{}, key string) (int, error) {
	if input == nil {
		return 0, fmt.Errorf("missing input")
	}
	v, ok := input[key]
	if !ok {
		return 0, fmt.Errorf("missing key %q", key)
	}
	switch t := v.(type) {
	case float64:
		return int(t), nil
	case int:
		return t, nil
	default:
		return 0, fmt.Errorf("key %q must be integer", key)
	}
}

func OptionalBool(input map[string]interface{}, key string, fallback bool) bool {
	if input == nil {
		return fallback
	}
	v, ok := input[key]
	if !ok {
		return fallback
	}
	b, ok := v.(bool)
	if !ok {
		return fallback
	}
	return b
}
