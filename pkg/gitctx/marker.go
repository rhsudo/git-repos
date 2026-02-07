package gitctx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const markerFileName = ".gitrepos"

// MarkerInfo represents the parsed contents of a per-entry .gitrepos marker file.
type MarkerInfo struct {
	Version   string
	Timestamp time.Time
	LocalPath string // relative path where marker was found
}

// WriteMarkerFile writes a per-entry .gitrepos marker file with format `+ <version> [TIMESTAMP]`.
func WriteMarkerFile(localPath, version string) error {
	markerPath := filepath.Join(localPath, markerFileName)
	timestamp := time.Now().Format(time.RFC3339)
	content := fmt.Sprintf("+ %s [%s]\n", version, timestamp)
	return os.WriteFile(markerPath, []byte(content), 0644)
}

// ReadMarkerFile parses a per-entry .gitrepos marker file and returns the version and timestamp.
func ReadMarkerFile(localPath string) (*MarkerInfo, error) {
	markerPath := filepath.Join(localPath, markerFileName)
	content, err := os.ReadFile(markerPath)
	if err != nil {
		return nil, err
	}

	line := strings.TrimSpace(string(content))
	if !strings.HasPrefix(line, "+ ") {
		return nil, fmt.Errorf("invalid marker file format: %s", markerPath)
	}

	// Format: + <version> [TIMESTAMP]
	rest := strings.TrimPrefix(line, "+ ")
	bracketIdx := strings.Index(rest, " [")
	if bracketIdx < 0 {
		return nil, fmt.Errorf("invalid marker file format (missing timestamp): %s", markerPath)
	}

	version := rest[:bracketIdx]
	tsStr := strings.Trim(rest[bracketIdx+1:], " []")
	ts, err := time.Parse(time.RFC3339, tsStr)
	if err != nil {
		return nil, fmt.Errorf("invalid timestamp in marker file %s: %w", markerPath, err)
	}

	return &MarkerInfo{
		Version:   version,
		Timestamp: ts,
		LocalPath: localPath,
	}, nil
}

// ExcludeMarkerFile adds `<localPath>/.gitrepos` to `.git/info/exclude` if not already present.
func ExcludeMarkerFile(localPath string) error {
	excludePath := filepath.Join(".git", "info", "exclude")

	// Ensure .git/info directory exists
	if err := os.MkdirAll(filepath.Dir(excludePath), 0755); err != nil {
		return fmt.Errorf("cannot create .git/info directory: %w", err)
	}

	entry := filepath.Join(localPath, markerFileName)

	// Read existing exclude file
	content, err := os.ReadFile(excludePath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("cannot read %s: %w", excludePath, err)
	}

	// Check if entry already present
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == entry {
			return nil // already excluded
		}
	}

	// Append entry
	f, err := os.OpenFile(excludePath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", excludePath, err)
	}
	defer f.Close()

	_, err = fmt.Fprintf(f, "%s\n", entry)
	return err
}

// ScanMarkerFiles finds all per-entry .gitrepos marker files under rootDir.
// It walks the directory tree looking for .gitrepos files whose content starts with "+".
func ScanMarkerFiles(rootDir string) ([]*MarkerInfo, error) {
	var markers []*MarkerInfo

	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip inaccessible paths
		}
		if info.IsDir() || info.Name() != markerFileName {
			return nil
		}

		// Check if it's a marker file (starts with "+")
		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		if !strings.HasPrefix(strings.TrimSpace(string(content)), "+") {
			return nil // not a marker file (could be root config)
		}

		dir := filepath.Dir(path)
		relDir, err := filepath.Rel(rootDir, dir)
		if err != nil {
			return nil
		}
		// Skip root .gitrepos (the config file itself)
		if relDir == "." {
			return nil
		}

		marker, err := ReadMarkerFile(dir)
		if err != nil {
			return nil
		}
		marker.LocalPath = relDir
		markers = append(markers, marker)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("error scanning for marker files: %w", err)
	}

	return markers, nil
}
