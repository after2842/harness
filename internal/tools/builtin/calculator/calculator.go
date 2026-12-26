package calculator

import (
	"context"
	"errors"
	"encoding/json"
	"fmt"
	"strconv"

	"harness/core/domain"
	"harness/core/ports"
)

type Calculator struct{}

func NewCalculator() *Calculator {
	return &Calculator{}
}

var _ ports.Tool = Calculator{} // is Calculator{} IS ports.Tools?

func (Calculator) ToolDefinitions() []domain.ToolDefinition {
	return []domain.ToolDefinition{{
		Name:        "calculator",
		Description: "Add two numbers and return the sum. Use this instead of doing arithmetic yourself.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"a": {"type": "number", "description": "first number"},
				"b": {"type": "number", "description": "second number"}
			},
			"required": ["a", "b"],
			"additionalProperties": false
		}`),
	}}
}

func (Calculator) Execute(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error) {
	var args struct {
		A *float64 `json:"a"`
		B *float64 `json:"b"`
	}

	if err := json.Unmarshal(call.Arguments, &args); err != nil {
		return domain.ToolResult{}, fmt.Errorf("invalid arguments: %w", err)
	}

	if args.A == nil || args.B == nil {
		return domain.ToolResult{}, errors.New("both a and b are required")
	}

	return domain.ToolResult{
		CallID:  call.ID,
		Content: strconv.FormatFloat(*args.A+*args.B, 'f', -1, 64),
	}, nil
}
