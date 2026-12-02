package ports

import (
	"context"

	"harness/core/domain"
)

type ToolExecutor interface {
	Execute(ctx context.Context, domain.ToolCall) (domain.ToolResult, error)
}