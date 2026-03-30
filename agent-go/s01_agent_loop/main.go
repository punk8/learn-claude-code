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

	system := fmt.Sprintf("You are a coding agent at %s. Use bash to solve tasks. Act, don't explain.", workDir)
	tools := []core.ToolDefinition{core.BashTool()}
	fileTools := core.NewFileTools(workDir)

	history := make([]core.Message, 0)
	for {
		query, err := core.ReadUserInput("\033[36ms01 >> \033[0m")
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
			command, err := core.MustString(block.Input, "command")
			if err != nil {
				command = ""
			}
			fmt.Printf("\033[33m$ %s\033[0m\n", command)
			output := fileTools.RunBash(command)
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
