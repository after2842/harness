package ports

import (
	"context"
	"harness/core/domain"
)

type Provider interface {
	Generate (ctx context.Context, req domain.Request) (domain.Response, error)
}