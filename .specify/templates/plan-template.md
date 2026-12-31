# Implementation Plan: [FEATURE]

**Branch**: `[###-feature-name]` | **Date**: [DATE] | **Spec**: [spec.md](./spec.md)

## Summary

[Primary requirement and technical approach.]

## Technical Context

- **Language/Version**: Go (`go.mod` `1.23.0`) + POSIX `/bin/sh` (`bash`, `zsh` compatible)
- **Primary Dependencies**: Go stdlib + `golang.org/x/term`
- **State / Storage**: Plain-text palette selection in `$XDG_STATE_HOME/ansipath/palette` (default `~/.local/state/ansipath/palette`)
- **Testing**: `go test -v -race ./...`, `sh shell_helpers/pathmunge_test.sh`, `sh shell_helpers/whichfunc_test.sh`
- **Target Platform**: Unix-like systems (Linux, macOS)
- **Project Type**: Single-binary CLI with embedded palettes and sourced POSIX shell helpers
- **Constraints**: Zero external runtime dependencies; non-destructive atomic rc editing; zero leaked shell variables

## Constitution Check

- [ ] Single portable binary & `//go:embed` preserved
- [ ] Narrow scope respected (publishing channels kept separate)
- [ ] POSIX `/bin/sh` compatibility and variable cleanup verified (`sh`, `bash`, `zsh`)
- [ ] Non-destructive, atomic, symlink-safe file updates preserved
- [ ] TDD coverage and docstrings planned for all touched code

## Project Structure

```text
main.go
internal/
├── app/         # CLI dispatch, undo prompt, --env cleanup
├── install/     # Target resolution, atomic/symlink-safe writes
├── palette/     # Embedded JSON palette catalog
├── pathview/    # Sanitization, depth colorization, diagnostics
├── shellinit/   # Shell rc rewriting, deduplication, managed block
└── xdg/         # XDG Base Directory resolution
palettes/        # Embedded JSON color palettes
shell_helpers/   # pathmunge.sh, whichfunc.sh, *_test.sh
nix/modules/     # NixOS, nix-darwin, Home Manager modules
```

## Verification Gates

```sh
test -z "$(gofmt -l .)" && \
go vet ./... && \
go test -v -race ./... && \
sh shell_helpers/pathmunge_test.sh && \
sh shell_helpers/whichfunc_test.sh && \
CGO_ENABLED=0 go build -trimpath -o ansipath .
```

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| None | — | — |
