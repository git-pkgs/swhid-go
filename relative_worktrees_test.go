package swhid

import (
	"os"
	"path/filepath"
	"testing"
)

// git worktree add --relative-paths sets extensions.relativeworktrees.
func TestRepositoryWithRelativeWorktreesExtensionOpens(t *testing.T) {
	repoPath, _, commitHash := repositoryWithEmptyCommit(t)
	configPath := filepath.Join(repoPath, ".git", "config")
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	config = append(config, "[extensions]\n\trelativeworktrees = true\n"...)
	if err := os.WriteFile(configPath, config, 0o600); err != nil {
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
