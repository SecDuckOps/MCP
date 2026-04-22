package runner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveCommandUsesPath(t *testing.T) {
	tempDir := t.TempDir()
	toolPath := filepath.Join(tempDir, "duckops-test-tool")
	if err := os.WriteFile(toolPath, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write tool: %v", err)
	}

	t.Setenv("PATH", tempDir)

	got, ok := resolveCommand("duckops-test-tool")
	if !ok {
		t.Fatal("expected command to resolve from PATH")
	}
	if got != toolPath {
		t.Fatalf("unexpected resolved path: got %q want %q", got, toolPath)
	}
}

func TestResolveCommandRejectsMissingBinary(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	if _, ok := resolveCommand("does-not-exist"); ok {
		t.Fatal("expected missing command to be unavailable")
	}
}
