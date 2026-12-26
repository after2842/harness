package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"harness/config"
	"harness/core/domain"
	"harness/core/ports"
	clientFactory "harness/internal/adapters/provider"
	"harness/internal/memory"
	"harness/internal/runtime"
	"harness/internal/storage"
	"harness/internal/tools"
	"harness/internal/tools/builtin/calculator"
	"harness/internal/tools/builtin/shell"

	"github.com/charmbracelet/huh"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Chat with your saved agents.",
	RunE: func(cmd *cobra.Command, args []string) error {
		apiKey, err := config.GetAPIKey(provider)
		if err != nil {
			return err
		}
		client, err := clientFactory.New(provider, apiKey, model)
		if err != nil {
			return err
		}
		paths, err := config.NewPaths()
		if err != nil {
			return err
		}
		c := newChat(paths, client)
		defer c.shells.Close()
		if err := c.memory.EnsureSharedMemory(); err != nil {
			return err
		}

		sessionID, err := cmd.Flags().GetString("session")
		if err != nil {
			return err
		}
		scanner := bufio.NewScanner(os.Stdin)
		var session *domain.Session
		for {
			if session == nil {
				session, err = c.openSession(sessionID)
				if err != nil {
					return err
				}
				sessionID = ""
				fmt.Printf("\n%s [%s]   /help\n", session.Title, session.ID)
				c.showHistory(session)
			}

			if id := session.ActiveAgentID; id != "" {
				fmt.Printf("[%s] ", shortID(id))
			}
			fmt.Print(">> ")
			if !scanner.Scan() {
				return scanner.Err()
			}
			input := strings.TrimSpace(scanner.Text())
			switch input {
			case "":
				continue
			case "/exit":
				return nil
			case "/list":
				session = nil
				continue
			case "/new":
				session, err = c.newSession(session.ActiveAgentID)
				if err != nil {
					return err
				}
				fmt.Printf("New chat [%s]\n", session.ID)
				continue
			}
			if strings.HasPrefix(input, "/") {
				if err := c.command(session, input); err != nil {
					fmt.Fprintln(os.Stderr, err)
					continue
				}
				if err := c.sessions.Save(session); err != nil {
					return err
				}
				continue
			}

			agent, prompt, err := c.speaker(session, input)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}
			if len(session.Messages) == 0 && session.Title == "New Chat" {
				title, _, _ := strings.Cut(prompt, "\n")
				r := []rune(title)
				session.Title = string(r[:min(50, len(r))])
			}
			_, runErr := c.runner.Run(cmd.Context(), session, agent, prompt, func(msg domain.Message) {
				printMessage(agent.Name, msg)
			})
			if err := errors.Join(runErr, c.sessions.Save(session)); err != nil {
				return err
			}
		}
	},
}

func init() {
	chatCmd.Flags().String("session", "", "Open a session ID or 'new' to skip the picker")
	rootCmd.AddCommand(chatCmd)
}

type chat struct {
	agents   *storage.AgentStore
	sessions *storage.SessionStore
	memory   *memory.Store
	runner   *runtime.Runtime
	shells   *shell.ShellTool
}

func newChat(paths config.Paths, client ports.Provider) *chat {
	registry := tools.NewRegistry()
	registry.RegisterTool(calculator.NewCalculator())
	shells := shell.NewShellTool(paths)
	if _, err := exec.LookPath("srt"); err == nil {
		registry.RegisterTool(shells)
	} else {
		fmt.Fprintln(os.Stderr, "srt is missing from PATH. Bash and memory writes are disabled.")
	}
	return &chat{
		agents:   storage.NewAgentStore(paths),
		sessions: storage.NewSessionStore(paths),
		memory:   memory.NewStore(paths),
		runner:   runtime.New(client, registry, paths),
		shells:   shells,
	}
}

func (c *chat) openSession(id string) (*domain.Session, error) {
	if id == "" {
		sessions, err := c.sessions.List()
		if err != nil {
			return nil, err
		}
		options := []huh.Option[string]{huh.NewOption("New Chat", "new")}
		for _, s := range sessions {
			options = append(options, huh.NewOption(s.Title+" ["+shortID(s.ID)+"]", s.ID))
		}
		err = huh.NewSelect[string]().Title("Session List. Select to resume or start a chat.").
			Options(options...).Value(&id).Run()
		if err != nil {
			return nil, err
		}
	}
	if id == "new" {
		return c.newSession("")
	}
	return c.sessions.Load(id)
}

// Reuse the oldest saved main bot on launch. /new keeps the selected bot.
func (c *chat) newSession(agentID string) (*domain.Session, error) {
	if agentID == "" {
		agents, err := c.agents.List()
		if err != nil {
			return nil, err
		}
		for _, a := range agents {
			if a.IsMain {
				agentID = a.ID
				break
			}
		}
		if agentID == "" {
			a, err := c.createAgent("Default Agent", "")
			if err != nil {
				return nil, err
			}
			agentID = a.ID
		}
	}
	s := domain.NewSession(uuid.NewString(), []string{agentID}, "New Chat")
	return s, c.sessions.Save(s)
}

func (c *chat) showHistory(s *domain.Session) {
	names := map[string]string{}
	for _, m := range s.Messages {
		if m.Type != domain.TypeMessage {
			continue
		}
		if m.Role == domain.RoleUser {
			fmt.Println("[You]", m.Content)
		} else if m.Role == domain.RoleAssistant {
			if _, ok := names[m.AgentID]; !ok {
				names[m.AgentID] = shortID(m.AgentID)
				if a, err := c.agents.Load(m.AgentID); err == nil {
					names[m.AgentID] = a.Name
				}
			}
			printMessage(names[m.AgentID], m)
		}
	}
}

func printMessage(name string, msg domain.Message) {
	switch msg.Type {
	case domain.TypeMessage:
		fmt.Printf("[%s] %s\n", name, msg.Content)
	case domain.TypeReasoning:
		if msg.Reasoning != nil && msg.Reasoning.Summary != "" {
			fmt.Printf("[%s] Reasoning: %s\n", name, msg.Reasoning.Summary)
		}
	case domain.TypeToolCall:
		if call := msg.ToolCall; call != nil {
			fmt.Printf("[%s] Tool Call: %s %s\n", name, call.Name, call.Arguments)
		}
	case domain.TypeToolResult:
		if result := msg.ToolResult; result != nil {
			fmt.Printf("[%s] Tool Result: %s\n", name, result.Content)
		}
	}
}
