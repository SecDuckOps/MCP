package sast

import (
	"context"
	"fmt"

	"github.com/SecDuckOps/duckops-mcp-server/internal/runner"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
)

type SemgrepTool struct{}

func (t *SemgrepTool) Name() string { return "sast__semgrep" }
func (t *SemgrepTool) Description() string {
	return "Run Semgrep SAST scanner on source code. Detects security vulnerabilities, bugs, and code smells using pattern matching rules."
}
func (t *SemgrepTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"target": map[string]string{"type": "string", "description": "Directory or file to scan"},
			"config": map[string]string{"type": "string", "description": "Semgrep config (e.g., 'auto', 'p/security-audit', 'p/owasp-top-ten'). Default: auto"},
		},
		Required: []string{"target"},
	}
}
func (t *SemgrepTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	target := args["target"].(string)
	config := "auto"
	if v, ok := args["config"].(string); ok && v != "" {
		config = v
	}
	return runner.Run(ctx, "semgrep", []string{"scan", "--config", config, "--json", target}, 300)
}

type GosecTool struct{}

func (t *GosecTool) Name() string { return "sast__gosec" }
func (t *GosecTool) Description() string {
	return "Run gosec Go security checker. Inspects Go source code for security problems."
}
func (t *GosecTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"target": map[string]string{"type": "string", "description": "Go package path to scan (e.g., './...')"},
		},
		Required: []string{"target"},
	}
}
func (t *GosecTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	target := args["target"].(string)
	return runner.Run(ctx, "gosec", []string{"-fmt=json", target}, 300)
}

type BanditTool struct{}

func (t *BanditTool) Name() string { return "sast__bandit" }
func (t *BanditTool) Description() string {
	return "Run Bandit Python security linter. Finds common security issues in Python code."
}
func (t *BanditTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"path":   map[string]string{"type": "string", "description": "Python file or directory to scan"},
			"target": map[string]string{"type": "string", "description": "Python file or directory to scan (alias for path)"},
		},
		Required: []string{"path"},
	}
}
func (t *BanditTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	target := ""
	if v, ok := args["path"]; ok && v != nil {
		if s, ok := v.(string); ok && s != "" {
			target = s
		}
	}
	if target == "" {
		if v, ok := args["target"]; ok && v != nil {
			if s, ok := v.(string); ok && s != "" {
				target = s
			}
		}
	}
	if target == "" {
		return "", fmt.Errorf("path or target is required, got: %+v", args)
	}
	return runner.Run(ctx, "bandit", []string{"-r", "-f", "json", target}, 300)
}

type ESLintTool struct{}

func (t *ESLintTool) Name() string { return "sast__eslint" }
func (t *ESLintTool) Description() string {
	return "Run ESLint JavaScript/TypeScript linter with security rules."
}
func (t *ESLintTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"target": map[string]string{"type": "string", "description": "JavaScript/TypeScript file or directory to lint"},
		},
		Required: []string{"target"},
	}
}
func (t *ESLintTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	target := args["target"].(string)
	return runner.Run(ctx, "eslint", []string{"--format", "json", target}, 120)
}

type RetireTool struct{}

func (t *RetireTool) Name() string { return "sast__retire" }
func (t *RetireTool) Description() string {
	return "Run retire.js to detect use of JavaScript libraries with known vulnerabilities."
}
func (t *RetireTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"path": map[string]string{"type": "string", "description": "Path containing JavaScript files to check"},
		},
		Required: []string{"path"},
	}
}
func (t *RetireTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	path := args["path"].(string)
	return runner.Run(ctx, "retire", []string{"--path", path, "--outputformat", "json"}, 120)
}
