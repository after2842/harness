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
	Short: "This is the chat with LLM.",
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

		// user ask to agent's final ans
		for {
			fmt.Print("You: ")

			if !scanner.Scan() {
				break
			}

			prompt := scanner.Text()

			if prompt == "/exit" {
				break
			}

			_, err := agent.Run(cmd.Context(), 
			session, 
			prompt, 
			func(msg domain.Message){
				switch msg.Type{
				case domain.TypeMessage:
					fmt.Println("[AI]: ", msg.Content)
				case domain.TypeReasoning:
					if msg.Reasoning != nil {
						fmt.Println("[AI] Reasoning: ", msg.Reasoning.Summary)
					} else {
						fmt.Println("[AI]: Reasoning is nil", )
					}
					
				case domain.TypeToolCall:
					if msg.ToolCall != nil {
						fmt.Println("[AI] Tool Call: ", msg.ToolCall.Name)
					}else{
						fmt.Println("[AI]: ToolCall is nil", )
					}
					
				case domain.TypeToolResult:
					if msg.ToolResult != nil {
						fmt.Println("[AI] ToolResult : ", msg.ToolResult.Content)
					} else {
						fmt.Println("[AI]: ToolResult is nil", )
					}
					
				} 
			},
		)

			if err != nil {
				return err
			}

		
		}

		return scanner.Err()
	},
}

func init() {
	rootCmd.AddCommand(chatCmd)
}
