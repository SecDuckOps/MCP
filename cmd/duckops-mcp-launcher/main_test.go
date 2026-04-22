package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func restoreLauncherHooks() func() {
	origLookPath := lookPath
	origRunCommand := runCommand
	origRunAttachedCommand := runAttachedCommand
	origLauncherGOOS := launcherGOOS
	origLauncherGetenv := launcherGetenv
	origLauncherSleep := launcherSleep

	return func() {
		lookPath = origLookPath
		runCommand = origRunCommand
		runAttachedCommand = origRunAttachedCommand
		launcherGOOS = origLauncherGOOS
		launcherGetenv = origLauncherGetenv
		launcherSleep = origLauncherSleep
	}
}

func TestEnsureDockerAvailableFailsWhenDockerMissing(t *testing.T) {
	t.Cleanup(restoreLauncherHooks())

	lookPath = func(file string) (string, error) {
		return "", errors.New("not found")
	}

	err := (&launcherConfig{}).ensureDockerAvailable()
	if err == nil {
		t.Fatal("expected docker availability check to fail")
	}
	if !strings.Contains(err.Error(), "docker unavailable") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEnsureDockerAvailableReportsPermissionDenied(t *testing.T) {
	t.Cleanup(restoreLauncherHooks())

	lookPath = func(file string) (string, error) {
		return "/usr/bin/docker", nil
	}
	runCommand = func(name string, args ...string) (string, error) {
		return "permission denied while trying to connect to the Docker daemon socket", errors.New("exit status 1")
	}
	launcherGOOS = "linux"

	err := (&launcherConfig{}).ensureDockerAvailable()
	if err == nil {
		t.Fatal("expected docker availability check to fail")
	}
	if !strings.Contains(err.Error(), "docker permission denied") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEnsureDockerAvailableStartsDaemonAndRetries(t *testing.T) {
	t.Cleanup(restoreLauncherHooks())

	lookPath = func(file string) (string, error) {
		return "/usr/bin/docker", nil
	}
	launcherGOOS = "linux"
	launcherSleep = func(time.Duration) {}

	dockerInfoCalls := 0
	runCommand = func(name string, args ...string) (string, error) {
		switch {
		case name == "docker" && len(args) == 1 && args[0] == "info":
			dockerInfoCalls++
			if dockerInfoCalls == 1 {
				return "Cannot connect to the Docker daemon", errors.New("exit status 1")
			}
			return "Server Version: 29.3.0", nil
		case name == "systemctl" && len(args) == 2 && args[0] == "start" && args[1] == "docker":
			return "", nil
		default:
			return "", errors.New("unexpected command")
		}
	}

	if err := (&launcherConfig{}).ensureDockerAvailable(); err != nil {
		t.Fatalf("expected docker availability check to recover, got %v", err)
	}
}

func TestEnsureDockerImagePullsMissingImage(t *testing.T) {
	t.Cleanup(restoreLauncherHooks())

	var calls []string
	runCommand = func(name string, args ...string) (string, error) {
		calls = append(calls, name+" "+strings.Join(args, " "))
		switch {
		case name == "docker" && len(args) >= 3 && args[0] == "image" && args[1] == "inspect":
			return "", errors.New("exit status 1")
		case name == "docker" && len(args) == 2 && args[0] == "pull":
			return "pulled", nil
		default:
			return "", errors.New("unexpected command")
		}
	}

	cfg := &launcherConfig{
		image:      "ghcr.io/example/duckops-mcp-server:latest",
		pullPolicy: "missing",
	}
	if err := cfg.ensureDockerImage(); err != nil {
		t.Fatalf("expected docker image pull to succeed, got %v", err)
	}
	if len(calls) != 2 {
		t.Fatalf("expected inspect then pull, got %v", calls)
	}
}

func TestEnsureDockerImageFailsWhenPullFails(t *testing.T) {
	t.Cleanup(restoreLauncherHooks())

	runCommand = func(name string, args ...string) (string, error) {
		switch {
		case name == "docker" && len(args) >= 3 && args[0] == "image" && args[1] == "inspect":
			return "", errors.New("exit status 1")
		case name == "docker" && len(args) == 2 && args[0] == "pull":
			return "pull access denied", errors.New("exit status 1")
		default:
			return "", errors.New("unexpected command")
		}
	}

	cfg := &launcherConfig{
		image:      "ghcr.io/example/duckops-mcp-server:latest",
		pullPolicy: "missing",
	}
	err := cfg.ensureDockerImage()
	if err == nil {
		t.Fatal("expected docker image pull to fail")
	}
	if !strings.Contains(err.Error(), "image pull failed") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDockerRunArgsIncludeReadonlyWorkspaceAndCache(t *testing.T) {
	cfg := &launcherConfig{
		image:            "ghcr.io/example/duckops-mcp-server:latest",
		workspace:        "/tmp/workspace",
		cacheDir:         "/tmp/cache",
		network:          "bridge",
		workspaceMount:   "/workspace",
		containerWorkdir: "/workspace",
		cacheMount:       "/var/lib/duckops",
		readOnlyRootFS:   true,
		env:              []string{"DUCKOPS_LOG_LEVEL=debug"},
		extraArgs:        []string{"--cap-drop=ALL"},
	}

	args := strings.Join(cfg.dockerRunArgs(), " ")
	if !strings.Contains(args, "--pull=never") {
		t.Fatalf("expected pull policy to be disabled at run time, got %q", args)
	}
	if !strings.Contains(args, "--mount type=bind,src=/tmp/workspace,dst=/workspace,readonly") {
		t.Fatalf("expected readonly workspace mount, got %q", args)
	}
	if !strings.Contains(args, "--mount type=bind,src=/tmp/cache,dst=/var/lib/duckops") {
		t.Fatalf("expected writable cache mount, got %q", args)
	}
	if !strings.Contains(args, "--read-only --tmpfs /tmp:rw,noexec,nosuid,size=256m") {
		t.Fatalf("expected read-only root filesystem, got %q", args)
	}
	if !strings.Contains(args, "-e DUCKOPS_LOG_LEVEL=debug") {
		t.Fatalf("expected env passthrough, got %q", args)
	}
}
