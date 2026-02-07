package apply

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/roberthamel/git-repos/pkg/gitctx"
	"github.com/spf13/cobra"
)

const gitreposFilename = "./.gitrepos"

func runApply(cmd *cobra.Command) error {
	repos, err := gitctx.ReadGitReposFile(gitreposFilename)
	if err != nil {
		return fmt.Errorf("error reading .gitrepos: %w", err)
	}

	if len(repos) == 0 {
		fmt.Println("No repositories configured in .gitrepos")
		return nil
	}

	for _, repo := range repos {
		repoPath := filepath.Join(filepath.Dir(gitreposFilename), repo.LocalPath)

		if dryRun {
			status, currentVersion, err := getRepoStatus(repo, repoPath)
			if err != nil {
				fmt.Printf("%s: ERROR - %v\n", repo.LocalPath, err)
				continue
			}

			switch status {
			case "U":
				fmt.Printf("%s: Would be up to date\n", repo.LocalPath)
			case "M":
				fmt.Printf("%s: Would clone (target: %s)\n", repo.LocalPath, repo.Version)
			case "B":
				fmt.Printf("%s: Would update from %s to %s\n", repo.LocalPath, currentVersion, repo.Version)
			}
			continue
		}

		// Actual apply mode
		if !repo.IsRepositoryCloned(repoPath) {
			// Clone the repository
			if err := cloneRepository(repo, repoPath); err != nil {
				fmt.Printf("%s: CLONE FAILED - %v\n", repo.LocalPath, err)
				continue
			}
			fmt.Printf("%s: Cloned to %s\n", repo.LocalPath, repoPath)
		} else {
			// Check if update is needed
			currentVersion, err := repo.GetCurrentVersion(repoPath)
			if err != nil {
				fmt.Printf("%s: ERROR - cannot determine current version: %v\n", repo.LocalPath, err)
				continue
			}

			if currentVersion != repo.Version {
				if err := updateRepository(repo, repoPath); err != nil {
					fmt.Printf("%s: UPDATE FAILED - %v\n", repo.LocalPath, err)
					continue
				}
				fmt.Printf("%s: Updated to %s\n", repo.LocalPath, repo.Version)
			} else {
				fmt.Printf("%s: Already up to date\n", repo.LocalPath)
			}
		}
	}

	return nil
}

func getRepoStatus(repo *gitctx.GitCtx, repoPath string) (string, string, error) {
	if !repo.IsRepositoryCloned(repoPath) {
		return "M", "-", nil
	}

	currentVersion, err := repo.GetCurrentVersion(repoPath)
	if err != nil {
		return "E", "-", fmt.Errorf("cannot determine current version: %w", err)
	}

	if currentVersion == repo.Version {
		return "U", currentVersion, nil
	}
	return "B", currentVersion, nil
}

func cloneRepository(repo *gitctx.GitCtx, repoPath string) error {
	// Ensure parent directory exists
	parentDir := filepath.Dir(repoPath)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return fmt.Errorf("cannot create directory %s: %w", parentDir, err)
	}

	// Clone the repository
	cmd := exec.Command("git", "clone", repo.RepoURL, repoPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git clone failed: %w (output: %s)", err, string(output))
	}

	// Checkout specific version if specified
	if repo.Version != "" && repo.Version != "main" && repo.Version != "master" {
		cmd = exec.Command("git", "checkout", repo.Version)
		cmd.Dir = repoPath
		output, err = cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("git checkout failed: %w (output: %s)", err, string(output))
		}
	}

	return nil
}

func updateRepository(repo *gitctx.GitCtx, repoPath string) error {
	// Fetch latest changes
	cmd := exec.Command("git", "fetch")
	cmd.Dir = repoPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git fetch failed: %w (output: %s)", err, string(output))
	}

	// Checkout specific version
	cmd = exec.Command("git", "checkout", repo.Version)
	cmd.Dir = repoPath
	output, err = cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git checkout failed: %w (output: %s)", err, string(output))
	}

	return nil
}