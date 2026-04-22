package discovery

import (
	"context"

	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
	"github.com/SecDuckOps/duckops-mcp-server/internal/runner"
)

type SubfinderTool struct{}

func (t *SubfinderTool) Name() string { return "discovery__subfinder" }
func (t *SubfinderTool) Description() string {
	return "Enumerate subdomains for a target domain using subfinder. Returns discovered subdomains."
}
func (t *SubfinderTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"domain":  map[string]string{"type": "string", "description": "Target domain to enumerate subdomains for"},
			"timeout": map[string]interface{}{"type": "integer", "description": "Timeout in seconds (default: 120)", "default": 120},
		},
		Required: []string{"domain"},
	}
}
func (t *SubfinderTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	domain := args["domain"].(string)
	timeout := 120
	if v, ok := args["timeout"]; ok {
		timeout = int(v.(float64))
	}
	return runner.Run(ctx, "subfinder", []string{"-d", domain, "-silent"}, timeout)
}

type NaabuTool struct{}

func (t *NaabuTool) Name() string { return "discovery__naabu" }
func (t *NaabuTool) Description() string {
	return "Fast port scanning using naabu. Discovers open ports on target host."
}
func (t *NaabuTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"host":    map[string]string{"type": "string", "description": "Target host or IP to scan"},
			"ports":   map[string]string{"type": "string", "description": "Port range (e.g., '1-1000', 'top-100'). Default: top-100"},
			"timeout": map[string]interface{}{"type": "integer", "description": "Timeout in seconds (default: 120)", "default": 120},
		},
		Required: []string{"host"},
	}
}
func (t *NaabuTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	host := args["host"].(string)
	cmdArgs := []string{"-host", host, "-silent"}
	if ports, ok := args["ports"].(string); ok && ports != "" {
		cmdArgs = append(cmdArgs, "-p", ports)
	} else {
		cmdArgs = append(cmdArgs, "-top-ports", "100")
	}
	timeout := 120
	if v, ok := args["timeout"]; ok {
		timeout = int(v.(float64))
	}
	return runner.Run(ctx, "naabu", cmdArgs, timeout)
}

