package cmd

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/roberthamel/git-repos/internal/helpers"
)

func TestRootExecute(t *testing.T) {
	// Setup test directory
	dirname := "/tmp/git-repos"
	if err := os.RemoveAll(dirname); err != nil {
		t.Fatalf("RemoveAll() error = %v; want nil", err)
	}
	if err := os.MkdirAll(dirname, 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v; want nil", err)
	}

	root := NewRootCmd()

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{})
	err := root.Execute()

	if err != nil {
		t.Errorf("Execute() error = %v; want nil", err)
	}
	expected := fmt.Sprintf("%s\n\n", rootShortHelp)
	if buf.String() != expected {
		t.Errorf("Output = %q; want %q", buf.String(), expected)
	}

	// Cleanup
	os.RemoveAll(dirname)
}

func TestRootCmd(t *testing.T) {
	// Setup test directory and file
	filename := "/tmp/git-repos/.gitrepos"
	dirname := "/tmp/git-repos"
	if err := os.RemoveAll(dirname); err != nil {
		t.Fatalf("RemoveAll() error = %v; want nil", err)
	}
	if err := os.MkdirAll(dirname, 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v; want nil", err)
	}

	root := NewRootCmd()

	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{})
	err := root.Execute()

	if err != nil {
		t.Errorf("Execute() error = %v; want nil", err)
	}
	expected := fmt.Sprintf("%s\n\n", rootShortHelp)
	if buf.String() != expected {
		t.Errorf("Output = %q; want %q", buf.String(), expected)
	}

	// Cleanup
	os.RemoveAll(dirname)
	if helpers.FileExists(filename) {
		t.Error("Test file still exists after cleanup")
	}
}