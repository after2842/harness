package runtime

import (
	"fmt"
	"context"

	"harness/core/ports"
)

type Runtime struct {
	provider ports.Provider
}

func New(provider ports.Provider) (*Runtime) {
	return &Runtime{provider: provider,}
}

func (r *Runtime) Run(ctx context.Context, prompt string) (string, err){
	ans, err := r.provider.Generate(ctx, prompt)
	return ans, err
}