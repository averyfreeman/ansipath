# Feature Specification: Unix Manual Page & Packaging (`v0.3.0`)

**Feature Branch**: `feat/manpages`
**Created**: 2026-12-31
**Status**: Active
**Input**: Apply `/spit-roast:build-man` to `ansipath`, shipping `man/man1/ansipath.1` and wiring installation into `ansipath install` and `package.nix`.

## Scope Boundary

- **In scope**: Portable `mdoc(7)` manual page at `man/man1/ansipath.1`, embedding via `//go:embed` in `main.go`, automatic installation to `<prefix>/share/man/man1/ansipath.1` in `internal/install`, `postInstall` hook in `package.nix`, CI lint check, and `v0.3.0` release.
- **Out of scope**: GitHub Pages documentation site migration (`docs/`, `mkdocs.yml`) and future CLI subcommands.

## User Scenarios & Testing

### User Story 1 - Read Local `ansipath(1)` Manual Page (Priority: P1)

A Unix user runs `man ansipath` (or `man ./man/man1/ansipath.1` / `man -l man/man1/ansipath.1`) and gets an accurate, readable manual covering every command, flag, environment variable, helper script, file path, and exit status.

**Independent Test**: `mandoc -Tlint -Wwarning man/man1/ansipath.1 && mandoc -Tutf8 -O width=80 man/man1/ansipath.1 | col -b`

**Acceptance Scenarios**:
1. **Given** `man/man1/ansipath.1` authored in semantic `mdoc(7)`, **When** linted on macOS/BSD (`mandoc -Tlint -Wwarning`) or Linux (`groff -ww -z -mdoc -Tutf8`), **Then** zero errors or warnings are reported.
2. **Given** `man/man1/ansipath.1`, **When** rendered at 80 columns, **Then** `NAME`, `SYNOPSIS`, `DESCRIPTION`, `COMMANDS`, `OPTIONS`, `ENVIRONMENT`, `FILES`, `EXIT STATUS`, `EXAMPLES`, `SEE ALSO`, and `AUTHORS` accurately match `ansipath` v0.3.0 behavior with no invented flags.

---

### User Story 2 - Install Man Page Automatically via `ansipath install` & Nix (Priority: P1)

A user installs `ansipath` via `./ansipath install [--prefix DIR]`, `sudo ./ansipath install`, or the Nix flake (`package.nix`), and the `ansipath(1)` manual page is installed automatically under `<prefix>/share/man/man1/ansipath.1` (or `$out/share/man/man1/ansipath.1`).

**Independent Test**: `go test -v -race ./internal/install ./internal/app`

**Acceptance Scenarios**:
1. **Given** non-root `./ansipath install` (or `--prefix DIR`), **When** run, **Then** `ansipath.1` is atomically installed at `<prefix>/share/man/man1/ansipath.1` (mode `0644`) and reported in `Result.Changed`.
2. **Given** `sudo ./ansipath install`, **When** run, **Then** `ansipath.1` installs at `/usr/share/man/man1/ansipath.1` alongside `/usr/bin/ansipath`.
3. **Given** `package.nix`, **When** built by Nix, **Then** `postInstall` installs `man/man1/ansipath.1` into `$out/share/man/man1/ansipath.1`.

## Requirements

- **FR-001**: `man/man1/ansipath.1` MUST be written in portable semantic `mdoc(7)` with zero `mandoc -Tlint -Wwarning` or `groff -ww -z -mdoc` warnings.
- **FR-002**: `main.go` MUST embed `man/man1/*.1` in `embeddedAssets`.
- **FR-003**: `internal/install.ResolveTarget` MUST populate `Target.ManPath = <prefix>/share/man/man1/ansipath.1`, and `internal/install.Install` MUST install it atomically (mode `0644`) when present in `assets`.
- **FR-004**: `package.nix` MUST install `man/man1/ansipath.1` to `$out/share/man/man1/ansipath.1`.
- **FR-005**: `.github/workflows/ci.yml` MUST lint `man/man1/ansipath.1` with `groff -ww -z -mdoc` on Ubuntu CI.

## Success Criteria

- **SC-001**: Full `ansipath` verification gate (`gofmt`, `go vet`, `go test -v -race ./...`, `pathmunge_test.sh`, `whichfunc_test.sh`, `mandoc -Tlint -Wwarning`, `CGO_ENABLED=0 go build`) exits `0`.
- **SC-002**: Annotated tag `v0.3.0` is pushed on `main` and all tracking GitHub issues are closed.
