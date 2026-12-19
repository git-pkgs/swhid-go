package swhid

import (
	"os"
	"testing"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
)

const descriptorRounds = 20

func openDescriptors(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("/dev/fd")
	if err != nil {
		t.Skipf("cannot count open descriptors: %v", err)
	}
	return len(entries)
}

func TestPackedRepositoryDescriptorsAreReleased(t *testing.T) {
	repoPath, repo, commitHash := repositoryWithEmptyCommit(t)
	payload := "object " + commitHash.String() + "\n" +
		"type commit\n" +
		"tag v1.0.0\n" +
		"tagger Test <test@example.com> 1000000000 +0000\n\n"
	tagHash := storeObject(t, repo, plumbing.TagObject, payload)
	if err := repo.Storer.SetReference(plumbing.NewHashReference(plumbing.NewTagReferenceName("v1.0.0"), tagHash)); err != nil {
		t.Fatalf("SetReference() error = %v", err)
	}
	storeObject(t, repo, plumbing.TreeObject, "")
	if err := repo.RepackObjects(&git.RepackConfig{}); err != nil {
		t.Fatalf("RepackObjects() error = %v", err)
	}
	if err := repo.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	before := openDescriptors(t)
	for range descriptorRounds {
		if _, err := FromRevision(repoPath, "HEAD"); err != nil {
			t.Fatalf("FromRevision() error = %v", err)
		}
		if _, err := FromRelease(repoPath, "v1.0.0"); err != nil {
			t.Fatalf("FromRelease() error = %v", err)
		}
		if _, err := FromSnapshot(repoPath); err != nil {
			t.Fatalf("FromSnapshot() error = %v", err)
		}
		if _, err := FromDirectoryPath(repoPath); err != nil {
			t.Fatalf("FromDirectoryPath() error = %v", err)
		}
	}
	if after := openDescriptors(t); after > before {
		t.Errorf("open descriptors grew from %d to %d", before, after)
	}
}
