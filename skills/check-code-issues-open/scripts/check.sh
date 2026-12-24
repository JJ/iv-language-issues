#!/usr/bin/env bash
set -uo pipefail

target_dir="${1:-.}"
if [[ "$#" -gt 1 ]]; then
  printf 'Usage: %s [repository-dir]\n' "$0" >&2
  exit 2
fi

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
analyzer="$script_dir/../../iv-language-issues/scripts/run.sh"

for command_name in gh jq; do
  if ! command -v "$command_name" >/dev/null 2>&1; then
    printf 'error: %s is required\n' "$command_name" >&2
    exit 2
  fi
done

if [[ ! -x "$analyzer" ]]; then
  printf 'error: issue analyzer not found at %s\n' "$analyzer" >&2
  exit 2
fi

temporary_dir="$(mktemp -d)"
trap 'rm -rf "$temporary_dir"' EXIT
analysis_file="$temporary_dir/analysis.json"

if ! "$analyzer" "$target_dir" >"$analysis_file"; then
  printf 'error: issue analysis failed\n' >&2
  exit 2
fi

if ! jq -e '.issues | type == "array"' "$analysis_file" >/dev/null; then
  printf 'error: issue analyzer returned invalid JSON\n' >&2
  exit 2
fi

repository_root="$(git -C "$target_dir" rev-parse --show-toplevel 2>/dev/null)" || {
  printf 'error: %s is not inside a Git repository\n' "$target_dir" >&2
  exit 2
}

issue_count="$(jq '.issues | length' "$analysis_file")"
if [[ "$issue_count" -eq 0 ]]; then
  jq '{status: "PASS", repository: null, issues: []}' "$analysis_file"
  exit 0
fi

repository="$(
  cd "$repository_root"
  gh repo view --json nameWithOwner --jq .nameWithOwner
)" || {
  printf 'error: could not determine the GitHub repository for %s\n' "$repository_root" >&2
  exit 2
}

results_file="$temporary_dir/results.jsonl"
: >"$results_file"
has_closed=0
has_error=0

while IFS= read -r issue_json; do
  number="$(jq -r '.issue' <<<"$issue_json")"
  gh_error="$temporary_dir/gh-error.txt"

  if issue_state="$(gh issue view "$number" --repo "$repository" \
      --json number,title,state,url 2>"$gh_error")"; then
    jq -cn \
      --argjson source "$issue_json" \
      --argjson state "$issue_state" \
      '$source + $state | .error = null' >>"$results_file"

    if [[ "$(jq -r '.state' <<<"$issue_state")" == "CLOSED" ]]; then
      has_closed=1
    fi
  else
    error_message="$(tr '\n' ' ' <"$gh_error" | sed 's/[[:space:]]*$//')"
    jq -cn \
      --argjson source "$issue_json" \
      --arg error "$error_message" \
      '$source + {title: null, state: null, url: null, error: $error}' \
      >>"$results_file"
    has_error=1
  fi
done < <(jq -c '.issues[]' "$analysis_file")

if [[ "$has_error" -eq 1 ]]; then
  status="ERROR"
  exit_code=2
elif [[ "$has_closed" -eq 1 ]]; then
  status="FAIL"
  exit_code=1
else
  status="PASS"
  exit_code=0
fi

jq -s \
  --arg status "$status" \
  --arg repository "$repository" \
  '{status: $status, repository: $repository, issues: sort_by(.issue)}' \
  "$results_file"

exit "$exit_code"
