# Feature Specification: Core `ansipath` CLI & Shell Helpers

**Feature Branch**: `001-core-ansipath`
**Created**: 2026-12-31
**Status**: Migrated
**Source**: Brownfield migration from `ansipath` v0.2.0 (`6f7b5c0`) + approved behavioral clarifications

## Scope Boundary

- **In scope**: The `ansipath` Go binary (`ansipath [PATH]`, `palette`, `install`, `remove-dupes [--env] [--no-copy]`), embedded palettes, XDG state/data resolution, shell-init rewriting/cleaning, and the POSIX shell adapters (`pathmunge.sh`, `whichfunc.sh`).
- **Out of scope**: GitHub Pages documentation site (`docs/`, `mkdocs.yml`, `.github/workflows/docs.yml`), static site themes, and publishing-channel ADRs.

## User Scenarios & Testing

### User Story 1 - Render & Diagnose `$PATH` (Priority: P1)

A terminal user runs `ansipath` (or `ansipath "<path-string>"`) to inspect `$PATH` one entry per line, colorized by directory depth, with immediate callouts for duplicate entries and missing/non-directory paths.

**Independent Test**: `go test -v ./internal/pathview ./internal/app`

**Acceptance Scenarios**:
1. **Given** a valid `$PATH` (or positional argument), **When** running `ansipath`, **Then** each non-empty colon-separated entry prints on its own line with depth-based ANSI colors from the active palette and exit code `0`.
2. **Given** a `$PATH` with duplicate entries or non-existent/non-directory entries, **When** running `ansipath`, **Then** dead/non-directory entries are annotated inline (`[DEAD LINK]`) and summary warning/alert sections list duplicate counts and broken paths.
3. **Given** raw `which` failure text such as `which: no foo in (/usr/bin:/bin)`, **When** passed as a positional argument, **Then** `ansipath` extracts and renders the inner colon-separated path list without corrupting valid path names.
4. **Given** a relative `$PATH` entry (e.g., `.` or `bin/tools`), **When** rendered, **Then** no spurious leading `/` is prepended.
5. **Given** `NO_COLOR` is set to a non-empty value, **When** running `ansipath`, **Then** ANSI escape sequences are omitted while preserving line layout and duplicate/broken-path diagnostics.
6. **Given** an empty or whitespace-only path source, **When** running `ansipath`, **Then** it prints a single `Error: ...` message to `stderr` and exits `1`.

---

### User Story 2 - Manage Embedded Palettes (Priority: P2)

A user lists bundled palettes and switches the active palette persistently via XDG state storage.

**Independent Test**: `go test -v ./internal/palette ./internal/xdg ./internal/app`

**Acceptance Scenarios**:
1. **Given** no saved palette selection, **When** running `ansipath palette list`, **Then** bundled palettes are listed alphabetically with `* catppuccin_mocha` marked active.
2. **Given** a valid palette name (e.g., `dracula`), **When** running `ansipath palette dracula`, **Then** the selection is atomically saved to `$XDG_STATE_HOME/ansipath/palette` (default `~/.local/state/ansipath/palette`, mode `0600`) and used by subsequent runs.
3. **Given** an invalid palette name or corrupted state file, **When** selecting or rendering, **Then** `palette NAME` exits `1` with an error, and rendering warns on `stderr` and falls back to `catppuccin_mocha`.

---

### User Story 3 - Mutate Current Shell `$PATH` & Wrap `which` (Priority: P2)

A Bash or Zsh user sources `pathmunge.sh` and `whichfunc.sh` to safely prepend, append, or remove `$PATH` entries in their live shell and get colorized `$PATH` diagnostics when `which` fails.

**Independent Test**: `sh shell_helpers/pathmunge_test.sh && sh shell_helpers/whichfunc_test.sh`

**Acceptance Scenarios**:
1. **Given** `pathmunge.sh` is sourced in `sh`, `bash`, or `zsh`, **When** invoking `pathmunge <prepend|append|remove> <dir>`, **Then**:
   - `prepend`/`append` skips missing directories (status `2`) and already-present entries (status `3`), preserves logical symlink paths (does not rewrite symlinks via `pwd -P`), strips redundant trailing slashes (except `/`), exports `$PATH`, and returns `0`.
   - `remove` deletes a single matching occurrence per call (exact normalized match first, physical `pwd -P` fallback if not matched literally), returns `4` when removed, and returns `5` when not present.
   - Invalid usage returns `1`.
   - Zero `ansipath_*` helper variables remain set in the caller's shell after return.
2. **Given** `whichfunc.sh` is sourced in `sh`, `bash`, or `zsh`, **When** invoking `which <args...>`:
   - All arguments (including flags such as `-a` and multiple command names) are forwarded to the system `which` executable.
   - When found, `stdout` matches standard `which` output and exit status is `0`.
   - When not found (exit `1`), the failure banner and `ansipath` diagnostic output are written to `stderr` (leaving `stdout` clean for command substitution) and exit status `1` is preserved.
   - Zero `ansipath_*` helper variables remain set in the caller's shell after return.

---

### User Story 4 - Install Binary, Helpers & Rewrite Shell Profiles (Priority: P2)

A user runs `ansipath install [--prefix DIR]` (as a normal user or under `sudo`) to install the binary, deploy shell helpers, and rewrite existing shell-init `PATH` assignments into idempotent `pathmunge` calls.

