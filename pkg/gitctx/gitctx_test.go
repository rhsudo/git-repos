package gitctx

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/roberthamel/git-repos/internal/testhelpers"
)

func TestNew_ValidSchema(t *testing.T) {
	gr, err := New("https://valid.url", "subpath", "version", "localPath", false)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}
	if gr.String() != "-? https://valid.url subpath version localPath\n" {
		t.Errorf("String() = %q; want %q", gr.String(), "-? https://valid.url subpath version localPath\n")
	}
}

func TestValidate_EmptyRepoURL(t *testing.T) {
	gr, err := New("", "subpath", "version", "localPath", false)
	if gr != nil {
		t.Errorf("New() with empty URL returned non-nil gr; want nil")
	}
	errs := strings.Split(err.Error(), "\n")
	if len(errs) != 2 {
		t.Errorf("Error split into %d parts; want 2", len(errs))
	}
	if errs[0] != "- missing required flag --repo-url" {
		t.Errorf("First error = %q; want %q", errs[0], "- missing required flag --repo-url")
	}
	if errs[1] != "- invalid repo URL. Must start with https:// or git@" {
		t.Errorf("Second error = %q; want %q", errs[1], "- invalid repo URL. Must start with https:// or git@")
	}
}

func TestValidate_InvalidRepoURL(t *testing.T) {
	gr, err := New("invalidURL", "subpath", "version", "localPath", false)
	if gr != nil {
		t.Errorf("New() with invalid URL returned non-nil gr; want nil")
	}
	errs := strings.Split(err.Error(), "\n")
	if len(errs) != 1 || errs[0] != "- invalid repo URL. Must start with https:// or git@" {
		t.Errorf("Error = %v; want single error about invalid URL", err)
	}
}

func TestValidate_EmptyVersion(t *testing.T) {
	gr, err := New("https://valid.url", "subpath", "", "localPath", false)
	if gr != nil {
		t.Errorf("New() with empty version returned non-nil gr; want nil")
	}
	errs := strings.Split(err.Error(), "\n")
	if len(errs) != 1 || errs[0] != "- missing required flag --version" {
		t.Errorf("Error = %v; want single error about missing version", err)
	}
}

func TestValidate_ValidGitCtxHttps(t *testing.T) {
	gr, err := New("https://valid.url", "subpath", "version", "localPath", false)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}
	if gr.String() != "-? https://valid.url subpath version localPath\n" {
		t.Errorf("String() = %q; want %q", gr.String(), "-? https://valid.url subpath version localPath\n")
	}
}

func TestValidate_ValidGitCtxGit(t *testing.T) {
	gr, err := New("git@valid.url", "subpath", "version", "localPath", true)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}
	if gr.String() != "-! git@valid.url subpath version localPath\n" {
		t.Errorf("String() = %q; want %q", gr.String(), "-! git@valid.url subpath version localPath\n")
	}
}

func TestString_ShouldIgnore(t *testing.T) {
	gr, err := New("https://valid.url", "subpath", "version", "localPath", true)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}
	if gr.String() != "-! https://valid.url subpath version localPath\n" {
		t.Errorf("String() = %q; want %q", gr.String(), "-! https://valid.url subpath version localPath\n")
	}
}

func TestString_ShouldNotIgnore(t *testing.T) {
	gr, err := New("https://valid.url", "subpath", "version", "localPath", false)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}
	if gr.String() != "-? https://valid.url subpath version localPath\n" {
		t.Errorf("String() = %q; want %q", gr.String(), "-? https://valid.url subpath version localPath\n")
	}
}

func TestAddTimestampToString_ValidFormat(t *testing.T) {
	gr, err := New("https://valid.url", "", "version", "", false)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}
	ts := time.Now().Format(time.RFC3339)
	ss, err := gr.AddTimestampToString(ts)
	if err != nil {
		t.Fatalf("AddTimestampToString() error = %v; want nil", err)
	}
	expected := "-? https://valid.url * version . [" + ts + "]\n"
	if ss != expected {
		t.Errorf("AddTimestampToString() = %q; want %q", ss, expected)
	}
}

func TestAddTimestampToString_InvalidFormat(t *testing.T) {
	gr, err := New("https://valid.url", "subpath", "version", "localPath", false)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}
	ts := time.Now()
	ss, err := gr.AddTimestampToString(ts.String())
	if ss != "" {
		t.Errorf("AddTimestampToString() returned non-empty string %q for invalid format; want empty", ss)
	}
	if err == nil {
		t.Error("AddTimestampToString() returned nil error for invalid format; want error")
	} else if !strings.HasPrefix(err.Error(), "timestamp does not conform to RFC3339:") {
		t.Errorf("Error = %v; want prefix %q", err, "timestamp does not conform to RFC3339:")
	}
}

func TestAddTimestampToString_EmptyString(t *testing.T) {
	gr, err := New("https://valid.url", "subpath", "version", "localPath", false)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}
	ss, err := gr.AddTimestampToString("")
	if ss != "" {
		t.Errorf("AddTimestampToString() returned non-empty string %q for empty input; want empty", ss)
	}
	if err == nil {
		t.Error("AddTimestampToString() returned nil error for empty string; want error")
	} else if !strings.HasPrefix(err.Error(), "timestamp does not conform to RFC3339:") {
		t.Errorf("Error = %v; want prefix %q", err, "timestamp does not conform to RFC3339:")
	}
}

func TestAddToFile(t *testing.T) {
	gr, err := New("https://github.com/test/repo", "subpath", "v1.0.0", "tmp/test-repo", false)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}

	filename := "/tmp/git-repos-addtofile-test/.gitrepos"
	testhelpers.BeforeTest(t, filename)
	defer testhelpers.AfterTest(t, filename)

	err = gr.AddToFile(filename)
	if err != nil {
		t.Fatalf("AddToFile() error = %v; want nil", err)
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("ReadFile() error = %v; want nil", err)
	}
	expected := "-? https://github.com/test/repo subpath v1.0.0 tmp/test-repo\n"
	if string(content) != expected {
		t.Errorf("File content = %q; want %q", string(content), expected)
	}
}

func TestAddToFile_Append(t *testing.T) {
	gr1, err := New("https://github.com/test/repo1", "sub1", "v1.0.0", "tmp/repo1", false)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}

	gr2, err := New("https://github.com/test/repo2", "sub2", "v2.0.0", "tmp/repo2", true)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}

	filename := "/tmp/git-repos-append-test/.gitrepos"
	testhelpers.BeforeTest(t, filename)
	defer testhelpers.AfterTest(t, filename)

	// Write first entry
	err = gr1.AddToFile(filename)
	if err != nil {
		t.Fatalf("AddToFile() first call error = %v; want nil", err)
	}

	// Append second entry
	err = gr2.AddToFile(filename)
	if err != nil {
		t.Fatalf("AddToFile() second call error = %v; want nil", err)
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("ReadFile() error = %v; want nil", err)
	}
	expected := "-? https://github.com/test/repo1 sub1 v1.0.0 tmp/repo1\n-! https://github.com/test/repo2 sub2 v2.0.0 tmp/repo2\n"
	if string(content) != expected {
		t.Errorf("File content = %q; want %q", string(content), expected)
	}
}