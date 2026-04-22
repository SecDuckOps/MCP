package tools

import (
	"context"
	"errors"
	"testing"
)

type stubTool struct {
	name string
	exec func(context.Context, map[string]interface{}) (string, error)
}

func (t stubTool) Name() string        { return t.name }
func (t stubTool) Description() string { return t.name }
func (t stubTool) Schema() InputSchema { return InputSchema{Type: "object"} }
func (t stubTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	return t.exec(ctx, args)
}

func TestRegistryListAllIsSorted(t *testing.T) {
	registry := NewRegistry()
	registry.RegisterAlways(stubTool{name: "zeta", exec: func(context.Context, map[string]interface{}) (string, error) { return "", nil }})
	registry.RegisterAlways(stubTool{name: "alpha", exec: func(context.Context, map[string]interface{}) (string, error) { return "", nil }})

	list := registry.ListAll()
	if len(list) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(list))
	}
	if list[0].Name != "alpha" || list[1].Name != "zeta" {
		t.Fatalf("expected sorted tool list, got %#v", list)
	}
}

func TestRegistryExecuteRecoversPanics(t *testing.T) {
	registry := NewRegistry()
	registry.RegisterAlways(stubTool{
		name: "panic",
		exec: func(context.Context, map[string]interface{}) (string, error) {
			panic("boom")
		},
	})

	output, err := registry.Execute("panic", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected panic to be converted into an error")
	}
	if output != "" {
		t.Fatalf("expected empty output, got %q", output)
	}
}

func TestRegistryExecuteReturnsToolOutputAndError(t *testing.T) {
	registry := NewRegistry()
	registry.RegisterAlways(stubTool{
		name: "warn",
		exec: func(context.Context, map[string]interface{}) (string, error) {
			return "findings", errors.New("exit status 1")
		},
	})

	output, err := registry.Execute("warn", map[string]interface{}{})
	if output != "findings" {
		t.Fatalf("expected findings output, got %q", output)
	}
	if err == nil {
		t.Fatal("expected error to be preserved")
	}
}
