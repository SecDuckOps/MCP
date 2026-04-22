package sca

import (
	"context"

	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
	"github.com/SecDuckOps/duckops-mcp-server/internal/runner"
)

type TrivyFSTool struct{}

func (t *TrivyFSTool) Name() string { return "sca__trivy_fs" }
func (t *TrivyFSTool) Description() string {
	return "Scan filesystem/project for vulnerable dependencies using Trivy. Detects CVEs in package manifests (package.json, go.mod, requirements.txt, etc.)."
}
func (t *TrivyFSTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"path":     map[string]string{"type": "string", "description": "Directory path to scan for dependency vulnerabilities"},
			"severity": map[string]string{"type": "string", "description": "Minimum severity filter (UNKNOWN,LOW,MEDIUM,HIGH,CRITICAL). Default: MEDIUM"},
		},
		Required: []string{"path"},
	}
}
func (t *TrivyFSTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	path := args["path"].(string)
	cmdArgs := []string{"fs", "--format", "json", "--scanners", "vuln"}
	if sev, ok := args["severity"].(string); ok && sev != "" {
		cmdArgs = append(cmdArgs, "--severity", sev)
	} else {
		cmdArgs = append(cmdArgs, "--severity", "MEDIUM,HIGH,CRITICAL")
	}
	cmdArgs = append(cmdArgs, path)
	return runner.Run(ctx, "trivy", cmdArgs, 300)
}

type SyftTool struct{}

func (t *SyftTool) Name() string { return "sca__syft_sbom" }
func (t *SyftTool) Description() string {
	return "Generate a Software Bill of Materials (SBOM) using Syft. Lists all packages and dependencies."
}
func (t *SyftTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"path":   map[string]string{"type": "string", "description": "Directory or container image to generate SBOM for"},
			"format": map[string]string{"type": "string", "description": "Output format: spdx-json, cyclonedx-json, json. Default: json"},
		},
		Required: []string{"path"},
	}
}
func (t *SyftTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	path := args["path"].(string)
	format := "json"
	if v, ok := args["format"].(string); ok && v != "" {
		format = v
	}
	return runner.Run(ctx, "syft", []string{"scan", path, "-o", format}, 300)
}

