# ansipath 🌈

`ansipath` makes `$PATH` legible: each entry is printed on its own line with
colors based on directory depth, duplicate entries are highlighted, and dead
directories are called out.

## Features

- A portable Go binary with no runtime dependencies.
- Colorized `$PATH` output and duplicate/dead-path diagnostics.
- Palette switching stored under `$XDG_STATE_HOME/ansipath` (or
  `$HOME/.local/state/ansipath`).
- Bash and Zsh `pathmunge` and `which` helpers.
- Shell-init rewriting for `.bashrc`, `.bash_profile`, `.profile`, `.zprofile`,
  and `.zshrc`.

## Installation

Build and install the binary from the repository root:

```sh
go build -trimpath -o ansipath .
./ansipath install
```

`ansipath install` installs the executable at `$HOME/.local/bin/ansipath`,
installs the `ansipath(1)` manual page at
`$HOME/.local/share/man/man1/ansipath.1`, copies helper scripts to
`$HOME/.local/share/ansipath/shell_helpers`, and updates existing shell init
files. It does not create missing init files.

For a system installation, use:

```sh
sudo ./ansipath install
```

With `sudo`, the executable is installed under `/usr/bin`, the manual page is
installed under `/usr/share/man/man1/ansipath.1`, and the shell files belonging
to `SUDO_USER` are updated. Source the changed profile or open a new shell
after installation.

## Usage

```sh
ansipath                 # render the current PATH
ansipath --help          # show all commands
ansipath palette list    # list palettes
ansipath palette dracula # select a palette for future runs
ansipath remove-dupes    # clean existing shell-init PATH assignments
```

Set `NO_COLOR=1` (or any non-empty value) to disable ANSI escape sequences
while keeping line-by-line output and duplicate/broken-path diagnostics.

`remove-dupes` prints every changed file, line, and path. It then asks
`Undo? N/y`; entering `y` restores the original files (pressing `Ctrl-C` also
restores the original files and exits `130`). To inspect an environment value
and apply cleanup to the current shell, use:

```sh
eval "$(ansipath remove-dupes --env)"
```

Pass `--no-copy` alongside `--env` to skip clipboard updates (useful in
scripts). The environment mode emits shell-safe audit comments, one
`pathmunge remove` call for each entry being removed, and a final cleaned
`export PATH=...` line. Duplicate entries are removed `N-1` times so one copy
remains. The final export is copied to the clipboard automatically when a
supported clipboard utility is available (unless `--no-copy` is passed);
otherwise, copy that last line manually. It does not prompt because a child
process cannot directly change its parent shell.

The shell rewriter recognizes `export PATH="..."`, `PATH="..."`, `PATH=...;
export PATH`, and bare `PATH` anchors. It loads `pathmunge` before generated
calls, preserves unresolved `$VAR` and `~` references, preserves the execution
context of functions and conditionals, and keeps discovered path ordering
deterministic.

## Development

```sh
test -z "$(gofmt -l .)"
go vet ./...
go test -v -race ./...
sh shell_helpers/pathmunge_test.sh
sh shell_helpers/whichfunc_test.sh
mandoc -Tlint -Wwarning man/man1/ansipath.1
CGO_ENABLED=0 go build -trimpath -o ansipath .
```

Palettes are JSON files in `palettes/` and are embedded into the binary at
build time.
