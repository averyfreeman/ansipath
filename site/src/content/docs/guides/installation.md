---
title: Installation & Build Variants
description: Build and install ansipath using Make, Go build tags (-tags monochrome, -tags noscripts), sudo system installs, or Nix flakes.
---

`ansipath` ships as one portable Go binary with zero external runtime dependencies.

## Build and install with `make`

```sh
make build
make install
```

All `Makefile` targets honor `PREFIX` (default `$HOME/.local`) and `DESTDIR`:

| Target | Purpose |
| :--- | :--- |
| `make build` | Standard single binary with embedded palettes, POSIX shell helpers, and `ansipath(1)` |
| `make install` | Builds and runs `./ansipath install --prefix "$(PREFIX)"` (or stages under `DESTDIR`) |
| `make man` | Lints `man/man1/ansipath.1` (`mandoc`/`groff`) and installs to `share/man/man1/` |
| `make web-docs` | Builds a local copy of this Astro Starlight documentation site |
| `make monochrome` | Builds with `-tags monochrome` — excludes all embedded palette JSON bytes |
| `make no-scripts` | Builds with `-tags noscripts` — excludes shell helpers; `install` writes binary & man page only |
| `make test` | Runs `gofmt`, `go vet`, `go test -v -race ./...`, all 3 shell suites, and `mandoc` lint |

Combine build tags directly when you want a minimal standalone diagnostic binary:

```sh
CGO_ENABLED=0 go build -trimpath -tags "monochrome,noscripts" -o ansipath .
```

## System-wide installation (`sudo`)

```sh
sudo ./ansipath install
```

With `sudo`, the binary installs to `/usr/bin/ansipath` and the manual page to `/usr/share/man/man1/ansipath.1`, while shell helpers, newly created ancestor directories, and rewritten startup files preserve `SUDO_USER` ownership. Symlinked dotfiles (Home Manager, GNU Stow) are resolved safely rather than clobbered.

## Local Unix manual page

`ansipath install` and `package.nix` install `ansipath(1)` automatically. Locate and open it anytime:

```sh
ansipath man-locate --verbose
man "$(ansipath man-locate)"
```

## Nix Flake

`ansipath` ships `packages.<system>.default` alongside `nixosModules.default`, `darwinModules.default`, and `homeManagerModules.default` in `flake.nix` and `package.nix`.
