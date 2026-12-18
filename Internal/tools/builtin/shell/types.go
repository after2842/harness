package shell

import "time"

type ShellStatus string

const (
    ShellRunning ShellStatus = "running"
    ShellExited  ShellStatus = "exited"
    ShellFailed  ShellStatus = "failed"
)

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