# Changelog

All notable changes to `ansipath` are documented in this file.
This project follows [Semantic Versioning](https://semver.org/).

## [0.4.2] — 2026-12-31

### Fixed
- Computed and verified `package.nix` `vendorHash` against the pinned `nixpkgs` Go toolchain in `flake.lock` (replacing `vendorHash = null`).

### Added
- Automated `nix-build` CI job in `.github/workflows/ci.yml` verifying `nix build .#ansipath`, installed `ansipath.1` man page, and `nix flake check --no-build`.

## [0.4.1] — 2026-12-31

### Added
- Astro Starlight documentation site under `site/` with merged terminal-app Command Reference pairing compact, dynamically-resizable `asciinema` `.cast` demos (left) directly beside written command, sub-argument, and flag definitions (right).
- Five deterministic fixture-backed terminal demos and PNG posters under `site/public/demos/`.
- Core component blueprint at `docs/blueprints/README.md`.

### Changed
- Replaced legacy MkDocs site scaffolding (`mkdocs.yml`, `docs/index.md`, `docs/installation.md`, `docs/javascripts/`, `docs/stylesheets/`, `docs/screenshots/`) and migrated `.github/workflows/docs.yml` to Astro Starlight GitHub Pages deployment.

## [0.4.0] — 2026-12-31

### Breaking Changes
- **`ansipath remove-dupes` default behavior changed (`v0.3.0` → `v0.4.0`):**
  - Bare `ansipath remove-dupes` now targets the **live shell `$PATH`** (applied directly via the `ansipath()` shell wrapper shim without manual `eval`, or printing sourceable commands when invoked outside the shim). `--env` remains as an explicit alias.
  - Shell-init file cleaning moved to `ansipath remove-dupes --files` (preserving the audit trail and `Undo? N/y` prompt). Use `ansipath remove-dupes --all` to clean both shell-init files and the live shell `$PATH`.

### Added
- POSIX `/bin/sh` (Bash & Zsh compatible) `varmunge` helper (`shell_helpers/varmunge.sh`) for managing arbitrary colon-separated path-list environment variables (`MANPATH`, `XDG_DATA_DIRS`, `PKG_CONFIG_PATH`, `LD_LIBRARY_PATH`, `FPATH`, etc.) with strict identifier validation and zero leaked variables.
- Thin `ansipath()` shell wrapper shim in the managed loader block enabling live `ansipath prepend <DIR>`, `ansipath append <DIR>`, `ansipath remove <DIR>`, `ansipath varmunge <VAR> <action> <DIR>`, and `ansipath remove-dupes` directly in the active shell.
- Go subcommands `prepend`, `append`, `remove`, `varmunge`, and `man-locate` (`--verbose`).
- Portable `Makefile` (`build`, `install`, `uninstall`, `man`, `web-docs`, `monochrome`, `no-scripts`, `test`, `clean`) and renamed `installation.md` → `INSTALL.md`.
- Composable Go build tags `-tags monochrome` (strips embedded palettes) and `-tags noscripts` (strips embedded shell helpers and skips shell-rc edits).
- Interactive live alt-screen palette switcher (`ansipath palette` / `ansipath palette switch`) rendering the host's live `$PATH` as you browse, 10 additional curated MIT palettes (22 total, attributed in `THIRD_PARTY_NOTICES.md`), and runtime custom palette loading from `$XDG_CONFIG_HOME/ansipath/palettes/*.json`.
- Read-only system+user shell initialization audit (`ansipath audit`) flagging system-vs-user and user-vs-user duplicates, dead entries, and `varmunge` opportunities.
- Interactive `[y/N]` shell-init consolidation (`ansipath migrate [--path | --vars | --all]`) grouping unconditional top-level `PATH` and colon-list `varmunge` directives into shell-optimized managed blocks while preserving conditional guards in place.
- ADR 0001 (`docs/adr/0001-shell-wrapper-shim-for-parent-env-mutation.md`).

## [0.3.0] — 2026-12-31

### Added
- Portable semantic `mdoc(7)` Unix manual page at `man/man1/ansipath.1`, linted under both macOS `mandoc` and Ubuntu Linux `groff`.
- Automatic embedding and installation of `ansipath.1` to `<prefix>/share/man/man1/ansipath.1` in `ansipath install` and `package.nix`.
- Ubuntu CI `groff -ww -z -mdoc` manual page lint check.

## [0.2.1] — 2026-12-31

### Added
- `AGENTS.md`, Spec Kit constitution (`.specify/`), and brownfield core specification (`specs/001-core-ansipath/`).
- `NO_COLOR` environment variable support and `ansipath remove-dupes --env --no-copy`.
- `shell_helpers/whichfunc_test.sh` and CI enforcement of shell helper test suites.
- Complete Go package/symbol doc comments and POSIX shell function docblocks.

### Fixed
- `pathmunge.sh`: preserved logical symlinks (macOS `/tmp`, Nix, Homebrew), fixed exact-match-first `remove` with physical fallback, stripped multiple trailing slashes, added `CDPATH=` protection, and eliminated leaked `ansipath_*` shell variables.
- `whichfunc.sh`: forwarded all arguments (`"$@"`), directed failure diagnostics and `ansipath` output to `stderr`, honored `-s`, and eliminated leaked `ansipath_*` variables.
- `internal/shellinit`: preserved unresolved `$VAR` and `~` references, prevented empty-body `then\nfi` syntax errors during `Clean`, reported real 1-based line numbers, and handled `PATH="..."; export PATH`.
- `internal/install`: fixed `sudo` ancestor directory ownership, prevented `/root` expansion under `sudo`, and preserved symlinked dotfiles atomically.
- `internal/pathview` & `internal/app`: fixed relative path rendering, non-directory detection, doubled `Error:` prefix, and raw-mode `Ctrl-C`/`Ctrl-D`/`Esc` handling at the `Undo? N/y` prompt.

## [0.2.0] — 2026-09-14

### Changed
- Ported the `ansipath` runtime from Python to a standalone single Go binary with embedded palettes and shell helpers.

## [0.1.2] — 2026-08-05

### Added
- Embedded palette collection and initial MkDocs documentation site.

## [0.1.1] — 2026-08-04

### Changed
- Updated Nix flake for `nixos-unstable`.

## [0.1.0] — 2026-08-04

### Added
- Initial GPL-3.0 release with Nix packaging and POSIX shell helpers.
