# Code issues

`iv-language-issues` contains a script that maps issue references in Git commit
messages to the lines of the repository's current programming-language source
that those commits introduced. Its deterministic JSON interface is suitable for
skills, agents, scripts, and CI.

Only tracked programming files are included. Documentation, configuration,
vendor code, generated code, dotfiles, binary files, and images are excluded.

## Install as a Copilot or Claude Code plugin

The repository is both a marketplace catalog and a plugin. Write this to first
download the catalog and then all plugins:

```text
/plugin marketplace add JJ/iv-language-issues
/plugin install iv-language-issues@iv-language-issues
```

The plugin installs two skills:

- `/iv-language-issues` returns the issues affecting current source code.
- `/iv-language-issues:check-code-issues-open` checks that those issues are
  still open with `gh`, without changing issue state.

Because both skills are inside the plugin's `skills/` directory, no separate
catalog entry is needed. The analyzer skill automatically uses a matching
prebuilt release binary, if one exists, and otherwise compiles the pinned
plugin source with Go. Plugin installation does not provide a general-purpose
post-install hook, so the binary is fetched or compiled on the skill's first
use rather than at marketplace installation time.

## Install the CLI independently

Download and verify the release binary for Linux or macOS:

```bash
IV_LANGUAGE_ISSUES_INSTALL_DIR="$HOME/.local/bin" \
  ./skills/iv-language-issues/scripts/install.sh
```

The installer verifies `checksums.txt` before installing. Add
`$HOME/.local/bin` to `PATH` if needed.

On any platform supported by Go, install from the pinned module instead:

```bash
go install github.com/JJ/iv-language-issues/cmd/iv-language-issues@latest
```

Windows archives are published for direct use, although the automatic skill
bootstrap script targets Unix-like systems with Bash.

## Use and compose

```bash
iv-language-issues .
```

The output is one JSON object containing issue numbers, commit SHAs, and exact
current-file line ranges:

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

Skills are reusable instructions, not subprocess or function dependencies.
A parent skill should therefore instruct the agent to use
`iv-language-issues` (when installed on `PATH`) or this plugin skill's
`scripts/run.sh`, then parse the `issues[].issue` values. For example, a parent
skill can say: "Run iv-language-issues on the repository, then perform the
requested operation on every returned issue number."

## Releases

Pushing a `v<version>` tag publishes Linux, macOS, and Windows binaries for
amd64 and arm64, plus SHA-256 checksums. `plugin.json` is the single version
source; the release workflow rejects tags that do not match it:

```bash
make release
git push --follow-tags
```

A container is not the primary distribution format: mounting a repository,
preserving `.git`, handling user IDs, and reading host Git configuration would
add friction without providing a better interface than a standalone binary. A
container can still wrap the published binary when an isolated environment is
required.

### Version story

- v0.2.1: refines `check-code-issues-open` to have a reusable check

## Development

```bash
make build
make vet
```

Tests run in the repository's CI workflow.
