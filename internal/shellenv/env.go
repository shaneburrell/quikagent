// Package shellenv provides a minimal environment for subprocesses.
package shellenv

import (
	"os"
	"strings"
)

// Scrub keeps a minimal environment and strips secrets (API keys, tokens).
func Scrub() []string {
	allow := map[string]bool{
		"PATH": true, "HOME": true, "USER": true, "LOGNAME": true,
		"LANG": true, "LC_ALL": true, "LC_CTYPE": true, "TERM": true,
		"TMPDIR": true, "TMP": true, "TEMP": true, "PWD": true,
		"GOPATH": true, "GOROOT": true, "GOTOOLCHAIN": true,
	}
	var out []string
	for _, e := range os.Environ() {
		k, _, _ := strings.Cut(e, "=")
		uk := strings.ToUpper(k)
		if strings.HasPrefix(uk, "QUIKAGENT_") {
			continue
		}
		if strings.Contains(uk, "API_KEY") || strings.Contains(uk, "SECRET") || strings.Contains(uk, "TOKEN") || strings.Contains(uk, "PASSWORD") {
			continue
		}
		if allow[k] || strings.HasPrefix(k, "LC_") {
			out = append(out, e)
		}
	}
	return out
}
