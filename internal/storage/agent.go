package storage

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"harness/config"
	"harness/core/domain"
)

type AgentStore struct{ paths config.Paths }

func NewAgentStore(paths config.Paths) *AgentStore {
	return &AgentStore{paths: paths}
}

func (s *AgentStore) Save(agent domain.Agent) error {
	if err := config.CheckID(agent.ID); err != nil {
		return err
	}
	return saveJSON(s.paths.AgentFile(agent.ID), agent)
}

func (s *AgentStore) Load(id string) (domain.Agent, error) {
	var agent domain.Agent
	if err := config.CheckID(id); err != nil {
		return agent, err
	}
	if err := loadJSON(s.paths.AgentFile(id), &agent); err != nil {
		return agent, err
	}
	if agent.ID != id {
		return domain.Agent{}, fmt.Errorf("unexpected agent ID in %s.json", id)
	}
	return agent, nil
}

func (s *AgentStore) List() ([]domain.Agent, error) {
	entries, err := os.ReadDir(s.paths.AgentsDir())
	if err != nil {
		return nil, err
	}
	var agents []domain.Agent
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !entry.Type().IsRegular() {
			continue
		}
		a, err := s.Load(id)
		if err != nil {
			return nil, err
		}
		agents = append(agents, a)
	}
	slices.SortStableFunc(agents, func(a, b domain.Agent) int { return a.CreatedAt.Compare(b.CreatedAt) })
	return agents, nil
}
