package cmd

import (
	"fmt"
	"bufio"
	"os"

	"harness/internal/runtime"
	clientFactory "harness/internal/adapters/provider"
	"harness/core/domain"
	"harness/config"

	"github.com/spf13/cobra"
)

var chatCmd = &cobra.Command{
    Use: "chat",
	Short: "This is a one turn chat.",
	RunE: func(cmd *cobra.Command, args []string) error {

		apiKey, err := config.GetAPIKey(provider)

		if err != nil {
			return err
		}

		// factory builds the client
		client, err := clientFactory.New(provider, apiKey, model)

		
		// runner contains an application logic of this app.
		// initialize runtime
		agent := runtime.New(client) 

		scanner := bufio.NewScanner(os.Stdin)

		req := domain.Request{
			Messages: []domain.Message{},
		}
	
		for {
			fmt.Print("You: ")
	
			if !scanner.Scan() {
				break
			}
	
			prompt := scanner.Text()
	
			if prompt == "/exit" {
				break
			}

			req.Messages = append(req.Messages, domain.Message{
					Role: "user", 
					Content: prompt,
				},
			)
	
			res, err := agent.Run(cmd.Context(), req)
			if err != nil {
				return err
			}

			req.Messages = append(req.Messages, res.Message)

			fmt.Println("Agent:", res.Message.Content)
		}
	
		return scanner.Err()
	},
}

func init() {
    rootCmd.AddCommand(chatCmd)
}