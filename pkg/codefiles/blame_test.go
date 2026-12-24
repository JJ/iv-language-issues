package codefiles

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// USER_STORY_NO_COMMITS_ISSUE only touched CI configuration, not code files.
const USER_STORY_NO_COMMITS_ISSUE = 1

// ACTUAL_CODE_ISSUES lists repository issues with commits affecting code files.
// Go does not allow const arrays, so a fixed-size package array is used.
var ACTUAL_CODE_ISSUES = [...]int{2, 3}

func TestBlameIssues_MultipleCommitsIssuesAndFiles(t *testing.T) {
	repo := initTestGitRepo(t)

	// Commit 1 (#1): initial code file and a non-code README.
	writeRepoFile(t, repo, "main.go", strings.Join([]string{
		"package main",
		"",
		"func a() int { return 1 }",
		"func b() int { return 2 }",
		"func c() int { return 3 }",
		"func d() int { return 4 }",
	}, "\n")+"\n")
	writeRepoFile(t, repo, "README.md", "# Title\n")
	c1 := commitRepo(t, repo, "#1 initial implementation")

	// Commit 2 (#2, #3): insert lines in the middle of main.go and add a Python file.
	writeRepoFile(t, repo, "main.go", strings.Join([]string{
		"package main",
		"",
		"func a() int { return 1 }",
		"func mid1() int { return 10 }",
		"func mid2() int { return 20 }",
		"func b() int { return 2 }",
		"func c() int { return 3 }",
		"func d() int { return 4 }",
	}, "\n")+"\n")
	writeRepoFile(t, repo, "helper/calc.py", strings.Join([]string{
		"def add(x, y):",
		"    return x + y",
		"",
		"def sub(x, y):",
		"    return x - y",
	}, "\n")+"\n")
	c2 := commitRepo(t, repo, "closes #2, #3 add helper and middle funcs")

	// Commit 3 (no issue): overwrite line 2 in main.go, splitting c1's lines 1..3.
	writeRepoFile(t, repo, "main.go", strings.Join([]string{
		"package main",
		"// package comment without issue",
		"func a() int { return 1 }",
		"func mid1() int { return 10 }",
		"func mid2() int { return 20 }",
		"func b() int { return 2 }",
		"func c() int { return 3 }",
		"func d() int { return 4 }",
	}, "\n")+"\n")
	c3 := commitRepo(t, repo, "Minor cleanup without issue")

	// Commit 4 (issue in body + duplicate #2): edit line 2 of helper/calc.py.
	writeRepoFile(t, repo, "helper/calc.py", strings.Join([]string{
		"def add(x, y):",
		"    return x + y + 0",
		"",
		"def sub(x, y):",
		"    return x - y",
	}, "\n")+"\n")
	c4 := commitRepo(t, repo, "Refine addition\n\nFixes #2 and updates #2")

	// Uncommitted change in main.go and untracked code file should be ignored.
	writeRepoFile(t, repo, "main.go", strings.Join([]string{
		"package main",
		"// package comment without issue",
		"func a() int { return 1 }",
		"func mid1() int { return 10 }",
		"func mid2() int { return 20 }",
		"func b() int { return 2 }",
		"func c() int { return 3 }",
		"func d() int { return 4 }",
		"// uncommitted trailing line",
	}, "\n")+"\n")
	writeRepoFile(t, repo, "untracked.go", "package main\nfunc unused() {}\n")

	got, err := BlameIssues(repo)
	if err != nil {
		t.Fatalf("BlameIssues(%q) returned unexpected error: %v", repo, err)
	}

	mainPath := filepath.Join(repo, "main.go")
	pyPath := filepath.Join(repo, "helper", "calc.py")

	if len(got) != 3 {
		t.Fatalf("expected 3 issues (1, 2, 3), got %d: %#v", len(got), got)
	}

	// Issue 1: only c1.
	if len(got[1]) != 1 {
		t.Fatalf("expected 1 commit for issue #1, got %#v", got[1])
	}
	wantC1 := []LineRange{
		{File: mainPath, Start: 1, End: 1},
		{File: mainPath, Start: 3, End: 3},
		{File: mainPath, Start: 6, End: 8},
	}
	if !slices.Equal(got[1][c1], wantC1) {
		t.Errorf("issue #1 commit %s ranges = %#v, want %#v", c1, got[1][c1], wantC1)
	}

	// Issue 2: c2 and c4.
	if len(got[2]) != 2 {
		t.Fatalf("expected 2 commits for issue #2, got %#v", got[2])
	}
	wantC2 := []LineRange{
		{File: pyPath, Start: 1, End: 1},
		{File: pyPath, Start: 3, End: 5},
		{File: mainPath, Start: 4, End: 5},
	}
	if !slices.Equal(got[2][c2], wantC2) {
		t.Errorf("issue #2 commit %s ranges = %#v, want %#v", c2, got[2][c2], wantC2)
	}
	wantC4 := []LineRange{
		{File: pyPath, Start: 2, End: 2},
	}
	if !slices.Equal(got[2][c4], wantC4) {
		t.Errorf("issue #2 commit %s ranges = %#v, want %#v", c4, got[2][c4], wantC4)
	}

	// Issue 3: c2 only.
	if len(got[3]) != 1 {
		t.Fatalf("expected 1 commit for issue #3, got %#v", got[3])
	}
	if !slices.Equal(got[3][c2], wantC2) {
		t.Errorf("issue #3 commit %s ranges = %#v, want %#v", c2, got[3][c2], wantC2)
	}

	// Ensure commit without issue (c3) is absent everywhere.
	for issue, commits := range got {
		if _, exists := commits[c3]; exists {
			t.Errorf("did not expect issueless commit %s under issue #%d", c3, issue)
		}
	}
}

