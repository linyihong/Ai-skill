package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnvWithoutGitRepoVarsDropsOnlyRepositoryPinningVariables(t *testing.T) {
	in := []string{
		"PATH=/usr/bin",
		"GIT_DIR=/repo/.git/worktrees/wt",
		"GIT_WORK_TREE=/repo",
		"GIT_INDEX_FILE=/repo/.git/index",
		"GIT_PREFIX=",
		"GIT_EXEC_PATH=/usr/lib/git-core",
		"GIT_DIRECTORY_NOT_A_VAR=keep",
		"HOME=/home/u",
	}
	got := envWithoutGitRepoVars(in)
	want := []string{"PATH=/usr/bin", "GIT_EXEC_PATH=/usr/lib/git-core", "GIT_DIRECTORY_NOT_A_VAR=keep", "HOME=/home/u"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// A hook-style GIT_DIR must not reach the tests: fixture `git config` calls would otherwise
// rewrite the repository the hook runs in.
func TestFixtureGitConfigNeverTouchesAHookRepository(t *testing.T) {
	for _, name := range gitRepoEnvVars {
		if v := os.Getenv(name); v != "" {
			t.Fatalf("%s=%q leaked into the test process; TestMain must clear it", name, v)
		}
	}
	base := t.TempDir()
	victim := filepath.Join(base, "victim")
	fixture := filepath.Join(base, "fixture")
	for _, dir := range []string{victim, fixture} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		runGit(t, dir, "init")
	}
	hookEnv := append(os.Environ(), "GIT_DIR="+filepath.Join(victim, ".git"))

	// Positive control: with the hook-style GIT_DIR left in place, the fixture command
	// lands in the wrong repository. If this stops holding, the test below proves nothing.
	control := exec.Command("git", "-C", fixture, "config", "scrub.control", "wrote")
	control.Env = hookEnv
	if out, err := control.CombinedOutput(); err != nil {
		t.Fatalf("control git config failed: %v\n%s", err, out)
	}
	if got := optionalGitConfigWithEnv(t, victim, "scrub.control", os.Environ()); got != "wrote" {
		t.Skipf("this git does not honour GIT_DIR with -C (got %q); nothing to guard", got)
	}

	cmd := exec.Command("git", "-C", fixture, "config", "scrub.probe", "fixture")
	cmd.Env = envWithoutGitRepoVars(hookEnv)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git config failed: %v\n%s", err, out)
	}
	if got := optionalGitConfigWithEnv(t, victim, "scrub.probe", os.Environ()); got != "" {
		t.Fatalf("victim repository config was written: scrub.probe=%q", got)
	}
	if got := optionalGitConfig(t, fixture, "scrub.probe"); got != "fixture" {
		t.Fatalf("fixture repository config not written: scrub.probe=%q", got)
	}
}

func optionalGitConfigWithEnv(t *testing.T, repo, key string, env []string) string {
	t.Helper()
	cmd := exec.Command("git", "-C", repo, "config", "--get", key)
	cmd.Env = envWithoutGitRepoVars(env)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
