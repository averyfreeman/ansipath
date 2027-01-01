# ansipath 🌈

`ansipath` makes `$PATH` legible: each entry is printed on its own line with
colors based on directory depth, duplicate entries are highlighted, and dead
directories are called out.

Read the full interactive documentation and live command demos at
**[averyfreeman.github.io/ansipath](https://averyfreeman.github.io/ansipath/)**.

## Features

- A portable single Go binary with no external runtime dependencies (plus
  optional `-tags monochrome` and `-tags noscripts` build variants via `Makefile`).
- Colorized `$PATH` output (`NO_COLOR` compliant) with duplicate and
  broken/non-directory diagnostics.
- 22 embedded MIT-attributed palettes + runtime custom palettes in
  `$XDG_CONFIG_HOME/ansipath/palettes/*.json`, with a live interactive
  alt-screen palette switcher (`ansipath palette`).
- POSIX `/bin/sh`, Bash, and Zsh `varmunge`, `pathmunge`, and `which` helpers
  plus a thin `ansipath()` shell wrapper shim so `ansipath prepend|append|remove`,
  `ansipath varmunge`, and `ansipath remove-dupes` mutate the live shell without
  manual `eval`.
- Read-only system + user startup audit (`ansipath audit`) and interactive
  `[y/N]` consolidation (`ansipath migrate [--path | --vars | --all]`).
- Embedded `ansipath(1)` manual page installed automatically and discoverable
  via `ansipath man-locate`.

## Installation

See [INSTALL.md](INSTALL.md) for all `Makefile` and Go build options
(`make build`, `make install`, `make man`, `make web-docs`, `make monochrome`,
`make no-scripts`):

```sh
make build
make install
```

For a system-wide binary + manual page while updating the invoking user's shell
files:

```sh
sudo ./ansipath install
```

Source the changed profile or open a new shell after installation.

## Usage

```sh
ansipath                                     # render the current PATH
ansipath palette                             # live interactive palette switcher
ansipath palette list                        # list embedded + custom palettes
ansipath palette dracula                     # select a palette directly
ansipath prepend /opt/bin                    # prepend directory to live PATH
ansipath varmunge MANPATH prepend ~/.local/share/man
ansipath remove-dupes                        # clean live shell PATH (v0.4.0 default)
ansipath remove-dupes --files                # clean shell-init files (Undo? N/y)
ansipath remove-dupes --all                  # clean both files and live PATH
ansipath audit                               # audit system + user PATH origins & dupes
ansipath migrate --all                       # consolidate PATH & varmunge blocks [y/N]
ansipath man-locate                          # print installed ansipath.1 path
```

Set `NO_COLOR=1` (or any non-empty value) to disable ANSI escape sequences.
See [CHANGELOG.md](CHANGELOG.md) for version history and the `v0.4.0`
`remove-dupes` breaking change.

## Development

```sh
make test
make build
```

Palettes are JSON files in `palettes/` (embedded at build time unless compiled
with `-tags monochrome`) and user overrides are loaded at runtime from
`$XDG_CONFIG_HOME/ansipath/palettes/*.json`. See
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for palette attributions.
