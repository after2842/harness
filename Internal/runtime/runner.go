package runtime

import (
	"context"

	"harness/core/ports"
	"harness/core/domain"

)

// Runtime is whoever can `Generate`
type Runtime struct {
	provider ports.Provider
}

func New(provider ports.Provider) (*Runtime) {
	return &Runtime{provider: provider,}
}

func (r *Runtime) Run(ctx context.Context, req domain.Request) (domain.Response, error){
	ans, err := r.provider.Generate(ctx, req)
	return ans, err
}