#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "$script_dir/.." && pwd)"
manifest="$repo_root/plugin.json"

version="$(
  perl -MJSON::PP -0777 -ne '
    my $plugin = decode_json($_);
    print $plugin->{version} // q{};
  ' "$manifest"
)"

if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.-]+)?$ ]]; then
  printf 'error: invalid or missing version in %s: %s\n' "$manifest" "${version:-<empty>}" >&2
  exit 1
fi

tag="v$version"

if ! git -C "$repo_root" diff --quiet -- "$manifest" ||
   ! git -C "$repo_root" diff --cached --quiet -- "$manifest"; then
  printf 'error: commit changes to %s before creating %s\n' "$manifest" "$tag" >&2
  exit 1
fi

if git -C "$repo_root" rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
  printf 'error: tag %s already exists\n' "$tag" >&2
  exit 1
fi

git -C "$repo_root" tag --annotate "$tag" --message "Release $tag"
printf 'Created annotated tag %s: Release %s\n' "$tag" "$tag"
