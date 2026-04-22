package runner

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"time"
)

// LocalRun executes a command natively using os/exec.
// The output is capped at MaxOutputSize (5MB).
func LocalRun(ctx context.Context, name string, args []string, timeoutSeconds int) (string, error) {
	return localRun(ctx, name, args, "", timeoutSeconds)
}

// LocalRunWithInput executes a command natively with stdin content.
func LocalRunWithInput(ctx context.Context, name string, args []string, input string, timeoutSeconds int) (string, error) {
	return localRun(ctx, name, args, input, timeoutSeconds)
}

func localRun(ctx context.Context, name string, args []string, input string, timeoutSeconds int) (string, error) {
	if timeoutSeconds <= 0 {
		timeoutSeconds = int(DefaultTimeout.Seconds())
	}

	execCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSeconds)*time.Second)
	defer cancel()

	resolvedName, ok := resolveCommand(name)
	if !ok {
		return "", fmt.Errorf("command %s not found on PATH or standard DuckOps tool locations", name)
	}

	cmd := exec.CommandContext(execCtx, resolvedName, args...)

	// Create a limited writer to prevent context overflow
	var buf bytes.Buffer
	lw := &limitWriter{w: &buf, limit: MaxOutputSize}

	if input != "" {
		cmd.Stdin = io.NopCloser(bytes.NewBufferString(input))
	}
	cmd.Stdout = lw
	cmd.Stderr = lw

	err := cmd.Run()
	output := buf.String()

	if execCtx.Err() == context.DeadlineExceeded {
		return output, fmt.Errorf("command timed out after %d seconds", timeoutSeconds)
	}

	if err != nil {
		if output == "" {
			return "", fmt.Errorf("command %s failed: %w", resolvedName, err)
		}
		// If we have output, return it alongside the error (common for linters)
		return output, fmt.Errorf("command %s finished with error: %w", resolvedName, err)
	}

	return output, nil
}
