package domain

import (
	"time"
)

type Session struct {
	ID string
	Messages []Message
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewSession (id string) (*Session) {
	return &Session{
		ID: id,
		Messages: []Message{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (s *Session) AppendSession(msg []Message) {
	s.Messages = append(s.Messages, msg...)
}
