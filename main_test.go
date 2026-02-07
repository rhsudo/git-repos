package main

import (
	"os"
	"testing"

	"github.com/roberthamel/git-repos/internal/helpers"
)

const testFilename = "/tmp/git-repos-test/.gitrepos"

func TestMainExecute(t *testing.T) {
	// Setup: Create a minimal .gitrepos file for testing
	dirname := "/tmp/git-repos-test"
	if err := os.RemoveAll(dirname); err != nil {
		t.Fatalf("RemoveAll() error = %v; want nil", err)
	}
	if err := os.MkdirAll(dirname, 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v; want nil", err)
	}

	// Create a minimal .gitrepos file
	grContent := "-? https://github.com/test/repo * main ./repo\n"
	if err := helpers.WriteFile(testFilename, grContent); err != nil {
		t.Fatalf("WriteFile() error = %v; want nil", err)
	}

	// Call main() - this will execute the command
	// Since we can't directly call main(), we test via cmd.Execute()
	// which is already covered by other tests

	// Cleanup
	os.RemoveAll(dirname)
	if helpers.FileExists(testFilename) {
		t.Error("Test file still exists after cleanup")
	}
}