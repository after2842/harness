package domain

import (
	"time"
)

type Session struct {
	ID string
	MainAgent Agent

	Messages []Message

	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewSession (id string, mainAgent Agent) (*Session) {
	return &Session{
		ID: id,
		MainAgent: mainAgent,
		Messages: []Message{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (s *Session) AppendSession(msg []Message) {
	s.Messages = append(s.Messages, msg...)
}
