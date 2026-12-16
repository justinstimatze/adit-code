package diff

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestValidateRef(t *testing.T) {
	tests := []struct {
		ref   string
		valid bool
	}{
		{"HEAD~1", true},
		{"main", true},
		{"abc123", true},
		{"v1.0.0", true},
		{"-flag", false},
		{"--exec", false},
	}
	for _, tt := range tests {
		err := ValidateRef(tt.ref)
		if tt.valid && err != nil {
			t.Errorf("ValidateRef(%q) returned error: %v", tt.ref, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("ValidateRef(%q) should have returned error", tt.ref)
		}
	}
}

func TestRepoRootAcceptsFilePath(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Skipf("git init: %v %s", err, out)
	}
	file := filepath.Join(dir, "a.go")
	if err := os.WriteFile(file, []byte("package a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fromFile, err := RepoRoot(file)
	if err != nil {
		t.Fatalf("RepoRoot(file): %v", err)
	}
	fromDir, err := RepoRoot(dir)
	if err != nil {
		t.Fatalf("RepoRoot(dir): %v", err)
	}
	if fromFile != fromDir {
		t.Errorf("RepoRoot(file) = %q, RepoRoot(dir) = %q", fromFile, fromDir)
	}
}
