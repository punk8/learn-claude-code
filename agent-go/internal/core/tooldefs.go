package core

func BashTool() ToolDefinition {
	return ToolDefinition{
		Name:        "bash",
		Description: "Run a shell command.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"command": map[string]interface{}{"type": "string"},
			},
			"required": []string{"command"},
		},
	}
}

func ReadFileTool() ToolDefinition {
	return ToolDefinition{
		Name:        "read_file",
		Description: "Read file contents.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path":  map[string]interface{}{"type": "string"},
				"limit": map[string]interface{}{"type": "integer"},
			},
			"required": []string{"path"},
		},
	}
}

func WriteFileTool() ToolDefinition {
	return ToolDefinition{
		Name:        "write_file",
		Description: "Write content to file.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path":    map[string]interface{}{"type": "string"},
				"content": map[string]interface{}{"type": "string"},
			},
			"required": []string{"path", "content"},
		},
	}
}

func EditFileTool() ToolDefinition {
	return ToolDefinition{
		Name:        "edit_file",
		Description: "Replace exact text in file.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path":     map[string]interface{}{"type": "string"},
				"old_text": map[string]interface{}{"type": "string"},
				"new_text": map[string]interface{}{"type": "string"},
			},
			"required": []string{"path", "old_text", "new_text"},
		},
	}
}

func TodoTool() ToolDefinition {
	return ToolDefinition{
		Name:        "todo",
		Description: "Update task list. Track progress on multi-step tasks.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"items": map[string]interface{}{
					"type": "array",
					"items": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"id":   map[string]interface{}{"type": "string"},
							"text": map[string]interface{}{"type": "string"},
							"status": map[string]interface{}{
								"type": "string",
								"enum": []string{"pending", "in_progress", "completed"},
							},
						},
						"required": []string{"id", "text", "status"},
					},
				},
			},
			"required": []string{"items"},
		},
	}
}

func TaskTool() ToolDefinition {
	return ToolDefinition{
		Name:        "task",
		Description: "Spawn a subagent with fresh context. It shares the filesystem but not conversation history.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"prompt": map[string]interface{}{"type": "string"},
				"description": map[string]interface{}{
					"type":        "string",
					"description": "Short description of the task",
				},
			},
			"required": []string{"prompt"},
		},
	}
}

func LoadSkillTool() ToolDefinition {
	return ToolDefinition{
		Name:        "load_skill",
		Description: "Load specialized knowledge by name.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"type":        "string",
					"description": "Skill name to load",
				},
			},
			"required": []string{"name"},
		},
	}
}

func CompactTool() ToolDefinition {
	return ToolDefinition{
		Name:        "compact",
		Description: "Trigger manual conversation compression.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"focus": map[string]interface{}{
					"type":        "string",
					"description": "What to preserve in the summary",
				},
			},
		},
	}
}

func TaskCreateTool() ToolDefinition {
	return ToolDefinition{
		Name:        "task_create",
		Description: "Create a new task.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"subject":     map[string]interface{}{"type": "string"},
				"description": map[string]interface{}{"type": "string"},
			},
			"required": []string{"subject"},
		},
	}
}

func TaskUpdateTool() ToolDefinition {
	return ToolDefinition{
		Name:        "task_update",
		Description: "Update a task's status or dependencies.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"task_id": map[string]interface{}{"type": "integer"},
				"status": map[string]interface{}{
					"type": "string",
					"enum": []string{"pending", "in_progress", "completed"},
				},
				"addBlockedBy": map[string]interface{}{
					"type":  "array",
					"items": map[string]interface{}{"type": "integer"},
				},
				"removeBlockedBy": map[string]interface{}{
					"type":  "array",
					"items": map[string]interface{}{"type": "integer"},
				},
				"owner": map[string]interface{}{"type": "string"},
			},
			"required": []string{"task_id"},
		},
	}
}

func TaskListTool() ToolDefinition {
	return ToolDefinition{
		Name:        "task_list",
		Description: "List all tasks with status summary.",
		InputSchema: map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		},
	}
}

func TaskGetTool() ToolDefinition {
	return ToolDefinition{
		Name:        "task_get",
		Description: "Get full details of a task by ID.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"task_id": map[string]interface{}{"type": "integer"},
			},
			"required": []string{"task_id"},
		},
	}
}

func BackgroundRunTool() ToolDefinition {
	return ToolDefinition{
		Name:        "background_run",
		Description: "Run command in background. Returns task_id immediately.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"command": map[string]interface{}{"type": "string"},
			},
			"required": []string{"command"},
		},
	}
}

func CheckBackgroundTool() ToolDefinition {
	return ToolDefinition{
		Name:        "check_background",
		Description: "Check background task status. Omit task_id to list all.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"task_id": map[string]interface{}{"type": "string"},
			},
		},
	}
}

func SpawnTeammateTool() ToolDefinition {
	return ToolDefinition{
		Name:        "spawn_teammate",
		Description: "Spawn a persistent teammate that runs in its own thread.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name":   map[string]interface{}{"type": "string"},
				"role":   map[string]interface{}{"type": "string"},
				"prompt": map[string]interface{}{"type": "string"},
			},
			"required": []string{"name", "role", "prompt"},
		},
	}
}

