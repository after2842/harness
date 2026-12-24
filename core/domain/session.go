package domain

import (
	"time"
)

type Session struct {
	ID string
	MainAgents []Agent

	Messages []Message

	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewSession (id string, mainAgents []Agent) (*Session) {
	return &Session{
		ID: id,
		mainAgents: mainAgents,
		Messages: []Message{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (s *Session) AppendSession(msg []Message) {
	s.Messages = append(s.Messages, msg...)
}
