package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"learn-claude-code/agent-go/internal/core"
)

const (
	maxTokens    = 8000
	workerRounds = 50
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

	teamDir := filepath.Join(workDir, ".team")
	bus, err := core.NewMessageBus(filepath.Join(teamDir, "inbox"))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	team, err := core.NewTeamManager(teamDir)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	system := fmt.Sprintf("You are a team lead at %s. Spawn teammates and communicate via inboxes.", workDir)

	teammateTools := append(core.FileToolDefinitions(),
		core.SendMessageTool(),
		core.ReadInboxTool(),
	)
	leadTools := append(core.FileToolDefinitions(),
		core.SpawnTeammateTool(),
		core.ListTeammatesTool(),
		core.SendMessageTool(),
		core.ReadInboxTool(),
		core.BroadcastTool(),
	)

	history := []core.Message{}
	for {
		query, err := core.ReadUserInput("\033[36ms09 >> \033[0m")
		if err != nil {
			fmt.Println()
			return
		}
		if core.ShouldExit(query) {
			return
		}
		if query == "/team" {
			fmt.Println(team.ListAll())
			continue
		}
		if query == "/inbox" {
			msgs, _ := bus.ReadInbox("lead")
			fmt.Println(toJSON(msgs))
			continue
		}

		history = append(history, core.Message{Role: "user", Content: query})
		resp, err := leadLoop(client, system, leadTools, teammateTools, fileTools, bus, team, &history)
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

func leadLoop(client *core.AnthropicClient, system string, leadTools, teammateTools []core.ToolDefinition, fileTools *core.FileTools, bus *core.MessageBus, team *core.TeamManager, history *[]core.Message) (*core.MessageResponse, error) {
	for {
		inbox, _ := bus.ReadInbox("lead")
		if len(inbox) > 0 {
			*history = append(*history, core.Message{
				Role:    "user",
				Content: "<inbox>" + toJSON(inbox) + "</inbox>",
			})
		}
		resp, err := client.CreateMessage(system, *history, leadTools, maxTokens)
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
			output := leadDispatch(block, client, teammateTools, fileTools, bus, team)
			fmt.Printf("> %s:\n", block.Name)
			fmt.Println(trim(output, 200))
			results = append(results, core.ToolResultBlock(block.ID, output))
		}
		*history = append(*history, core.Message{Role: "user", Content: results})
	}
}

func leadDispatch(block core.ContentBlock, client *core.AnthropicClient, teammateTools []core.ToolDefinition, fileTools *core.FileTools, bus *core.MessageBus, team *core.TeamManager) string {
	switch block.Name {
	case "spawn_teammate":
		name, _ := core.MustString(block.Input, "name")
		role, _ := core.MustString(block.Input, "role")
		prompt, _ := core.MustString(block.Input, "prompt")
		msg, err := team.Spawn(name, role, prompt, func(name, role, prompt string) {
			runTeammate(name, role, prompt, client, teammateTools, fileTools, bus, team)
		})
		if err != nil {
			return "Error: " + err.Error()
		}
		return msg
	case "list_teammates":
		return team.ListAll()
	case "send_message":
		to, _ := core.MustString(block.Input, "to")
		content, _ := core.MustString(block.Input, "content")
		msgType := core.OptionalString(block.Input, "msg_type", "message")
		return bus.Send("lead", to, content, msgType, nil)
	case "read_inbox":
		inbox, _ := bus.ReadInbox("lead")
		return toJSON(inbox)
	case "broadcast":
		content, _ := core.MustString(block.Input, "content")
		return bus.Broadcast("lead", content, team.MemberNames())
	default:
		return core.RunBaseTool(fileTools, block)
	}
}

func runTeammate(name, role, prompt string, client *core.AnthropicClient, tools []core.ToolDefinition, fileTools *core.FileTools, bus *core.MessageBus, team *core.TeamManager) {
	defer func() {
		_ = team.SetStatus(name, "idle")
	}()
	sysPrompt := fmt.Sprintf("You are %q, role: %s. Use send_message to communicate. Complete your task.", name, role)
	messages := []core.Message{{Role: "user", Content: prompt}}
	for i := 0; i < workerRounds; i++ {
		inbox, _ := bus.ReadInbox(name)
		for _, msg := range inbox {
			messages = append(messages, core.Message{Role: "user", Content: toJSON(msg)})
		}
		resp, err := client.CreateMessage(sysPrompt, messages, tools, maxTokens)
		if err != nil {
			return
		}
		messages = append(messages, core.Message{Role: "assistant", Content: core.BlocksToMessageContent(resp.Content)})
		if resp.StopReason != "tool_use" {
			return
		}
		results := []map[string]interface{}{}
		for _, block := range resp.Content {
			if block.Type != "tool_use" {
				continue
			}
			output := teammateDispatch(name, block, fileTools, bus)
			fmt.Printf("  [%s] %s: %s\n", name, block.Name, trim(output, 120))
			results = append(results, core.ToolResultBlock(block.ID, output))
		}
		messages = append(messages, core.Message{Role: "user", Content: results})
	}
}

func teammateDispatch(sender string, block core.ContentBlock, fileTools *core.FileTools, bus *core.MessageBus) string {
	switch block.Name {
	case "send_message":
		to, _ := core.MustString(block.Input, "to")
		content, _ := core.MustString(block.Input, "content")
		msgType := core.OptionalString(block.Input, "msg_type", "message")
		return bus.Send(sender, to, content, msgType, nil)
	case "read_inbox":
		inbox, _ := bus.ReadInbox(sender)
		return toJSON(inbox)
	default:
		return core.RunBaseTool(fileTools, block)
	}
}

func toJSON(v interface{}) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

func trim(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	return s[:max]
}
