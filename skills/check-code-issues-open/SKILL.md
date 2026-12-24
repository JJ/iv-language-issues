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
2. Run the sibling skill's analyzer:

   ```bash
   ../iv-language-issues/scripts/run.sh "$repository_dir"
   ```

   Resolve the script path from this skill's installed directory if necessary.
3. Save and parse the analyzer's JSON output. Treat `issues[].issue` as the
   issue numbers to check.
4. Resolve the GitHub repository with:

   ```bash
   gh repo view --json nameWithOwner --jq .nameWithOwner
   ```

   Run it in the target repository. If GitHub cannot be inferred, report the
   problem and stop instead of guessing.
5. Query every distinct issue number in that repository:

   ```bash
   gh issue view "$number" --repo "$repository" \
     --json number,title,state,url
   ```

   The check is not a success if `gh` cannot retrieve an issue. Report lookup
   failures separately.
6. Classify the result:
   - `PASS`: no issues are referenced by the current code, or every referenced
     issue is `OPEN`.
   - `FAIL`: at least one referenced issue is `CLOSED` or `MERGED`.
   - `ERROR`: an analyzer or GitHub lookup failed.
7. Report a concise table with issue number, state, title, URL, and the files
   and line ranges from the analyzer that reference it. Clearly distinguish
   closed issues from lookup errors.

Do not modify issue state. Do not reopen, close, or create issues.
Issue numbers are local to the repository, so never query them against another
repository.
