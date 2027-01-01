# Feature Specification: Live Interactive Palette Switcher & Expanded Palettes

**Feature Branch**: `feat/live-palette-switcher`
**Created**: 2026-12-31
**Status**: Active
**Milestone**: 3 of 4 (`v0.4.0`)

## Requirements

- **FR-001 (Expanded Embedded Palettes):** Add 10 curated MIT-attributed terminal palettes (`gruvbox_dark`, `gruvbox_light`, `nord`, `rose_pine`, `rose_pine_moon`, `rose_pine_dawn`, `solarized_dark`, `solarized_light`, `monokai`, `everblush`) under `palettes/*.json` alongside `THIRD_PARTY_NOTICES.md` while keeping `go.mod` at Go `1.23.0`.
- **FR-002 (Runtime Custom Palettes):** Add `xdg.ConfigDir()` and merge user-defined `*.json` palettes from `$XDG_CONFIG_HOME/ansipath/palettes/` (default `~/.config/ansipath/palettes/`) over embedded palettes at runtime without rebuilding.
- **FR-003 (Live Interactive Switcher):** `ansipath palette` (no args on a TTY) and `ansipath palette switch` / `pick` open a zero-new-dependency alt-screen interactive picker using `golang.org/x/term` that renders the host's live `$PATH` on every keypress (`↑`/`↓`/`j`/`k`/`g`/`G`, `Enter` to persist, `Esc`/`q`/`Ctrl-C` to cancel without saving). Non-TTY invocations fail cleanly with guidance.
