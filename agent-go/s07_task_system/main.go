package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"learn-claude-code/agent-go/internal/core"
)

const maxTokens = 8000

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
	taskManager, err := core.NewTaskManager(filepath.Join(workDir, ".tasks"))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	system := fmt.Sprintf("You are a coding agent at %s. Use task tools to plan and track work.", workDir)
	tools := append(core.FileToolDefinitions(),
		core.TaskCreateTool(),
		core.TaskUpdateTool(),
		core.TaskListTool(),
		core.TaskGetTool(),
	)

	history := []core.Message{}
	for {
		query, err := core.ReadUserInput("\033[36ms07 >> \033[0m")
		if err != nil {
			fmt.Println()
			return
		}
		if core.ShouldExit(query) {
			return
		}
		history = append(history, core.Message{Role: "user", Content: query})
		resp, err := agentLoop(client, system, tools, fileTools, taskManager, &history)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		if text := core.ResponseText(resp); text != "" {
			fmt.Println(text)
		}
		fmt.Println()
	}
}

func agentLoop(client *core.AnthropicClient, system string, tools []core.ToolDefinition, fileTools *core.FileTools, tasks *core.TaskManager, history *[]core.Message) (*core.MessageResponse, error) {
	for {
		resp, err := client.CreateMessage(system, *history, tools, maxTokens)
		if err != nil {
			return nil, err
		}
		*history = append(*history, core.Message{Role: "assistant", Content: core.BlocksToMessageContent(resp.Content)})
		if resp.StopReason != "tool_use" {
			return resp, nil
		}
		results := []map[string]interface{}{}
		for _, block := range resp.Content {
			if block.Type != "tool_use" {
				continue
			}
			output := dispatch(block, fileTools, tasks)
			fmt.Printf("> %s:\n", block.Name)
			if len(output) > 200 {
				fmt.Println(output[:200])
			} else {
				fmt.Println(output)
			}
			results = append(results, core.ToolResultBlock(block.ID, output))
		}
		*history = append(*history, core.Message{Role: "user", Content: results})
	}
}

func dispatch(block core.ContentBlock, fileTools *core.FileTools, tasks *core.TaskManager) string {
	switch block.Name {
	case "task_create":
		subject, _ := core.MustString(block.Input, "subject")
		desc := core.OptionalString(block.Input, "description", "")
		out, err := tasks.Create(subject, desc)
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	case "task_update":
		taskID, err := core.MustInt(block.Input, "task_id")
		if err != nil {
			return "Error: " + err.Error()
		}
		status := core.OptionalString(block.Input, "status", "")
		var ownerPtr *string
		owner := core.OptionalString(block.Input, "owner", "")
		if strings.TrimSpace(owner) != "" {
			ownerPtr = &owner
		}
		add := core.ParseIntSlice(block.Input, "addBlockedBy")
		remove := core.ParseIntSlice(block.Input, "removeBlockedBy")
		out, err := tasks.Update(taskID, status, ownerPtr, add, remove)
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	case "task_list":
		out, err := tasks.ListAll()
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	case "task_get":
		taskID, err := core.MustInt(block.Input, "task_id")
		if err != nil {
			return "Error: " + err.Error()
		}
		out, err := tasks.Get(taskID)
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	default:
		return core.RunBaseTool(fileTools, block)
	}
}
