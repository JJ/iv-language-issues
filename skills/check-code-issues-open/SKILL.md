---
name: check-code-issues-open
description: >-
  Check that every GitHub issue referenced by the commits responsible for the
  current programming source code is still open. Use when validating that code
  references, issue-driven work, or releases do not depend on closed issues.
---

# Check that code-referenced issues are open

Check the GitHub state of every issue identified by the
`iv-language-issues` analyzer.

## Workflow

1. Determine the target repository. Use the current Git worktree unless the
   user provides a directory.
2. Run the composable check script:

   ```bash
   ./scripts/check.sh "$repository_dir"
   ```

   Resolve the script path from this skill's installed directory if necessary.
   It runs the sibling analyzer, resolves the GitHub repository, and queries
   every distinct issue read-only through `gh`.
3. Parse the script's JSON output. Use its `status` and `issues` fields:
   - `PASS`: no issues are referenced by the current code, or every referenced
     issue is `OPEN`.
   - `FAIL`: at least one referenced issue is `CLOSED`.
   - `ERROR`: an analyzer or GitHub lookup failed.
4. Report a concise table with issue number, state, title, URL, and the files
   and line ranges in `commits`. Clearly distinguish closed issues from lookup
   errors.

Do not modify issue state. Do not reopen, close, or create issues.
Issue numbers are local to the repository, so never query them against another
repository.

When composing this check into another skill, call `scripts/check.sh` directly
and consume its JSON. Exit codes are `0` for `PASS`, `1` for `FAIL`, and `2`
for `ERROR`; do not attempt to invoke this skill as a nested slash command.
