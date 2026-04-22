package cliargs

import "github.com/google/shlex"

// Split parses a shell-style argument string while preserving quoted segments.
func Split(raw string) ([]string, error) {
	return shlex.Split(raw)
}
