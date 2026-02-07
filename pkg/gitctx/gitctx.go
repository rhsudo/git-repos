package gitctx

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// GitCtx represents a single entry in the .gitrepos file
type GitCtx struct {
	RepoURL      string
	Subpath      string
	Version      string
	LocalPath    string
	ShouldIgnore bool
}

// New creates a new GitRepo object
func New(repoURL, subpath, version, localPath string, ignore bool) (*GitCtx, error) {
	gctx := &GitCtx{
		RepoURL:      repoURL,
		Subpath:      subpath,
		Version:      version,
		LocalPath:    localPath,
		ShouldIgnore: ignore,
	}
	errs := gctx.validate()
	if len(errs) > 0 {
		errStrings := make([]string, len(errs))
		for i, err := range errs {
			errStrings[i] = fmt.Sprintf("- %s", err.Error())
		}
		return nil, errors.New(strings.Join(errStrings, "\n"))
	}
	return gctx, nil
}

// String returns a string representation of the GitRepo object
func (gr *GitCtx) String() string {
	var ignore string
	if gr.ShouldIgnore {
		ignore = "!"
	} else {
		ignore = "?"
	}
	if gr.Version == "" {
		return fmt.Sprintf("-%s %s %s %s\n", ignore, gr.RepoURL, gr.Subpath, gr.LocalPath)
	}
	return fmt.Sprintf("-%s %s %s %s %s\n", ignore, gr.RepoURL, gr.Subpath, gr.Version, gr.LocalPath)
}

// AddTimestampToString appends a timestamp to the end of the string and validates
// that the supplied timestamp is in the correct format (RFC3339)
func (gr *GitCtx) AddTimestampToString(timestamp string) (string, error) {
	_, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		return "", fmt.Errorf("timestamp does not conform to RFC3339: %v", err)
	}
	ss := strings.TrimRight(gr.String(), "\n")
	return fmt.Sprintf("%s [%s]\n", ss, time.Now().Format(time.RFC3339)), nil
}

// AddToFile appends the GitRepo object to the end of the file
func (gr *GitCtx) AddToFile(filename string) error {
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(gr.String())
	if err != nil {
		return err
	}
	return nil
}

// Validate checks if the GitRepo object has all required fields
func (gr *GitCtx) validate() []error {
	err := make([]error, 0)
	if gr.RepoURL == "" {
		err = append(err, errors.New("missing required flag --repo-url"))
	}
	if !strings.HasPrefix(gr.RepoURL, "https://") && !strings.HasPrefix(gr.RepoURL, "git@") &&
		!strings.HasPrefix(gr.RepoURL, "file://") && !strings.HasPrefix(gr.RepoURL, "/") {
		err = append(err, errors.New("invalid repo URL. Must start with https://, git@, file://, or /"))
	}
	if gr.Subpath == "" {
		gr.Subpath = "*"
	}
	gr.Subpath = strings.TrimPrefix(gr.Subpath, "/")
	if gr.LocalPath == "" {
		gr.LocalPath = "."
	}
	gr.LocalPath = strings.TrimPrefix(gr.LocalPath, "/")
	if len(err) > 0 {
		return err
	}
	return []error{}
}

// ResolveDefaultBranch runs `git ls-remote --symref <url> HEAD` and returns the default branch name.
func ResolveDefaultBranch(repoURL string) (string, error) {
	cmd := exec.Command("git", "ls-remote", "--symref", repoURL, "HEAD")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to resolve default branch for %s: %w", repoURL, err)
	}
	// Output format: "ref: refs/heads/main\tHEAD\n<sha>\tHEAD\n"
	for _, line := range strings.Split(string(output), "\n") {
		if strings.HasPrefix(line, "ref: refs/heads/") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				branch := strings.TrimPrefix(parts[0], "ref: refs/heads/")
				return branch, nil
			}
		}
	}
	return "", fmt.Errorf("could not determine default branch for %s", repoURL)
}

// IsRepositoryCloned checks if a repository has been cloned to the given path
func (gr *GitCtx) IsRepositoryCloned(repoPath string) bool {
	info, err := os.Stat(filepath.Join(repoPath, ".git"))
	return err == nil && info.IsDir()
}

// GetCurrentVersion returns the current SHA or branch of the repository at the given path
func (gr *GitCtx) GetCurrentVersion(repoPath string) (string, error) {
	// First check if .git directory exists
	if !gr.IsRepositoryCloned(repoPath) {
		return "", fmt.Errorf("repository not cloned at %s", repoPath)
	}

	// Try to get the current branch first
	branch, err := gr.getCurrentBranch(repoPath)
	if err == nil && branch != "" {
		return branch, nil
	}

	// Fall back to getting the current SHA
	sha, err := gr.getCurrentSHA(repoPath)
	if err != nil {
		return "", err
	}
	return sha, nil
}

