package memory

import (
	"harness/config"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSafeSummary(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	p, err := config.NewPaths()
	if err != nil {
		t.Fatal(err)
	}
	store := NewStore(p)
	if err := store.EnsureAgentMemory("a"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(p.AgentMemoryDir("a"), "summary.md")
	if err := os.WriteFile(path, []byte(strings.Repeat("a", maxSummaryBytes+1)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureAgentMemory("a"); err != nil {
		t.Fatal(err)
	}
	s, err := store.LoadSummary("a")
	if err != nil || len(s.Agent) != maxSummaryBytes {
		t.Fatal("summary lost or exceeded budget", err)
	}
	if err := os.Symlink(p.DatabaseDir, p.AgentMemoryDir("link")); err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureAgentMemory("link"); err == nil {
		t.Fatal("followed directory symlink")
	}
	if err := os.Symlink(path, filepath.Join(p.SharedMemoryDir(), "summary.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LoadSummary("a"); err == nil {
		t.Fatal("followed summary symlink")
	}
	if err := store.EnsureAgentMemory(".."); err == nil {
		t.Fatal("accepted parent ID")
	}
}
