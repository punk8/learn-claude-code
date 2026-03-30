package main

import (
	"fmt"
	"os"
	"path/filepath"

	"learn-claude-code/agent-go/internal/core"
)

const (
	maxTokens   = 8000
	threshold   = 50000
	keepRecent  = 3
	transcriptD = ".transcripts"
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
	system := fmt.Sprintf("You are a coding agent at %s. Use tools to solve tasks.", workDir)
	tools := append(core.FileToolDefinitions(), core.CompactTool())

	history := []core.Message{}
	for {
		query, err := core.ReadUserInput("\033[36ms06 >> \033[0m")
		if err != nil {
			fmt.Println()
			return
		}
		if core.ShouldExit(query) {
			return
		}
		history = append(history, core.Message{Role: "user", Content: query})
		resp, err := agentLoop(client, system, tools, fileTools, workDir, &history)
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

func agentLoop(client *core.AnthropicClient, system string, tools []core.ToolDefinition, fileTools *core.FileTools, workDir string, history *[]core.Message) (*core.MessageResponse, error) {
	preserve := map[string]bool{"read_file": true}
	for {
		core.MicroCompact(history, keepRecent, preserve)
		if core.EstimateTokens(*history) > threshold {
			fmt.Println("[auto_compact triggered]")
			newMessages, transcriptPath, err := core.AutoCompact(client, *history, filepath.Join(workDir, transcriptD))
			if err != nil {
				return nil, err
			}
			fmt.Printf("[transcript saved: %s]\n", transcriptPath)
			*history = newMessages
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
		manualCompact := false
		for _, block := range resp.Content {
			if block.Type != "tool_use" {
				continue
			}
			output := ""
			if block.Name == "compact" {
				manualCompact = true
				output = "Compressing..."
			} else {
				output = core.RunBaseTool(fileTools, block)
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

		if manualCompact {
			fmt.Println("[manual compact]")
			newMessages, transcriptPath, err := core.AutoCompact(client, *history, filepath.Join(workDir, transcriptD))
			if err != nil {
				return nil, err
			}
			fmt.Printf("[transcript saved: %s]\n", transcriptPath)
			*history = newMessages
			return &core.MessageResponse{}, nil
		}
	}
}
