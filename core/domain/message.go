package domain

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

type Message struct {
	Role       Role
	Content    string
	ToolCalls  []ToolCall
	ToolResult *ToolResult // It's a pointer, because ToolResult is either nil or something.
}

type Response struct {
	Message Message
}

type Request struct {
    ToolDefinitions []ToolDefinition
	Messages []Message
}
