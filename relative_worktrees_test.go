package swhid

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// git worktree add --relative-paths (Git 2.48) sets extensions.relativeworktrees
// in the main repository's config. go-git v5 refused to open such a repository
// with "unknown extension: relativeworktrees" (#29).
func TestRepositoryWithRelativeWorktreesExtensionOpens(t *testing.T) {
	repoPath, _, commitHash := repositoryWithEmptyCommit(t)
	configPath := filepath.Join(repoPath, ".git", "config")
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	// The extension needs repository format version 1, which go-git v6
	// writes on init and v5 does not write at all.
	version := regexp.MustCompile(`(?m)^\s*repositoryformatversion = \d+\n`)
	text := version.ReplaceAllString(string(config), "")
	text = regexp.MustCompile(`(?m)^\[core\]\n`).ReplaceAllString(text, "[core]\n\trepositoryformatversion = 1\n") +
		"[extensions]\n\trelativeworktrees = true\n"
	if !regexp.MustCompile(`repositoryformatversion = 1`).MatchString(text) {
		t.Fatalf("no [core] section in config:\n%s", config)
	}
	if err := os.WriteFile(configPath, []byte(text), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	id, err := FromRevision(repoPath, "HEAD")
	if err != nil {
		t.Fatalf("FromRevision() error = %v", err)
	}
	if id.ObjectHash != commitHash.String() {
		t.Errorf("FromRevision() hash = %s, want %s", id.ObjectHash, commitHash)
	}
	if _, err := FromSnapshot(repoPath); err != nil {
		t.Errorf("FromSnapshot() error = %v", err)
	}
}