func ListTeammatesTool() ToolDefinition {
	return ToolDefinition{
		Name:        "list_teammates",
		Description: "List all teammates with name, role, status.",
		InputSchema: map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		},
	}
}

func SendMessageTool() ToolDefinition {
	return ToolDefinition{
		Name:        "send_message",
		Description: "Send a message to a teammate.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"to":      map[string]interface{}{"type": "string"},
				"content": map[string]interface{}{"type": "string"},
				"msg_type": map[string]interface{}{
					"type": "string",
					"enum": []string{"message", "broadcast", "shutdown_request", "shutdown_response", "plan_approval_response"},
				},
			},
			"required": []string{"to", "content"},
		},
	}
}

func ReadInboxTool() ToolDefinition {
	return ToolDefinition{
		Name:        "read_inbox",
		Description: "Read and drain your inbox.",
		InputSchema: map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		},
	}
}

func BroadcastTool() ToolDefinition {
	return ToolDefinition{
		Name:        "broadcast",
		Description: "Send a message to all teammates.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"content": map[string]interface{}{"type": "string"},
			},
			"required": []string{"content"},
		},
	}
}

func ShutdownRequestTool() ToolDefinition {
	return ToolDefinition{
		Name:        "shutdown_request",
		Description: "Request a teammate to shut down gracefully. Returns a request_id for tracking.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"teammate": map[string]interface{}{"type": "string"},
			},
			"required": []string{"teammate"},
		},
	}
}

func ShutdownResponseTool() ToolDefinition {
	return ToolDefinition{
		Name:        "shutdown_response",
		Description: "Respond to a shutdown request or check request status.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"request_id": map[string]interface{}{"type": "string"},
				"approve":    map[string]interface{}{"type": "boolean"},
				"reason":     map[string]interface{}{"type": "string"},
			},
		},
	}
}

func PlanApprovalTool() ToolDefinition {
	return ToolDefinition{
		Name:        "plan_approval",
		Description: "Submit a plan for lead approval or review a teammate plan.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"plan":       map[string]interface{}{"type": "string"},
				"request_id": map[string]interface{}{"type": "string"},
				"approve":    map[string]interface{}{"type": "boolean"},
				"feedback":   map[string]interface{}{"type": "string"},
			},
		},
	}
}

func IdleTool() ToolDefinition {
	return ToolDefinition{
		Name:        "idle",
		Description: "Enter idle state.",
		InputSchema: map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		},
	}
}

func ClaimTaskTool() ToolDefinition {
	return ToolDefinition{
		Name:        "claim_task",
		Description: "Claim a task from the board by ID.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"task_id": map[string]interface{}{"type": "integer"},
			},
			"required": []string{"task_id"},
		},
	}
}

func TaskBindWorktreeTool() ToolDefinition {
	return ToolDefinition{
		Name:        "task_bind_worktree",
		Description: "Bind a task to a worktree name.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"task_id":  map[string]interface{}{"type": "integer"},
				"worktree": map[string]interface{}{"type": "string"},
				"owner":    map[string]interface{}{"type": "string"},
			},
			"required": []string{"task_id", "worktree"},
		},
	}
}

func WorktreeCreateTool() ToolDefinition {
	return ToolDefinition{
		Name:        "worktree_create",
		Description: "Create a git worktree and optionally bind it to a task.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name":     map[string]interface{}{"type": "string"},
				"task_id":  map[string]interface{}{"type": "integer"},
				"base_ref": map[string]interface{}{"type": "string"},
			},
			"required": []string{"name"},
		},
	}
}

func WorktreeListTool() ToolDefinition {
	return ToolDefinition{
		Name:        "worktree_list",
		Description: "List worktrees tracked in .worktrees/index.json.",
		InputSchema: map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		},
	}
}

func WorktreeStatusTool() ToolDefinition {
	return ToolDefinition{
		Name:        "worktree_status",
		Description: "Show git status for one worktree.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{"type": "string"},
			},
			"required": []string{"name"},
		},
	}
}

func WorktreeRunTool() ToolDefinition {
	return ToolDefinition{
		Name:        "worktree_run",
		Description: "Run a shell command in a named worktree directory.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name":    map[string]interface{}{"type": "string"},
				"command": map[string]interface{}{"type": "string"},
			},
			"required": []string{"name", "command"},
		},
	}
}

func WorktreeKeepTool() ToolDefinition {
	return ToolDefinition{
		Name:        "worktree_keep",
		Description: "Mark a worktree as kept in lifecycle state.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{"type": "string"},
			},
			"required": []string{"name"},
		},
	}
}

func WorktreeRemoveTool() ToolDefinition {
	return ToolDefinition{
		Name:        "worktree_remove",
		Description: "Remove a worktree and optionally mark its bound task completed.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name":          map[string]interface{}{"type": "string"},
				"force":         map[string]interface{}{"type": "boolean"},
				"complete_task": map[string]interface{}{"type": "boolean"},
			},
			"required": []string{"name"},
		},
	}
}

func WorktreeEventsTool() ToolDefinition {
	return ToolDefinition{
		Name:        "worktree_events",
		Description: "List recent worktree/task lifecycle events.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"limit": map[string]interface{}{"type": "integer"},
			},
		},
	}
}
