# Core Component Blueprint (`ansipath`)

`ansipath` is a portable single-binary Go CLI with embedded JSON palettes, POSIX `/bin/sh` shell helpers (`varmunge.sh`, `pathmunge.sh`, `whichfunc.sh`), and a semantic `mdoc(7)` manual page (`man/man1/ansipath.1`). It renders depth-colored `$PATH` diagnostics, switches palettes interactively at runtime, audits system and user shell startup files, and consolidates `PATH` and colon-list environment variables safely across Bash and Zsh.

## Core Components

| Name | Path | Responsibility | Public Interface | Data Owned | Entry Points |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Entrypoint & Build-Tag Embeds | `main.go`, `embed_*.go` | Composes `multiFS` from build-tag-gated embeds (`palettes/*.json`, `shell_helpers/*.sh`, `man/man1/*.1`) and dispatches to `app.Run`. | `main()` + `-tags monochrome` / `-tags noscripts` build flags. | Embedded assets (`palettes/`, `shell_helpers/`, `man/`). | `ansipath` binary (`Makefile`, `package.nix`). |
| CLI, Live Picker & Subcommands | `internal/app/` (`app.go`, `cleanup.go`, `munge.go`, `manlocate.go`, `picker.go`, `audit.go`, `prompt.go`, `features_*.go`) | Subcommand routing (`render`, `prepend`/`append`/`remove`, `varmunge`, `remove-dupes`, `palette`, `audit`, `migrate`, `install`, `man-locate`), alt-screen live palette picker, raw-mode prompts, and clipboard copy. | `app.Version`, `app.MonochromeBuild`, `app.NoScriptsBuild`, `app.Run(...)`. | Saved palette state (`$XDG_STATE_HOME/ansipath/palette`). | Called from `main.go` and invoked through the `ansipath()` shell wrapper shim. |
| Renderer & Diagnostics | `internal/pathview/pathview.go` | Sanitizes `which` wrappers, renders depth-colored relative/absolute path entries, and reports duplicate and missing/non-directory diagnostics. | `pathview.Style`, `pathview.Render(...)`, `pathview.Sanitize(...)`. | Stateless pure renderer. | `internal/app.render` and `internal/app.renderPickerFrame`. |
| Palette Catalog | `internal/palette/palette.go`, `palettes/*.json` | Loads 22 embedded MIT palettes and merges runtime user overrides from `$XDG_CONFIG_HOME/ansipath/palettes/*.json`. | `palette.DefaultName`, `palette.Definition`, `palette.Catalog`, `palette.Load`, `palette.LoadWithCustom`. | Validated in-memory palette map. | `internal/app.loadPaletteCatalog`. |
| Shell-Init Engine (Rewrite, Clean, Audit, Migrate) | `internal/shellinit/` (`rewrite.go`, `audit.go`, `migrate.go`) | Parses Bash/Zsh rc files and system `/etc/paths` / `/etc/profile` sources; emits the managed loader + `ansipath()` shell shim; preserves `$VAR`/`~` and conditional blocks. | `Rewrite`, `Clean`, `CleanPathValue`, `ManagedBlock`, `Audit`, `PlanMigration`, `ShellQuote`, `EnvironmentMap`. | Managed block markers (`ansipath shell helpers`, `managed PATH`, `managed vars`). | `internal/install.Install` and `internal/app` (`remove-dupes`, `audit`, `migrate`). |
| Atomic Installer & XDG Paths | `internal/install/install.go`, `internal/xdg/xdg.go` | Resolves user/`SUDO_USER` destinations (`BinaryPath`, `ManPath`, `DataDir`, `Profiles`) and performs symlink-safe atomic writes preserving `SUDO_USER` ancestor ownership. | `install.ResolveTarget`, `install.EnvForTarget`, `install.Install`, `install.WriteAtomic`; `xdg.HomeDir`, `DataDir`, `StateDir`, `ConfigDir`. | Installed binary, `ansipath.1`, helper scripts, and rewritten startup files. | `ansipath install`, `remove-dupes --files`, `migrate`. |
| POSIX Shell Helpers | `shell_helpers/` (`varmunge.sh`, `pathmunge.sh`, `whichfunc.sh`, `*_test.sh`) | Mutates parent-shell `$PATH` and arbitrary colon-list variables in-process and wraps `which` with colorized `stderr` diagnostics while unsetting all `ansipath_*` vars. | `varmunge`, `report_varmunge_status`, `pathmunge`, `report_pathmunge_status`, `which`. | Live parent shell exported variables. | Sourced by `ManagedBlock` in Bash and Zsh. |
| Manual Page & Packaging | `man/man1/ansipath.1`, `Makefile`, `flake.nix`, `package.nix`, `nix/modules/` | Ships portable `mdoc(7)` manual page, GNU/POSIX `Makefile` targets, and NixOS/nix-darwin/Home Manager modules. | `make build|install|man|monochrome|no-scripts|test`, Nix flake outputs. | Static build/install artifacts. | User builds, CI, and Nix flakes. |

## Dependency Direction & Test Seams

```text
main.go (multiFS build-tag embeds)
  └──► internal/app
         ├──► internal/pathview
         ├──► internal/palette
         ├──► internal/xdg
         ├──► internal/install ──► internal/shellinit + internal/xdg
         └──► internal/shellinit

shell_helpers/{varmunge,pathmunge,whichfunc}.sh  ◄── sourced by ManagedBlock in Bash/Zsh
```

- **Primary test seams:** `make test` runs `gofmt`, `go vet ./...`, `go test -v -race ./...`, `shell_helpers/{varmunge,pathmunge,whichfunc}_test.sh` across `sh`/`bash`/`zsh`, and `mandoc -Tlint -Wwarning man/man1/ansipath.1`. CI also builds all 4 Go build-tag combinations and cross-lints `ansipath.1` with Linux `groff -ww -z -mdoc`.

## Documentation Priority

1. **Unified Command Reference (`site/src/content/docs/commands/index.mdx`)** — side-by-side live `asciinema` demos (left) and written command/sub-argument definitions (right).
2. **`man/man1/ansipath.1`** — canonical local Unix manual reference installed with every build.
3. **`internal/app/app.go` & `internal/shellinit/{rewrite,audit,migrate}.go`** — CLI contract, breaking `v0.4.0` `remove-dupes` semantics, and shell-init safety invariants.
4. **`shell_helpers/{varmunge,pathmunge,whichfunc}.sh`** — POSIX exit codes (`0`–`5`) and parent-shell contract.
5. **`INSTALL.md` & `CHANGELOG.md`** — build variants (`Makefile`, `monochrome`, `no-scripts`) and release migration notes.

## Open Questions & Excluded Paths

- **Excluded from docstring edits:** `.git/`, `.worktrees/`, `.specify/`, `.agents/`, `site/node_modules/`, `site/dist/`, `site/.astro/`, `palettes/*.json`, and binary media under `screenshots/` and `site/public/demos/`.

## Handoff Note

`add-docstrings` and `build-docs` read this file when present to prioritize public surfaces and respect excluded generated/build paths.
