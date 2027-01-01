---
title: Blueprint & Shell Shim ADR
description: Core component architecture, dependency seams, and ADR 0001 explaining how ansipath mutates parent-shell environments cleanly.
---

Source blueprint: [`docs/blueprints/README.md`](https://github.com/averyfreeman/ansipath/blob/main/docs/blueprints/README.md) · ADR 0001: [`docs/adr/0001-shell-wrapper-shim-for-parent-env-mutation.md`](https://github.com/averyfreeman/ansipath/blob/main/docs/adr/0001-shell-wrapper-shim-for-parent-env-mutation.md)

## Component Architecture

```text
main.go (multiFS build-tag embeds: palettes / scripts / man)
  └──► internal/app (CLI dispatch, live picker, prompts, munge, audit/migrate)
         ├──► internal/pathview (sanitize, depth colorize, diagnostics)
         ├──► internal/palette (22 embedded + XDG_CONFIG_HOME custom palettes)
         ├──► internal/xdg (HOME, XDG_DATA_HOME, XDG_STATE_HOME, XDG_CONFIG_HOME)
         ├──► internal/install (sudo/user target resolution, symlink-safe atomic writes)
         └──► internal/shellinit (rewrite, clean, audit, migrate, ManagedBlock)

shell_helpers/{varmunge,pathmunge,whichfunc}.sh ◄── sourced by ManagedBlock in Bash & Zsh
```

## ADR 0001: Thin `ansipath()` Shell Wrapper Shim

On Unix-like systems, environment variables live inside the parent shell process — a child Go binary cannot directly mutate its caller's `$PATH` or `$MANPATH`.

`ansipath` solves this cleanly via a thin `ansipath()` wrapper function inside the managed loader block (`# >>> ansipath shell helpers >>>`):

- `ansipath prepend|append|remove <DIR>` runs `pathmunge` in-process (zero forks).
- `ansipath varmunge <VAR> <action> <DIR>` runs `varmunge` in-process (zero forks).
- `ansipath remove-dupes` evaluates the single shell-safe `export PATH='...'` emitted by the Go binary while printing human-readable audit lines to `stderr`.
- Every other command (`ansipath`, `palette`, `audit`, `migrate`, `install`, `man-locate`) passes straight through to `command "${ANSIPATH_BIN:-ansipath}" "$@"`.
- Outside the shim (or in `-tags noscripts` builds), the Go binary remains fully scriptable by printing shell-safe `export` statements on `stdout`.
