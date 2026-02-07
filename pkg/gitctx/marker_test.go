package gitctx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteMarkerFile(t *testing.T) {
	dir := t.TempDir()
	err := WriteMarkerFile(dir, "main")
	if err != nil {
		t.Fatalf("WriteMarkerFile() error = %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, ".gitrepos"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	line := strings.TrimSpace(string(content))
	if !strings.HasPrefix(line, "+ main [") {
		t.Errorf("marker content = %q; want prefix '+ main ['", line)
	}
	if !strings.HasSuffix(line, "]") {
		t.Errorf("marker content = %q; want suffix ']'", line)
	}
}

func TestReadMarkerFile(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().Format(time.RFC3339)
	content := "+ v1.0.0 [" + now + "]\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitrepos"), []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	marker, err := ReadMarkerFile(dir)
	if err != nil {
		t.Fatalf("ReadMarkerFile() error = %v", err)
	}
	if marker.Version != "v1.0.0" {
		t.Errorf("Version = %q; want %q", marker.Version, "v1.0.0")
	}
}

func TestReadMarkerFile_InvalidFormat(t *testing.T) {
	dir := t.TempDir()
	// Write a non-marker .gitrepos file (root config format)
	content := "-? https://github.com/user/repo * main .\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitrepos"), []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := ReadMarkerFile(dir)
	if err == nil {
		t.Error("ReadMarkerFile() should return error for non-marker file")
	}
}

func TestReadMarkerFile_Missing(t *testing.T) {
	dir := t.TempDir()
	_, err := ReadMarkerFile(dir)
	if err == nil {
		t.Error("ReadMarkerFile() should return error for missing file")
	}
}

func TestWriteReadMarkerFile_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := WriteMarkerFile(dir, "feature-branch"); err != nil {
		t.Fatalf("WriteMarkerFile() error = %v", err)
	}

	marker, err := ReadMarkerFile(dir)
	if err != nil {
		t.Fatalf("ReadMarkerFile() error = %v", err)
	}
	if marker.Version != "feature-branch" {
		t.Errorf("Version = %q; want %q", marker.Version, "feature-branch")
	}
	if time.Since(marker.Timestamp) > 5*time.Second {
		t.Errorf("Timestamp too old: %v", marker.Timestamp)
	}
}

func TestExcludeMarkerFile(t *testing.T) {
	dir := t.TempDir()
	gitInfoDir := filepath.Join(dir, ".git", "info")
	if err := os.MkdirAll(gitInfoDir, 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	// Change to temp dir so .git/info/exclude is relative
	origDir, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(origDir)

	err := ExcludeMarkerFile("lib-a")
	if err != nil {
		t.Fatalf("ExcludeMarkerFile() error = %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.Contains(string(content), "lib-a/.gitrepos") {
		t.Errorf("exclude file should contain 'lib-a/.gitrepos', got: %q", string(content))
	}
}

func TestExcludeMarkerFile_Idempotent(t *testing.T) {
	dir := t.TempDir()
	gitInfoDir := filepath.Join(dir, ".git", "info")
	if err := os.MkdirAll(gitInfoDir, 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	origDir, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(origDir)

	// Call twice
	ExcludeMarkerFile("lib-a")
	ExcludeMarkerFile("lib-a")

	content, err := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	count := strings.Count(string(content), "lib-a/.gitrepos")
	if count != 1 {
		t.Errorf("exclude file contains %d entries for 'lib-a/.gitrepos'; want 1", count)
	}
}

func TestScanMarkerFiles(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().Format(time.RFC3339)

	// Create two directories with marker files
	for _, name := range []string{"lib-a", "lib-b"} {
		subdir := filepath.Join(dir, name)
		os.MkdirAll(subdir, 0755)
		content := "+ main [" + now + "]\n"
		os.WriteFile(filepath.Join(subdir, ".gitrepos"), []byte(content), 0644)
	}

	// Create a directory without a marker file
	os.MkdirAll(filepath.Join(dir, "lib-c"), 0755)

	// Create root .gitrepos (not a marker)
	os.WriteFile(filepath.Join(dir, ".gitrepos"), []byte("-? https://example.com * main lib-a\n"), 0644)

	markers, err := ScanMarkerFiles(dir)
	if err != nil {
		t.Fatalf("ScanMarkerFiles() error = %v", err)
	}
	if len(markers) != 2 {
		t.Errorf("ScanMarkerFiles() found %d markers; want 2", len(markers))
	}

	found := make(map[string]bool)
	for _, m := range markers {
		found[m.LocalPath] = true
		if m.Version != "main" {
			t.Errorf("marker %s: Version = %q; want 'main'", m.LocalPath, m.Version)
		}
	}
	if !found["lib-a"] || !found["lib-b"] {
		t.Errorf("expected markers for lib-a and lib-b, found: %v", found)
	}
}

func TestScanMarkerFiles_Empty(t *testing.T) {
	dir := t.TempDir()
	markers, err := ScanMarkerFiles(dir)
	if err != nil {
		t.Fatalf("ScanMarkerFiles() error = %v", err)
	}
	if len(markers) != 0 {
		t.Errorf("ScanMarkerFiles() found %d markers; want 0", len(markers))
	}
}
