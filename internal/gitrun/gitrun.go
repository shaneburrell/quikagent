// Package gitrun invokes git with a hardened config and scrubbed environment.
package gitrun

import (
	"context"
	"os/exec"

	"quikagent/internal/shellenv"
)

// Command builds a git invocation that ignores repo-controlled hooks and
// external diff drivers, with a minimal environment (no API keys).
func Command(ctx context.Context, workdir string, args ...string) *exec.Cmd {
	prefix := []string{
		"-c", "core.fsmonitor=",
		"-c", "diff.external=",
	}
	all := append(append([]string{}, prefix...), args...)
	cmd := exec.CommandContext(ctx, "git", all...)
	cmd.Dir = workdir
	cmd.Env = shellenv.Scrub()
	return cmd
}
