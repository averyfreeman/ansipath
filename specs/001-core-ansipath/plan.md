# Implementation Plan: Core `ansipath` CLI & Shell Helpers

**Branch**: `001-core-ansipath` | **Date**: 2026-12-31 | **Spec**: [spec.md](./spec.md)
**Status**: Migrated (brownfield baseline + gap remediation)

## Summary

`ansipath` is a single-binary Go CLI with embedded JSON palettes and sourced POSIX `/bin/sh` shell adapters (`pathmunge.sh`, `whichfunc.sh`). This plan documents the migrated architecture and the phased remediation of bugs, architectural duplication, technical debt, and docstrings discovered during brownfield adoption.

## Technical Context

- **Language/Version**: Go `1.23.0` (`go.mod`) + POSIX `/bin/sh` (Bash & Zsh compatible)
- **Primary Dependencies**: Go stdlib, `golang.org/x/term v0.28.0`
- **Storage**: Plain-text palette name at `$XDG_STATE_HOME/ansipath/palette`
- **Testing**: `go test -v -race ./...`, `sh shell_helpers/pathmunge_test.sh`, `sh shell_helpers/whichfunc_test.sh`
- **Target Platform**: Linux and macOS (Unix-like shells)
- **Project Type**: Single-binary CLI + sourced shell helpers + Nix flake packaging

## Constitution Check

- [x] Single portable binary with `//go:embed` palettes and shell helpers
- [x] Core spec strictly decoupled from GitHub Pages docs site (`docs/`, `mkdocs.yml`)
- [x] POSIX `/bin/sh` helpers tested across `sh`, `bash`, and `zsh`
- [x] Atomic, non-destructive rc editing (with symlink & `sudo` ownership fixes scheduled)
- [x] Automated Go + shell tests and docstrings required before completion

## Project Structure

```text
main.go                         # Binary entrypoint & //go:embed assets
internal/
├── app/                        # CLI dispatch, undo prompt, --env cleanup
├── install/                    # Target resolution, atomic/symlink-safe writes
├── palette/                    # Embedded JSON palette catalog
├── pathview/                   # Sanitization, depth colorization, diagnostics
├── shellinit/                  # Shell rc rewriting, deduplication, managed block
└── xdg/                        # XDG Base Directory resolution
palettes/                       # 12 embedded JSON palettes
shell_helpers/                  # pathmunge.sh, whichfunc.sh, pathmunge_test.sh, whichfunc_test.sh
nix/modules/                    # home-manager.nix, darwin.nix, nixos.nix
```

## Remediation Sequence

1. **Bug Fixes & Architectural Streamlining (Pre-Debt Pass)**:
   - Fix `pathmunge.sh` (symlink handling, trailing slashes, `CDPATH`, variable leakage).
   - Fix `whichfunc.sh` (argument forwarding, `stderr` diagnostics, Zsh/Bash resolution, variable leakage).
   - Fix `internal/shellinit` (preserve `$VAR`/`~`, prevent empty-block syntax errors, real line numbers, shared block helper).
   - Fix `internal/install` (`sudo` ancestor dir `chown`, target-user env cloning, symlink-safe atomic writes, `xdg.DataDir` reuse).
   - Fix `internal/pathview` (relative paths, `IsDir()` check, paired parens in `Sanitize`).
   - Fix `internal/app` (doubled `Error:` prefix, raw-mode `Ctrl-C`/`Ctrl-D`/`Esc`, `NO_COLOR`, `--no-copy`, `copyToClipboard` return semantics, shared helpers).
2. **Post-Streamlining Technical Debt Removal**:
   - Remove legacy Python leftovers (`reservedName`, `.gitignore` Python entries), dead code (`virtualPath`, `User.Shell`, unused blanks), untrack `site/` from Git, wire shell tests into `.github/workflows/ci.yml`, and fix `package.nix` if verifiable.
3. **Idiomatic Docstrings (Pre-GH Pages Gate)**:
   - Complete Go doc comments across `main.go` and `internal/*/*.go` and POSIX docblocks in `shell_helpers/*.sh`.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Sourced POSIX shell helpers alongside Go binary | A child process cannot mutate its parent shell's `$PATH` or replace interactive `which` directly | Go-only binary cannot alter live shell `$PATH` without shell adapters |
