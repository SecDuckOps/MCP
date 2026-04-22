package iac

import (
	"context"

	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
	"github.com/SecDuckOps/duckops-mcp-server/internal/runner"
)

type CheckovTool struct{}

func (t *CheckovTool) Name() string { return "iac__checkov" }
func (t *CheckovTool) Description() string {
	return "Scan Infrastructure as Code (Terraform, CloudFormation, Kubernetes, Dockerfile) for misconfigurations using Checkov."
}
func (t *CheckovTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"path":      map[string]string{"type": "string", "description": "Directory containing IaC files to scan"},
			"framework": map[string]string{"type": "string", "description": "Framework: terraform, cloudformation, kubernetes, dockerfile, all. Default: all"},
		},
		Required: []string{"path"},
	}
}
func (t *CheckovTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	path := args["path"].(string)
	cmdArgs := []string{"-d", path, "-o", "json", "--compact"}
	if fw, ok := args["framework"].(string); ok && fw != "" {
		cmdArgs = append(cmdArgs, "--framework", fw)
	}
	return runner.Run(ctx, "checkov", cmdArgs, 300)
}

type TfsecTool struct{}

func (t *TfsecTool) Name() string { return "iac__tfsec" }
func (t *TfsecTool) Description() string {
	return "Scan Terraform files for security issues using tfsec."
}
func (t *TfsecTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"path": map[string]string{"type": "string", "description": "Directory containing Terraform files"},
		},
		Required: []string{"path"},
	}
}
func (t *TfsecTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	path := args["path"].(string)
	return runner.Run(ctx, "tfsec", []string{path, "--format", "json"}, 120)
}

