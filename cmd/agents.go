package cmd

import (
	"fmt"
	"strings"
	"time"

	"harness/core/domain"

	"github.com/google/uuid"
)

const help = `/agents                     List saved bots, members (+), and current speaker (*)
/create NAME | INSTRUCTION  Create, invite and select a bot (instruction optional)
/invite NAME                Invite a saved bot
/use NAME                   Select the default speaker in this session
@NAME message               Ask a member once without changing the default
/remove NAME                Remove a member and close its shells in this chat
/refresh                    Reload the selected bot's memory on its next turn
/title TITLE                Rename this chat
/new                        Start a new chat with the selected bot
/list                       Pick a chat or start one with the default bot
/exit                       Save and exit
Names and IDs work. Use the short ID for @mentions of names with spaces.`

func shortID(id string) string { return id[:min(len(id), 8)] }

func (c *chat) createAgent(name, instruction string) (domain.Agent, error) {
	agent := domain.NewAgent(uuid.NewString(), name, true)
	agent.Instruction = instruction
	if err := c.memory.EnsureAgentMemory(agent.ID); err != nil {
		return domain.Agent{}, err
	}
	return agent, c.agents.Save(agent)
}

func (c *chat) findAgent(query string) (domain.Agent, error) {
	bots, err := c.agents.List()
	if err != nil {
		return domain.Agent{}, err
	}
	var match domain.Agent
	for _, bot := range bots {
		if !bot.IsMain {
			continue
		}
		if bot.ID == query {
			return bot, nil
		}
		if shortID(bot.ID) == query || strings.EqualFold(bot.Name, query) {
			if match.ID != "" {
				return domain.Agent{}, fmt.Errorf("ambiguous name, use an agent ID")
			}
			match = bot
		}
	}
	if match.ID == "" {
		return match, fmt.Errorf("unknown agent %q, see /agents", query)
	}
	return match, nil
}

func (c *chat) speaker(s *domain.Session, input string) (domain.Agent, string, error) {
	if !strings.HasPrefix(input, "@") {
		if !s.HasAgent(s.ActiveAgentID) {
			return domain.Agent{}, "", fmt.Errorf("invite a bot with /invite or /create")
		}
		a, err := c.agents.Load(s.ActiveAgentID)
		return a, input, err
	}
	name, body, _ := strings.Cut(input[1:], " ")
	body = strings.TrimSpace(body)
	if body == "" {
		return domain.Agent{}, "", fmt.Errorf("use @NAME followed by your message")
	}
	a, err := c.findAgent(name)
	if err != nil {
		return domain.Agent{}, "", err
	}
	if !s.HasAgent(a.ID) {
		return domain.Agent{}, "", fmt.Errorf("invite %s first", a.Name)
	}
	return a, body, nil
}

func (c *chat) command(s *domain.Session, input string) error {
	op, arg, _ := strings.Cut(input, " ")
	arg = strings.TrimSpace(arg)
	switch op {
	case "/help":
		fmt.Println(help)
	case "/agents":
		bots, err := c.agents.List()
		if err != nil {
			return err
		}
		for _, a := range bots {
			mark := " "
			if a.ID == s.ActiveAgentID {
				mark = "*"
			} else if s.HasAgent(a.ID) {
				mark = "+"
			}
			fmt.Printf("%s %s  %s\n", mark, a.ID, a.Name)
		}
	case "/create":
		name, instruction, _ := strings.Cut(arg, "|")
		name = strings.TrimSpace(name)
		if name == "" {
			return fmt.Errorf("usage: /create NAME | INSTRUCTION")
		}
		bot, err := c.createAgent(name, strings.TrimSpace(instruction))
		if err != nil {
			return err
		}
		if err := s.AddAgent(bot.ID); err != nil {
			return err
		}
		fmt.Printf("Created and selected %s [%s]\n", bot.Name, shortID(bot.ID))
		return s.SelectAgent(bot.ID)
	case "/invite", "/use", "/remove":
		a, err := c.findAgent(arg)
		if err != nil {
			return err
		}
		switch op {
		case "/invite":
			return s.AddAgent(a.ID)
		case "/use":
			return s.SelectAgent(a.ID)
		case "/remove":
			if !s.HasAgent(a.ID) {
				return fmt.Errorf("%s is not in this chat", a.Name)
			}
			caller := domain.ToolCaller{SessionID: s.ID, AgentID: a.ID}
			if err := c.shells.CloseOwner(caller); err != nil {
				return err
			}
			c.runner.ForgetContext(caller)
			return s.RemoveAgent(a.ID)
		}
	case "/refresh":
		c.runner.ForgetContext(domain.ToolCaller{SessionID: s.ID, AgentID: s.ActiveAgentID})
	case "/title":
		if arg == "" {
			return fmt.Errorf("usage: /title TITLE")
		}
		s.Title = arg
		s.UpdatedAt = time.Now()
	default:
		return fmt.Errorf("unknown command %s, see /help", op)
	}
	return nil
}
