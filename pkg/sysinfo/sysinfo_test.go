package sysinfo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspectGitRepoAndWorktree(t *testing.T) {
	// Normal repo directory
	repo := t.TempDir()
	gitDir := filepath.Join(repo, ".git")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/feat/demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(repo, "pkg", "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	info := InspectGit(sub)
	if info.Branch != "feat/demo" {
		t.Fatalf("expected branch feat/demo, got %+v", info)
	}
	if info.Root != repo {
		t.Fatalf("expected root %q, got %q", repo, info.Root)
	}

	// Linked worktree (.git file pointing to gitdir)
	wt := t.TempDir()
	wtGit := filepath.Join(t.TempDir(), "wt-git")
	if err := os.MkdirAll(wtGit, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtGit, "HEAD"), []byte("abcdef1234567890\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+wtGit+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wtInfo := InspectGit(wt)
	if wtInfo.Branch != "abcdef1" {
		t.Fatalf("expected detached SHA abcdef1, got %+v", wtInfo)
	}
}
