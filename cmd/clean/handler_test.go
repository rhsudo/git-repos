package clean

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func setupCleanTest(t *testing.T) (string, func()) {
	t.Helper()
	dir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	os.Chdir(dir)
	return dir, func() { os.Chdir(origDir) }
}

func TestClean_RemovesManagedDirectories(t *testing.T) {
	dir, cleanup := setupCleanTest(t)
	defer cleanup()

	// Create .gitrepos config
	config := "-? https://github.com/user/repo * main lib-a\n-? https://github.com/user/repo2 * v1.0 lib-b\n"
	os.WriteFile(filepath.Join(dir, ".gitrepos"), []byte(config), 0644)

	// Create the directories
	os.MkdirAll(filepath.Join(dir, "lib-a"), 0755)
	os.MkdirAll(filepath.Join(dir, "lib-b"), 0755)
	os.WriteFile(filepath.Join(dir, "lib-a", "file.txt"), []byte("test"), 0644)

	cmd := NewCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	// Verify directories were deleted
	if _, err := os.Stat(filepath.Join(dir, "lib-a")); !os.IsNotExist(err) {
		t.Error("lib-a directory should be deleted")
	}
	if _, err := os.Stat(filepath.Join(dir, "lib-b")); !os.IsNotExist(err) {
		t.Error("lib-b directory should be deleted")
	}
}

func TestClean_DryRun(t *testing.T) {
	dir, cleanup := setupCleanTest(t)
	defer cleanup()

	config := "-? https://github.com/user/repo * main lib-a\n"
	os.WriteFile(filepath.Join(dir, ".gitrepos"), []byte(config), 0644)
	os.MkdirAll(filepath.Join(dir, "lib-a"), 0755)

	cmd := NewCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"--dry-run"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	// Directory should still exist
	if _, err := os.Stat(filepath.Join(dir, "lib-a")); os.IsNotExist(err) {
		t.Error("lib-a directory should NOT be deleted in dry-run mode")
	}
}

func TestClean_MissingGitreposFile(t *testing.T) {
	_, cleanup := setupCleanTest(t)
	defer cleanup()

	cmd := NewCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if err == nil {
		t.Error("Execute() should return error when .gitrepos file is missing")
	}
}

func TestClean_AlreadyClean(t *testing.T) {
	dir, cleanup := setupCleanTest(t)
	defer cleanup()

	config := "-? https://github.com/user/repo * main lib-a\n"
	os.WriteFile(filepath.Join(dir, ".gitrepos"), []byte(config), 0644)
	// Don't create lib-a directory

	cmd := NewCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
}
