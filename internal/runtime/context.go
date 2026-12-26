package runtime

import (
	"slices"

	"harness/core/domain"
	"harness/internal/prompt"
)

// The CLI runs one turn at a time. Snapshot memory once for each
// (session, agent) and keep it out of the durable conversation history.
func (r *Runtime) buildContext(caller domain.ToolCaller, tools []domain.ToolDefinition) ([]domain.Message, error) {
	var messages []domain.Message
	personalID := ""
	if !caller.IsSubAgent {
		personalID = caller.AgentID
	}

	summary, loaded := r.summaries[caller]
	if !loaded {
		if err := r.memory.EnsureSharedMemory(); err != nil {
			return nil, err
		}
		if personalID != "" {
			if err := r.memory.EnsureAgentMemory(personalID); err != nil {
				return nil, err
			}
		}
		var err error
		summary, err = r.memory.LoadSummary(personalID)
		if err != nil {
			return nil, err
		}
		r.summaries[caller] = summary
	}

	if hasTool(tools, "shell_create") {
		workspace := r.paths.AgentWorkspace(caller.SessionID, caller.AgentID)
		messages = append(messages, prompt.Environment(workspace))
		if hasTool(tools, "shell_write") && hasTool(tools, "shell_read") {
			personalDir := ""
			if personalID != "" {
				personalDir = r.paths.AgentMemoryDir(personalID)
			}
			messages = append(messages, prompt.MemoryPaths(r.paths.SharedMemoryDir(), personalDir))
		}
	}
	if summary.Shared != "" || summary.Agent != "" {
		messages = append(messages, prompt.MemorySummary(summary.Shared, summary.Agent))
	}
	return messages, nil
}

func (r *Runtime) ForgetContext(caller domain.ToolCaller) {
	delete(r.summaries, caller)
}

func hasTool(tools []domain.ToolDefinition, name string) bool {
	return slices.ContainsFunc(tools, func(tool domain.ToolDefinition) bool { return tool.Name == name })
}
