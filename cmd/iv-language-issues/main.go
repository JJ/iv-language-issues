// Command iv-language-issues inspects a Git repository directory, identifies
// programming source code files via codefiles.Find, attributes lines via
// git blame, and writes an LLM-consumable JSON report mapping issue numbers
// to commits and line ranges on stdout.
package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/JJ/iv-language-issues/pkg/codefiles"
)

const (
	exitOK           = 0
	exitRuntimeError = 1
	exitUsageError   = 2
	defaultDir       = "."
)

var version = "dev"

// Report is the top-level JSON document emitted on stdout.
type Report struct {
	Directory string        `json:"directory"`
	Issues    []IssueReport `json:"issues"`
}

// IssueReport groups blamed commits and line ranges for a single issue number.
type IssueReport struct {
	Issue   int            `json:"issue"`
	Commits []CommitReport `json:"commits"`
}

// CommitReport lists the contiguous line ranges attributed to a single commit.
type CommitReport struct {
	Commit string                `json:"commit"`
	Ranges []codefiles.LineRange `json:"ranges"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var flagBuf bytes.Buffer
	fs := flag.NewFlagSet("iv-language-issues", flag.ContinueOnError)
	fs.SetOutput(&flagBuf)
	showVersion := fs.Bool("version", false, "print version and exit")
	fs.Usage = func() {
		out := fs.Output()
		fmt.Fprintln(out, "Usage: iv-language-issues [dir]")
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "Analyze programming source files in dir (defaults to \".\") with git blame")
		fmt.Fprintln(out, "and output a JSON report mapping issue numbers to commits and line ranges.")
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "Output schema (stdout):")
		fmt.Fprintln(out, "  {\"directory\": string, \"issues\": [{\"issue\": int, \"commits\": [{\"commit\": string, \"ranges\": [{\"file\": string, \"start\": int, \"end\": int}]}]}]}")
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "Options:")
		fmt.Fprintln(out, "  -version  Print version and exit")
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "Exit codes:")
		fmt.Fprintln(out, "  0  Success")
		fmt.Fprintln(out, "  1  Runtime or git/filesystem error (message written to stderr)")
		fmt.Fprintln(out, "  2  Invalid command-line arguments")
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, flagBuf.String())
			return exitOK
		}
		fmt.Fprint(stderr, flagBuf.String())
		return exitUsageError
	}

	if *showVersion {
		if fs.NArg() != 0 {
			fmt.Fprintln(&flagBuf, "error: -version does not accept arguments")
			fs.Usage()
			fmt.Fprint(stderr, flagBuf.String())
			return exitUsageError
		}
		fmt.Fprintln(stdout, version)
		return exitOK
	}

	if fs.NArg() > 1 {
		fmt.Fprintf(stderr, "error: expected at most 1 directory argument, got %d\n", fs.NArg())
		fs.SetOutput(stderr)
		fs.Usage()
		return exitUsageError
	}

	dir := defaultDir
	if fs.NArg() == 1 && fs.Arg(0) != "" {
		dir = fs.Arg(0)
	}

	byIssue, err := codefiles.BlameIssues(dir)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return exitRuntimeError
	}

	report := buildReport(dir, byIssue)
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(report); err != nil {
		fmt.Fprintf(stderr, "error encoding JSON output: %v\n", err)
		return exitRuntimeError
	}

	return exitOK
}

func buildReport(dir string, byIssue map[int]map[string][]codefiles.LineRange) Report {
	issueNums := make([]int, 0, len(byIssue))
	for issue := range byIssue {
		issueNums = append(issueNums, issue)
	}
	slices.Sort(issueNums)

	issues := make([]IssueReport, 0, len(issueNums))
	for _, issue := range issueNums {
		byCommit := byIssue[issue]
		hashes := make([]string, 0, len(byCommit))
		for hash := range byCommit {
			hashes = append(hashes, hash)
		}
		slices.Sort(hashes)

		commits := make([]CommitReport, 0, len(hashes))
		for _, hash := range hashes {
			ranges := slices.Clone(byCommit[hash])
			slices.SortFunc(ranges, compareLineRanges)
			commits = append(commits, CommitReport{
				Commit: hash,
				Ranges: ranges,
			})
		}

		issues = append(issues, IssueReport{
			Issue:   issue,
			Commits: commits,
		})
	}

	return Report{
		Directory: dir,
		Issues:    issues,
	}
}

func compareLineRanges(a, b codefiles.LineRange) int {
	if c := cmp.Compare(a.File, b.File); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Start, b.Start); c != 0 {
		return c
	}
	return cmp.Compare(a.End, b.End)
}
