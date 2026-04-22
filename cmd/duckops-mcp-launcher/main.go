package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	defaultPullPolicy     = "missing"
	defaultNetwork        = "bridge"
	defaultWorkspaceMount = "/workspace"
	defaultCacheMount     = "/var/lib/duckops"
)

var (
	lookPath   = exec.LookPath
	runCommand = func(name string, args ...string) (string, error) {
		cmd := exec.Command(name, args...)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	runAttachedCommand = func(name string, args ...string) error {
		cmd := exec.Command(name, args...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	launcherGOOS   = runtime.GOOS
	launcherGetenv = os.Getenv
	launcherSleep  = time.Sleep
)

type stringListFlag []string

func (f *stringListFlag) String() string {
	return strings.Join(*f, ",")
}

func (f *stringListFlag) Set(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.New("flag value cannot be empty")
	}
	*f = append(*f, value)
	return nil
}

type launcherConfig struct {
	image            string
	workspace        string
	cacheDir         string
	pullPolicy       string
	network          string
	workspaceMount   string
	containerWorkdir string
	cacheMount       string
	readOnlyRootFS   bool
	env              []string
	extraArgs        []string
}

func main() {
	cfg, err := parseFlags(os.Args[1:])
	if err != nil {
		fatal(err)
	}

	if err := cfg.prepare(); err != nil {
		fatal(err)
	}
	if err := cfg.ensureDockerAvailable(); err != nil {
		fatal(err)
	}
	if err := cfg.ensureDockerImage(); err != nil {
		fatal(err)
	}
	if err := cfg.runDockerServer(); err != nil {
		fatal(fmt.Errorf("docker mcp failed: %w", err))
	}
}

func parseFlags(args []string) (*launcherConfig, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("cannot determine user home: %w", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("cannot determine working directory: %w", err)
	}

	cfg := &launcherConfig{}
	var envVars stringListFlag
	var extraArgs stringListFlag

	fs := flag.NewFlagSet("duckops-mcp-launcher", flag.ContinueOnError)
	fs.SetOutput(bytes.NewBuffer(nil))
	fs.StringVar(&cfg.image, "image", "", "registry image reference for duckops-mcp-server")
	fs.StringVar(&cfg.workspace, "workspace", cwd, "workspace directory to mount inside docker")
	fs.StringVar(&cfg.cacheDir, "cache-dir", filepath.Join(home, ".duckops", "data", "mcp-cache", "duckops-mcp-server"), "host cache directory for docker-backed runs")
	fs.StringVar(&cfg.pullPolicy, "pull-policy", defaultPullPolicy, "image pull policy: missing | always | never")
	fs.StringVar(&cfg.network, "network", defaultNetwork, "docker network mode: bridge | none | host")
	fs.StringVar(&cfg.workspaceMount, "workspace-mount", defaultWorkspaceMount, "workspace mount path inside the container")
	fs.StringVar(&cfg.containerWorkdir, "container-workdir", "", "working directory inside the container")
	fs.StringVar(&cfg.cacheMount, "cache-mount", defaultCacheMount, "writable cache mount path inside the container")
	fs.BoolVar(&cfg.readOnlyRootFS, "read-only-rootfs", true, "run the container with a read-only root filesystem")
	fs.Var(&envVars, "env", "environment variable passed through to the container (KEY=VALUE)")
	fs.Var(&extraArgs, "extra-arg", "additional docker run argument")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	cfg.image = strings.TrimSpace(cfg.image)
	if cfg.image == "" {
		return nil, errors.New("--image is required")
	}

	absWorkspace, err := filepath.Abs(cfg.workspace)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w", err)
	}
	cfg.workspace = absWorkspace
	cfg.cacheDir = expandHome(cfg.cacheDir)
	cfg.pullPolicy = normalizePullPolicy(cfg.pullPolicy)
	cfg.network = normalizeNetwork(cfg.network)
	cfg.workspaceMount = normalizeMountPath(cfg.workspaceMount, defaultWorkspaceMount)
	cfg.containerWorkdir = normalizeMountPath(cfg.containerWorkdir, cfg.workspaceMount)
	cfg.cacheMount = normalizeMountPath(cfg.cacheMount, defaultCacheMount)
	cfg.env = []string(envVars)
	cfg.extraArgs = []string(extraArgs)

	for _, envVar := range cfg.env {
		if !strings.Contains(envVar, "=") {
			return nil, fmt.Errorf("invalid --env value %q: expected KEY=VALUE", envVar)
		}
	}

	return cfg, nil
}

func (c *launcherConfig) prepare() error {
	if err := os.MkdirAll(c.cacheDir, 0o755); err != nil {
		return fmt.Errorf("create cache dir: %w", err)
	}
	return nil
}

func (c *launcherConfig) ensureDockerAvailable() error {
	if _, err := lookPath("docker"); err != nil {
		return errors.New("docker unavailable: docker CLI not found. Install Docker Engine or Docker Desktop and retry")
	}

	ok, detail, failureKind := dockerReady()
	if ok {
		return nil
	}
	if failureKind == dockerFailurePermissionDenied {
		return dockerPermissionError()
	}

	_, _ = tryStartDocker()
	for i := 0; i < 15; i++ {
		launcherSleep(2 * time.Second)
		ok, detail, failureKind = dockerReady()
		if ok {
			return nil
		}
		if failureKind == dockerFailurePermissionDenied {
			return dockerPermissionError()
		}
	}

	return fmt.Errorf("docker unavailable: %s", trimDockerDetail(detail))
}

type dockerFailureKind int

const (
	dockerFailureUnknown dockerFailureKind = iota
	dockerFailurePermissionDenied
)

func dockerReady() (bool, string, dockerFailureKind) {
	out, err := runCommand("docker", "info")
	if err == nil {
		return true, "", dockerFailureUnknown
	}

	detail := trimDockerDetail(out)
	if isPermissionDenied(detail) {
		return false, detail, dockerFailurePermissionDenied
	}
	return false, detail, dockerFailureUnknown
}

func tryStartDocker() (bool, error) {
	switch launcherGOOS {
	case "linux":
		if _, err := runCommand("systemctl", "start", "docker"); err == nil {
			return true, nil
		}
		if _, err := runCommand("service", "docker", "start"); err == nil {
			return true, nil
		}
		return false, errors.New("unable to start the docker daemon automatically on linux")
	case "darwin":
		if _, err := runCommand("open", "-gj", "-a", "Docker"); err != nil {
			return false, fmt.Errorf("failed to open Docker Desktop: %w", err)
		}
		return true, nil
	case "windows":
		exePath := filepath.Join(launcherGetenv("ProgramFiles"), "Docker", "Docker", "Docker Desktop.exe")
		if strings.TrimSpace(exePath) == "" {
			exePath = `C:\Program Files\Docker\Docker\Docker Desktop.exe`
		}
		if _, err := runCommand("cmd", "/c", "start", "", exePath); err != nil {
			return false, fmt.Errorf("failed to open Docker Desktop: %w", err)
		}
		return true, nil
	default:
		return false, fmt.Errorf("docker auto-start is unsupported on %q", launcherGOOS)
	}
}

func (c *launcherConfig) ensureDockerImage() error {
	policy := normalizePullPolicy(c.pullPolicy)

	if policy != "always" {
		if _, err := runCommand("docker", "image", "inspect", c.image); err == nil {
			return nil
		} else if policy == "never" {
			return fmt.Errorf("image pull failed: docker image %q is not present locally and pull_policy=never", c.image)
		}
	}

	if out, err := runCommand("docker", "pull", c.image); err != nil {
		detail := trimDockerDetail(out)
		if detail == "" {
			return fmt.Errorf("image pull failed for %q", c.image)
		}
		return fmt.Errorf("image pull failed for %q: %s", c.image, detail)
	}
	return nil
}

func (c *launcherConfig) runDockerServer() error {
	return runAttachedCommand("docker", c.dockerRunArgs()...)
}

func (c *launcherConfig) dockerRunArgs() []string {
	args := []string{
		"run", "--rm", "-i",
		"--pull=never",
		"--network=" + normalizeNetwork(c.network),
		"--add-host=host.docker.internal:host-gateway",
		"--mount", fmt.Sprintf("type=bind,src=%s,dst=%s,readonly", c.workspace, c.workspaceMount),
		"--mount", fmt.Sprintf("type=bind,src=%s,dst=%s", c.cacheDir, c.cacheMount),
		"--workdir", c.containerWorkdir,
	}
	if c.readOnlyRootFS {
		args = append(args,
			"--read-only",
			"--tmpfs", "/tmp:rw,noexec,nosuid,size=256m",
			"--tmpfs", "/var/tmp:rw,noexec,nosuid,size=64m",
			"--tmpfs", "/home/duckops/.local/share:rw,nosuid,size=256m,uid=1000,gid=1000,mode=0755",
			"--tmpfs", "/home/duckops/.pki:rw,nosuid,size=64m,uid=1000,gid=1000,mode=0755",
		)
	}
	for _, envVar := range c.env {
		args = append(args, "-e", envVar)
	}
	args = append(args, c.extraArgs...)
	args = append(args, c.image)
	return args
}

func normalizePullPolicy(policy string) string {
	switch strings.ToLower(strings.TrimSpace(policy)) {
	case "", defaultPullPolicy:
		return defaultPullPolicy
	case "always", "never":
		return strings.ToLower(strings.TrimSpace(policy))
	default:
		return defaultPullPolicy
	}
}

func normalizeNetwork(network string) string {
	switch strings.ToLower(strings.TrimSpace(network)) {
	case "", defaultNetwork:
		return defaultNetwork
	case "none", "host":
		return strings.ToLower(strings.TrimSpace(network))
	default:
		return defaultNetwork
	}
}

func normalizeMountPath(path string, fallback string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return fallback
	}
	if !strings.HasPrefix(path, "/") {
		return fallback
	}
	return path
}

