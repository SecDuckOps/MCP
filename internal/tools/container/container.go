package container

import (
	"context"

	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
	"github.com/SecDuckOps/duckops-mcp-server/internal/runner"
)

type TrivyImageTool struct{}

func (t *TrivyImageTool) Name() string { return "container__trivy_image" }
func (t *TrivyImageTool) Description() string {
	return "Scan Docker container images for vulnerabilities using Trivy."
}
func (t *TrivyImageTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"image":    map[string]string{"type": "string", "description": "Docker image name (e.g., 'nginx:latest', 'myapp:v1')"},
			"severity": map[string]string{"type": "string", "description": "Minimum severity: LOW,MEDIUM,HIGH,CRITICAL. Default: MEDIUM"},
		},
		Required: []string{"image"},
	}
}
func (t *TrivyImageTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	image := args["image"].(string)
	cmdArgs := []string{"image", "--format", "json"}
	if sev, ok := args["severity"].(string); ok && sev != "" {
		cmdArgs = append(cmdArgs, "--severity", sev)
	} else {
		cmdArgs = append(cmdArgs, "--severity", "MEDIUM,HIGH,CRITICAL")
	}
	cmdArgs = append(cmdArgs, image)
	return runner.Run(ctx, "trivy", cmdArgs, 300)
}

type DockerBenchTool struct{}

func (t *DockerBenchTool) Name() string { return "container__docker_bench" }
func (t *DockerBenchTool) Description() string {
	return "Run Docker Bench for Security — CIS Docker Benchmark checks on the host Docker configuration."
}
func (t *DockerBenchTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type:       "object",
		Properties: map[string]interface{}{},
	}
}
func (t *DockerBenchTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	return runner.Run(ctx, "docker-bench-security", []string{"-l", "/tmp/docker-bench.log"}, 120)
}

