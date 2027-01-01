# Installing `ansipath`

`ansipath` is distributed as one portable Go binary. It supports POSIX `/bin/sh`,
Bash, and Zsh on Unix-like systems.

## Build and install with `make` (recommended)

```sh
make build
make install
```

Standard `Makefile` targets (all honor `PREFIX` and `DESTDIR`, defaulting to
`PREFIX=$HOME/.local`):

| Target | Purpose |
| :--- | :--- |
| `make build` | Build the standard single binary with embedded palettes, helpers, and `ansipath(1)` |
| `make install` | Build and run `./ansipath install --prefix "$(PREFIX)"` (or stage under `DESTDIR`) |
| `make man` | Lint and install `man/man1/ansipath.1` to `$(DESTDIR)$(PREFIX)/share/man/man1/` |
| `make web-docs` | Build a local copy of the web documentation site |
| `make monochrome` | Build with `-tags monochrome` (excludes all embedded palettes) |
| `make no-scripts` | Build with `-tags noscripts` (excludes shell helpers; `install` touches binary & man page only) |
| `make test` | Run `gofmt`, `go vet`, `go test -v -race`, shell helper tests, and `mandoc` lint |
| `make uninstall` | Remove the installed binary and manual page from `$(DESTDIR)$(PREFIX)` |

You can also combine Go build tags directly:

```sh
CGO_ENABLED=0 go build -trimpath -tags "monochrome,noscripts" -o ansipath .
```

## Build directly with Go

```sh
go build -trimpath -o ansipath .
./ansipath install
```

The default user installation:

- copies the binary to `$HOME/.local/bin/ansipath`;
- installs `ansipath(1)` at `$HOME/.local/share/man/man1/ansipath.1`;
- copies shell helpers (`varmunge.sh`, `pathmunge.sh`, `whichfunc.sh`) to
  `$HOME/.local/share/ansipath/shell_helpers`;
- updates existing `.bashrc`, `.bash_profile`, `.profile`, `.zprofile`, and
  `.zshrc` files selected for the active shell with the managed helper loader
  and thin `ansipath()` wrapper shim;
- leaves missing shell files untouched.

For a system-wide binary + man page while updating the invoking user's shell
files, run:

```sh
sudo ./ansipath install
```

Source the changed shell file or start a new shell when installation finishes.
Locate the installed manual page anytime with `ansipath man-locate`.
