package runtime

import (
	"context"

	"harness/core/ports"
	"harness/core/domain"

)

type Runtime struct {
	provider ports.Provider	//provider is whoever can `generate` LLM infer
	toolExecutor port.ToolExecutor // ToolExecutor is whoever can `execute` tool
	maxLoop int
}

func New(provider ports.Provider, toolExecutor ports.ToolExecutor) (*Runtime) {
	return &Runtime{
		provider: provider,
		toolExecutor: toolExecutor,
		maxLoop: 10,
	}
}

func (r *Runtime) Run(ctx context.Context, session domain.Session, prompt string) (domain.Response, error){
	
	session.Append(domain.Message{
		Role: "user", 
		Content: prompt,
	})

	for i := 0; i < r.maxLoop; i++ {
		req := domain.Request{Messages: session.Messages}

		res, err := r.provider.Generate(ctx, req)

		if err != nil {
			return domain.Response{}, err
		}

		session.AppendSession(res.Message)

		if len(res.Message.ToolCalls) == 0 {
			return res, nil		
		}

	

		for _, call := range res.ToolCalls{
			toolRes, err := r.toolExecutor.Execute(ctx, call)
			if err {
				toolRes = domain.ToolResult{
					CallID: call.ID, 
					Content: err.Error(), 
					IsError: true,
				}
			}
			session.AppendSession(domain.Message{
				Role: domain.RoleTool, 
				ToolResult: &toolRes,
			})
		}
	}

	return domain.Response{}, fmt.Errorf("tool loop exceeded %d iterations", r.maxLoop)
}