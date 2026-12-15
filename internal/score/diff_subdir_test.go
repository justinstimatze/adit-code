package score_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Running --diff from a subdirectory used to report a modified file as
// deleted, because HEAD scores were keyed by working-directory-relative paths.
func TestScoreRepoDiffFromSubdirectory(t *testing.T) {
	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("git %v: %v %s", args, err, out)
		}
	}
	file := filepath.Join(repo, "pkg", "sub", "mod.py")
	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		t.Fatal(err)
	}
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	write("def a():\n    return 1\n")
	git("add", ".")
	git("commit", "-q", "-m", "one")
	write("def a():\n    return 1\n\n\ndef b():\n    return 2\n")
	git("commit", "-q", "-am", "two")

	t.Chdir(filepath.Join(repo, "pkg"))
	result, err := newTestPipeline().ScoreRepoDiff([]string{"sub"}, "HEAD~1")
	if err != nil {
		t.Fatalf("ScoreRepoDiff: %v", err)
	}
	if len(result.Files) != 1 {
		t.Fatalf("got %d changed files, want 1: %+v", len(result.Files), result.Files)
	}
	if got := result.Files[0].Status; got != "modified" {
		t.Errorf("status = %q, want modified", got)
	}
}
