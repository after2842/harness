package runtime

import (
	"context"
	"fmt"
	"time"

	"harness/config"
	"harness/core/domain"
	"harness/core/ports"
	"harness/internal/memory"
	"harness/internal/prompt"
)

type Runtime struct {
	provider  ports.Provider
	tool      ports.Tool
	maxLoop   int
	paths     config.Paths
	memory    *memory.Store
	summaries map[domain.ToolCaller]memory.Summary
}

func New(provider ports.Provider, tool ports.Tool, paths config.Paths) *Runtime {
	return &Runtime{
		provider:  provider,
		tool:      tool,
		maxLoop:   10,
		paths:     paths,
		memory:    memory.NewStore(paths),
		summaries: make(map[domain.ToolCaller]memory.Summary),
	}
}

func (r *Runtime) Run(
	ctx context.Context,
	session *domain.Session,
	agent domain.Agent,
	userInput string,
	onMessage func(domain.Message),
) (domain.Response, error) {
	if !session.HasAgent(agent.ID) {
		return domain.Response{}, fmt.Errorf("agent %q is not in this session", agent.ID)
	}
	caller := domain.ToolCaller{SessionID: session.ID, AgentID: agent.ID, IsSubAgent: !agent.IsMain}
	tools := r.tool.ToolDefinitions()
	messages, err := r.buildContext(caller, tools)
	if err != nil {
		return domain.Response{}, err
	}

	session.AppendSession([]domain.Message{{
		Type: domain.TypeMessage, Role: domain.RoleUser, Content: userInput, CreatedAt: time.Now(),
	}})
	input := prompt.Input{
		Instructions:    agent.Instruction,
		ContextMessages: messages,
		Tools:           tools,
	}

	// Agentic loop. Feed the provider complete call/result pairs from this agent.
	for i := 0; i < r.maxLoop; i++ {
		input.History = session.HistoryFor(agent.ID)
		res, err := r.provider.Generate(ctx, input.Build())
		if err != nil {
			return domain.Response{}, err
		}

		var calls []domain.ToolCall
		for j := range res.Messages {
			msg := &res.Messages[j]
			msg.AgentID = agent.ID
			if msg.Type == domain.TypeToolCall && msg.ToolCall != nil {
				calls = append(calls, *msg.ToolCall)
			}
		}
		session.AppendSession(res.Messages)
		if onMessage != nil {
			for _, msg := range res.Messages {
				onMessage(msg)
			}
		}
		if len(calls) == 0 {
			return res, nil
		}

		for _, call := range calls {
			// Identity is supplied by the runner. Never trust model arguments here.
			call.Caller = &caller
			result, err := r.tool.Execute(ctx, call)
			if err != nil {
				result = domain.ToolResult{CallID: call.ID, Content: err.Error(), IsError: true}
			}
			msg := domain.Message{
				Type:       domain.TypeToolResult,
				Role:       domain.RoleTool,
				AgentID:    agent.ID,
				ToolResult: &result,
				CreatedAt:  time.Now(),
			}
			session.AppendSession([]domain.Message{msg})
			if onMessage != nil {
				onMessage(msg)
			}
		}
	}
	return domain.Response{}, fmt.Errorf("tool loop exceeded %d iterations", r.maxLoop)
}
