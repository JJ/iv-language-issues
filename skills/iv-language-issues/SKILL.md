---
name: iv-language-issues
description: >-
  Identify which GitHub issues affect the current programming source code of a
  Git repository and retrieve the commits and line ranges attributed to each
  issue. Use when the user asks which issues affect current code, wants to map
  source lines or files to issues via git blame, or wants to audit issue-to-code
  traceability.
---

# iv-language-issues

Maps GitHub `#<number>` issue references in Git commit messages to the exact
commits and contiguous 1-based line ranges in the current programming source
files of a repository (excluding documentation, configuration, dotfiles, vendor
directories, binary files, images, and generated code via `go-enry`).

## How to Run

Execute the helper script [run.sh](./scripts/run.sh), optionally passing a
target directory (defaults to `.`):

```bash
./scripts/run.sh [dir]
```

Or invoke the installed CLI binary directly if `iv-language-issues` is on
`PATH`:

```bash
iv-language-issues [dir]
```

## Output Schema (`stdout`)

The command prints deterministic JSON to `stdout` (and errors to `stderr`):

```json
{
  "directory": ".",
  "issues": [
    {
      "issue": 2,
      "commits": [
        {
          "commit": "720985e04d504c2617a4a48cca2add51d0fae07b",
          "ranges": [
            {
              "file": "pkg/codefiles/codefiles.go",
              "start": 4,
              "end": 15
            }
          ]
        }
      ]
    }
  ]
}
```

- `issues`: sorted ascending by `issue` number (`[]` if no issues affect tracked code files).
- `commits`: sorted ascending by full `commit` SHA.
- `ranges`: sorted by `file`, `start`, and `end` (1-based inclusive line numbers in the current file).
- Uncommitted lines, untracked files, non-code files, and commits without `#<number>` references are omitted.

## Exit Codes

- `0`: Success (valid JSON written to `stdout`).
- `1`: Runtime, filesystem, or Git error (message written to `stderr`).
- `2`: Invalid CLI arguments or flags (usage written to `stderr`).

## Workflow Notes

1. If the repository is a shallow clone (`git rev-parse --is-shallow-repository` is `true`), `git blame` attributes older lines to the shallow boundary commit; note this caveat when reporting results.
2. To inspect how an issue's wording relates to the code it changed, read the returned `file` and `[start, end]` line ranges directly after running the tool.
