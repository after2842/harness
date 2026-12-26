package memory

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"harness/config"
)

type Store struct{ paths config.Paths }

type Summary struct {
	Shared string
	Agent  string
}

func NewStore(paths config.Paths) *Store { return &Store{paths: paths} }

func (s *Store) EnsureSharedMemory() error { return ensureMemory(s.paths.SharedMemoryDir()) }

func (s *Store) EnsureAgentMemory(agentID string) error {
	if err := config.CheckID(agentID); err != nil {
		return err
	}
	return ensureMemory(s.paths.AgentMemoryDir(agentID))
}

func ensureMemory(dir string) error {
	if err := config.EnsureDir(dir); err != nil {
		return err
	}
	if err := config.EnsureDir(filepath.Join(dir, "records")); err != nil {
		return err
	}
	for _, name := range []string{"summary.md", "MEMORY.md"} {
		path := filepath.Join(dir, name)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, os.ErrExist) {
			info, err := os.Lstat(path)
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("expected regular file: %s", path)
			}
			continue
		}
		if err != nil {
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	}
	return nil
}

// Only summaries are loaded into the prompt. The agent searches the rest using Bash.
func (s *Store) LoadSummary(agentID string) (Summary, error) {
	shared, err := readSummary(s.paths.SharedMemoryDir())
	if err != nil {
		return Summary{}, err
	}
	summary := Summary{Shared: shared}
	if agentID != "" {
		if err := config.CheckID(agentID); err != nil {
			return Summary{}, err
		}
		summary.Agent, err = readSummary(s.paths.AgentMemoryDir(agentID))
	}
	return summary, err
}

const maxSummaryBytes = 16 << 10

func readSummary(dir string) (string, error) {
	// The agent may have replaced this file since its last turn. The host
	// must never follow a link out of memory or block on a named pipe.
	f, err := os.OpenFile(filepath.Join(dir, "summary.md"), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("expected regular file: %s", f.Name())
	}
	data, err := io.ReadAll(io.LimitReader(f, maxSummaryBytes))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(strings.ToValidUTF8(string(data), "")), nil
}
