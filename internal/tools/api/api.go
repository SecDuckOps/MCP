package api

import (
	"context"
	"fmt"
	"strings"

	"github.com/SecDuckOps/duckops-mcp-server/internal/runner"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/cliargs"
)

type HttpxTool struct{}

func (t *HttpxTool) Name() string { return "api__httpx" }
func (t *HttpxTool) Description() string {
	return "HTTP probing toolkit using httpx. Discovers live hosts, tech, status codes, content length, and more."
}
func (t *HttpxTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"targets": map[string]string{"type": "string", "description": "Comma-separated URLs or domains to probe"},
			"options": map[string]string{"type": "string", "description": "Additional httpx flags (e.g., '-tech-detect -status-code')"},
		},
		Required: []string{"targets"},
	}
}
func (t *HttpxTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	targets, err := splitTargets(args["targets"])
	if err != nil {
		return "", err
	}
	cmdArgs := []string{"-silent", "-json"}
	if opts, ok := args["options"].(string); ok && opts != "" {
		parsed, err := cliargs.Split(opts)
		if err != nil {
			return "", fmt.Errorf("invalid httpx options: %w", err)
		}
		cmdArgs = append(cmdArgs, parsed...)
	}
	return runner.RunWithInput(ctx, "httpx", append(cmdArgs, "-l", "-"), strings.Join(targets, "\n")+"\n", 120)
}

type ArjunTool struct{}

func (t *ArjunTool) Name() string { return "api__arjun" }
func (t *ArjunTool) Description() string {
	return "HTTP parameter discovery using Arjun. Finds hidden GET/POST parameters in web endpoints."
}
func (t *ArjunTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"url":    map[string]string{"type": "string", "description": "Target URL to find parameters for"},
			"method": map[string]string{"type": "string", "description": "HTTP method: GET, POST, JSON. Default: GET"},
		},
		Required: []string{"url"},
	}
}
func (t *ArjunTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	url := args["url"].(string)
	cmdArgs := []string{"-u", url, "--stable", "-oJ", "-"}
	if method, ok := args["method"].(string); ok && method != "" {
		cmdArgs = append(cmdArgs, "-m", method)
	}
	return runner.Run(ctx, "arjun", cmdArgs, 120)
}

type JWTToolTool struct{}

func (t *JWTToolTool) Name() string { return "api__jwt_tool" }
func (t *JWTToolTool) Description() string {
	return "JWT security analysis using jwt_tool. Tests JWT tokens for common vulnerabilities (none algorithm, key confusion, etc.)."
}
func (t *JWTToolTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"token": map[string]string{"type": "string", "description": "JWT token string to analyze"},
			"mode":  map[string]string{"type": "string", "description": "Test mode: 'at' for all tests, 'pb' for playbook. Default: at"},
		},
		Required: []string{"token"},
	}
}
func (t *JWTToolTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	token := args["token"].(string)
	mode := "at"
	if v, ok := args["mode"].(string); ok && v != "" {
		mode = v
	}
	return runner.Run(ctx, "jwt_tool", []string{token, "-M", mode, "--bare"}, 60)
}

func splitTargets(raw interface{}) ([]string, error) {
	targets, ok := raw.(string)
	if !ok || strings.TrimSpace(targets) == "" {
		return nil, fmt.Errorf("targets must be a non-empty string")
	}

	parts := strings.Split(targets, ",")
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		cleaned = append(cleaned, part)
	}
	if len(cleaned) == 0 {
		return nil, fmt.Errorf("targets must include at least one hostname or URL")
	}
	return cleaned, nil
}