func (gr *GitCtx) getCurrentBranch(repoPath string) (string, error) {
	output, err := os.ReadFile(filepath.Join(repoPath, ".git", "HEAD"))
	if err != nil {
		return "", err
	}

	// HEAD file contains either "ref: refs/heads/branchname" or a raw SHA
	headContent := string(output)
	if len(headContent) > 0 && headContent[0] == 'r' {
		// It's a ref, extract the branch name
		parts := strings.Split(strings.TrimSpace(headContent), "/")
		if len(parts) > 0 {
			return parts[len(parts)-1], nil
		}
	}

	// It's a raw SHA
	return strings.TrimSpace(headContent), nil
}

func (gr *GitCtx) getCurrentSHA(repoPath string) (string, error) {
	output, err := os.ReadFile(filepath.Join(repoPath, ".git", "HEAD"))
	if err != nil {
		return "", err
	}

	// If HEAD contains a ref, we need to resolve it
	headContent := strings.TrimSpace(string(output))
	if strings.HasPrefix(headContent, "ref: ") {
		refPath := strings.TrimPrefix(headContent, "ref: ")
		refContent, err := os.ReadFile(filepath.Join(repoPath, ".git", refPath))
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(refContent)), nil
	}

	// Already a SHA
	return headContent, nil
}

// ReadGitReposFile reads and parses all entries from a .gitrepos file
func ReadGitReposFile(filename string) ([]*GitCtx, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("error reading .gitrepos file: %w", err)
	}

	var repos []*GitCtx
	lines := strings.Split(string(content), "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		gr, err := parseGitReposLine(line, filename, i+1)
		if err != nil {
			return nil, fmt.Errorf("error parsing line %d: %w", i+1, err)
		}
		repos = append(repos, gr)
	}
	return repos, nil
}

// UpdateTimestampsInFile rewrites the root .gitrepos file, updating the timestamp
// for each entry whose LocalPath is in the processedPaths set.
func UpdateTimestampsInFile(filename string, processedPaths map[string]bool) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("error reading %s: %w", filename, err)
	}

	lines := strings.Split(string(content), "\n")
	var result []string
	now := time.Now().Format(time.RFC3339)

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			result = append(result, line)
			continue
		}

		// Strip existing timestamp if present
		coreLine := trimmed
		if idx := strings.Index(trimmed, " ["); idx >= 0 {
			if end := strings.Index(trimmed[idx:], "]"); end >= 0 {
				coreLine = strings.TrimSpace(trimmed[:idx])
			}
		}

		// Parse to find the local path
		gr, err := parseGitReposLine(coreLine, filename, 0)
		if err != nil {
			result = append(result, line)
			continue
		}

		if processedPaths[gr.LocalPath] {
			result = append(result, fmt.Sprintf("%s [%s]", coreLine, now))
		} else {
			result = append(result, line)
		}
	}

	return os.WriteFile(filename, []byte(strings.Join(result, "\n")), 0644)
}

func parseGitReposLine(line string, _ string, lineNumber int) (*GitCtx, error) {
	// Format: -[!?] <repo-url> <subpath> [<version>] <local-path> [TIMESTAMP]
	// Example: -? https://github.com/user/repo * main . or -! git@host.com/repo sub v1.0 ./path
	if len(line) == 0 || line[0] != '-' {
		return nil, fmt.Errorf("invalid format at line %d: missing leading '-': %s", lineNumber, line)
	}

	// Strip trailing timestamp [TIMESTAMP] if present
	if idx := strings.Index(line, " ["); idx >= 0 {
		if end := strings.Index(line[idx:], "]"); end >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
	}

	// Check for ignore flag
	ignore := false
	rest := line[1:]
	if len(rest) > 0 && rest[0] == '!' {
		ignore = true
		rest = strings.TrimSpace(rest[1:])
	} else if len(rest) > 0 && rest[0] == '?' {
		rest = strings.TrimSpace(rest[1:])
	}

	// Split the remaining parts
	parts := strings.Fields(rest)
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid format at line %d: expected 3+ fields, got %d", lineNumber, len(parts))
	}

	repoURL := parts[0]
	subpath := parts[1]
	var version, localPath string
	if len(parts) == 3 {
		// 3-field format: <repo-url> <subpath> <local-path> (no version)
		version = ""
		localPath = parts[2]
	} else {
		// 4+ field format: <repo-url> <subpath> <version> <local-path>
		version = parts[2]
		localPath = parts[3]
	}

	return New(repoURL, subpath, version, localPath, ignore)
}
