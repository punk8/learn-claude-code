package main

import (
	"fmt"
	"os"
	"path/filepath"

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
	skills, err := core.NewSkillLoader(filepath.Join(workDir, "skills"))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	system := fmt.Sprintf(
		"You are a coding agent at %s.\nUse load_skill to access specialized knowledge before tackling unfamiliar topics.\n\nSkills available:\n%s",
		workDir,
		skills.Descriptions(),
	)
	tools := append(core.FileToolDefinitions(), core.LoadSkillTool())

	history := []core.Message{}
	for {
		query, err := core.ReadUserInput("\033[36ms05 >> \033[0m")
		if err != nil {
			fmt.Println()
			return
		}
		if core.ShouldExit(query) {
			return
		}
		history = append(history, core.Message{Role: "user", Content: query})
		resp, err := agentLoop(client, system, tools, fileTools, skills, &history)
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

func agentLoop(client *core.AnthropicClient, system string, tools []core.ToolDefinition, fileTools *core.FileTools, skills *core.SkillLoader, history *[]core.Message) (*core.MessageResponse, error) {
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
			output := ""
			if block.Name == "load_skill" {
				name, _ := core.MustString(block.Input, "name")
				output = skills.Content(name)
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
	}
}
