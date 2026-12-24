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
	"github.com/google/uuid"
	"github.com/charmbracelet/huh"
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


		// build tool registry
		toolRegistry := tools.NewRegistry()

		toolRegistry.RegisterTool(builtin.NewCalculator())

		paths, err := srt.NewPaths()
		if err != nil {
			return err
		}
		toolRegistry.RegisterTool(builtin.NewShellTool(paths))

		// runner contains an application logic of this app.
		// initialize runtime
		agent := runtime.New(client, toolRegistry)

		scanner := bufio.NewScanner(os.Stdin)

		var session *domain.Session
		sessionMap := make(map[string]*domain.Session)
		sessionsList := []string{"New Chat"}
		showSessionList := true
		

		// user ask to agent's final ans
		for {
				var sessionID string
				
				if showSessionList {
					err := huh.NewSelect[string]().
					Title("Session List. Select to Resume or Start the chat.").
					Options(
						(huh.NewOptions(sessionsList...))...
					).
					Value(&sessionID).
					Run()

					if err != nil{
						return err
					}				
					
					if sessionID == "New Chat"{
						agent := domain.NewAgent(uuid.NewString(), "Default Agent")
						session = domain.NewSession(uuid.NewString(), []domain.Agent{agent})

						sessionsList = append(sessionsList, session.ID)

						sessionMap[session.ID] = session
					} else {
						session = sessionMap[sessionID]
					}
					showSessionList = false
				}

				fmt.Print(">> ")
				if !scanner.Scan() {
					return scanner.Err()
				}
				userInput := scanner.Text()
				
				switch userInput {
				case "/exit":
					return nil
				case "/list":
					showSessionList = true
					continue
				}

				_, err = agent.Run(cmd.Context(), 
				session, 
				userInput, 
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
							fmt.Printf("[AI] Tool Call Input: %s", msg.ToolCall.Arguments)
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
