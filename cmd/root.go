package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var provider string
var model string

var rootCmd = &cobra.Command{
    Use:   "harness",
    Short: "Memory-centric agent harness",
    RunE: func(cmd *cobra.Command, args []string) error {
        fmt.Println("provider:", provider)
        fmt.Println("model:", model)
        return nil
    },
}

func init() {
    rootCmd.PersistentFlags().StringVar(
        &provider, "provider", "openai", "LLM provider",
    )

    rootCmd.PersistentFlags().StringVar(
        &model, "model", "", "Model name",
    )    
}

func Main() error {
    return rootCmd.Execute()
}
    
