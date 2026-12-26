package domain

import (
	"fmt"
	"slices"
	"time"
)

type Session struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	MainAgentIDs  []string  `json:"main_agent_ids"`
	ActiveAgentID string    `json:"active_agent_id,omitempty"`
	Messages      []Message `json:"messages"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func NewSession(id string, mainAgentIDs []string, title string) *Session {
	now := time.Now()
	s := &Session{
		ID:           id,
		Title:        title,
		MainAgentIDs: slices.Clone(mainAgentIDs),
		Messages:     []Message{},
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if len(mainAgentIDs) > 0 {
		s.ActiveAgentID = mainAgentIDs[0]
	}
	return s
}

func (s *Session) AppendSession(msg []Message) {
	s.Messages = append(s.Messages, msg...)
	s.UpdatedAt = time.Now()
}

func (s *Session) HasAgent(agentID string) bool {
	return agentID != "" && slices.Contains(s.MainAgentIDs, agentID)
}

func (s *Session) AddAgent(agentID string) error {
	if agentID == "" || s.HasAgent(agentID) {
		return fmt.Errorf("invalid or duplicate agent %q", agentID)
	}
	s.MainAgentIDs = append(s.MainAgentIDs, agentID)
	if s.ActiveAgentID == "" {
		s.ActiveAgentID = agentID
	}
	s.UpdatedAt = time.Now()
	return nil
}

func (s *Session) RemoveAgent(agentID string) error {
	i := slices.Index(s.MainAgentIDs, agentID)
	if i < 0 {
		return fmt.Errorf("agent %q is not in this session", agentID)
	}
	s.MainAgentIDs = slices.Delete(s.MainAgentIDs, i, i+1)
	if s.ActiveAgentID == agentID {
		s.ActiveAgentID = ""
		if len(s.MainAgentIDs) > 0 {
			s.ActiveAgentID = s.MainAgentIDs[0]
		}
	}
	s.UpdatedAt = time.Now()
	return nil
}

func (s *Session) SelectAgent(agentID string) error {
	if !s.HasAgent(agentID) {
		return fmt.Errorf("agent %q is not in this session", agentID)
	}
	s.ActiveAgentID = agentID
	s.UpdatedAt = time.Now()
	return nil
}

// Keep the shared conversation and this agent's own tool/response sequence.
// Other agents' public messages are attributed quotes, not our own answers.
func (s *Session) HistoryFor(agentID string) []Message {
	history := make([]Message, 0, len(s.Messages))
	for _, m := range s.Messages {
		switch {
		case m.Role == RoleUser, m.AgentID == agentID:
			history = append(history, m)
		case m.Type == TypeMessage && m.Role == RoleAssistant:
			history = append(history, Message{
				Type: TypeMessage, Role: RoleUser, AgentID: m.AgentID, CreatedAt: m.CreatedAt,
				Content: fmt.Sprintf("[Peer agent %s]\n%s", m.AgentID, m.Content),
			})
		}
	}
	return history
}
