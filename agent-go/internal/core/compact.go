package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func EstimateTokens(messages []Message) int {
	b, _ := json.Marshal(messages)
	return len(b) / 4
}

func MicroCompact(messages *[]Message, keepRecent int, preserveResultTools map[string]bool) {
	if messages == nil || keepRecent < 0 {
		return
	}
	type resultRef struct {
		msgIdx   int
		partIdx  int
		toolUse  string
		content  string
		partData map[string]interface{}
	}

	toolNameByID := map[string]string{}
	toolResults := make([]resultRef, 0)

	for i, msg := range *messages {
		parts := contentParts(msg.Content)
		if msg.Role == "assistant" {
			for _, p := range parts {
				if strVal(p["type"]) != "tool_use" {
					continue
				}
				id := strVal(p["id"])
				name := strVal(p["name"])
				if id != "" {
					toolNameByID[id] = name
				}
			}
			continue
		}
		if msg.Role == "user" {
			for j, p := range parts {
				if strVal(p["type"]) != "tool_result" {
					continue
				}
				toolResults = append(toolResults, resultRef{
					msgIdx:   i,
					partIdx:  j,
					toolUse:  strVal(p["tool_use_id"]),
					content:  strVal(p["content"]),
					partData: p,
				})
			}
		}
	}

	if len(toolResults) <= keepRecent {
		return
	}
	for _, r := range toolResults[:len(toolResults)-keepRecent] {
		if len(r.content) <= 100 {
			continue
		}
		toolName := toolNameByID[r.toolUse]
		if preserveResultTools != nil && preserveResultTools[toolName] {
			continue
		}
		r.partData["content"] = fmt.Sprintf("[Previous: used %s]", fallback(toolName, "unknown"))
	}
}

func AutoCompact(client *AnthropicClient, messages []Message, transcriptDir string) ([]Message, string, error) {
	if err := os.MkdirAll(transcriptDir, 0o755); err != nil {
		return nil, "", err
	}
	transcriptPath := filepath.Join(transcriptDir, fmt.Sprintf("transcript_%d.jsonl", time.Now().Unix()))
	f, err := os.Create(transcriptPath)
	if err != nil {
		return nil, "", err
	}
	for _, msg := range messages {
		b, _ := json.Marshal(msg)
		if _, err := f.Write(append(b, '\n')); err != nil {
			_ = f.Close()
			return nil, "", err
		}
	}
	_ = f.Close()

	raw, _ := json.Marshal(messages)
	conv := string(raw)
	if len(conv) > 80000 {
		conv = conv[len(conv)-80000:]
	}
	prompt := "Summarize this conversation for continuity. Include: 1) What was accomplished, 2) Current state, 3) Key decisions made. Be concise but preserve critical details.\n\n" + conv
	resp, err := client.CreateMessage("", []Message{{Role: "user", Content: prompt}}, nil, 2000)
	if err != nil {
		return nil, "", err
	}
	summary := strings.TrimSpace(ResponseText(resp))
	newMessages := []Message{
		{
			Role: "user",
			Content: fmt.Sprintf("[Conversation compressed. Transcript: %s]\n\n%s",
				transcriptPath, summary),
		},
	}
	return newMessages, transcriptPath, nil
}

func contentParts(content interface{}) []map[string]interface{} {
	switch v := content.(type) {
	case []map[string]interface{}:
		return v
	case []interface{}:
		out := make([]map[string]interface{}, 0, len(v))
		for _, p := range v {
			if m, ok := p.(map[string]interface{}); ok {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

func strVal(v interface{}) string {
	s, _ := v.(string)
	return s
}

func fallback(v, defaultValue string) string {
	if strings.TrimSpace(v) == "" {
		return defaultValue
	}
	return v
}
