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