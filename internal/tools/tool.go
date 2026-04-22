package tools

import (
	"context"
)

// InputSchema defines the JSON Schema for an MCP tool's parameters.
type InputSchema struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties,omitempty"`
	Required   []string               `json:"required,omitempty"`
}

// Tool is the interface that all security tools must implement.
type Tool interface {
	// Name returns the MCP tool name (e.g., "sast__semgrep").
	Name() string
	// Description returns a human-readable description for the LLM.
	Description() string
	// InputSchema returns the JSON Schema for the tool's parameters.
	Schema() InputSchema
	// Execute runs the tool with the given arguments and returns the output.
	Execute(ctx context.Context, args map[string]interface{}) (string, error)
}
