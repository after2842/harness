package domain

import(
    "time"
)

type MessageType string
type Role string

const (
    TypeMessage    MessageType = "message"
    TypeReasoning  MessageType = "reasoning"
    TypeToolCall   MessageType = "tool_call"
    TypeToolResult MessageType = "tool_result"
)

const (
    RoleSystem    Role = "system"
    RoleDeveloper Role = "developer"
    RoleUser      Role = "user"
    RoleAssistant Role = "assistant"
    RoleTool      Role = "tool"
)

type Message struct {
    Type    MessageType `json:"type"`
    Role    Role        `json:"role"`
    Content string      `json:"content,omitempty"`

    AgentID string `json:"agent_id,omitempty"`

    ToolCall   *ToolCall   `json:"tool_call,omitempty"`
    ToolResult *ToolResult `json:"tool_result,omitempty"`
    Reasoning  *Reasoning  `json:"reasoning,omitempty"`

    CreatedAt time.Time `json:"created_at"`
}

type Response struct {
	Messages []Message
}

type Request struct {
    ToolDefinitions []ToolDefinition
	Messages []Message
}
