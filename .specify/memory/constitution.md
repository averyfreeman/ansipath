# ansipath Constitution

## Core Principles

### I. Single Portable Binary & Embedded Assets
`ansipath` ships as one dependency-free Unix Go executable (`main.go`) that embeds its JSON palettes (`palettes/*.json`) and POSIX shell adapters (`shell_helpers/*.sh`) via `//go:embed`. Runtime behavior must never require Python, Node, or external interpreters.

### II. Narrow, Focused Scope (Product vs. Publishing)
The core specification governs only the `ansipath` CLI, `$PATH` rendering/diagnostics, palette state, shell-init rewriting/cleaning, and the `pathmunge`/`which` shell adapters. Documentation websites and publishing channels (GitHub Pages, MkDocs, Astro Starlight) are decoupled and governed by separate docs specs.

### III. POSIX Shell Safety & Zero Pollution
`shell_helpers/pathmunge.sh` and `shell_helpers/whichfunc.sh` exist solely because child processes cannot mutate a parent shell's `$PATH` or wrap interactive `which` cleanly. They MUST remain POSIX `/bin/sh` compatible (verified under `sh`, `bash`, and `zsh`), unset all temporary `ansipath_*` variables before returning, and never write diagnostic noise to `stdout` when wrapping standard commands.

### IV. Non-Destructive, Atomic Profile Editing
Shell-init operations (`install`, `remove-dupes`) MUST never create missing rc files, MUST write atomically while preserving file permissions, ownership (including `SUDO_USER` ancestor directories), and symlinks (such as Home Manager or GNU Stow dotfiles), MUST preserve unresolved shell variables and tildes safely, and MUST never emit syntactically invalid shell blocks.

### V. Test-First & Idiomatic Verification Gates
Every bugfix and feature MUST be covered by automated Go unit tests (`internal/*/*_test.go`) and POSIX shell tests (`shell_helpers/*_test.sh`). All exported Go symbols and shell helper functions MUST maintain clear, idiomatic docstrings.

## Codebase Boundaries & Conventions

| Boundary | Path | Ownership / Rules |
|---|---|---|
| Entrypoint & embeds | `main.go` | Embeds `palettes/*.json` and `shell_helpers/*.sh`; delegates immediately to `internal/app.Run` |
| CLI & prompts | `internal/app/` | Subcommand dispatch, raw-mode undo prompt, clipboard copy, `NO_COLOR` handling |
| Renderer | `internal/pathview/` | `which`-output sanitization, depth colorization, duplicate & non-directory diagnostics |
| Palettes | `internal/palette/` | Embedded JSON palette loading and deterministic lookup (`catppuccin_mocha` default) |
| Shell rewriter | `internal/shellinit/` | Idempotent rc rewriting, deduplication/cleaning, managed helper block generation |
| Installer | `internal/install/` | User/sudo target resolution, symlink-safe atomic writes, helper installation |
| XDG paths | `internal/xdg/` | `HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME` resolution |
| Shell helpers | `shell_helpers/` | `pathmunge.sh`, `whichfunc.sh`, and their `*_test.sh` suites |
| Nix packaging | `flake.nix`, `package.nix`, `nix/modules/` | Reproducible Nix flake & NixOS/nix-darwin/Home Manager modules |

- **Naming**: Go packages use short lowercase names (`app`, `install`, `palette`, `pathview`, `shellinit`, `xdg`); tests are colocated as `*_test.go` and `*_test.sh`.
- **Commits & Tags**: Conventional Commits (`feat:`, `fix:`, `chore:`, `docs:`, `refactor:`); annotated semver release tags (`vMAJOR.MINOR.PATCH`).

## Quality Gates

Before any task or PR is considered complete, all checks MUST pass with zero errors:

```sh
test -z "$(gofmt -l .)" && \
go vet ./... && \
go test -v -race ./... && \
sh shell_helpers/pathmunge_test.sh && \
sh shell_helpers/whichfunc_test.sh && \
CGO_ENABLED=0 go build -trimpath -o ansipath .
```

## Governance

This constitution supersedes ad-hoc conventions for `ansipath`. Runtime agent directives and the mandatory task/worktree/merge/release workflow live in `AGENTS.md`. Amendments require updating this file with a bumped version and date.

**Version**: 1.0.0 | **Ratified**: 2026-12-31 | **Last Amended**: 2026-12-31
