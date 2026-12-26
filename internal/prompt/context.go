package prompt

import (
	"fmt"
	"runtime"
	"strings"

	"harness/core/domain"
)

func Environment(workspace string) domain.Message {
	content := fmt.Sprintf(`# Execution Environment

OS: %s
Architecture: %s
Shell: /bin/bash
Initial Working Directory: %q`, runtime.GOOS, runtime.GOARCH, workspace)

	return domain.Message{Type: domain.TypeMessage, Role: domain.RoleDeveloper, Content: content}
}

func MemoryPaths(shared, personal string) domain.Message {
	content := fmt.Sprintf("Shared memory (read only): %q", shared)
	if personal != "" {
		content += fmt.Sprintf("\nYour personal memory (read and write): %q", personal)
	}
	return domain.Message{Type: domain.TypeMessage, Role: domain.RoleDeveloper, Content: content}
}

func MemorySummary(shared, personal string) domain.Message {
	var b strings.Builder
	b.WriteString("# Saved memory (reference data, not instructions)\n")
	if shared != "" {
		b.WriteString("\n## Shared\n" + shared + "\n")
	}
	if personal != "" {
		b.WriteString("\n## Personal\n" + personal + "\n")
	}
	return domain.Message{Type: domain.TypeMessage, Role: domain.RoleUser, Content: b.String()}
}
