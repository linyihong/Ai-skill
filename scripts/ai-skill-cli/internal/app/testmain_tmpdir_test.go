package app

import (
	"fmt"
	"os"
	"testing"
)

// TestMain points the temp directory (TMPDIR / TMP / TEMP) at a per-run directory so hook tests never write to
// the real hook runtime files (bootstrap caches, logs, and the incremental
// transcript shadow ledger whose records count as Phase 2a evidence in
// plans/active/2026-11-25-0842-verification-architecture-contract).
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ai-skill-app-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "TestMain: create temp dir:", err)
		os.Exit(1)
	}
	// os.TempDir reads TMPDIR on Unix but TMP / TEMP on Windows.
	for _, k := range []string{"TMPDIR", "TMP", "TEMP"} {
		if err := os.Setenv(k, dir); err != nil {
			fmt.Fprintln(os.Stderr, "TestMain: set", k+":", err)
			os.Exit(1)
		}
	}
	if os.TempDir() != dir {
		fmt.Fprintln(os.Stderr, "TestMain: os.TempDir() not redirected:", os.TempDir())
		os.Exit(1)
	}
	// Tests create their own git repositories. Under a hook run from a linked worktree git
	// exports GIT_DIR to the process tree; left in place, fixture `git config` calls would
	// rewrite the real repository's shared .git/config (bare, hooksPath, identity).
	for _, name := range gitRepoEnvVars {
		if err := os.Unsetenv(name); err != nil {
			fmt.Fprintln(os.Stderr, "TestMain: unset", name+":", err)
			os.Exit(1)
		}
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
