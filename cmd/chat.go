package cmd

import (
	"bufio"
	"fmt"
	"os"

	"harness/config"
	"harness/core/domain"
	clientFactory "harness/internal/adapters/provider"
	"harness/internal/runtime"
	"harness/internal/tools"
	"harness/internal/tools/builtin"

	"github.com/spf13/cobra"
)

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "This is a one turn chat.",
	RunE: func(cmd *cobra.Command, args []string) error {

		apiKey, err := config.GetAPIKey(provider)

		if err != nil {
			return err
		}

		// factory builds the client
		client, err := clientFactory.New(provider, apiKey, model)
		if err != nil {
			return err
		}


		
		toolRegistry := tools.NewRegistry()
		toolRegistry.RegisterTool(&builtin.Calculator{})

		// runner contains an application logic of this app.
		// initialize runtime
		agent := runtime.New(client, toolRegistry)

		scanner := bufio.NewScanner(os.Stdin)

		session := domain.NewSession("sess1")

		for {
			fmt.Print("You: ")

			if !scanner.Scan() {
				break
			}

			prompt := scanner.Text()

			if prompt == "/exit" {
				break
			}

			res, err := agent.Run(cmd.Context(), session, prompt)

			if err != nil {
				return err
			}

			fmt.Println("Agent:", res.Message.Content)
		}

		return scanner.Err()
	},
}

func init() {
	rootCmd.AddCommand(chatCmd)
}
