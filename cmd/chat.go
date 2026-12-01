package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var chatCmd = &cobra.Command{
    Use: "chat",
	Short: "Chat starts from here.",
    RunE: func(cmd *cobra.Command, args []string) error {
       fmt.Println("chat is starting now...")
	   fmt.Println("provider: ", provider)
	   fmt.Println("model: ", model)
		return nil
    },
}

func init() {
    rootCmd.AddCommand(chatCmd)
}