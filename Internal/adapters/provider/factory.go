package provider //Simple Factory Pattern

import (
    "fmt"

    "harness/core/ports"
    "harness/internal/provider/openai"
    "harness/internal/provider/anthropic"
)

func New(proName string, apiKey string, model apiKey) (ports.Provider, error) {

	switch proName {

		case "openai":
			return openai.New(apiKey, model), nil

		case "anthropic":
			return nil, mt.Errorf("Anthropic is not registered provider %s", proName)

		default:
			return nil, fmt.Errorf("Unknown provider %s", proName)
			
	}
}