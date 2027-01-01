# Feature Specification: POSIX `varmunge`, `ansipath()` Shell Shim, Live `remove-dupes` & `man-locate`

**Feature Branch**: `feat/shell-shim-varmunge`
**Created**: 2026-12-31
**Status**: Active
**Milestone**: 1 of 4 (`v0.4.0`)

## Scope Boundary

- **In scope**: `CHANGELOG.md`, `docs/adr/0001-shell-wrapper-shim-for-parent-env-mutation.md`, POSIX `shell_helpers/varmunge.sh` + `varmunge_test.sh`, `pathmunge.sh` delegation, `ansipath()` shell wrapper shim in `ManagedBlock`, Go subcommands `prepend`, `append`, `remove`, `varmunge`, `man-locate`, and breaking `v0.4.0` `remove-dupes` default (live shell default, `--files` for rc files, `--all` for both).
- **Out of scope**: `Makefile`/build tags (Milestone 2), live palette switcher (Milestone 3), `audit`/`migrate` (Milestone 4), and GitHub Pages docs site.

## Requirements

- **FR-001 (`varmunge.sh`):** POSIX `/bin/sh` helper (`sh`, `bash`, `zsh`) supporting `varmunge <VAR> <prepend|append|remove> <DIR>` with strict identifier validation (`^[A-Za-z_][A-Za-z0-9_]*$`), logical symlink preservation, multi-slash stripping, exact-match-first `remove` with physical fallback, `0/1/2/3/4/5` status codes, `report_varmunge_status`, and zero leaked `ansipath_*` variables.
- **FR-002 (`pathmunge.sh`):** Delegates cleanly to `varmunge PATH "$@"` when `varmunge` is loaded while remaining self-contained if sourced standalone.
- **FR-003 (`ansipath()` shim & Go subcommands):** `ManagedBlock` sources `varmunge.sh`, `pathmunge.sh`, `whichfunc.sh` and defines `ansipath()` so `ansipath prepend|append|remove <DIR>`, `ansipath varmunge <VAR> <action> <DIR>`, and `ansipath remove-dupes` mutate the active shell directly without manual `eval`. Raw Go binary invocations print shell-safe `export VAR='...'` lines with identical validation and `0/1/2/3/4/5` status codes.
- **FR-004 (Breaking `v0.4.0` `remove-dupes`):** Bare `ansipath remove-dupes` (and `--env`) cleans the live `$PATH`; `--files` cleans shell-init files with `Undo? N/y`; `--all` cleans files then live `$PATH`; `--no-copy` skips clipboard updates. Breaking change from `v0.3.0` → `v0.4.0` MUST be documented in Go docstrings and `CHANGELOG.md`.
- **FR-005 (`man-locate`):** `ansipath man-locate [--verbose]` locates installed `ansipath.1`, prints its path to `stdout` (exit `0`), or prints an actionable message to `stderr` (exit `1`).

## Acceptance Criteria

- `go test -v -race ./...` covers `prepend`, `append`, `remove`, `varmunge`, breaking `remove-dupes` (`default`/`--env`/`--files`/`--all`/`--no-copy`), `man-locate`, and `ManagedBlock` shim generation.
- `sh shell_helpers/varmunge_test.sh && sh shell_helpers/pathmunge_test.sh && sh shell_helpers/whichfunc_test.sh` passes under `/bin/sh`, `bash`, and `zsh` including live `ansipath()` shim execution tests.
