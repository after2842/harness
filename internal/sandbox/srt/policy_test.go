package srt

import (
	"path/filepath"
	"slices"
	"testing"

	"harness/config"
	"harness/core/domain"
	"harness/internal/memory"
)

func TestPolicyForBothPlatforms(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	p, err := config.NewPaths()
	if err != nil {
		t.Fatal(err)
	}
	caller := domain.ToolCaller{SessionID: "chat", AgentID: "alice"}
	work, err := p.EnsureAgentWorkspace(caller.SessionID, caller.AgentID)
	if err != nil {
		t.Fatal(err)
	}
	if err = memory.NewStore(p).EnsureAgentMemory(caller.AgentID); err != nil {
		t.Fatal(err)
	}
	own := p.AgentMemoryDir("alice")
	for _, platform := range []string{"linux", "darwin"} {
		t.Run(platform, func(t *testing.T) {
			policy, err := policyFor(platform, p, caller)
			if err != nil {
				t.Fatal(err)
			}
			rules := policy.Filesystem
			if !slices.Equal(rules.AllowWrite, []string{work, own}) {
				t.Fatal(rules.AllowWrite)
			}
			for _, denied := range []string{p.SettingsDir, p.DatabaseDir} {
				if !slices.Contains(rules.DenyRead, denied) || !slices.Contains(rules.DenyWrite, denied) {
					t.Fatal(denied)
				}
			}
			if !slices.Contains(rules.DenyWrite, p.SharedMemoryDir()) {
				t.Fatal("missing shared protection")
			}
			for _, dir := range []string{p.MemoryDir, filepath.Dir(own), own} {
				if slices.Contains(rules.DenyWrite, dir) {
					t.Fatal("owner blocked", dir)
				}
			}
			for _, dir := range []string{p.MemoryDir, own, p.AgentMemoryDir("bob"), p.SharedMemoryDir()} {
				if slices.Contains(rules.DenyRead, dir) {
					t.Fatal("unexpected read denial", dir)
				}
			}
			sub := caller
			sub.IsSubAgent = true
			policy, err = policyFor(platform, p, sub)
			if err != nil || !slices.Equal(policy.Filesystem.AllowWrite, []string{work}) {
				t.Fatalf("wrong temporary agent policy: %+v %v", policy, err)
			}
		})
	}
	for _, invalid := range []string{"", "..", "alice/../bob", "*", "alice?", "/tmp"} {
		caller.AgentID = invalid
		if _, err = policyFor("darwin", p, caller); err == nil {
			t.Fatalf("accepted %q", invalid)
		}
	}
}
