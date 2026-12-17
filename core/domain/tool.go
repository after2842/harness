package domain

import "encoding/json"

type ToolDefinition struct {
    Name        string          `json:"name"`
    Description string          `json:"description"`
    Parameters  json.RawMessage `json:"parameters"`
}

type ToolCall struct {
    ID        string          `json:"id"`
    Name      string          `json:"name"`
    Arguments json.RawMessage `json:"arguments"`

	Caller 	*ToolCaller			`json:"-"`
}

type ToolCaller struct{
	SessionID	string 
	AgentID		string 
}

type ToolResult struct {
    CallID  string `json:"call_id"`
    Content string `json:"content"`
    IsError bool   `json:"is_error"`
}