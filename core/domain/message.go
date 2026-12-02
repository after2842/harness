package domain

type Role string 

const (
    RoleSystem Role = "system"
    RoleUser Role = "user"
    RoleAssistant Role = "assistant"
    RoleTool Role = "tool"
)

type Message struct {
    Role    Role
    Content string
    ToolCalls []ToolCall
    ToolResult *ToolResult
}

type Response struct {
    Message Message
}

type Request struct {
    Messages []Message
}
