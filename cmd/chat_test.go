package cmd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"harness/config"
	"harness/core/domain"
)

type echoProvider struct{}

func (echoProvider) Generate(_ context.Context, req domain.Request) (domain.Response, error) {
	return domain.Response{Messages: []domain.Message{{
		Type: domain.TypeMessage, Role: domain.RoleAssistant,
		Content: "reply to " + req.Messages[len(req.Messages)-1].Content,
	}}}, nil
}

func TestReopenChatAndSelectPeers(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	paths, err := config.NewPaths()
	if err != nil {
		t.Fatal(err)
	}
	c := newChat(paths, echoProvider{})
	s, err := c.openSession("new")
	if err != nil {
		t.Fatal(err)
	}
	first := s.ActiveAgentID
	if err = c.command(s, "/create Alice | Review Go code."); err != nil {
		t.Fatal(err)
	}
	alice := s.ActiveAgentID
	if alice == first || !s.HasAgent(first) {
		t.Fatal("creation lost default agent")
	}
	if err = c.command(s, "/title Go review"); err != nil {
		t.Fatal(err)
	}
	if err = c.command(s, "/use "+first); err != nil {
		t.Fatal(err)
	}
	a, prompt, err := c.speaker(s, "@Alice review this")
	if err != nil || a.ID != alice || prompt != "review this" || a.Instruction != "Review Go code." || s.ActiveAgentID != first {
		t.Fatalf("mention: %+v %q %v", a, prompt, err)
	}
	if _, err = c.runner.Run(context.Background(), s, a, prompt, nil); err != nil {
		t.Fatal(err)
	}
	if err = c.sessions.Save(s); err != nil {
		t.Fatal(err)
	}

	// Recreate all stores. Nothing in the first chat is shared in process.
	c = newChat(paths, echoProvider{})
	loaded, err := c.openSession(s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ActiveAgentID != first || !loaded.HasAgent(alice) || loaded.Title != "Go review" ||
		len(loaded.Messages) != 2 || loaded.Messages[1].AgentID != alice {
		t.Fatalf("reloaded: %+v", loaded)
	}
	list, err := c.sessions.List()
	if err != nil || len(list) != 1 || list[0].Title != "Go review" {
		t.Fatalf("list: %v %v", list, err)
	}
	next, err := c.openSession("new")
	if err != nil || next.ActiveAgentID != first || next.ID == s.ID || len(next.Messages) != 0 {
		t.Fatalf("default agent was not reused: %+v %v", next, err)
	}
	if _, _, err = c.speaker(next, "@Alice hi"); err == nil {
		t.Fatal("non-member allowed")
	}
	if err = c.command(next, "/invite Alice"); err != nil {
		t.Fatal(err)
	}
	if err = c.command(next, "/invite Alice"); err == nil {
		t.Fatal("duplicate allowed")
	}
	if err = c.command(next, "/use Alice"); err != nil {
		t.Fatal(err)
	}
	if err = c.command(next, "/remove Alice"); err != nil {
		t.Fatal(err)
	}
	if next.ActiveAgentID != first || next.HasAgent(alice) || !loaded.HasAgent(alice) {
		t.Fatal("removal must only affect this session")
	}

	for _, file := range []string{paths.AgentFile(alice), filepath.Join(paths.SessionDir(s.ID), "session.json"), filepath.Join(paths.AgentMemoryDir(alice), "summary.md")} {
		info, err := os.Stat(file)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("private file %s: %v", file, err)
		}
	}
	agents, err := c.agents.List()
	if err != nil || len(agents) != 2 {
		t.Fatalf("agents: %v %v", agents, err)
	}
	if _, err := c.agents.Load("../bad"); err == nil || !strings.Contains(err.Error(), "invalid ID") {
		t.Fatal("unsafe agent ID")
	}
}
