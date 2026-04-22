package dast

import (
	"context"
	"fmt"

	"github.com/SecDuckOps/duckops-mcp-server/internal/runner"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/cliargs"
)

type NucleiTool struct{}

func (t *NucleiTool) Name() string { return "dast__nuclei" }
func (t *NucleiTool) Description() string {
	return "Run Nuclei vulnerability scanner with community templates. Fast, template-based vulnerability scanning."
}
func (t *NucleiTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"target":   map[string]string{"type": "string", "description": "Target URL or host to scan"},
			"tags":     map[string]string{"type": "string", "description": "Template tags filter (e.g., 'cve,owasp-top-10')"},
			"severity": map[string]string{"type": "string", "description": "Severity filter: info,low,medium,high,critical"},
		},
		Required: []string{"target"},
	}
}
func (t *NucleiTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	target := args["target"].(string)
	cmdArgs := []string{"-u", target, "-jsonl", "-silent", "-t", "/opt/nuclei-templates", "-duc"}
	if tags, ok := args["tags"].(string); ok && tags != "" {
		cmdArgs = append(cmdArgs, "-tags", tags)
	}
	if sev, ok := args["severity"].(string); ok && sev != "" {
		cmdArgs = append(cmdArgs, "-severity", sev)
	}
	return runner.Run(ctx, "nuclei", cmdArgs, 600)
}

type SqlmapTool struct{}

func (t *SqlmapTool) Name() string { return "dast__sqlmap" }
func (t *SqlmapTool) Description() string {
	return "Automatic SQL injection detection and exploitation using sqlmap."
}
func (t *SqlmapTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"url":     map[string]string{"type": "string", "description": "Target URL with query parameter to test (e.g., 'http://example.com/page?id=1')"},
			"options": map[string]string{"type": "string", "description": "Additional sqlmap flags (e.g., '--dbs --batch')"},
		},
		Required: []string{"url"},
	}
}
func (t *SqlmapTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	url := args["url"].(string)
	cmdArgs := []string{"-u", url, "--batch", "--output-dir=/tmp/sqlmap"}
	if opts, ok := args["options"].(string); ok && opts != "" {
		parsed, err := cliargs.Split(opts)
		if err != nil {
			return "", fmt.Errorf("invalid sqlmap options: %w", err)
		}
		cmdArgs = append(cmdArgs, parsed...)
	}
	return runner.Run(ctx, "sqlmap", cmdArgs, 300)
}

type WapitiTool struct{}

func (t *WapitiTool) Name() string { return "dast__wapiti" }
func (t *WapitiTool) Description() string {
	return "Web application vulnerability scanner using Wapiti. Tests for XSS, SQLi, file inclusion, and more."
}
func (t *WapitiTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"url":    map[string]string{"type": "string", "description": "Target URL to scan"},
			"format": map[string]string{"type": "string", "description": "Output format: json, html, txt. Default: json"},
		},
		Required: []string{"url"},
	}
}
func (t *WapitiTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	url := args["url"].(string)
	format := "json"
	if v, ok := args["format"].(string); ok && v != "" {
		format = v
	}
	return runner.Run(ctx, "wapiti", []string{"-u", url, "-f", format, "-o", "/tmp/wapiti_report"}, 600)
}
