# Tasks: Core `ansipath` CLI & Shell Helpers

**Input**: `specs/001-core-ansipath/{spec.md,plan.md}`
**Status**: Migrated baseline + Remediation complete (1 Nix-host follow-up noted)

## Migrated Baseline (Implemented in v0.2.0)

- [x] `main.go`: Single Go binary entrypoint with `//go:embed palettes/*.json shell_helpers/*.sh`
- [x] `internal/pathview/`: Depth-colored `$PATH` rendering, duplicate detection, dead-entry flagging, `which` sanitization
- [x] `internal/palette/`: Embedded JSON palette loader and catalog (`catppuccin_mocha` default)
- [x] `internal/xdg/`: `HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME` resolution
- [x] `internal/shellinit/`: Managed helper loader block, `PATH` assignment rewriting, `remove-dupes` cleaning
- [x] `internal/install/`: User and `sudo` target resolution, atomic binary/helper/profile installation
- [x] `internal/app/`: CLI dispatch (`render`, `palette`, `install`, `remove-dupes [--env]`), raw-mode undo prompt, clipboard copy
- [x] `shell_helpers/`: POSIX `pathmunge.sh`, `whichfunc.sh`, and `pathmunge_test.sh`

## Identified Gaps & Remediation Tasks

### Task 1: Fix `shell_helpers/pathmunge.sh` and `shell_helpers/whichfunc.sh` + Expand Shell Tests
- [x] Fix symlink preservation & exact-match-first `remove` (with `pwd -P` fallback), multiple trailing slashes, `CDPATH=`, and `unset` leaked `ansipath_*` vars in `shell_helpers/pathmunge.sh`
- [x] Fix argument forwarding (`"$@"`), `stderr` diagnostics, external `which` resolution across Bash/Zsh, and `unset` leaked `ansipath_*` vars in `shell_helpers/whichfunc.sh`
- [x] Expand `shell_helpers/pathmunge_test.sh` and add `shell_helpers/whichfunc_test.sh`

### Task 2: Fix `internal/shellinit` Bugs & Streamline Shared Helpers
- [x] Preserve `$VAR`, `${VAR}`, `$HOME`, `~` unexpanded in rewritten `pathmunge` calls; expand in-memory against target user env only for `Clean` existence checks
- [x] Prevent empty-body shell syntax errors (`then\nfi`) by emitting `:` when cleaning removes all entries inside an inline conditional/block
- [x] Report original 1-based file line numbers in `Clean` audit changes
- [x] Harden quoting (`\\"` escapes, single-quoted literals, `PATH=...; export PATH`)
- [x] Unify managed-block insertion & remove dead `virtualPath` state

### Task 3: Fix `internal/install`, `internal/pathview`, and `internal/app` Bugs + Ergonomics
- [x] `internal/install`: `chown` newly created ancestor dirs under `sudo`, clone env with `HOME = target.Home`, preserve symlinked rc files safely, reuse `xdg.DataDirFor`
- [x] `internal/pathview`: Preserve relative PATH entries without leading `/`, check `info.IsDir()`, only strip paired outer parens in `Sanitize`
- [x] `internal/app`: Fix doubled `Error: Error:`, handle `Ctrl-C`/`Ctrl-D`/`Esc` in raw-mode `readUndoKeys`, fix `copyToClipboard` return semantics, add `NO_COLOR` and `remove-dupes --env --no-copy`, deduplicate `ShellQuote`/`EnvironmentMap`/atomic-write helpers

### Task 4: Technical Debt Cleanup & CI Wiring
- [x] Remove legacy Python `reservedName` filter in `internal/palette/palette.go` and Python leftovers in `.gitignore`
- [x] Remove dead code (`User.Shell` branch, `_ = name`, `_ = found`)
- [x] Untrack generated `site/` files from Git (`git rm -r --cached site/`) without modifying `docs/` or `mkdocs.yml`
- [x] Wire `shell_helpers/pathmunge_test.sh` and `shell_helpers/whichfunc_test.sh` into `.github/workflows/ci.yml`
- [ ] Recompute `package.nix` `vendorHash` on a Nix-enabled host (`nix` CLI is not installed in the current environment)

### Task 5: Idiomatic Go & Shell Docstrings
- [x] Add complete Go doc comments across `main.go` and `internal/*/*.go`
- [x] Add POSIX header & function docblocks in `shell_helpers/pathmunge.sh` and `shell_helpers/whichfunc.sh`
- [x] Sync `README.md` for `NO_COLOR` / `--no-copy` and updated behavior notes
