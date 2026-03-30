package main

import (
	"fmt"
	"os"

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

	system := fmt.Sprintf("You are a coding agent at %s. Use tools to solve tasks. Act, don't explain.", workDir)
	tools := []core.ToolDefinition{
		core.BashTool(),
		core.ReadFileTool(),
		core.WriteFileTool(),
		core.EditFileTool(),
	}

	history := make([]core.Message, 0)
	for {
		query, err := core.ReadUserInput("\033[36ms02 >> \033[0m")
		if err != nil {
			fmt.Println()
			return
		}
		if core.ShouldExit(query) {
			return
		}
		history = append(history, core.Message{Role: "user", Content: query})
		resp, err := agentLoop(client, system, tools, fileTools, &history)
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

func agentLoop(client *core.AnthropicClient, system string, tools []core.ToolDefinition, fileTools *core.FileTools, history *[]core.Message) (*core.MessageResponse, error) {
	for {
		resp, err := client.CreateMessage(system, *history, tools, maxTokens)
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
			switch block.Name {
			case "bash":
				command, _ := core.MustString(block.Input, "command")
				output = fileTools.RunBash(command)
			case "read_file":
				path, _ := core.MustString(block.Input, "path")
				limit := core.OptionalInt(block.Input, "limit", 0)
				output = fileTools.RunRead(path, limit)
			case "write_file":
				path, _ := core.MustString(block.Input, "path")
				content, _ := core.MustString(block.Input, "content")
				output = fileTools.RunWrite(path, content)
			case "edit_file":
				path, _ := core.MustString(block.Input, "path")
				oldText, _ := core.MustString(block.Input, "old_text")
				newText, _ := core.MustString(block.Input, "new_text")
				output = fileTools.RunEdit(path, oldText, newText)
			default:
				output = "Unknown tool: " + block.Name
			}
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
