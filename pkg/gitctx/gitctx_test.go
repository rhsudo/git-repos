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
	if errs[1] != "- invalid repo URL. Must start with https://, git@, file://, or /" {
		t.Errorf("Second error = %q; want %q", errs[1], "- invalid repo URL. Must start with https://, git@, file://, or /")
	}
}

func TestValidate_InvalidRepoURL(t *testing.T) {
	gr, err := New("invalidURL", "subpath", "version", "localPath", false)
	if gr != nil {
		t.Errorf("New() with invalid URL returned non-nil gr; want nil")
	}
	errs := strings.Split(err.Error(), "\n")
	if len(errs) != 1 || errs[0] != "- invalid repo URL. Must start with https://, git@, file://, or /" {
		t.Errorf("Error = %v; want single error about invalid URL", err)
	}
}

func TestValidate_EmptyVersion(t *testing.T) {
	gr, err := New("https://valid.url", "subpath", "", "localPath", false)
	if err != nil {
		t.Fatalf("New() error = %v; want nil (version is now optional)", err)
	}
	if gr.Version != "" {
		t.Errorf("Version = %q; want empty string", gr.Version)
	}
	// Versionless format: 3 fields instead of 4
	expected := "-? https://valid.url subpath localPath\n"
	if gr.String() != expected {
		t.Errorf("String() = %q; want %q", gr.String(), expected)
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

func TestNew_NoVersion(t *testing.T) {
	gr, err := New("https://valid.url", "subpath", "", "localPath", false)
	if err != nil {
		t.Fatalf("New() error = %v; want nil", err)
	}
	expected := "-? https://valid.url subpath localPath\n"
	if gr.String() != expected {
		t.Errorf("String() = %q; want %q", gr.String(), expected)
	}
}

func TestParseGitReposLine_Versionless(t *testing.T) {
	// 3-field format: -? <repo-url> <subpath> <local-path>
	content := "-? https://github.com/user/repo * lib-a\n"
	filename := "/tmp/git-repos-parseline-test/.gitrepos"
	dir := "/tmp/git-repos-parseline-test"
	os.MkdirAll(dir, 0755)
	defer os.RemoveAll(dir)
	os.WriteFile(filename, []byte(content), 0644)

	repos, err := ReadGitReposFile(filename)
	if err != nil {
		t.Fatalf("ReadGitReposFile() error = %v", err)
	}
	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}
	if repos[0].Version != "" {
		t.Errorf("Version = %q; want empty", repos[0].Version)
	}
	if repos[0].LocalPath != "lib-a" {
		t.Errorf("LocalPath = %q; want 'lib-a'", repos[0].LocalPath)
	}
}

func TestParseGitReposLine_WithTimestamp(t *testing.T) {
	content := "-? https://github.com/user/repo * main lib-a [2024-01-15T10:30:00Z]\n"
	filename := "/tmp/git-repos-timestamp-test/.gitrepos"
	dir := "/tmp/git-repos-timestamp-test"
	os.MkdirAll(dir, 0755)
	defer os.RemoveAll(dir)
	os.WriteFile(filename, []byte(content), 0644)

	repos, err := ReadGitReposFile(filename)
	if err != nil {
		t.Fatalf("ReadGitReposFile() error = %v", err)
	}
	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}
	if repos[0].Version != "main" {
		t.Errorf("Version = %q; want 'main'", repos[0].Version)
	}
	if repos[0].LocalPath != "lib-a" {
		t.Errorf("LocalPath = %q; want 'lib-a'", repos[0].LocalPath)
	}
}

func TestUpdateTimestampsInFile(t *testing.T) {
	filename := "/tmp/git-repos-update-ts-test/.gitrepos"
	dir := "/tmp/git-repos-update-ts-test"
	os.MkdirAll(dir, 0755)
	defer os.RemoveAll(dir)

	content := "-? https://github.com/user/repo * main lib-a\n-? https://github.com/user/repo2 * v1.0 lib-b\n"
	os.WriteFile(filename, []byte(content), 0644)

	processed := map[string]bool{"lib-a": true}
	err := UpdateTimestampsInFile(filename, processed)
	if err != nil {
		t.Fatalf("UpdateTimestampsInFile() error = %v", err)
	}

	result, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	lines := strings.Split(string(result), "\n")
	// First line should have timestamp
	if !strings.Contains(lines[0], "[") {
		t.Errorf("line 0 should have timestamp: %q", lines[0])
	}
	// Second line should NOT have timestamp
	if strings.Contains(lines[1], "[") {
		t.Errorf("line 1 should NOT have timestamp: %q", lines[1])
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