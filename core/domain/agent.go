package domain

import(
	"time"
)

type Agent struct {
	ID string 
	Name string 
	Instruction string
	IsMain	bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewAgent(id string, name string, isMain bool) (Agent) {
	return Agent{
		ID: id,
		Name: name,
		IsMain: isMain,
		CreatedAt: time.Now(),
	}
}