package clean

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/roberthamel/git-repos/pkg/gitctx"
	"github.com/spf13/cobra"
)

const gitreposFilename = "./.gitrepos"

func runClean(_ *cobra.Command) error {
	repos, err := gitctx.ReadGitReposFile(gitreposFilename)
	if err != nil {
		return fmt.Errorf("error reading .gitrepos: %w", err)
	}

	if len(repos) == 0 {
		fmt.Println("No repositories configured in .gitrepos")
		return nil
	}

	rootDir := filepath.Dir(gitreposFilename)
	var deleted []string

	for _, repo := range repos {
		localPath := filepath.Join(rootDir, repo.LocalPath)

		// Check if directory exists
		if _, err := os.Stat(localPath); os.IsNotExist(err) {
			continue // already absent, skip
		}

		if dryRun {
			fmt.Printf("%s: Would delete\n", repo.LocalPath)
			deleted = append(deleted, repo.LocalPath)
			continue
		}

		if err := os.RemoveAll(localPath); err != nil {
			fmt.Printf("%s: DELETE FAILED - %v\n", repo.LocalPath, err)
			continue
		}
		fmt.Printf("%s: Deleted\n", repo.LocalPath)
		deleted = append(deleted, repo.LocalPath)
	}

	if len(deleted) == 0 {
		fmt.Println("Nothing to clean")
	}

	return nil
}
