package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// MaxOutputSize limits output to 5MB to prevent LLM context overflow.
	MaxOutputSize = 5 * 1024 * 1024
	// DefaultTimeout is the default command execution timeout.
	DefaultTimeout = 300 * time.Second
)

// Result holds the output of a command execution.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
	TimedOut bool
}

// IsAvailable returns true if the tool exists in the container's PATH.
func IsAvailable(name string) bool {
	_, ok := resolveCommand(name)
	return ok
}

// Run executes a command locally if available, or falls back to forwarding it
// to the DuckOps Agent API. This allows the MCP server to use tools installed
// inside its own Docker container while still allowing the Agent to handle
// tools it knows about.
func Run(ctx context.Context, name string, args []string, timeoutSeconds int) (string, error) {
	// 1. Try local execution first (since tools are in the Docker image)
	if IsAvailable(name) {
		return LocalRun(ctx, name, args, timeoutSeconds)
	}

	// 2. Fallback to Agent API if tool is not local
	return AgentRun(ctx, name, args, timeoutSeconds)
}

// RunWithInput executes a command with stdin content when the binary is
// available locally. Tools that depend on piped stdin should be bundled in the
// image rather than forwarded to the agent API.
func RunWithInput(ctx context.Context, name string, args []string, input string, timeoutSeconds int) (string, error) {
	if IsAvailable(name) {
		return LocalRunWithInput(ctx, name, args, input, timeoutSeconds)
	}
	return "", fmt.Errorf("command %s is not available locally for stdin-backed execution", name)
}

func formatResult(r Result) string {
	var sb strings.Builder
	if r.Stdout != "" {
		sb.WriteString(r.Stdout)
	}
	if r.Stderr != "" {
		if sb.Len() > 0 {
			sb.WriteString("\n--- STDERR ---\n")
		}
		sb.WriteString(r.Stderr)
	}
	if r.TimedOut {
		sb.WriteString("\n[TIMED OUT]")
	}
	return sb.String()
}

// limitWriter wraps an io.Writer and stops writing after limit bytes.
type limitWriter struct {
	w     *bytes.Buffer
	limit int
	n     int
}

func (lw *limitWriter) Write(p []byte) (int, error) {
	remaining := lw.limit - lw.n
	if remaining <= 0 {
		return len(p), nil // discard silently
	}
	if len(p) > remaining {
		p = p[:remaining]
	}
	n, err := lw.w.Write(p)
	lw.n += n
	return n, err
}

func resolveCommand(name string) (string, bool) {
	if strings.TrimSpace(name) == "" {
		return "", false
	}

	if strings.ContainsRune(name, filepath.Separator) {
		if isExecutableFile(name) {
			return name, true
		}
		return "", false
	}

	if resolved, err := exec.LookPath(name); err == nil {
		return resolved, true
	}

	for _, dir := range duckopsToolSearchPaths() {
		candidate := filepath.Join(dir, name)
		if isExecutableFile(candidate) {
			return candidate, true
		}
	}
	return "", false
}

func duckopsToolSearchPaths() []string {
	seen := make(map[string]struct{})
	paths := make([]string, 0, 16)

	add := func(dir string) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			return
		}
		if _, ok := seen[dir]; ok {
			return
		}
		seen[dir] = struct{}{}
		paths = append(paths, dir)
	}

	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		add(dir)
	}

	add("/usr/local/bin")
	add("/usr/bin")
	add("/bin")
	add("/home/duckops/go/bin")
	add("/home/duckops/.local/bin")
	add("/home/duckops/.npm-global/bin")

	return paths
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return info.Mode()&0o111 != 0
}
