package srt

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"harness/config"
	"harness/core/domain"
)

type SandboxPolicy struct {
	Filesystem FilesystemPolicy `json:"filesystem"`
	Network    NetworkPolicy    `json:"network"`
}

type FilesystemPolicy struct {
	DenyRead   []string `json:"denyRead"`
	AllowRead  []string `json:"allowRead"`
	AllowWrite []string `json:"allowWrite"`
	DenyWrite  []string `json:"denyWrite"`
}

type NetworkPolicy struct {
	AllowedDomains []string `json:"allowedDomains"`
	DeniedDomains  []string `json:"deniedDomains"`
}

func NewSandboxPolicy(paths config.Paths, caller domain.ToolCaller) (SandboxPolicy, error) {
	return policyFor(runtime.GOOS, paths, caller)
}

func policyFor(goos string, paths config.Paths, caller domain.ToolCaller) (SandboxPolicy, error) {
	if err := config.CheckID(caller.SessionID); err != nil {
		return SandboxPolicy{}, err
	}
	if err := config.CheckID(caller.AgentID); err != nil {
		return SandboxPolicy{}, err
	}
	workspace := paths.AgentWorkspace(caller.SessionID, caller.AgentID)
	protected := []string{paths.SettingsDir, paths.DatabaseDir}
	writable := []string{workspace}
	if !caller.IsSubAgent {
		writable = append(writable, paths.AgentMemoryDir(caller.AgentID))
	}
	// The memory root must stay outside denyWrite: a parent deny overrides
	// the owner's allowance. Every other agent's directory is off the allowlist.
	dirs := slices.Concat(protected, []string{paths.SharedMemoryDir()}, writable)
	for i, dir := range dirs {
		if !plainDir(dir) {
			return SandboxPolicy{}, fmt.Errorf("invalid sandbox directory %q", dir)
		}
		for _, other := range dirs[:i] {
			if inside(dir, other) || inside(other, dir) {
				return SandboxPolicy{}, fmt.Errorf("sandbox directories overlap: %q and %q", dir, other)
			}
		}
	}

	sensitive := []string{
		".ssh",
		".gnupg",
		".aws",
		".kube",
		".config/gcloud",
		".config/gh",
		".docker/config.json",
		".codex/auth.json",
		".git-credentials",
		".netrc",
		".npmrc",
		".env",
		".env.*",
		"*.pem",
		"*.key",
	}

	rules := FilesystemPolicy{
		DenyRead:   slices.Clone(protected),
		AllowRead:  []string{},
		AllowWrite: writable,
		DenyWrite:  append(slices.Clone(protected), paths.SharedMemoryDir()),
	}

	switch goos {

	case "darwin":
		for _, name := range append(
			sensitive,
			"Library/Keychains",
		) {
			rules.DenyRead = append(
				rules.DenyRead,
				filepath.Join("/", "**", name),
			)
		}

		rules.DenyWrite = append(rules.DenyWrite, rules.DenyRead[len(protected):]...)
		rules.DenyWrite = append(rules.DenyWrite, "/private/tmp/claude")

	case "linux":
		if err := addLinuxRules(
			&rules,
			workspace,
			sensitive,
		); err != nil {
			return SandboxPolicy{}, err
		}

	default:
		return SandboxPolicy{}, fmt.Errorf(
			"unsupported SRT platform %q", goos,
		)
	}

	rules.DenyWrite = append(
		rules.DenyWrite,
		"/tmp/claude",
		"~/.npm/_logs",
		"~/.claude/debug",
	)

	return SandboxPolicy{
		Filesystem: rules,
		Network: NetworkPolicy{
			AllowedDomains: []string{},
			DeniedDomains:  []string{},
		},
	}, nil
}

// Linux SRT only expands read patterns below a literal directory, at
// wrap time. A persistent shell does not rescan when new files appear.
func addLinuxRules(rules *FilesystemPolicy, workspace string, sensitive []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if !plainDir(home) {
		return fmt.Errorf("invalid harness home %q", home)
	}
	roots := []string{home}
	if !inside(home, workspace) {
		// A custom workspace tree has the layout <root>/<session>/<agent>.
		root := filepath.Dir(filepath.Dir(workspace))
		if !plainDir(root) {
			return fmt.Errorf("cannot determine workspace tree from %q", workspace)
		}
		roots = append(roots, root)
	}
	for _, root := range roots {
		for _, name := range sensitive {
			rules.DenyRead = append(rules.DenyRead, filepath.Join(root, "**", name))
		}
	}
	rules.DenyRead = append(rules.DenyRead, "/etc/shadow", "/etc/gshadow",
		"/etc/ssl/private", "/etc/ssh/ssh_host_*_key", "/run/secrets")

	// Linux denyWrite takes concrete paths only. Reserve a few predictable
	// names at the workspace root even when they are absent at launch.
	fixed := []string{".env.local", ".env.development", ".env.production", ".env.test"}
	for _, name := range sensitive {
		if !strings.ContainsAny(name, "/*?[]") {
			fixed = append(fixed, name)
		}
	}
	for _, dir := range rules.AllowWrite {
		if err := protectWritableDir(rules, dir, fixed, sensitive); err != nil {
			return err
		}
	}
	return nil
}

func protectWritableDir(rules *FilesystemPolicy, workspace string, fixed, sensitive []string) error {
	for _, name := range fixed {
		rules.DenyWrite = append(rules.DenyWrite, filepath.Join(workspace, name))
	}
	err := filepath.WalkDir(workspace, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == workspace {
			if !d.IsDir() {
				return fmt.Errorf("workspace must be a directory")
			}
			return nil
		}
		rel, err := filepath.Rel(workspace, path)
		if err != nil {
			return err
		}
		if !sensitiveName(rel, sensitive) {
			return nil
		}
		if strings.ContainsAny(path, "*?[]") {
			return fmt.Errorf("cannot encode literal Linux write deny %q as a plain path", path)
		}
		if !slices.Contains(fixed, rel) {
			rules.DenyWrite = append(rules.DenyWrite, path)
		}
		if d.IsDir() {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("scan workspace: %w", err)
	}
	return nil
}

func sensitiveName(rel string, patterns []string) bool {
	base := filepath.Base(rel)
	for _, pattern := range patterns {
		if strings.Contains(pattern, "/") {
			if rel == pattern || strings.HasSuffix(rel, "/"+pattern) {
				return true
			}
		} else if match, _ := filepath.Match(pattern, base); match {
			return true
		}
	}
	return false
}

func plainDir(dir string) bool {
	return filepath.IsAbs(dir) && dir != "/" && filepath.Clean(dir) == dir && !strings.ContainsAny(dir, "*?[]\x00")
}

func inside(root, dir string) bool {
	rel, err := filepath.Rel(root, dir)
	return err == nil && filepath.IsLocal(rel)
}