func isPermissionDenied(detail string) bool {
	detail = strings.ToLower(strings.TrimSpace(detail))
	return strings.Contains(detail, "permission denied")
}

func dockerPermissionError() error {
	if launcherGOOS == "linux" {
		return errors.New("docker permission denied: the current user cannot access the docker daemon. Add the user to the docker group, then log out and log back in")
	}
	return errors.New("docker permission denied: Docker Desktop is installed, but the current user cannot access the docker daemon")
}

func trimDockerDetail(detail string) string {
	detail = strings.TrimSpace(detail)
	if detail == "" {
		return "docker daemon is not ready"
	}
	lines := strings.Split(detail, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Join(lines, " ")
}

func expandHome(path string) string {
	if path == "" || !strings.HasPrefix(path, "~") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if path == "~" {
		return home
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~/"))
}

func fatal(err error) {
	if err == nil {
		os.Exit(0)
	}
	msg := strings.TrimSpace(err.Error())
	if msg != "" {
		var buf bytes.Buffer
		buf.WriteString("[duckops-mcp-launcher] ")
		buf.WriteString(msg)
		if !strings.HasSuffix(msg, "\n") {
			buf.WriteByte('\n')
		}
		_, _ = os.Stderr.Write(buf.Bytes())
	}
	os.Exit(1)
}
