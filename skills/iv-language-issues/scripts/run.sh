#!/usr/bin/env bash
set -euo pipefail

target_dir="${1:-.}"

if command -v iv-language-issues >/dev/null 2>&1; then
  exec iv-language-issues "$target_dir"
fi

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if binary="$(IV_LANGUAGE_ISSUES_INSTALL_DIR="${XDG_CACHE_HOME:-$HOME/.cache}/iv-language-issues/bin" "$script_dir/install.sh")"; then
  exec "$binary" "$target_dir"
fi

repo_root="$(cd "$script_dir/../../.." && pwd)"
if [[ -f "$repo_root/cmd/iv-language-issues/main.go" ]] && command -v go >/dev/null 2>&1; then
  if [[ "$target_dir" != /* ]]; then
    target_dir="$PWD/$target_dir"
  fi
  exec go -C "$repo_root" run ./cmd/iv-language-issues "$target_dir"
fi

printf '%s\n' "error: unable to install iv-language-issues and Go is unavailable" >&2
exit 1
