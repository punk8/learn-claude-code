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

	repoRoot := core.DetectRepoRoot(workDir)
	taskManager, err := core.NewTaskManager(filepath.Join(repoRoot, ".tasks"))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	events, err := core.NewEventBus(filepath.Join(repoRoot, ".worktrees", "events.jsonl"))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	worktrees, err := core.NewWorktreeManager(repoRoot, taskManager, events)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Repo root for s12: %s\n", repoRoot)
	if !worktrees.GitAvailable {
		fmt.Println("Note: Not in a git repo. worktree_* tools will return errors.")
	}

	system := fmt.Sprintf(
		"You are a coding agent at %s. Use task + worktree tools for multi-task work. "+
			"For parallel or risky changes: create tasks, allocate worktree lanes, run commands in those lanes, "+
			"then choose keep/remove for closeout. Use worktree_events for lifecycle visibility.",
		workDir,
	)
	tools := append(core.FileToolDefinitions(),
		core.TaskCreateTool(),
		core.TaskListTool(),
		core.TaskGetTool(),
		core.TaskUpdateTool(),
		core.TaskBindWorktreeTool(),
		core.WorktreeCreateTool(),
		core.WorktreeListTool(),
		core.WorktreeStatusTool(),
		core.WorktreeRunTool(),
		core.WorktreeKeepTool(),
		core.WorktreeRemoveTool(),
		core.WorktreeEventsTool(),
	)

	history := []core.Message{}
	for {
		query, err := core.ReadUserInput("\033[36ms12 >> \033[0m")
		if err != nil {
			fmt.Println()
			return
		}
		if core.ShouldExit(query) {
			return
		}
		history = append(history, core.Message{Role: "user", Content: query})
		resp, err := agentLoop(client, system, tools, fileTools, taskManager, worktrees, events, &history)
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

func agentLoop(client *core.AnthropicClient, system string, tools []core.ToolDefinition, fileTools *core.FileTools, tasks *core.TaskManager, worktrees *core.WorktreeManager, events *core.EventBus, history *[]core.Message) (*core.MessageResponse, error) {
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
			output := dispatch(block, fileTools, tasks, worktrees, events)
			fmt.Printf("> %s:\n%s\n", block.Name, trim(output, 200))
			results = append(results, core.ToolResultBlock(block.ID, output))
		}
		*history = append(*history, core.Message{Role: "user", Content: results})
	}
}

func dispatch(block core.ContentBlock, fileTools *core.FileTools, tasks *core.TaskManager, worktrees *core.WorktreeManager, events *core.EventBus) string {
	switch block.Name {
	case "task_create":
		subject, _ := core.MustString(block.Input, "subject")
		desc := core.OptionalString(block.Input, "description", "")
		out, err := tasks.Create(subject, desc)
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
	case "task_bind_worktree":
		taskID, err := core.MustInt(block.Input, "task_id")
		if err != nil {
			return "Error: " + err.Error()
		}
		worktreeName, _ := core.MustString(block.Input, "worktree")
		owner := core.OptionalString(block.Input, "owner", "")
		out, err := tasks.BindWorktree(taskID, worktreeName, owner)
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	case "worktree_create":
		name, _ := core.MustString(block.Input, "name")
		baseRef := core.OptionalString(block.Input, "base_ref", "HEAD")
		taskID := optionalIntPointer(block.Input, "task_id")
		out, err := worktrees.Create(name, taskID, baseRef)
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	case "worktree_list":
		out, err := worktrees.ListAll()
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	case "worktree_status":
		name, _ := core.MustString(block.Input, "name")
		out, err := worktrees.Status(name)
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	case "worktree_run":
		name, _ := core.MustString(block.Input, "name")
		command, _ := core.MustString(block.Input, "command")
		out, err := worktrees.Run(name, command)
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	case "worktree_keep":
		name, _ := core.MustString(block.Input, "name")
		out, err := worktrees.Keep(name)
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	case "worktree_remove":
		name, _ := core.MustString(block.Input, "name")
		force := core.OptionalBool(block.Input, "force", false)
		completeTask := core.OptionalBool(block.Input, "complete_task", false)
		out, err := worktrees.Remove(name, force, completeTask)
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	case "worktree_events":
		limit := core.OptionalInt(block.Input, "limit", 20)
		return events.ListRecent(limit)
	default:
		return core.RunBaseTool(fileTools, block)
	}
}

func optionalIntPointer(input map[string]interface{}, key string) *int {
	if input == nil {
		return nil
	}
	v, ok := input[key]
	if !ok {
		return nil
	}
	switch t := v.(type) {
	case float64:
		n := int(t)
		return &n
	case int:
		n := t
		return &n
	default:
		return nil
	}
}

func trim(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	return s[:max]
}
