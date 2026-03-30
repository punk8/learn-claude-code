package main

import (
	"fmt"
	"os"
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
	bg := core.NewBackgroundManager(workDir)

	system := fmt.Sprintf("You are a coding agent at %s. Use background_run for long-running commands.", workDir)
	tools := append(core.FileToolDefinitions(),
		core.BackgroundRunTool(),
		core.CheckBackgroundTool(),
	)

	history := []core.Message{}
	for {
		query, err := core.ReadUserInput("\033[36ms08 >> \033[0m")
		if err != nil {
			fmt.Println()
			return
		}
		if core.ShouldExit(query) {
			return
		}
		history = append(history, core.Message{Role: "user", Content: query})
		resp, err := agentLoop(client, system, tools, fileTools, bg, &history)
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

func agentLoop(client *core.AnthropicClient, system string, tools []core.ToolDefinition, fileTools *core.FileTools, bg *core.BackgroundManager, history *[]core.Message) (*core.MessageResponse, error) {
	for {
		notifs := bg.DrainNotifications()
		if len(notifs) > 0 {
			lines := make([]string, 0, len(notifs))
			for _, n := range notifs {
				lines = append(lines, fmt.Sprintf("[bg:%s] %s: %s", n.TaskID, n.Status, n.Result))
			}
			*history = append(*history, core.Message{
				Role:    "user",
				Content: fmt.Sprintf("<background-results>\n%s\n</background-results>", strings.Join(lines, "\n")),
			})
		}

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
			output := dispatch(block, fileTools, bg)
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

func dispatch(block core.ContentBlock, fileTools *core.FileTools, bg *core.BackgroundManager) string {
	switch block.Name {
	case "background_run":
		command, _ := core.MustString(block.Input, "command")
		return bg.Run(command)
	case "check_background":
		taskID := core.OptionalString(block.Input, "task_id", "")
		return bg.Check(taskID)
	default:
		return core.RunBaseTool(fileTools, block)
	}
}
