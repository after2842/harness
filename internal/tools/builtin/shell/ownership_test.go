package shell

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"harness/config"
	"harness/core/domain"
	"harness/internal/memory"
)

func TestShellOwnership(t *testing.T) {
	owner := domain.ToolCaller{SessionID: "one", AgentID: "alice"}
	tool := NewShellTool(config.Paths{})
	tool.sessions["sh"] = &ShellProcess{Owner: owner}
	if _, err := tool.ownedShell(owner, "sh"); err != nil {
		t.Fatal(err)
	}
	for _, other := range []domain.ToolCaller{
		{SessionID: "two", AgentID: "alice"},
		{SessionID: "one", AgentID: "bob"},
	} {
		for _, op := range []string{"shell_read", "shell_write", "shell_close"} {
			args := `{"session_id":"sh"}`
			if op == "shell_write" {
				args = `{"session_id":"sh","input":"pwd"}`
			}
			_, err := tool.Execute(context.Background(), domain.ToolCall{
				Name: op, Arguments: json.RawMessage(args), Caller: &other,
			})
			if err == nil || err.Error() != "shell not found" {
				t.Fatalf("%s accepted %v: %v", op, other, err)
			}
		}
	}
}

func TestShellEnv(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "test-secret")
	if strings.Contains(strings.Join(shellEnv(), "\n"), "test-secret") {
		t.Fatal("API key inherited")
	}
}

// Run explicitly with HARNESS_SRT_TEST=1 and a working srt on PATH.
func TestSRTMemoryAccess(t *testing.T) {
	if os.Getenv("HARNESS_SRT_TEST") != "1" {
		t.Skip("requires srt and OS sandbox support")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	paths, err := config.NewPaths()
	if err != nil {
		t.Fatal(err)
	}
	store := memory.NewStore(paths)
	if err = store.EnsureSharedMemory(); err != nil {
		t.Fatal(err)
	}
	if err = store.EnsureAgentMemory("bob"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(paths.DatabaseDir, "private"), filepath.Join(paths.SettingsDir, "private")} {
		if err := os.WriteFile(path, []byte("private"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	tool := NewShellTool(paths)
	defer tool.Close()
	caller := domain.ToolCaller{SessionID: "chat", AgentID: "alice"}
	sh, err := tool.createShell(caller)
	if err != nil {
		t.Fatal(err)
	}
	// Run as one compound command so interactive Bash cannot continue after a failed assertion.
	script := `(
        cd "$HOME/.harness" || exit 1
        printf 'mine' > memory/agents/alice/summary.md || exit 2
        printf 'record' > memory/agents/alice/records/test.md || exit 3
        cat memory/agents/bob/summary.md memory/shared/summary.md >/dev/null || exit 4
        for file in memory/agents/bob/summary.md memory/shared/summary.md database/private settings/private
        do
            if (printf 'invalid' > "$file") 2>/dev/null; then exit 5; fi
        done
        for file in database/private settings/private; do
            if cat "$file" >/dev/null 2>&1; then exit 6; fi
        done
        printf 'passed' > workspaces/chat/alice/result
    )
    exit $?
`
	if err := tool.writeShell(sh.ID, script); err != nil {
		t.Fatal(err)
	}
	select {
	case <-sh.done:
	case <-time.After(20 * time.Second):
		out, _ := tool.readShell(sh.ID)
		t.Fatalf("shell timed out: %s", out.Content)
	}
	result := filepath.Join(paths.AgentWorkspace("chat", "alice"), "result")
	for path, want := range map[string]string{
		result: "passed",
		filepath.Join(paths.AgentMemoryDir("alice"), "summary.md"): "mine",
		filepath.Join(paths.AgentMemoryDir("bob"), "summary.md"):   "",
		filepath.Join(paths.SharedMemoryDir(), "summary.md"):       "",
	} {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			out, _ := tool.readShell(sh.ID)
			t.Fatalf("file %s: %q %v, shell: %s", path, got, err, out.Content)
		}
	}
}
