package codefiles

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var issueRefPattern = regexp.MustCompile(`#([0-9]+)\b`)

// LineRange represents a contiguous inclusive 1-based line range in File
// attributed to a commit in the current version of the file.
type LineRange struct {
	File  string `json:"file"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

// BlameIssues finds programming source files in dir via Find, runs git blame on
// each tracked file, and returns a map keyed by issue number to commit hash to
// the list of line ranges in the current files affected by that commit.
//
// Issue numbers are extracted from #<number> references anywhere in each
// commit's message. Commits without issue references, uncommitted lines, and
// untracked files are omitted.
func BlameIssues(dir string) (map[int]map[string][]LineRange, error) {
	files, err := Find(dir)
	if err != nil {
		return nil, err
	}

	targetDir := dir
	if targetDir == "" {
		targetDir = "."
	}

	if err := ensureGitRepo(targetDir); err != nil {
		return nil, err
	}

	hasHead, err := hasHeadCommit(targetDir)
	if err != nil {
		return nil, err
	}
	if !hasHead || len(files) == 0 {
		return map[int]map[string][]LineRange{}, nil
	}

	tracked, err := trackedFiles(targetDir)
	if err != nil {
		return nil, err
	}

	commitRanges := make(map[string][]LineRange)
	var commitOrder []string

	for _, file := range files {
		relPath, err := filepath.Rel(targetDir, file)
		if err != nil {
			return nil, fmt.Errorf("relative path for %q: %w", file, err)
		}
		slashRel := filepath.ToSlash(relPath)
		if _, ok := tracked[slashRel]; !ok {
			continue
		}

		if err := blameFile(targetDir, slashRel, file, commitRanges, &commitOrder); err != nil {
			return nil, err
		}
	}

	if len(commitOrder) == 0 {
		return map[int]map[string][]LineRange{}, nil
	}

	messages, err := commitMessages(targetDir, commitOrder)
	if err != nil {
		return nil, err
	}

	result := make(map[int]map[string][]LineRange)
	for _, hash := range commitOrder {
		issues := extractIssueNumbers(messages[hash])
		if len(issues) == 0 {
			continue
		}
		ranges := commitRanges[hash]
		for _, issue := range issues {
			if result[issue] == nil {
				result[issue] = make(map[string][]LineRange)
			}
			result[issue][hash] = slices.Clone(ranges)
		}
	}

	return result, nil
}

func runGit(dir string, stdin io.Reader, args ...string) ([]byte, error) {
	fullArgs := append([]string{"-C", dir}, args...)
	cmd := exec.Command("git", fullArgs...)
	cmd.Stdin = stdin

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg != "" {
			return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, errMsg)
		}
		return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}

	return stdout.Bytes(), nil
}

func ensureGitRepo(dir string) error {
	out, err := runGit(dir, nil, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(out)) != "true" {
		return fmt.Errorf("%q is not inside a git working tree", dir)
	}
	return nil
}

func hasHeadCommit(dir string) (bool, error) {
	_, err := runGit(dir, nil, "rev-parse", "--verify", "--quiet", "HEAD")
	if err == nil {
		return true, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return false, nil
	}
	return false, err
}

func trackedFiles(dir string) (map[string]struct{}, error) {
	out, err := runGit(dir, nil, "ls-files", "-z")
	if err != nil {
		return nil, err
	}

	tracked := make(map[string]struct{})
	for _, entry := range bytes.Split(out, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		tracked[string(entry)] = struct{}{}
	}
	return tracked, nil
}

func blameFile(
	dir string,
	relPath string,
	displayPath string,
	commitRanges map[string][]LineRange,
	commitOrder *[]string,
) error {
	cmd := exec.Command("git", "-C", dir, "blame", "--porcelain", "--", relPath)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("git blame pipe for %q: %w", displayPath, err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start git blame for %q: %w", displayPath, err)
	}

	reader := bufio.NewReader(stdout)
	inBlock := false
	var currentHash string
	var currentLine int
	var parseErr error

	for {
		rawLine, readErr := reader.ReadString('\n')
		if len(rawLine) > 0 && parseErr == nil {
			line := strings.TrimSuffix(strings.TrimSuffix(rawLine, "\n"), "\r")
			if !inBlock {
				hash, finalLine, ok := parseBlameHeader(line)
				if !ok {
					parseErr = fmt.Errorf("unexpected git blame header %q in %q", line, displayPath)
				} else {
					currentHash = hash
					currentLine = finalLine
					inBlock = true
				}
			} else if strings.HasPrefix(rawLine, "\t") {
				if !isZeroHash(currentHash) {
					if _, seen := commitRanges[currentHash]; !seen {
						*commitOrder = append(*commitOrder, currentHash)
					}
					commitRanges[currentHash] = appendLineRange(commitRanges[currentHash], displayPath, currentLine)
				}
				inBlock = false
			}
		}

		if readErr != nil {
			if readErr != io.EOF && parseErr == nil {
				parseErr = fmt.Errorf("read git blame output for %q: %w", displayPath, readErr)
			}
			break
		}
	}

	waitErr := cmd.Wait()
	if waitErr != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg != "" {
			return fmt.Errorf("git blame %q: %w: %s", displayPath, waitErr, errMsg)
		}
		return fmt.Errorf("git blame %q: %w", displayPath, waitErr)
	}
	if parseErr != nil {
		return parseErr
	}
	if inBlock {
		return fmt.Errorf("unexpected EOF while parsing git blame output for %q", displayPath)
	}
	return nil
}

func parseBlameHeader(line string) (string, int, bool) {
	fields := strings.Fields(line)
	if len(fields) < 3 {
		return "", 0, false
	}
	hash := fields[0]
	if !isHexHash(hash) {
		return "", 0, false
	}
	finalLine, err := strconv.Atoi(fields[2])
	if err != nil || finalLine <= 0 {
		return "", 0, false
	}
	return strings.ToLower(hash), finalLine, true
}

func isHexHash(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func isZeroHash(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '0' {
			return false
		}
	}
	return true
}

func appendLineRange(ranges []LineRange, file string, line int) []LineRange {
	if n := len(ranges); n > 0 {
		last := &ranges[n-1]
		if last.File == file && last.End+1 == line {
			last.End = line
			return ranges
		}
	}
	return append(ranges, LineRange{
		File:  file,
		Start: line,
		End:   line,
	})
}

func commitMessages(dir string, commits []string) (map[string]string, error) {
	stdin := strings.Join(commits, "\n") + "\n"
	out, err := runGit(dir, strings.NewReader(stdin), "log", "--no-walk", "--stdin", "--format=%H%x00%B%x00")
	if err != nil {
		return nil, err
	}

	parts := strings.Split(string(out), "\x00")
	msgs := make(map[string]string, len(commits))
	for i := 0; i+1 < len(parts); i += 2 {
		hash := strings.ToLower(strings.TrimSpace(parts[i]))
		if hash != "" {
			msgs[hash] = parts[i+1]
		}
	}
	return msgs, nil
}

func extractIssueNumbers(msg string) []int {
	matches := issueRefPattern.FindAllStringSubmatch(msg, -1)
	if len(matches) == 0 {
		return nil
	}

	seen := make(map[int]struct{}, len(matches))
	var issues []int
	for _, match := range matches {
		num, err := strconv.Atoi(match[1])
		if err != nil || num <= 0 {
			continue
		}
		if _, ok := seen[num]; ok {
			continue
		}
		seen[num] = struct{}{}
		issues = append(issues, num)
	}
	return issues
}
