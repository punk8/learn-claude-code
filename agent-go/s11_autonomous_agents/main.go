package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"learn-claude-code/agent-go/internal/core"
)

const (
	maxTokens    = 8000
	workerRounds = 50
	pollInterval = 5 * time.Second
	idleTimeout  = 60 * time.Second
)

type shutdownTracker struct {
	Target string `json:"target"`
	Status string `json:"status"`
}

type planTracker struct {
	From   string `json:"from"`
	Plan   string `json:"plan"`
	Status string `json:"status"`
}

var (
	shutdownRequests = map[string]shutdownTracker{}
	planRequests     = map[string]planTracker{}
	trackerMu        sync.Mutex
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
	tasks, err := core.NewTaskManager(filepath.Join(workDir, ".tasks"))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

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

	system := fmt.Sprintf("You are a team lead at %s. Teammates are autonomous -- they find work themselves.", workDir)

	teammateTools := append(core.FileToolDefinitions(),
		core.SendMessageTool(),
		core.ReadInboxTool(),
		core.ShutdownResponseTool(),
		core.PlanApprovalTool(),
		core.IdleTool(),
		core.ClaimTaskTool(),
	)
	leadTools := append(core.FileToolDefinitions(),
		core.SpawnTeammateTool(),
		core.ListTeammatesTool(),
		core.SendMessageTool(),
		core.ReadInboxTool(),
		core.BroadcastTool(),
		core.ShutdownRequestTool(),
		core.ShutdownResponseTool(),
		core.PlanApprovalTool(),
		core.IdleTool(),
		core.ClaimTaskTool(),
	)

	history := []core.Message{}
	for {
		query, err := core.ReadUserInput("\033[36ms11 >> \033[0m")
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
		if query == "/tasks" {
			list, err := tasks.ListAll()
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println(list)
			}
			continue
		}
		history = append(history, core.Message{Role: "user", Content: query})
		resp, err := leadLoop(client, system, leadTools, teammateTools, fileTools, tasks, bus, team, &history)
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

func leadLoop(client *core.AnthropicClient, system string, leadTools, teammateTools []core.ToolDefinition, fileTools *core.FileTools, tasks *core.TaskManager, bus *core.MessageBus, team *core.TeamManager, history *[]core.Message) (*core.MessageResponse, error) {
	for {
		inbox, _ := bus.ReadInbox("lead")
		if len(inbox) > 0 {
			*history = append(*history, core.Message{Role: "user", Content: "<inbox>" + toJSON(inbox) + "</inbox>"})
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
			output := leadDispatch(block, client, teammateTools, fileTools, tasks, bus, team)
			fmt.Printf("> %s:\n%s\n", block.Name, trim(output, 200))
			results = append(results, core.ToolResultBlock(block.ID, output))
		}
		*history = append(*history, core.Message{Role: "user", Content: results})
	}
}

func leadDispatch(block core.ContentBlock, client *core.AnthropicClient, teammateTools []core.ToolDefinition, fileTools *core.FileTools, tasks *core.TaskManager, bus *core.MessageBus, team *core.TeamManager) string {
	switch block.Name {
	case "spawn_teammate":
		name, _ := core.MustString(block.Input, "name")
		role, _ := core.MustString(block.Input, "role")
		prompt, _ := core.MustString(block.Input, "prompt")
		msg, err := team.Spawn(name, role, prompt, func(name, role, prompt string) {
			runAutonomousTeammate(name, role, prompt, client, teammateTools, fileTools, tasks, bus, team)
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
	case "shutdown_request":
		teammate, _ := core.MustString(block.Input, "teammate")
		reqID := nextRequestID()
		trackerMu.Lock()
		shutdownRequests[reqID] = shutdownTracker{Target: teammate, Status: "pending"}
		trackerMu.Unlock()
		_ = bus.Send("lead", teammate, "Please shut down gracefully.", "shutdown_request", map[string]interface{}{"request_id": reqID})
		return fmt.Sprintf("Shutdown request %s sent to %q", reqID, teammate)
	case "shutdown_response":
		requestID, _ := core.MustString(block.Input, "request_id")
		trackerMu.Lock()
		info, ok := shutdownRequests[requestID]
		trackerMu.Unlock()
		if !ok {
			return `{"error":"not found"}`
		}
		return toJSON(info)
	case "plan_approval":
		requestID, _ := core.MustString(block.Input, "request_id")
		approve := core.OptionalBool(block.Input, "approve", false)
		feedback := core.OptionalString(block.Input, "feedback", "")
		trackerMu.Lock()
		req, ok := planRequests[requestID]
		if ok {
			req.Status = ternary(approve, "approved", "rejected")
			planRequests[requestID] = req
		}
		trackerMu.Unlock()
		if !ok {
			return fmt.Sprintf("Error: Unknown plan request_id %q", requestID)
		}
		_ = bus.Send("lead", req.From, feedback, "plan_approval_response", map[string]interface{}{
			"request_id": requestID,
			"approve":    approve,
			"feedback":   feedback,
		})
		return fmt.Sprintf("Plan %s for %q", req.Status, req.From)
	case "idle":
		return "Lead does not idle."
	case "claim_task":
		taskID, err := core.MustInt(block.Input, "task_id")
		if err != nil {
			return "Error: " + err.Error()
		}
		out, err := tasks.Claim(taskID, "lead")
		if err != nil {
			return "Error: " + err.Error()
		}
		return out
	default:
		return core.RunBaseTool(fileTools, block)
	}
}

func runAutonomousTeammate(name, role, prompt string, client *core.AnthropicClient, tools []core.ToolDefinition, fileTools *core.FileTools, tasks *core.TaskManager, bus *core.MessageBus, team *core.TeamManager) {
	teamName := team.TeamName()
	messages := []core.Message{{Role: "user", Content: prompt}}
	sysPrompt := fmt.Sprintf("You are %q, role: %s, team: %s. Use idle tool when you have no more work. You will auto-claim new tasks.", name, role, teamName)

	for {
		_ = team.SetStatus(name, "working")
		enteredIdle := false

		for i := 0; i < workerRounds; i++ {
			inbox, _ := bus.ReadInbox(name)
			for _, msg := range inbox {
				if msgType, _ := msg["type"].(string); msgType == "shutdown_request" {
					_ = team.SetStatus(name, "shutdown")
					return
				}
				messages = append(messages, core.Message{Role: "user", Content: toJSON(msg)})
			}

			resp, err := client.CreateMessage(sysPrompt, messages, tools, maxTokens)
			if err != nil {
				_ = team.SetStatus(name, "idle")
				return
			}
			messages = append(messages, core.Message{Role: "assistant", Content: core.BlocksToMessageContent(resp.Content)})
			if resp.StopReason != "tool_use" {
				break
			}

			results := []map[string]interface{}{}
			for _, block := range resp.Content {
				if block.Type != "tool_use" {
					continue
				}
				output, idleNow := teammateDispatch(name, block, fileTools, tasks, bus)
				fmt.Printf("  [%s] %s: %s\n", name, block.Name, trim(output, 120))
				results = append(results, core.ToolResultBlock(block.ID, output))
				if idleNow {
					enteredIdle = true
				}
			}
			messages = append(messages, core.Message{Role: "user", Content: results})
			if enteredIdle {
				break
			}
		}

		_ = team.SetStatus(name, "idle")
		resume := false
		deadline := time.Now().Add(idleTimeout)
		for time.Now().Before(deadline) {
			time.Sleep(pollInterval)
			inbox, _ := bus.ReadInbox(name)
			if len(inbox) > 0 {
				for _, msg := range inbox {
					if msgType, _ := msg["type"].(string); msgType == "shutdown_request" {
						_ = team.SetStatus(name, "shutdown")
						return
					}
					messages = append(messages, core.Message{Role: "user", Content: toJSON(msg)})
				}
				resume = true
				break
			}

			unclaimed, err := tasks.ScanUnclaimed()
			if err != nil || len(unclaimed) == 0 {
				continue
			}
			task := unclaimed[0]
			if _, err := tasks.Claim(task.ID, name); err != nil {
				continue
			}
			if len(messages) <= 3 {
				messages = append([]core.Message{
					{Role: "user", Content: fmt.Sprintf("<identity>You are '%s', role: %s, team: %s. Continue your work.</identity>", name, role, teamName)},
					{Role: "assistant", Content: "Continuing."},
				}, messages...)
			}
			taskPrompt := fmt.Sprintf("<auto-claimed>Task #%d: %s\n%s</auto-claimed>", task.ID, task.Subject, task.Description)
			messages = append(messages, core.Message{Role: "user", Content: taskPrompt})
			messages = append(messages, core.Message{Role: "assistant", Content: fmt.Sprintf("Claimed task #%d. Working on it.", task.ID)})
			resume = true
			break
		}
		if !resume {
			_ = team.SetStatus(name, "shutdown")
			return
		}
	}
}

func teammateDispatch(sender string, block core.ContentBlock, fileTools *core.FileTools, tasks *core.TaskManager, bus *core.MessageBus) (string, bool) {
	switch block.Name {
	case "send_message":
		to, _ := core.MustString(block.Input, "to")
		content, _ := core.MustString(block.Input, "content")
		msgType := core.OptionalString(block.Input, "msg_type", "message")
		return bus.Send(sender, to, content, msgType, nil), false
	case "read_inbox":
		inbox, _ := bus.ReadInbox(sender)
		return toJSON(inbox), false
	case "shutdown_response":
		requestID, _ := core.MustString(block.Input, "request_id")
		approve := core.OptionalBool(block.Input, "approve", false)
		reason := core.OptionalString(block.Input, "reason", "")
		trackerMu.Lock()
		req, ok := shutdownRequests[requestID]
		if ok {
			req.Status = ternary(approve, "approved", "rejected")
			shutdownRequests[requestID] = req
		}
		trackerMu.Unlock()
		_ = bus.Send(sender, "lead", reason, "shutdown_response", map[string]interface{}{
			"request_id": requestID,
			"approve":    approve,
		})
		return fmt.Sprintf("Shutdown %s", ternary(approve, "approved", "rejected")), approve
	case "plan_approval":
		planText := core.OptionalString(block.Input, "plan", "")
		reqID := nextRequestID()
		trackerMu.Lock()
		planRequests[reqID] = planTracker{
			From:   sender,
			Plan:   planText,
			Status: "pending",
		}
		trackerMu.Unlock()
		_ = bus.Send(sender, "lead", planText, "plan_approval_response", map[string]interface{}{
			"request_id": reqID,
			"plan":       planText,
		})
		return fmt.Sprintf("Plan submitted (request_id=%s). Waiting for approval.", reqID), false
	case "idle":
		return "Entering idle phase. Will poll for new tasks.", true
	case "claim_task":
		taskID, err := core.MustInt(block.Input, "task_id")
		if err != nil {
			return "Error: " + err.Error(), false
		}
		out, err := tasks.Claim(taskID, sender)
		if err != nil {
			return "Error: " + err.Error(), false
		}
		return out, false
	default:
		return core.RunBaseTool(fileTools, block), false
	}
}

func nextRequestID() string {
	return fmt.Sprintf("%08x", uint32(time.Now().UnixNano()))
}

func ternary(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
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

func containsShutdownRequest(inbox []map[string]interface{}) bool {
	for _, msg := range inbox {
		if msgType, _ := msg["type"].(string); strings.TrimSpace(msgType) == "shutdown_request" {
			return true
		}
	}
	return false
}
