package secrets

import (
	"context"

	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
	"github.com/SecDuckOps/duckops-mcp-server/internal/runner"
)

type GitleaksTool struct{}

func (t *GitleaksTool) Name() string { return "secrets__gitleaks" }
func (t *GitleaksTool) Description() string {
	return "Scan git repositories or directories for hardcoded secrets and credentials using Gitleaks."
}
func (t *GitleaksTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"path":   map[string]string{"type": "string", "description": "Path to scan (git repo or directory)"},
			"format": map[string]string{"type": "string", "description": "Output format: json, csv, sarif. Default: json"},
		},
		Required: []string{"path"},
	}
}
func (t *GitleaksTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	path := args["path"].(string)
	format := "json"
	if v, ok := args["format"].(string); ok && v != "" {
		format = v
	}
	return runner.Run(ctx, "gitleaks", []string{"detect", "--source", path, "--report-format", format, "--no-banner", "-v"}, 300)
}

type TrufflehogTool struct{}

func (t *TrufflehogTool) Name() string { return "secrets__trufflehog" }
func (t *TrufflehogTool) Description() string {
	return "Deep secrets scanning using TruffleHog. Scans git history, filesystems, S3 buckets, etc. for leaked credentials."
}
func (t *TrufflehogTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"target":    map[string]string{"type": "string", "description": "Scan target: git repo URL or filesystem path"},
			"scan_type": map[string]string{"type": "string", "description": "Type of scan: git, filesystem. Default: filesystem"},
		},
		Required: []string{"target"},
	}
}
func (t *TrufflehogTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	target := args["target"].(string)
	scanType := "filesystem"
	if v, ok := args["scan_type"].(string); ok && v != "" {
		scanType = v
	}
	return runner.Run(ctx, "trufflehog", []string{scanType, target, "--json"}, 300)
}

