package runtime

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"harness/config"
	"harness/core/domain"
)

type scriptedProvider struct {
	requests []domain.Request
}

func (p *scriptedProvider) Generate(_ context.Context, req domain.Request) (domain.Response, error) {
	p.requests = append(p.requests, req)
	if len(p.requests) == 1 {
		return domain.Response{Messages: []domain.Message{
			{Type: domain.TypeReasoning, Role: domain.RoleAssistant, Reasoning: &domain.Reasoning{Summary: "private reasoning"}},
			{Type: domain.TypeToolCall, Role: domain.RoleAssistant, ToolCall: &domain.ToolCall{ID: "tc", Name: "shell_create"}},
		}}, nil
	}
	return domain.Response{Messages: []domain.Message{{Type: domain.TypeMessage, Role: domain.RoleAssistant, Content: "public answer"}}}, nil
}

type testTools struct{ caller domain.ToolCaller }

func (*testTools) ToolDefinitions() []domain.ToolDefinition {
	return []domain.ToolDefinition{{Name: "shell_create"}, {Name: "shell_write"}, {Name: "shell_read"}}
}
func (tools *testTools) Execute(_ context.Context, call domain.ToolCall) (domain.ToolResult, error) {
	tools.caller = *call.Caller
	return domain.ToolResult{CallID: call.ID, Content: "private tool output"}, nil
}

func TestTurnMemoryAndPeerHistory(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	paths, err := config.NewPaths()
	if err != nil {
		t.Fatal(err)
	}
	provider, tools := &scriptedProvider{}, &testTools{}
	runner := New(provider, tools, paths)
	if err = runner.memory.EnsureAgentMemory("alice"); err != nil {
		t.Fatal(err)
	}
	if err = runner.memory.EnsureAgentMemory("bob"); err != nil {
		t.Fatal(err)
	}
	write := func(dir, name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(paths.SharedMemoryDir(), "summary.md", "shared facts")
	write(paths.AgentMemoryDir("alice"), "summary.md", "alice facts")
	write(paths.AgentMemoryDir("bob"), "summary.md", "bob facts")
	write(paths.AgentMemoryDir("alice"), "MEMORY.md", "detail only")
	s := domain.NewSession("chat", []string{"alice", "bob"}, "meeting")
	alice := domain.NewAgent("alice", "Alice", true)
	bob := domain.NewAgent("bob", "Bob", true)
	run := func(a domain.Agent) string {
		t.Helper()
		if _, err := runner.Run(context.Background(), s, a, "hello", nil); err != nil {
			t.Fatal(err)
		}
		var texts []string
		for _, m := range provider.requests[len(provider.requests)-1].Messages {
			texts = append(texts, m.Content)
		}
		return strings.Join(texts, "\n")
	}

	text := run(alice)
	if tools.caller.AgentID != "alice" || tools.caller.SessionID != "chat" {
		t.Fatal(tools.caller)
	}
	for _, want := range []string{"# Execution Environment", paths.AgentWorkspace("chat", "alice"), paths.AgentMemoryDir("alice"), "shared facts", "alice facts", "summary.md"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %s", want, text)
		}
	}
	if strings.Contains(text, "bob facts") || strings.Contains(text, "detail only") {
		t.Fatal("injected unrelated memory")
	}
	if len(s.Messages) != 5 || s.Messages[2].AgentID != "alice" || s.Messages[3].ToolResult.Content != "private tool output" {
		t.Fatalf("history: %+v", s.Messages)
	}
	if len(provider.requests) != 2 {
		t.Fatal("expected one tool call and one answer")
	}

	write(paths.AgentMemoryDir("alice"), "summary.md", "updated facts")
	if got := run(alice); strings.Count(got, "alice facts") != 1 || strings.Contains(got, "updated facts") {
		t.Fatal("summary snapshot changed or duplicated")
	}
	text = run(bob)
	if !strings.Contains(text, "bob facts") || !strings.Contains(text, "[Peer agent alice]") || !strings.Contains(text, "public answer") || strings.Contains(text, "alice facts") {
		t.Fatal(text)
	}
	for _, m := range provider.requests[len(provider.requests)-1].Messages {
		if m.ToolCall != nil || m.ToolResult != nil || m.Reasoning != nil {
			t.Fatal("other agent's internal state leaked")
		}
	}
	runner.ForgetContext(tools.caller)
	if !strings.Contains(run(alice), "updated facts") {
		t.Fatal("refresh did not read latest summary")
	}

	before := len(s.Messages)
	if _, err = runner.Run(context.Background(), s, domain.NewAgent("guest", "guest", true), "unauthorized", nil); err == nil || len(s.Messages) != before {
		t.Fatal("nonmember turn")
	}
	messages, err := runner.buildContext(domain.ToolCaller{SessionID: "empty", AgentID: "temp", IsSubAgent: true}, nil)
	if err != nil || len(messages) != 1 || messages[0].Role != domain.RoleUser || !strings.Contains(messages[0].Content, "shared facts") {
		t.Fatalf("tool-less temporary agent: %v %v", messages, err)
	}
}
