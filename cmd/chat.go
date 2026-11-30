package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var chatCmd = &cobra.Command{
    Use: "chat",
	Short: "Chat starts from here.",
    RunE: func(cmd *cobra.Command, args []string) error {
        _, err := fmt.Println("chat is starting now...")
		return err
    },
}

func init() {
    rootCmd.AddCommand(chatCmd)
}