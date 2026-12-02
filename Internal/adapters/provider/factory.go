package provider //Simple Factory Pattern

import (
    "fmt"

    "harness/core/ports"
    "harness/internal/adapters/provider/openai"
    // "harness/internal/adapters/provider/anthropic"
)

func New(proName string, apiKey string, model string) (ports.Provider, error) {

	switch proName {

		case "openai":
			return openai.New(apiKey, model), nil

		case "anthropic":
			return nil, fmt.Errorf("Anthropic is not registered provider %s", proName)

		default:
			return nil, fmt.Errorf("Unknown provider %s", proName)

	}
}