package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JJ/iv-language-issues/pkg/codefiles"
)

const (
	testIssueFirst  = 1
	testIssueSecond = 2
	testMainFile    = "main.go"
	testReadmeFile  = "README.md"
	testGitEmail    = "test@example.com"
	testGitName     = "Test User"
	helpFlag        = "--help"
	unknownFlag     = "--unknown-flag"
	extraArgOne     = "dir1"
	extraArgTwo     = "dir2"
	missingDirName  = "does-not-exist"
	helpUsagePrefix = "Usage: iv-language-issues"
	firstLine       = 1
	initialEndLine  = 3
	extraLine       = 4
)

func TestRun_ExplicitAndDefaultDirectory(t *testing.T) {
	repo := initTestRepo(t)

	writeFile(t, repo, testMainFile, "package main\n\nfunc main() {}\n")
	writeFile(t, repo, testReadmeFile, "# Readme\n")
	c1 := commitAll(t, repo, fmt.Sprintf("#%d initial main", testIssueFirst))

	writeFile(t, repo, testMainFile, "package main\n\nfunc main() {}\nfunc extra() {}\n")
	c2 := commitAll(t, repo, fmt.Sprintf("refs #%d add extra", testIssueSecond))

	var stdout, stderr bytes.Buffer
	code := run([]string{repo}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("run([%q]) exit = %d, want %d; stderr=%s", repo, code, exitOK, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("expected empty stderr, got %q", stderr.String())
	}

	var got Report
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal stdout JSON: %v\nraw:\n%s", err, stdout.String())
	}

	want := Report{
		Directory: repo,
		Issues: []IssueReport{
			{
				Issue: testIssueFirst,
				Commits: []CommitReport{
					{
						Commit: c1,
						Ranges: []codefiles.LineRange{
							{File: filepath.Join(repo, testMainFile), Start: firstLine, End: initialEndLine},
						},
					},
				},
			},
			{
				Issue: testIssueSecond,
				Commits: []CommitReport{
					{
						Commit: c2,
						Ranges: []codefiles.LineRange{
							{File: filepath.Join(repo, testMainFile), Start: extraLine, End: extraLine},
						},
					},
				},
			},
		},
	}

	if !reportsEqual(got, want) {
		t.Errorf("Report mismatch:\ngot:  %#v\nwant: %#v", got, want)
	}

	// Default directory (no positional args) should inspect current working directory.
	t.Chdir(repo)
	stdout.Reset()
	stderr.Reset()

	code = run(nil, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("run(nil) exit = %d, want %d; stderr=%s", code, exitOK, stderr.String())
	}

	var cwdGot Report
	if err := json.Unmarshal(stdout.Bytes(), &cwdGot); err != nil {
		t.Fatalf("unmarshal cwd stdout JSON: %v", err)
	}
	if cwdGot.Directory != defaultDir {
		t.Errorf("Directory = %q, want %q", cwdGot.Directory, defaultDir)
	}
	if len(cwdGot.Issues) != len(want.Issues) {
		t.Fatalf("len(Issues) = %d, want %d", len(cwdGot.Issues), len(want.Issues))
	}
}

func TestRun_EmptyRepoProducesEmptyIssuesArray(t *testing.T) {
	repo := initTestRepo(t)

	var stdout, stderr bytes.Buffer
	code := run([]string{repo}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("run([%q]) exit = %d, want %d; stderr=%s", repo, code, exitOK, stderr.String())
	}

	if !strings.Contains(stdout.String(), `"issues": []`) {
		t.Errorf("expected non-null empty issues array in JSON output, got:\n%s", stdout.String())
	}
}

func TestRun_HelpAndErrors(t *testing.T) {
	t.Run("help flag", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{helpFlag}, &stdout, &stderr)
		if code != exitOK {
			t.Fatalf("exit = %d, want %d", code, exitOK)
		}
		if !strings.Contains(stdout.String(), helpUsagePrefix) {
			t.Errorf("expected usage on stdout, got %q", stdout.String())
		}
		if stderr.Len() != 0 {
			t.Errorf("expected empty stderr, got %q", stderr.String())
		}
	})

	t.Run("unknown flag", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{unknownFlag}, &stdout, &stderr)
		if code != exitUsageError {
			t.Fatalf("exit = %d, want %d", code, exitUsageError)
		}
		if stdout.Len() != 0 {
			t.Errorf("expected empty stdout, got %q", stdout.String())
		}
		if stderr.Len() == 0 {
			t.Errorf("expected error message on stderr")
		}
	})

	t.Run("too many positional arguments", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{extraArgOne, extraArgTwo}, &stdout, &stderr)
		if code != exitUsageError {
			t.Fatalf("exit = %d, want %d", code, exitUsageError)
		}
		if stdout.Len() != 0 {
			t.Errorf("expected empty stdout, got %q", stdout.String())
		}
		if !strings.Contains(stderr.String(), helpUsagePrefix) {
			t.Errorf("expected usage on stderr, got %q", stderr.String())
		}
	})

	t.Run("missing directory", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), missingDirName)
		var stdout, stderr bytes.Buffer
		code := run([]string{missing}, &stdout, &stderr)
		if code != exitRuntimeError {
			t.Fatalf("exit = %d, want %d", code, exitRuntimeError)
		}
		if stdout.Len() != 0 {
			t.Errorf("expected empty stdout, got %q", stdout.String())
		}
		if stderr.Len() == 0 {
			t.Errorf("expected error message on stderr")
		}
	})
}

func reportsEqual(a, b Report) bool {
	if a.Directory != b.Directory || len(a.Issues) != len(b.Issues) {
		return false
	}
	for i := range a.Issues {
		if a.Issues[i].Issue != b.Issues[i].Issue || len(a.Issues[i].Commits) != len(b.Issues[i].Commits) {
			return false
		}
		for j := range a.Issues[i].Commits {
			ca := a.Issues[i].Commits[j]
			cb := b.Issues[i].Commits[j]
			if ca.Commit != cb.Commit || !slices.Equal(ca.Ranges, cb.Ranges) {
				return false
			}
		}
	}
	return true
}

func initTestRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.email", testGitEmail)
	runGit(t, repo, "config", "user.name", testGitName)
	return repo
}

func writeFile(t *testing.T, repo, relPath, content string) {
	t.Helper()
	full := filepath.Join(repo, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %q: %v", relPath, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %q: %v", relPath, err)
	}
}

func commitAll(t *testing.T, repo, msg string) string {
	t.Helper()
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", msg)
	return strings.TrimSpace(runGit(t, repo, "rev-parse", "HEAD"))
}

func runGit(t *testing.T, repo string, args ...string) string {
	t.Helper()
	fullArgs := append([]string{"-C", repo}, args...)
	cmd := exec.Command("git", fullArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return string(out)
}
