package tools

import (
	"context"
	"fmt"
	"log"
	"sort"
	"sync"

	"github.com/SecDuckOps/duckops-mcp-server/internal/runner"
)

// ToolDefinition is the MCP-protocol representation of a tool.
type ToolDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema InputSchema `json:"inputSchema"`
}

// Registry holds all registered tools and dispatches execution.
type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

// NewRegistry creates an empty tool registry.
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register adds a tool to the registry.
// If the tool's underlying binary is not available on PATH, it is skipped.
func (r *Registry) Register(t Tool, binaryName string) {
	if binaryName != "" && !runner.IsAvailable(binaryName) {
		log.Printf("[registry] Skipping %s — binary %q not found on PATH", t.Name(), binaryName)
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[t.Name()] = t
	log.Printf("[registry] Registered tool: %s", t.Name())
}

// RegisterAlways adds a tool without checking binary availability.
func (r *Registry) RegisterAlways(t Tool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[t.Name()] = t
	log.Printf("[registry] Registered tool: %s", t.Name())
}

// ListAll returns MCP tool definitions for all registered tools.
func (r *Registry) ListAll() []ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	defs := make([]ToolDefinition, 0, len(r.tools))
	for _, t := range r.tools {
		defs = append(defs, ToolDefinition{
			Name:        t.Name(),
			Description: t.Description(),
			InputSchema: t.Schema(),
		})
	}
	sort.Slice(defs, func(i, j int) bool {
		return defs[i].Name < defs[j].Name
	})
	return defs
}

// Execute dispatches a tool call by name.
func (r *Registry) Execute(name string, args map[string]interface{}) (string, error) {
	r.mu.RLock()
	t, ok := r.tools[name]
	r.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("unknown tool: %s", name)
	}

	ctx := context.Background()
	output, err := safeExecute(ctx, t, args)
	if err != nil {
		return output, err
	}
	return output, nil
}

// Count returns the number of registered tools.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.tools)
}

func safeExecute(ctx context.Context, t Tool, args map[string]interface{}) (output string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("tool %s panicked: %v", t.Name(), recovered)
		}
	}()
	return t.Execute(ctx, args)
}
