package ports

import (
	"context"

	"harness/core/domain"
)

type Tool interface {
	ToolDefinitions() ([]domain.ToolDefinition)
	Execute(ctx context.Context, domain.ToolCall) (domain.ToolResult, error)
}