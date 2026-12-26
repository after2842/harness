package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

type Paths struct {
	RootDir          string
	SettingsDir      string
	RootWorkspaceDir string
	DatabaseDir      string
	MemoryDir        string
}

func NewPaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	if !filepath.IsAbs(home) {
		return Paths{}, fmt.Errorf("home must be absolute")
	}
	root := filepath.Join(home, ".harness")
	paths := Paths{
		RootDir:          root,
		SettingsDir:      filepath.Join(root, "settings"),
		RootWorkspaceDir: filepath.Join(root, "workspaces"),
		DatabaseDir:      filepath.Join(root, "database"),
		MemoryDir:        filepath.Join(root, "memory"),
	}
	if err := paths.EnsureBaseDirs(); err != nil {
		return Paths{}, err
	}
	return paths, nil
}

func (p Paths) AgentsDir() string   { return filepath.Join(p.DatabaseDir, "agents") }
func (p Paths) SessionsDir() string { return filepath.Join(p.DatabaseDir, "sessions") }

func (p Paths) AgentFile(agentID string) string {
	return filepath.Join(p.AgentsDir(), agentID+".json")
}

func (p Paths) SessionDir(sessionID string) string {
	return filepath.Join(p.SessionsDir(), sessionID)
}

func (p Paths) SharedMemoryDir() string { return filepath.Join(p.MemoryDir, "shared") }

func (p Paths) AgentMemoryDir(agentID string) string {
	return filepath.Join(p.MemoryDir, "agents", agentID)
}

func (p Paths) AgentWorkspace(sessionID, agentID string) string {
	return filepath.Join(p.RootWorkspaceDir, sessionID, agentID)
}

// Only use single, literal path components in database and sandbox paths.
var idPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

func CheckID(id string) error {
	if !idPattern.MatchString(id) {
		return fmt.Errorf("invalid ID %q", id)
	}
	return nil
}

// Create private directories one level at a time. Never follow a symlink
// in place of a directory we are about to give to the sandbox.
func EnsureDir(path string) error {
	if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("expected a directory without symlinks: %s", path)
	}
	return nil
}

func (p Paths) EnsureBaseDirs() error {
	for _, dir := range []string{
		p.RootDir, p.SettingsDir, p.RootWorkspaceDir,
		p.DatabaseDir, p.AgentsDir(), p.SessionsDir(),
		p.MemoryDir, p.SharedMemoryDir(), filepath.Join(p.MemoryDir, "agents"),
	} {
		if err := EnsureDir(dir); err != nil {
			return err
		}
	}
	return nil
}

func (p Paths) EnsureAgentWorkspace(sessionID, agentID string) (string, error) {
	if err := CheckID(sessionID); err != nil {
		return "", err
	}
	if err := CheckID(agentID); err != nil {
		return "", err
	}
	dir := p.AgentWorkspace(sessionID, agentID)
	if err := EnsureDir(filepath.Dir(dir)); err != nil {
		return "", err
	}
	return dir, EnsureDir(dir)
}
