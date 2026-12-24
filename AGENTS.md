# Agent Instructions

## Critical Rules

- **Never run tests.** Do not execute `go test` or any test runner commands locally in this repository. Tests are executed in CI via GitHub Actions (`.github/workflows/test.yml`).
- **Avoid brittle tests and literal constants in tests.** Always define descriptive named constants or constant arrays/slices (for example, `USER_STORY_NO_COMMITS_ISSUE`, `ACTUAL_CODE_ISSUES`, named test file paths, and named line/issue constants) instead of scattering raw literal numbers, issue IDs, or file paths across test setups and assertions.
- **Keep live-repository tests resilient.** Do not write repository assertions that break as new commits are added or when CI runs on a shallow checkout (`actions/checkout` defaults to `fetch-depth: 1`).

## Repository Overview

`github.com/JJ/iv-language-issues` is a Go module (`go.mod`) whose goal is to identify GitHub issues affecting the current source code of a repository.

### Key Files & Packages

- `go.mod` / `go.sum`: Go module definition (`go 1.27.5`) using `github.com/go-enry/go-enry/v2` for programming language and file classification.
- `pkg/codefiles/codefiles.go`: Defines `Find(dir string) ([]string, error)`, which recursively walks a directory and returns regular files classified as programming source code by `go-enry` (excluding dotfiles, vendor directories, documentation, configuration, images, binary files, and generated code).
- `pkg/codefiles/blame.go`: Defines `LineRange` and `BlameIssues(dir string) (map[int]map[string][]LineRange, error)`, which uses `Find(dir)`, runs `git blame --porcelain` over tracked code files, looks up commit messages via `git log`, extracts `#<number>` issue references, and returns a map of issue number -> commit hash -> contiguous `LineRange` slices in the current files.
- `pkg/codefiles/codefiles_test.go` and `pkg/codefiles/blame_test.go`: Unit and integration tests for `pkg/codefiles` (do not run them locally).
- `.github/workflows/test.yml`: CI pipeline running `go mod verify`, `go vet ./...`, `go build ./...`, and `go test -v -race ./...`.
