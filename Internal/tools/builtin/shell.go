import (
	"os"

	"harness/internal/domain"
)
type ShellProcess struct {
    ID       string
    Process  *exec.Cmd
    Terminal *os.File
}

type ShellTool struct {
    sessions   map[string]*ShellProcess
    policyPath string
    mu         sync.RWMutex
}

func NewShellTool(policyPath string) *ShellTool {
    return &ShellTool{
        sessions:   make(map[string]*ShellProcess),
        policyPath: policyPath,
    }
}