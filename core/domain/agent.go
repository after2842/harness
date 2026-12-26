package domain

import "time"

type Agent struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Instruction string    `json:"instruction"`
	IsMain      bool      `json:"is_main"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewAgent(id, name string, isMain bool) Agent {
	now := time.Now()
	return Agent{ID: id, Name: name, IsMain: isMain, CreatedAt: now, UpdatedAt: now}
}
