---
title: Go Packages, Shell Helpers & Man Page
description: Public Go internal package interfaces, POSIX shell helper contracts, and local Unix manual page reference.
---

## Go Internal Packages

| Package | Key Exported Surface | Source |
| :--- | :--- | :--- |
| `internal/app` | `Version`, `MonochromeBuild`, `NoScriptsBuild`, `Run(args, in, out, errOut, assets)` | [`internal/app/`](https://github.com/averyfreeman/ansipath/tree/main/internal/app) |
| `internal/pathview` | `Style`, `Render(pathSource, style, exists)`, `Sanitize(raw)` | [`internal/pathview/pathview.go`](https://github.com/averyfreeman/ansipath/blob/main/internal/pathview/pathview.go) |
| `internal/palette` | `DefaultName`, `Definition`, `Catalog`, `Load(assets)`, `LoadWithCustom(assets, customDir)` | [`internal/palette/palette.go`](https://github.com/averyfreeman/ansipath/blob/main/internal/palette/palette.go) |
| `internal/shellinit` | `Rewrite`, `Clean`, `CleanPathValue`, `ManagedBlock`, `Audit`, `PlanMigration`, `PrimaryInitFile`, `ShellQuote`, `EnvironmentMap` | [`internal/shellinit/`](https://github.com/averyfreeman/ansipath/tree/main/internal/shellinit) |
| `internal/install` | `ResolveTarget`, `EnvForTarget`, `Install`, `WriteAtomic` | [`internal/install/install.go`](https://github.com/averyfreeman/ansipath/blob/main/internal/install/install.go) |
| `internal/xdg` | `HomeDir`, `DataDir`, `DataDirFor`, `StateDir`, `ConfigDir` | [`internal/xdg/xdg.go`](https://github.com/averyfreeman/ansipath/blob/main/internal/xdg/xdg.go) |

Inspect live Go doc comments locally at any time with `go doc ./internal/...`.

## POSIX Shell Helper Contracts (`shell_helpers/`)

All three helpers are POSIX `/bin/sh` compatible (tested in CI under `/bin/sh`, `bash --noprofile --norc`, and `zsh -f`) and unset every temporary `ansipath_*` variable before returning:

- **[`varmunge.sh`](https://github.com/averyfreeman/ansipath/blob/main/shell_helpers/varmunge.sh):** `varmunge <VAR> <prepend|append|remove> <DIR>` & `report_varmunge_status`. Validates `^[A-Za-z_][A-Za-z0-9_]*$`, preserves logical symlinks (`pwd -L`), and tries exact match before `pwd -P` fallback on `remove`.
- **[`pathmunge.sh`](https://github.com/averyfreeman/ansipath/blob/main/shell_helpers/pathmunge.sh):** `pathmunge <prepend|append|remove> <DIR>` & `report_pathmunge_status`. Delegates to `varmunge PATH "$@"` when loaded together, and remains self-contained when sourced alone.
- **[`whichfunc.sh`](https://github.com/averyfreeman/ansipath/blob/main/shell_helpers/whichfunc.sh):** `which [options] <command...>`. Forwards all arguments (`"$@"`), honors `-s`, keeps `stdout` clean for command substitution, and writes failure diagnostics + `ansipath` output to `stderr`.

### Exit Codes (`varmunge` / `pathmunge`)

| Code | Meaning |
| :--- | :--- |
| `0` | Directory added (`prepend` / `append`) |
| `1` | Invalid arguments, identifier, or action keyword |
| `2` | Target directory does not exist (`prepend` / `append`) |
| `3` | Directory already present in target variable |
| `4` | One matching occurrence removed (`remove`) |
| `5` | Target directory not found (`remove`) |

## Unix Manual Page (`man/man1/ansipath.1`)

Authored in portable semantic `mdoc(7)` and linted on both macOS (`mandoc -Tlint -Wwarning`) and Linux (`groff -ww -z -mdoc -Tutf8`):

```sh
man "$(ansipath man-locate)"
```
