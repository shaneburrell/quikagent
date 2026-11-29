package config

import (
	"os"
	"path/filepath"
	"strings"
)

// WorkdirTrusted reports whether project-local policy may merge over home config.
func WorkdirTrusted(workdir string, trusted []string) bool {
	if envTruthy(os.Getenv(EnvTrustWorkdir)) {
		return true
	}
	return workdirInTrustedList(workdir, trusted)
}

func workdirInTrustedList(workdir string, trusted []string) bool {
	if workdir == "" || len(trusted) == 0 {
		return false
	}
	abs, err := filepath.Abs(workdir)
	if err != nil {
		return false
	}
	abs = filepath.Clean(abs)
	for _, entry := range trusted {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		t, err := filepath.Abs(entry)
		if err != nil {
			continue
		}
		t = filepath.Clean(t)
		if abs == t {
			return true
		}
	}
	return false
}

// stripUntrustedProjectFields clears project-overlay fields that must not apply
// until the workdir is explicitly trusted.
func stripUntrustedProjectFields(f *fileConfig) {
	if f == nil {
		return
	}
	f.APIKey = ""
	f.BaseURL = ""
	f.Providers = nil
	f.ActiveProvider = ""
	f.WebSearchURL = ""
	f.WebSearchKey = ""
	f.MCPServers = nil
	f.Permissions.Allow = nil
	f.TrustedWorkdirs = nil
	if f.LSP != nil {
		f.LSP.Command = ""
	}
}
