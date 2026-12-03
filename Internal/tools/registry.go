package tools

import(
	"context"
	"fmt"

	"harness/core/ports"
	"harness/core/domain"
)


type Registry struct{
	tools map[string]ports.Tool // ports.Tool is an interface has definitions() and execute()
	toolList []ports.Tool
}

func NewRegistry() (*Registry){
	return &Registry{
		tools: make(map[string]ports.Tool),
	}
}

func (r *Registry) RegisterTool(tool ports.Tool) {
	r.toolList = append(r.toolList, tool)
	for _, def := range tool.ToolDefinitions() {
		r.tools[def.Name] = tool
	}
}

func (r *Registry)Execute(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error){
	targetTool, ok := r.tools[call.Name]
	if !ok {
		return domain.ToolResult{}, fmt.Errorf("unknown tool %s", call.Name)
	}
	return targetTool.Execute(ctx, call)
}

func (r *Registry)ToolDefinitions()([]domain.ToolDefinition){
	var defList []domain.ToolDefinition
	for _, tool := range r.toolList {
		oneDef := tool.ToolDefinitions()
		defList = append(defList, oneDef...)
	}
	return defList
}