func TestBlameIssues_SubdirectoryAndDefaultDir(t *testing.T) {
	repo := initTestGitRepo(t)

	writeRepoFile(t, repo, "root.go", "package root\n")
	writeRepoFile(t, repo, "sub/a.go", "package sub\n\nfunc A() {}\n")
	c1 := commitRepo(t, repo, "#10 add root and sub")

	subDir := filepath.Join(repo, "sub")
	subGot, err := BlameIssues(subDir)
	if err != nil {
		t.Fatalf("BlameIssues(%q) returned unexpected error: %v", subDir, err)
	}

	wantSub := []LineRange{
		{File: filepath.Join(subDir, "a.go"), Start: 1, End: 3},
	}
	if !slices.Equal(subGot[10][c1], wantSub) {
		t.Errorf("BlameIssues(%q) ranges = %#v, want %#v", subDir, subGot[10][c1], wantSub)
	}

	t.Chdir(repo)
	cwdGot, err := BlameIssues("")
	if err != nil {
		t.Fatalf("BlameIssues(\"\") returned unexpected error: %v", err)
	}
	wantAll := []LineRange{
		{File: "root.go", Start: 1, End: 1},
		{File: filepath.Join("sub", "a.go"), Start: 1, End: 3},
	}
	if !slices.Equal(cwdGot[10][c1], wantAll) {
		t.Errorf("BlameIssues(\"\") ranges = %#v, want %#v", cwdGot[10][c1], wantAll)
	}
}

func TestBlameIssues_CurrentRepository(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	codeFiles, err := Find(repoRoot)
	if err != nil {
		t.Fatalf("Find(%q) returned unexpected error: %v", repoRoot, err)
	}
	codeFileSet := make(map[string]struct{}, len(codeFiles))
	for _, f := range codeFiles {
		codeFileSet[f] = struct{}{}
	}

	got, err := BlameIssues(repoRoot)
	if err != nil {
		t.Fatalf("BlameIssues(%q) returned unexpected error: %v", repoRoot, err)
	}
	if got == nil {
		t.Fatalf("expected non-nil map from BlameIssues(%q)", repoRoot)
	}

	if _, exists := got[USER_STORY_NO_COMMITS_ISSUE]; exists {
		t.Errorf("did not expect non-code issue #%d in %#v", USER_STORY_NO_COMMITS_ISSUE, got)
	}

	if !isShallowRepo(t, repoRoot) {
		for _, issue := range ACTUAL_CODE_ISSUES {
			if len(got[issue]) == 0 {
				t.Errorf("expected commits for issue #%d in current repository, got %#v", issue, got)
			}
		}
	}

	for issue, commits := range got {
		if issue <= 1 {
			t.Errorf("expected positive non-user story issue number, got %d", issue)
		}
		if len(commits) == 0 {
			t.Errorf("issue #%d has empty commit map", issue)
		}
		for hash, ranges := range commits {
			if !isHexHash(hash) || isZeroHash(hash) {
				t.Errorf("issue #%d has invalid commit hash %q", issue, hash)
			}
			if len(ranges) == 0 {
				t.Errorf("issue #%d commit %s has empty line ranges", issue, hash)
			}
			for _, r := range ranges {
				if _, ok := codeFileSet[r.File]; !ok {
					t.Errorf("issue #%d commit %s references non-code or unexpected file %q", issue, hash, r.File)
				}
				if r.Start <= 0 || r.End < r.Start {
					t.Errorf("invalid line range %#v for issue #%d commit %s", r, issue, hash)
				}
			}
		}
	}
}

