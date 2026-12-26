package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"harness/config"
	"harness/core/domain"
)

type SessionStore struct{ paths config.Paths }

func NewSessionStore(paths config.Paths) *SessionStore {
	return &SessionStore{paths: paths}
}

func (s *SessionStore) Save(session *domain.Session) error {
	if err := config.CheckID(session.ID); err != nil {
		return err
	}
	dir := s.paths.SessionDir(session.ID)
	if err := config.EnsureDir(dir); err != nil {
		return err
	}
	return saveJSON(filepath.Join(dir, "session.json"), session)
}

func (s *SessionStore) Load(id string) (*domain.Session, error) {
	if err := config.CheckID(id); err != nil {
		return nil, err
	}
	var session domain.Session
	path := filepath.Join(s.paths.SessionDir(id), "session.json")
	if err := loadJSON(path, &session); err != nil {
		return nil, err
	}
	if session.ID != id {
		return nil, fmt.Errorf("unexpected session ID in %s", path)
	}
	if !session.HasAgent(session.ActiveAgentID) && len(session.MainAgentIDs) > 0 {
		session.ActiveAgentID = session.MainAgentIDs[0]
	}
	return &session, nil
}

// The picker needs titles and IDs; only keep messages for the open session.
func (s *SessionStore) List() ([]domain.Session, error) {
	entries, err := os.ReadDir(s.paths.SessionsDir())
	if err != nil {
		return nil, err
	}
	var sessions []domain.Session
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		session, err := s.Load(entry.Name())
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		session.Messages = nil
		sessions = append(sessions, *session)
	}
	slices.SortStableFunc(sessions, func(a, b domain.Session) int { return b.UpdatedAt.Compare(a.UpdatedAt) })
	return sessions, nil
}