**Independent Test**: `go test -v ./internal/install ./internal/shellinit ./internal/app`

**Acceptance Scenarios**:
1. **Given** a non-root user, **When** running `ansipath install`, **Then** the binary is installed at `~/.local/bin/ansipath` (or `<prefix>/bin/ansipath`), helpers at `$XDG_DATA_HOME/ansipath/shell_helpers` (default `~/.local/share/ansipath/shell_helpers`), and only existing interactive/login profiles for `$SHELL` (`.bashrc`, `.bash_profile`/`.profile`, `.zshrc`, `.zprofile`/`.profile`) are rewritten.
2. **Given** `sudo ./ansipath install`, **When** `SUDO_USER` is set, **Then** the binary installs under `/usr/bin/ansipath` while helpers, newly created ancestor directories, and rewritten rc files belong to `SUDO_USER` (using `SUDO_USER`'s home, never `/root`).
3. **Given** an rc file containing `export PATH="$CARGO_HOME/bin:~/bin:$PATH"` or inline conditionals (`if ...; then export PATH="..."; fi`), **When** rewritten, **Then**:
   - The managed helper loader block (`# >>> ansipath shell helpers >>>` ... `# <<< ansipath shell helpers <<<`) is placed before generated calls (after any shebang).
   - Unresolved `$VAR`, `${VAR}`, `$HOME`, and `~` segments are preserved unexpanded in generated `pathmunge` calls rather than corrupted into static paths.
   - Re-running `install` is idempotent.
   - Symlinked dotfiles (e.g., GNU Stow / Home Manager) are resolved safely rather than replaced by regular files, and read-only targets return a clear error.

---

### User Story 5 - Deduplicate & Clean Profiles or Live Environment (Priority: P3)

A user runs `ansipath remove-dupes` to prune duplicate or dead/non-directory `PATH` entries from shell-init files with an interactive undo prompt, or `eval "$(ansipath remove-dupes --env [--no-copy])"` to clean the current shell environment.

**Independent Test**: `go test -v ./internal/shellinit ./internal/app`

**Acceptance Scenarios**:
1. **Given** existing shell profiles with duplicate or dead `PATH` assignments or `pathmunge` calls, **When** running `ansipath remove-dupes`, **Then** each removed entry is printed with its real original file line number, the file remains valid shell syntax (emitting `:` if an inline/conditional block becomes empty), and the prompt `Undo? N/y` restores original files on `y`/`Y` and exits cleanly without trapping on `Ctrl-C`, `Ctrl-D`, or `Esc`.
2. **Given** `ansipath remove-dupes --env`, **When** run, **Then** it outputs shell-safe audit comments, `pathmunge remove` calls for each removed duplicate/dead entry, and a final `export PATH='...'` line, copying the export to the clipboard when available unless `--no-copy` is passed.

## Requirements

### Functional Requirements

- **FR-001**: `ansipath [PATH]` MUST render colon-separated path entries with depth colors (or plain text when `NO_COLOR` is non-empty), flag non-existent or non-directory entries, and report duplicate counts and broken paths.
- **FR-002**: `ansipath palette list` and `ansipath palette NAME` MUST enumerate embedded palettes deterministically and persist selections atomically under XDG state dir.
- **FR-003**: `shell_helpers/pathmunge.sh` MUST support `prepend`, `append`, and `remove` in POSIX `/bin/sh`, Bash, and Zsh, preserving logical symlinks, unsetting helper vars, and honoring exit codes `0/1/2/3/4/5`.
- **FR-004**: `shell_helpers/whichfunc.sh` MUST forward all arguments (`"$@"`), direct failure diagnostics and `ansipath` output to `stderr`, preserve exit status, and unset helper vars.
- **FR-005**: `ansipath install [--prefix DIR]` MUST install binary and helpers atomically, preserve `SUDO_USER` ownership across newly created directories, preserve symlinks on rc files, and rewrite `PATH` assignments idempotently without corrupting `$VAR`/`~`.
- **FR-006**: `ansipath remove-dupes` MUST report accurate original line numbers, avoid generating empty-body shell syntax errors, support safe `Undo? N/y` raw-mode input (`Ctrl-C`/`Ctrl-D`/`Esc`), and support `--env` with optional `--no-copy`.
- **FR-007**: All exported Go symbols and shell helper functions MUST carry clear idiomatic docstrings.

## Success Criteria

- **SC-001**: `test -z "$(gofmt -l .)" && go vet ./... && go test -v -race ./...` passes with zero errors.
- **SC-002**: `sh shell_helpers/pathmunge_test.sh && sh shell_helpers/whichfunc_test.sh` passes under `sh`, `bash`, and `zsh` and is enforced in `.github/workflows/ci.yml`.
- **SC-003**: `CGO_ENABLED=0 go build -trimpath -o ansipath .` produces a standalone binary with all palettes and helpers embedded.

## Assumptions

- Target platforms are Unix-like OSes (Linux, macOS) with POSIX `/bin/sh`, Bash, or Zsh.
- `pathmunge` status codes (`0` added, `1` usage/error, `2` missing dir, `3` already present, `4` removed, `5` not found) are an intentional public contract paired with `report_pathmunge_status`.
