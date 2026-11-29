package gitrun

import (
	"os"
	"strings"
	"testing"
)

func TestGitEnvStripsSecrets(t *testing.T) {
	t.Setenv("QUIKAGENT_API_KEY", "leak-me")
	t.Setenv("PATH", os.Getenv("PATH"))
	ctx := t.Context()
	cmd := Command(ctx, t.TempDir(), "version")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("expected git version output")
	}
	for _, e := range cmd.Env {
		if strings.Contains(e, "leak-me") || strings.HasPrefix(e, "QUIKAGENT_") {
			t.Fatalf("secret in git env: %q", e)
		}
	}
}
