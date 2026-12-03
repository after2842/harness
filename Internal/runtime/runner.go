package runtime

import (
	"context"
	"fmt"

	"harness/core/domain"
	"harness/core/ports"
)

type Runtime struct {
	provider ports.Provider //provider is whoever can `generate` LLM infer
	tool     ports.Tool     // Too is whoever can `execute` and can name `definition` of tool
	maxLoop  int
}

func New(provider ports.Provider, tool ports.Tool) *Runtime {
	return &Runtime{
		provider: provider,
		tool:     tool,
		maxLoop:  10,
	}
}

func (r *Runtime) Run(ctx context.Context, session *domain.Session, prompt string) (domain.Response, error) {

	session.AppendSession(domain.Message{
		Role:    "user",
		Content: prompt,
	})

	// Agentic loop
	for i := 0; i < r.maxLoop; i++ {
		req := domain.Request{
			Messages: session.Messages,
			ToolDefinitions: r.tool.ToolDefinitions(),
		}

		res, err := r.provider.Generate(ctx, req)

		if err != nil {
			return domain.Response{}, err
		}

		session.AppendSession(res.Message)

		if len(res.Message.ToolCalls) == 0 {
			return res, nil
		}

		for _, call := range res.Message.ToolCalls {
			toolRes, err := r.tool.Execute(ctx, call)
			if err != nil {
				toolRes = domain.ToolResult{
					CallID:  call.ID,
					Content: err.Error(),
					IsError: true,
				}
			}
			session.AppendSession(domain.Message{
				Role:       domain.RoleTool,
				ToolResult: &toolRes,
			})
		}
	}

	return domain.Response{}, fmt.Errorf("tool loop exceeded %d iterations", r.maxLoop)
}
