package config

import (
	"fmt"
	"os"
)

func GetAPIKey(provider string) (string, error) {

	var envName string

	switch provider {
	case "openai":
		envName = "OPENAI_API_KEY"
	case "anthropic":
		envName = "ANTHROPIC_API_KEY"
	default:
		return "", fmt.Errorf("unknown provider %s", provider)
	}

	key := os.Getenv(envName)

	if key == "" {
		return "", fmt.Errorf("%s is not set", envName)
	}

	return key, nil
}
