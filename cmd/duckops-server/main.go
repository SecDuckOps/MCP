package main

import (
	"log"
	"os"

	"github.com/SecDuckOps/duckops-mcp-server/internal/mcp"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/api"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/compliance"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/container"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/dast"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/discovery"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/iac"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/pentest"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/proxy"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/sast"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/sca"
	"github.com/SecDuckOps/duckops-mcp-server/internal/tools/secrets"
)

func main() {
	// Logs go to stderr so they don't interfere with JSON-RPC on stdout
	log.SetOutput(os.Stderr)
	log.SetPrefix("[duckops-mcp] ")

	registry := tools.NewRegistry()

	// Phase 0: Asset Discovery
	registry.Register(&discovery.SubfinderTool{}, "subfinder")
	registry.Register(&discovery.NaabuTool{}, "naabu")

	// Phase 3: SAST
	registry.Register(&sast.SemgrepTool{}, "semgrep")
	registry.Register(&sast.GosecTool{}, "gosec")
	registry.Register(&sast.BanditTool{}, "bandit")
	registry.Register(&sast.ESLintTool{}, "eslint")
	registry.Register(&sast.RetireTool{}, "retire")

	// Phase 4: SCA + SBOM
	registry.Register(&sca.TrivyFSTool{}, "trivy")
	registry.Register(&sca.SyftTool{}, "syft")

	// Phase 5: Secrets Detection
	registry.Register(&secrets.GitleaksTool{}, "gitleaks")
	registry.Register(&secrets.TrufflehogTool{}, "trufflehog")

	// Phase 6: API Security Testing
	registry.Register(&api.HttpxTool{}, "httpx")
	registry.Register(&api.ArjunTool{}, "arjun")
	registry.Register(&api.JWTToolTool{}, "jwt_tool")

	// Phase 7: DAST
	registry.Register(&dast.NucleiTool{}, "nuclei")
	registry.Register(&dast.SqlmapTool{}, "sqlmap")
	registry.Register(&dast.WapitiTool{}, "wapiti")

	// Phase 7b: Caido Proxy Integration
	registry.Register(&proxy.CaidoListRequestsTool{}, "caido-cli")
	registry.Register(&proxy.CaidoViewRequestTool{}, "caido-cli")
	registry.Register(&proxy.CaidoSendRequestTool{}, "caido-cli")
	registry.Register(&proxy.CaidoSitemapTool{}, "caido-cli")

	// Phase 8: Container Security
	registry.Register(&container.TrivyImageTool{}, "trivy")
	registry.Register(&container.DockerBenchTool{}, "docker-bench-security")

	// Phase 9: IaC + Cloud Posture
	registry.Register(&iac.CheckovTool{}, "checkov")
	registry.Register(&iac.TfsecTool{}, "tfsec")

	// Phase 10: Penetration Testing
	registry.Register(&pentest.NmapTool{}, "nmap")
	registry.Register(&pentest.GobusterTool{}, "gobuster")
	registry.Register(&pentest.FfufTool{}, "ffuf")
	registry.Register(&pentest.KatanaTool{}, "katana")

	// Phase 12: Compliance & Reporting (no external binary needed)
	registry.RegisterAlways(&compliance.CVSSReportTool{})

	log.Printf("DuckOps MCP Server started with %d tools registered", registry.Count())

	handler := mcp.NewHandler(registry)
	server := mcp.NewServer(handler)

	if err := server.Run(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
