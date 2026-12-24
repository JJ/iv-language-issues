#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
manifest="$script_dir/../../../plugin.json"
if [[ -n "${IV_LANGUAGE_ISSUES_VERSION:-}" ]]; then
  release_version="$IV_LANGUAGE_ISSUES_VERSION"
elif [[ -f "$manifest" ]]; then
  release_version="$(sed -n 's/.*"version": "\([^"]*\)".*/\1/p' "$manifest" | head -n 1)"
else
  printf 'error: cannot find %s; set IV_LANGUAGE_ISSUES_VERSION to override it\n' "$manifest" >&2
  exit 1
fi
if [[ -z "$release_version" ]]; then
  printf 'error: no plugin version is available\n' >&2
  exit 1
fi
release_version="v${release_version#v}"
repository="JJ/iv-language-issues"
install_dir="${IV_LANGUAGE_ISSUES_INSTALL_DIR:-$HOME/.local/bin}"

case "$(uname -s)" in
  Linux) platform="linux" ;;
  Darwin) platform="darwin" ;;
  *)
    printf 'error: automatic binary installation is unsupported on %s\n' "$(uname -s)" >&2
    printf 'Install with: go install github.com/JJ/iv-language-issues/cmd/iv-language-issues@%s\n' "$release_version" >&2
    exit 1
    ;;
esac

case "$(uname -m)" in
  x86_64 | amd64) architecture="amd64" ;;
  arm64 | aarch64) architecture="arm64" ;;
  *)
    printf 'error: automatic binary installation is unsupported on %s\n' "$(uname -m)" >&2
    exit 1
    ;;
esac

binary_name="iv-language-issues"
archive="${binary_name}_${release_version}_${platform}_${architecture}.tar.gz"
release_url="https://github.com/${repository}/releases/download/${release_version}"
destination="${install_dir}/${binary_name}"

if [[ -x "$destination" ]] && [[ "$("$destination" -version 2>/dev/null || true)" == "${release_version#v}" ]]; then
  printf '%s\n' "$destination"
  exit 0
fi

for command_name in curl tar; do
  if ! command -v "$command_name" >/dev/null 2>&1; then
    printf 'error: %s is required to install %s\n' "$command_name" "$binary_name" >&2
    exit 1
  fi
done

if command -v sha256sum >/dev/null 2>&1; then
  checksum_command=(sha256sum)
elif command -v shasum >/dev/null 2>&1; then
  checksum_command=(shasum -a 256)
else
  printf 'error: sha256sum or shasum is required to verify the download\n' >&2
  exit 1
fi

temporary_dir="$(mktemp -d)"
trap 'rm -rf "$temporary_dir"' EXIT

curl --fail --location --silent --show-error --retry 3 \
  "$release_url/$archive" --output "$temporary_dir/$archive"
curl --fail --location --silent --show-error --retry 3 \
  "$release_url/checksums.txt" --output "$temporary_dir/checksums.txt"

expected_checksum="$(awk -v archive="$archive" '$2 == archive { print $1; exit }' "$temporary_dir/checksums.txt")"
if [[ -z "$expected_checksum" ]]; then
  printf 'error: release checksum for %s is missing\n' "$archive" >&2
  exit 1
fi

actual_checksum="$("${checksum_command[@]}" "$temporary_dir/$archive" | awk '{print $1}')"
if [[ "$actual_checksum" != "$expected_checksum" ]]; then
  printf 'error: checksum mismatch for %s\n' "$archive" >&2
  exit 1
fi

tar -xzf "$temporary_dir/$archive" -C "$temporary_dir"
mkdir -p "$install_dir"
install -m 0755 "$temporary_dir/$binary_name" "$destination"
printf '%s\n' "$destination"