func TestBlameIssues_RepoWithoutCommits(t *testing.T) {
	repo := initTestGitRepo(t)
	writeRepoFile(t, repo, "main.go", "package main\n")
	runGitTest(t, repo, "add", "main.go")

	got, err := BlameIssues(repo)
	if err != nil {
		t.Fatalf("BlameIssues(%q) returned unexpected error: %v", repo, err)
	}
	if got == nil || len(got) != 0 {
		t.Errorf("expected empty non-nil map for repo without commits, got %#v", got)
	}
}

func TestBlameIssues_Errors(t *testing.T) {
	t.Run("nonexistent directory", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "does-not-exist")
		if _, err := BlameIssues(missing); err == nil {
			t.Fatalf("expected error for missing directory %q, got nil", missing)
		}
	})

	t.Run("path is a regular file", func(t *testing.T) {
		filePath := filepath.Join(t.TempDir(), "file.go")
		if err := os.WriteFile(filePath, []byte("package p\n"), 0o644); err != nil {
			t.Fatalf("write temp file: %v", err)
		}
		if _, err := BlameIssues(filePath); err == nil {
			t.Fatalf("expected error for file %q, got nil", filePath)
		}
	})

	t.Run("not a git repository", func(t *testing.T) {
		nonGit := t.TempDir()
		if err := os.WriteFile(filepath.Join(nonGit, "main.go"), []byte("package main\n"), 0o644); err != nil {
			t.Fatalf("write main.go: %v", err)
		}
		if _, err := BlameIssues(nonGit); err == nil {
			t.Fatalf("expected error for non-git directory %q, got nil", nonGit)
		}
	})
}

func TestExtractIssueNumbers(t *testing.T) {
	cases := []struct {
		name string
		msg  string
		want []int
	}{
		{name: "single subject ref", msg: "#2 adds documentation", want: []int{2}},
		{name: "multiple and duplicate", msg: "closes #2, #15\n\nRefs #2 and owner/repo#9", want: []int{2, 15, 9}},
		{name: "ignores zero and hex colors", msg: "color #123abc and #0", want: nil},
		{name: "no issue", msg: "Minor modifications", want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := extractIssueNumbers(tc.msg)
			if !slices.Equal(got, tc.want) {
				t.Errorf("extractIssueNumbers(%q) = %v, want %v", tc.msg, got, tc.want)
			}
		})
	}
}

func isShallowRepo(t *testing.T, repo string) bool {
	t.Helper()
	return strings.TrimSpace(runGitTest(t, repo, "rev-parse", "--is-shallow-repository")) == "true"
}

func initTestGitRepo(t *testing.T) string {
	t.Helper()
	// Create under t.TempDir() so git discovery stops within an isolated temp repo.
	repo := t.TempDir()
	runGitTest(t, repo, "init", "-q")
	runGitTest(t, repo, "config", "user.email", "test@example.com")
	runGitTest(t, repo, "config", "user.name", "Test User")
	return repo
}

func writeRepoFile(t *testing.T, repo, relPath, content string) {
	t.Helper()
	fullPath := filepath.Join(repo, relPath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("mkdir for %q: %v", relPath, err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write %q: %v", relPath, err)
	}
}

func commitRepo(t *testing.T, repo, message string) string {
	t.Helper()
	runGitTest(t, repo, "add", "-A")
	runGitTest(t, repo, "commit", "-q", "-m", message)
	return strings.TrimSpace(runGitTest(t, repo, "rev-parse", "HEAD"))
}

func runGitTest(t *testing.T, repo string, args ...string) string {
	t.Helper()
	fullArgs := append([]string{"-C", repo}, args...)
	cmd := exec.Command("git", fullArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return string(out)
}
