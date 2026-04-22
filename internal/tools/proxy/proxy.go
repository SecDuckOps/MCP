package proxy

import (
	"context"
	"fmt"
	"strings"

	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
	"github.com/SecDuckOps/duckops-mcp-server/internal/runner"
)

// --- Caido Proxy Tools ---

type CaidoListRequestsTool struct{}

func (t *CaidoListRequestsTool) Name() string { return "dast__caido_list_requests" }
func (t *CaidoListRequestsTool) Description() string {
	return "List captured HTTP requests from the Caido proxy. Filter by host, method, status code, or path."
}
func (t *CaidoListRequestsTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"filter": map[string]string{"type": "string", "description": "Filter expression (e.g., 'host:example.com method:POST')"},
			"limit":  map[string]interface{}{"type": "integer", "description": "Max results to return. Default: 50", "default": 50},
		},
	}
}
func (t *CaidoListRequestsTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	cmdArgs := []string{"requests", "list", "--format", "json"}
	if filter, ok := args["filter"].(string); ok && filter != "" {
		cmdArgs = append(cmdArgs, "--filter", filter)
	}
	limit := 50
	if v, ok := args["limit"].(float64); ok {
		limit = int(v)
	}
	cmdArgs = append(cmdArgs, "--limit", fmt.Sprintf("%d", limit))
	return runner.Run(ctx, "caido-cli", cmdArgs, 30)
}

type CaidoViewRequestTool struct{}

func (t *CaidoViewRequestTool) Name() string { return "dast__caido_view_request" }
func (t *CaidoViewRequestTool) Description() string {
	return "View full details (headers + body) of a specific captured HTTP request/response from Caido proxy."
}
func (t *CaidoViewRequestTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"request_id": map[string]string{"type": "string", "description": "The ID of the request to view"},
		},
		Required: []string{"request_id"},
	}
}
func (t *CaidoViewRequestTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	id := args["request_id"].(string)
	return runner.Run(ctx, "caido-cli", []string{"requests", "get", id, "--format", "json"}, 15)
}

type CaidoSendRequestTool struct{}

func (t *CaidoSendRequestTool) Name() string { return "dast__caido_send_request" }
func (t *CaidoSendRequestTool) Description() string {
	return "Send a new HTTP request through the Caido proxy. The request and response will be captured."
}
func (t *CaidoSendRequestTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"url":     map[string]string{"type": "string", "description": "Target URL"},
			"method":  map[string]string{"type": "string", "description": "HTTP method (GET, POST, PUT, DELETE). Default: GET"},
			"headers": map[string]string{"type": "string", "description": "Custom headers as 'Key: Value' lines"},
			"body":    map[string]string{"type": "string", "description": "Request body (for POST/PUT)"},
		},
		Required: []string{"url"},
	}
}
func (t *CaidoSendRequestTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	url := args["url"].(string)
	method := "GET"
	if v, ok := args["method"].(string); ok && v != "" {
		method = v
	}
	cmdArgs := []string{"requests", "send", "--url", url, "--method", method, "--format", "json"}
	if h, ok := args["headers"].(string); ok && h != "" {
		for _, header := range strings.Split(h, "\n") {
			header = strings.TrimSpace(header)
			if header != "" {
				cmdArgs = append(cmdArgs, "-H", header)
			}
		}
	}
	if body, ok := args["body"].(string); ok && body != "" {
		cmdArgs = append(cmdArgs, "--data", body)
	}
	return runner.Run(ctx, "caido-cli", cmdArgs, 30)
}

type CaidoSitemapTool struct{}

func (t *CaidoSitemapTool) Name() string { return "dast__caido_sitemap" }
func (t *CaidoSitemapTool) Description() string {
	return "List the sitemap entries discovered by the Caido proxy from captured traffic."
}
func (t *CaidoSitemapTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"host": map[string]string{"type": "string", "description": "Filter sitemap by host"},
		},
	}
}
func (t *CaidoSitemapTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	cmdArgs := []string{"sitemap", "list", "--format", "json"}
	if host, ok := args["host"].(string); ok && host != "" {
		cmdArgs = append(cmdArgs, "--host", host)
	}
	return runner.Run(ctx, "caido-cli", cmdArgs, 15)
}

