package status

import (
	"fmt"
	"path/filepath"

	"github.com/roberthamel/git-repos/pkg/gitctx"
	"github.com/spf13/cobra"
)

const gitreposFilename = "./.gitrepos"

func runStatus(_ *cobra.Command) error {
	// Read .gitrepos file
	repos, err := gitctx.ReadGitReposFile(gitreposFilename)
	if err != nil {
		return fmt.Errorf("error reading .gitrepos: %w", err)
	}

	if len(repos) == 0 {
		fmt.Println("No repositories configured in .gitrepos")
		return nil
	}

	if porcelain {
		return runStatusPorcelain(repos)
	}
	return runStatusHuman(repos)
}

func runStatusPorcelain(repos []*gitctx.GitCtx) error {
	for _, repo := range repos {
		status, currentVersion, err := getRepoStatus(repo)
		if err != nil {
			fmt.Printf("E %s - %s\n", repo.LocalPath, err.Error())
			continue
		}
		fmt.Printf("%s %s %s %s\n", status, repo.LocalPath, currentVersion, repo.Version)
	}
	return nil
}

func runStatusHuman(repos []*gitctx.GitCtx) error {
	allUpToDate := true
	for _, repo := range repos {
		status, currentVersion, err := getRepoStatus(repo)
		if err != nil {
			fmt.Printf("%s: ERROR - %v\n", repo.LocalPath, err)
			allUpToDate = false
			continue
		}

		switch status {
		case "U":
			fmt.Printf("%s: Up to date\n", repo.LocalPath)
		case "M":
			fmt.Printf("%s: Missing - needs clone\n", repo.LocalPath)
			allUpToDate = false
		case "B":
			fmt.Printf("%s: Out of date (current: %s, expected: %s)\n", repo.LocalPath, currentVersion, repo.Version)
			allUpToDate = false
		}
	}

	if allUpToDate {
		fmt.Println("All repositories are up to date")
	}
	return nil
}

func getRepoStatus(repo *gitctx.GitCtx) (string, string, error) {
	repoPath := filepath.Join(filepath.Dir(gitreposFilename), repo.LocalPath)

	// Check if repository exists
	if !repo.IsRepositoryCloned(repoPath) {
		return "M", "-", nil
	}

	// Get current version
	currentVersion, err := repo.GetCurrentVersion(repoPath)
	if err != nil {
		return "E", "-", fmt.Errorf("cannot determine current version: %w", err)
	}

	// Compare versions
	if currentVersion == repo.Version {
		return "U", currentVersion, nil
	}
	return "B", currentVersion, nil
}