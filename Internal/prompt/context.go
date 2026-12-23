package prompt

import (
    "fmt"
    "runtime"
    "strings"

    "harness/core/domain"
)

func Environment(workspace string) domain.Message {

    content := fmt.Sprintf(`
# Execution Environment

OS: %s
Architecture: %s
Shell: /bin/bash
Initial Working Directory: %q
`,
        runtime.GOOS,
        runtime.GOARCH,
        workspace,
    )

    return domain.Message{
        Type:    domain.TypeMessage,
        Role:    domain.RoleDeveloper,
        Content: content,
    }
}