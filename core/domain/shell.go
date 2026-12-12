package domain

import "time"

type ShellStatus string

const (
    ShellRunning ShellStatus = "running"
    ShellExited  ShellStatus = "exited"
    ShellFailed  ShellStatus = "failed"
)

type ShellSession struct {
    ID        string
    OwnerID   string
    WorkDir   string
    Status    ShellStatus
    CreatedAt time.Time
    UpdatedAt time.Time
}

type ShellCreateArgs struct {
    WorkDir string `json:"workdir"`
}

type ShellWriteArgs struct {
    SessionID string `json:"session_id"`
    Input     string `json:"input"`
}

type ShellReadArgs struct {
    SessionID string `json:"session_id"`
}

type ShellCloseArgs struct {
    SessionID string `json:"session_id"`
}

type ShellOutput struct {
    SessionID string      `json:"session_id"`
    Content   string      `json:"content"`
    Status    ShellStatus `json:"status"`
    Truncated bool        `json:"truncated"`
}