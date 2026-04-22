package mcp

import (
	"context"
	"errors"
	"testing"

	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
)

type stubTool struct {
	name string
	exec func(context.Context, map[string]interface{}) (string, error)
}

func (t stubTool) Name() string        { return t.name }
func (t stubTool) Description() string { return t.name }
func (t stubTool) Schema() tools.InputSchema {
	return tools.InputSchema{Type: "object"}
}
func (t stubTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	return t.exec(ctx, args)
}

func TestHandleToolsCallPreservesOutputWhenToolReturnsError(t *testing.T) {
	registry := tools.NewRegistry()
	registry.RegisterAlways(stubTool{
		name: "semgrep",
		exec: func(context.Context, map[string]interface{}) (string, error) {
			return "{\"results\":[1]}", errors.New("exit status 1")
		},
	})

	handler := NewHandler(registry)
	resp := handler.HandleRequest(&Request{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      "semgrep",
			"arguments": map[string]interface{}{},
		},
	})

	result := resp.Result.(map[string]interface{})
	if result["isError"].(bool) {
		t.Fatal("expected non-empty tool output to avoid MCP hard error")
	}

	content := result["content"].([]ContentBlock)
	if content[0].Text != "{\"results\":[1]}" {
		t.Fatalf("expected tool output to be preserved, got %q", content[0].Text)
	}
	if len(content) != 2 {
		t.Fatalf("expected output plus warning block, got %#v", content)
	}
}

func TestHandleToolsCallUsesErrorTextWhenToolReturnsNoOutput(t *testing.T) {
	registry := tools.NewRegistry()
	registry.RegisterAlways(stubTool{
		name: "broken",
		exec: func(context.Context, map[string]interface{}) (string, error) {
			return "", errors.New("boom")
		},
	})

	handler := NewHandler(registry)
	resp := handler.HandleRequest(&Request{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      "broken",
			"arguments": map[string]interface{}{},
		},
	})

	result := resp.Result.(map[string]interface{})
	if !result["isError"].(bool) {
		t.Fatal("expected empty-output failures to remain MCP errors")
	}

	content := result["content"].([]ContentBlock)
	if content[0].Text != "boom" {
		t.Fatalf("expected error text, got %q", content[0].Text)
	}
}
