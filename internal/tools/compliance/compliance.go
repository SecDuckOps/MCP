package compliance

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
)

// VulnReport is a CVSS v3.1 structured vulnerability report.
type VulnReport struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Severity    string  `json:"severity"`
	CVSSScore   float64 `json:"cvss_score"`
	CVSSVector  string  `json:"cvss_vector"`
	CWE         string  `json:"cwe_id"`
	Evidence    string  `json:"evidence"`
	Remediation string  `json:"remediation"`
	Timestamp   string  `json:"timestamp"`
}

type CVSSReportTool struct{}

func (t *CVSSReportTool) Name() string { return "compliance__create_vuln_report" }
func (t *CVSSReportTool) Description() string {
	return "Create a structured vulnerability report with CVSS v3.1 scoring. Saves report as JSON file."
}
func (t *CVSSReportTool) Schema() tools.InputSchema {
	return tools.InputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"title":       map[string]string{"type": "string", "description": "Vulnerability title"},
			"description": map[string]string{"type": "string", "description": "Detailed vulnerability description"},
			"severity":    map[string]string{"type": "string", "description": "Severity: critical, high, medium, low, info"},
			"cvss_score":  map[string]interface{}{"type": "number", "description": "CVSS v3.1 base score (0.0-10.0)"},
			"cvss_vector": map[string]string{"type": "string", "description": "CVSS v3.1 vector string"},
			"cwe_id":      map[string]string{"type": "string", "description": "CWE identifier (e.g., CWE-79)"},
			"evidence":    map[string]string{"type": "string", "description": "Proof of vulnerability"},
			"remediation": map[string]string{"type": "string", "description": "Recommended fix"},
		},
		Required: []string{"title", "severity", "description"},
	}
}
func (t *CVSSReportTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	report := VulnReport{
		Title:       args["title"].(string),
		Description: args["description"].(string),
		Severity:    args["severity"].(string),
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	}
	if v, ok := args["cvss_score"].(float64); ok {
		report.CVSSScore = v
	}
	if v, ok := args["cvss_vector"].(string); ok {
		report.CVSSVector = v
	}
	if v, ok := args["cwe_id"].(string); ok {
		report.CWE = v
	}
	if v, ok := args["evidence"].(string); ok {
		report.Evidence = v
	}
	if v, ok := args["remediation"].(string); ok {
		report.Remediation = v
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal report: %w", err)
	}

	filename := fmt.Sprintf("/tmp/vuln_report_%s.json", time.Now().Format("20060102_150405"))
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write report: %w", err)
	}

	return fmt.Sprintf("Report saved to %s\n\n%s", filename, string(data)), nil
}
