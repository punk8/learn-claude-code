package main

import (
	"fmt"
	"os"

	"learn-claude-code/agent-go/internal/core"
)

const (
	maxTokens    = 8000
	maxSubRounds = 30
)

func main() {
	workDir, err := os.Getwd()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	client, err := core.NewClientFromEnv()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fileTools := core.NewFileTools(workDir)

	system := fmt.Sprintf("You are a coding agent at %s. Use the task tool to delegate exploration or subtasks.", workDir)
	subSystem := fmt.Sprintf("You are a coding subagent at %s. Complete the given task, then summarize your findings.", workDir)

	baseTools := []core.ToolDefinition{
		core.BashTool(),
		core.ReadFileTool(),
		core.WriteFileTool(),
		core.EditFileTool(),
	}
	parentTools := append(append([]core.ToolDefinition{}, baseTools...), core.TaskTool())

	history := make([]core.Message, 0)
	for {
		query, err := core.ReadUserInput("\033[36ms04 >> \033[0m")
		if err != nil {
			fmt.Println()
			return
		}
		if core.ShouldExit(query) {
			return
		}
		history = append(history, core.Message{Role: "user", Content: query})
		resp, err := parentLoop(client, system, subSystem, parentTools, baseTools, fileTools, &history)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		text := core.ResponseText(resp)
		if text != "" {
			fmt.Println(text)
		}
		fmt.Println()
	}
}

func parentLoop(client *core.AnthropicClient, system, subSystem string, parentTools, childTools []core.ToolDefinition, fileTools *core.FileTools, history *[]core.Message) (*core.MessageResponse, error) {
	for {
		resp, err := client.CreateMessage(system, *history, parentTools, maxTokens)
		if err != nil {
			return nil, err
		}
		*history = append(*history, core.Message{
			Role:    "assistant",
			Content: core.BlocksToMessageContent(resp.Content),
		})
		if resp.StopReason != "tool_use" {
			return resp, nil
		}
		results := make([]map[string]interface{}, 0)
		for _, block := range resp.Content {
			if block.Type != "tool_use" {
				continue
			}
			var output string
			if block.Name == "task" {
				desc := core.OptionalString(block.Input, "description", "subtask")
				prompt, err := core.MustString(block.Input, "prompt")
				if err != nil {
					output = "Error: " + err.Error()
				} else {
					fmt.Printf("> task (%s): %s\n", desc, trimForLog(prompt, 80))
					output, err = runSubagent(client, subSystem, childTools, fileTools, prompt)
					if err != nil {
						output = "Error: " + err.Error()
					}
				}
			} else {
				output = runBaseTool(fileTools, block)
			}
			fmt.Printf("  %s\n", trimForLog(output, 200))
			results = append(results, core.ToolResultBlock(block.ID, output))
		}
		*history = append(*history, core.Message{Role: "user", Content: results})
	}
}

func runSubagent(client *core.AnthropicClient, subSystem string, childTools []core.ToolDefinition, fileTools *core.FileTools, prompt string) (string, error) {
	subMessages := []core.Message{{Role: "user", Content: prompt}}
	var last *core.MessageResponse

	for i := 0; i < maxSubRounds; i++ {
		resp, err := client.CreateMessage(subSystem, subMessages, childTools, maxTokens)
		if err != nil {
			return "", err
		}
		last = resp
		subMessages = append(subMessages, core.Message{
			Role:    "assistant",
			Content: core.BlocksToMessageContent(resp.Content),
		})
		if resp.StopReason != "tool_use" {
			break
		}
		results := make([]map[string]interface{}, 0)
		for _, block := range resp.Content {
			if block.Type != "tool_use" {
				continue
			}
			output := runBaseTool(fileTools, block)
			results = append(results, core.ToolResultBlock(block.ID, output))
		}
		subMessages = append(subMessages, core.Message{Role: "user", Content: results})
	}

	summary := core.ResponseText(last)
	if summary == "" {
		return "(no summary)", nil
	}
	return summary, nil
}

func runBaseTool(fileTools *core.FileTools, block core.ContentBlock) string {
	switch block.Name {
	case "bash":
		command, _ := core.MustString(block.Input, "command")
		return fileTools.RunBash(command)
	case "read_file":
		path, _ := core.MustString(block.Input, "path")
		limit := core.OptionalInt(block.Input, "limit", 0)
		return fileTools.RunRead(path, limit)
	case "write_file":
		path, _ := core.MustString(block.Input, "path")
		content, _ := core.MustString(block.Input, "content")
		return fileTools.RunWrite(path, content)
	case "edit_file":
		path, _ := core.MustString(block.Input, "path")
		oldText, _ := core.MustString(block.Input, "old_text")
		newText, _ := core.MustString(block.Input, "new_text")
		return fileTools.RunEdit(path, oldText, newText)
	default:
		return "Unknown tool: " + block.Name
	}
}

func trimForLog(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	return s[:max]
}
