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

	// Resolve default branch for versionless entries
	for _, repo := range repos {
		if repo.Version == "" {
			branch, err := gitctx.ResolveDefaultBranch(repo.RepoURL)
			if err != nil {
				fmt.Printf("%s: ERROR - %v\n", repo.LocalPath, err)
				continue
			}
			repo.Version = branch
		}
	}

	// Scan existing marker files to determine last-applied state
	rootDir := filepath.Dir(gitreposFilename)
	markers, err := gitctx.ScanMarkerFiles(rootDir)
	if err != nil {
		markers = nil // no markers found, treat all as new
	}

	// Build lookup maps
	markerByPath := make(map[string]*gitctx.MarkerInfo)
	for _, m := range markers {
		markerByPath[m.LocalPath] = m
	}

	configByPath := make(map[string]*gitctx.GitCtx)
	for _, repo := range repos {
		configByPath[repo.LocalPath] = repo
	}

	// Compute diff: added, changed, unchanged, removed
	type diffEntry struct {
		action string // "add", "update", "uptodate", "delete"
		repo   *gitctx.GitCtx
		marker *gitctx.MarkerInfo
	}

	var actions []diffEntry

	// Entries in config
	for _, repo := range repos {
		if repo.Version == "" {
			continue // failed to resolve, already reported
		}
		marker, hasMarker := markerByPath[repo.LocalPath]
		if !hasMarker {
			actions = append(actions, diffEntry{action: "add", repo: repo})
		} else if marker.Version != repo.Version {
			actions = append(actions, diffEntry{action: "update", repo: repo, marker: marker})
		} else {
			actions = append(actions, diffEntry{action: "uptodate", repo: repo, marker: marker})
		}
	}

	// Entries with markers but no longer in config (removed)
	for path, marker := range markerByPath {
		if _, inConfig := configByPath[path]; !inConfig {
			actions = append(actions, diffEntry{action: "delete", marker: marker})
		}
	}

	// Track successfully processed paths for timestamp updates
	processedPaths := make(map[string]bool)

	for _, entry := range actions {
		switch entry.action {
		case "add":
			repoPath := filepath.Join(rootDir, entry.repo.LocalPath)
			if dryRun {
				fmt.Printf("%s: Would clone (target: %s)\n", entry.repo.LocalPath, entry.repo.Version)
				continue
			}
			if err := cloneRepository(entry.repo, repoPath); err != nil {
				fmt.Printf("%s: CLONE FAILED - %v\n", entry.repo.LocalPath, err)
				continue
			}
			fmt.Printf("%s: Cloned to %s\n", entry.repo.LocalPath, repoPath)
			// Write marker and exclude
			if err := gitctx.WriteMarkerFile(repoPath, entry.repo.Version); err != nil {
				fmt.Printf("%s: WARNING - failed to write marker file: %v\n", entry.repo.LocalPath, err)
			}
			if err := gitctx.ExcludeMarkerFile(entry.repo.LocalPath); err != nil {
				fmt.Printf("%s: WARNING - failed to exclude marker file: %v\n", entry.repo.LocalPath, err)
			}
			processedPaths[entry.repo.LocalPath] = true

		case "update":
			repoPath := filepath.Join(rootDir, entry.repo.LocalPath)
			if dryRun {
				fmt.Printf("%s: Would update from %s to %s\n", entry.repo.LocalPath, entry.marker.Version, entry.repo.Version)
				continue
			}
			if err := updateRepository(entry.repo, repoPath); err != nil {
				fmt.Printf("%s: UPDATE FAILED - %v\n", entry.repo.LocalPath, err)
				continue
			}
			fmt.Printf("%s: Updated to %s\n", entry.repo.LocalPath, entry.repo.Version)
			// Update marker
			if err := gitctx.WriteMarkerFile(repoPath, entry.repo.Version); err != nil {
				fmt.Printf("%s: WARNING - failed to update marker file: %v\n", entry.repo.LocalPath, err)
			}
			processedPaths[entry.repo.LocalPath] = true

		case "uptodate":
			if dryRun {
				fmt.Printf("%s: Would be up to date\n", entry.repo.LocalPath)
				continue
			}
			fmt.Printf("%s: Already up to date\n", entry.repo.LocalPath)

		case "delete":
			localPath := filepath.Join(rootDir, entry.marker.LocalPath)
			if dryRun {
				fmt.Printf("%s: Would delete (removed from config)\n", entry.marker.LocalPath)
				continue
			}
			if err := os.RemoveAll(localPath); err != nil {
				fmt.Printf("%s: DELETE FAILED - %v\n", entry.marker.LocalPath, err)
				continue
			}
			fmt.Printf("%s: Deleted (removed from config)\n", entry.marker.LocalPath)
		}
	}

	// Update timestamps in root .gitrepos for processed entries
	if !dryRun && len(processedPaths) > 0 {
		if err := gitctx.UpdateTimestampsInFile(gitreposFilename, processedPaths); err != nil {
			fmt.Printf("WARNING - failed to update timestamps: %v\n", err)
		}
	}

	return nil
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
