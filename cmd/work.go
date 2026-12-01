package cmd

import (
    "fmt"
	"strings"

    "github.com/spf13/cobra"
)

var workCmd = &cobra.Command{
    Use:   "work [task]",
    Short: "Execute a task",
    Args:  cobra.MinimumNArgs(1),

    RunE: func(cmd *cobra.Command, args []string) error {
        task := strings.Join(args, " ")

        fmt.Println("Working Task:\n", task)
        // Execute task using agent runtime

        return nil
    },
}

func init() {
    rootCmd.AddCommand(workCmd)
}