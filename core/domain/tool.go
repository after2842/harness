package domain

import "encoding/json"

type ToolDefinition struct {
    Name        string
    Description string
    Parameters  json.RawMessage
}

type ToolCall struct {
    ID        string
    Name      string
    Arguments json.RawMessage
}

type ToolResult struct {
    CallID  string
    Content string
    IsError bool
}