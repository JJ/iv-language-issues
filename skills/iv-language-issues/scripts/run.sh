#!/usr/bin/env bash
set -euo pipefail

target_dir="${1:-.}"

if command -v iv-language-issues >/dev/null 2>&1; then
  exec iv-language-issues "$target_dir"
fi

if [[ "$target_dir" != /* ]]; then
  target_dir="$PWD/$target_dir"
fi

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "$script_dir/../../.." && pwd)"

if [[ -f "$repo_root/cmd/iv-language-issues/main.go" ]]; then
  exec go -C "$repo_root" run ./cmd/iv-language-issues "$target_dir"
fi

exec go run github.com/JJ/iv-language-issues/cmd/iv-language-issues@latest "$target_dir"
