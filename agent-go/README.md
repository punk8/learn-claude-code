# agent-go

`agent-go` 是 `learn-claude-code/agents` 的 Go 教学版示例目录，按“逐步增强 agent 能力”的方式组织。

## 目录结构

- `s01_agent_loop`: 最小 agent 循环（LLM -> tool_use -> tool_result）
- `s02_tool_use`: 工具分发（bash/read/write/edit）
- `s03_todo_write`: TodoWrite（让模型维护任务状态）
- `s04_subagent`: Subagent（子上下文隔离）
- `s05_skill_loading`: 按需加载技能（双层注入）
- `s06_context_compact`: 上下文压缩（micro + auto + manual）
- `s07_task_system`: 持久化任务板（.tasks）
- `s08_background_tasks`: 后台任务与通知注入
- `s09_agent_teams`: 团队与 inbox 协作
- `s10_team_protocols`: shutdown + plan approval 协议
- `s11_autonomous_agents`: idle 轮询与自动认领任务
- `s12_worktree_task_isolation`: 任务与 git worktree 隔离
- `internal/core`: 公共库（Anthropic API、工具实现、Todo/Task/Team/Worktree 等）

## 环境变量

与 Python 版本保持一致，优先从仓库根目录 `.env` 读取：

- `MODEL_ID` (必填)
- `ANTHROPIC_API_KEY` (推荐) 或 `ANTHROPIC_AUTH_TOKEN`
- `ANTHROPIC_BASE_URL` (可选，默认 `https://api.anthropic.com`)

## 运行方式

在 `agent-go` 目录执行：

```bash
go run ./s01_agent_loop
go run ./s02_tool_use
go run ./s03_todo_write
go run ./s04_subagent
go run ./s05_skill_loading
go run ./s06_context_compact
go run ./s07_task_system
go run ./s08_background_tasks
go run ./s09_agent_teams
go run ./s10_team_protocols
go run ./s11_autonomous_agents
go run ./s12_worktree_task_isolation
```

退出命令：输入空行、`q` 或 `exit`。

## 说明

- 示例默认工作目录是你启动命令时所在目录。
- `bash` 工具包含基础危险命令拦截（如 `rm -rf /`、`sudo`）。
- `s04_subagent` 的子 agent 共享文件系统，但不共享对话历史。
