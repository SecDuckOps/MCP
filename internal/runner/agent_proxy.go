package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// AgentRun forwards the execution to the DuckOps Agent REST API.
func AgentRun(ctx context.Context, name string, args []string, timeout int) (string, error) {
	reqBody := map[string]interface{}{
		"name":    name,
		"args":    args,
		"timeout": timeout,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	client := &http.Client{Timeout: time.Duration(timeout+5) * time.Second}

	var resp *http.Response
	var err error
	var lastErr error
	for _, agentURL := range agentURLs() {
		req, reqErr := http.NewRequestWithContext(ctx, "POST", agentURL, bytes.NewReader(bodyBytes))
		if reqErr != nil {
			lastErr = reqErr
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err = client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		break
	}
	if err != nil {
		return "", fmt.Errorf("failed to reach Agent API: %w", lastErr)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("agent returned HTTP %d", resp.StatusCode)
	}

	var result struct {
		Output string `json:"output"`
		Error  string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("invalid agent response: %w", err)
	}

	if result.Error != "" {
		return result.Output, fmt.Errorf("agent execution failed: %s", result.Error)
	}

	return result.Output, nil
}

func agentURLs() []string {
	if explicit := os.Getenv("DUCKOPS_AGENT_URL"); explicit != "" {
		return []string{explicit}
	}
	return []string{
		"http://host.docker.internal:4096/v1/tools/execute",
		"http://172.17.0.1:4096/v1/tools/execute",
		"http://127.0.0.1:4096/v1/tools/execute",
		"http://host.docker.internal:4096/v1/tools/execute",
		"http://172.17.0.1:4096/v1/tools/execute",
	}
}
