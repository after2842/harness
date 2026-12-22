package runtime

import (
	"context"
	"fmt"

	"harness/core/domain"
	"harness/core/ports"
	"harness/internal/prompt"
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

func (r *Runtime) Run(ctx context.Context, 
	session *domain.Session, 
	userInput string,
	onMessage func(msg domain.Message),
	) (domain.Response, error) {

	session.AppendSession([]domain.Message{domain.Message{
		Type: 		domain.TypeMessage,
		Role:		domain.RoleUser,
		Content: 	userInput,
	},
	})

	input := prompt.Input{
        Instructions: session.MainAgent.Instruction,
		ContextMessages: []domain.Message{}, //empty for now 
        Tools:        r.tool.ToolDefinitions(),

    }

	// Agentic loop
	for i := 0; i < r.maxLoop; i++ {

		// update history []Message from sessions generated so far
		input.History = session.Messages
		req := input.Build()	//
		
		// provider(client) logic 
		res, err := r.provider.Generate(ctx, req)

		if err != nil {
			return domain.Response{}, err
		}

		session.AppendSession(res.Messages)	// append whatever LLM generated


		// Among LLM generated Messages, send thinking+toolcall type to cmd as callback
		// and collect Toolcalls
		var toolCalls []domain.ToolCall

		for _, msg := range res.Messages {
			onMessage(msg)	// chat.go knows how the function execution looks like, and runtime is the oen who actually execute
	
			if msg.Type == domain.TypeToolCall && msg.ToolCall != nil {
				toolCalls = append(toolCalls, *msg.ToolCall)
			}
		}
	
		if len(toolCalls) == 0 {
			return domain.Response{}, nil		// needs to output final answer, but leave it as empty cause onMessage() will deliver that too for now
		}


		for _, call := range toolCalls {
			if call.Caller == nil{
				return domain.Response{}, fmt.Errorf("No Session ID and Agent ID")
			}

			call.Caller.SessionID = session.ID
			call.Caller.AgentID = session.ID

			toolRes, err := r.tool.Execute(ctx, call)
			onMessage(domain.Message{
				Type: domain.TypeToolResult,
				Role: domain.RoleTool,
				ToolResult: &toolRes,
			})

			if err != nil {
				toolRes = domain.ToolResult{
					CallID:  call.ID,
					Content: err.Error(),
					IsError: true,
				}
			}
			session.AppendSession([]domain.Message{
				{
				Type:		domain.TypeToolResult,
				Role:       domain.RoleTool,
				ToolResult:	&toolRes,
				},
			})
		}
	}

	return domain.Response{}, fmt.Errorf("tool loop exceeded %d iterations", r.maxLoop)
}
