package domain

import(
	"time"
)

type Agent struct {
	ID string 
	Name string 
	Instruction string
	CreatedAt time.Time
}

func NewAgent(id string, name string) (Agent) {
	return Agent{
		ID: id,
		Name: name,
		CreatedAt: time.Now(),
	}
}