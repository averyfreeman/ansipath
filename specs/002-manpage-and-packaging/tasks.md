# Tasks: Unix Manual Page & Packaging (`v0.3.0`)

**Input**: `specs/002-manpage-and-packaging/spec.md`

## Verification Gate (Every Task)

```sh
test -z "$(gofmt -l .)" && go vet ./... && go test -v -race ./... && sh shell_helpers/pathmunge_test.sh && sh shell_helpers/whichfunc_test.sh && mandoc -Tlint -Wwarning man/man1/ansipath.1 && CGO_ENABLED=0 go build -trimpath -o ansipath .
```

### Task 1: Spec 002 & Portable `mdoc(7)` Manual Page (`man/man1/ansipath.1`)
- **Files**: `specs/002-manpage-and-packaging/{spec.md,tasks.md}`, `man/man1/ansipath.1`
- **Done When**: `mandoc -Tlint -Wwarning man/man1/ansipath.1` exits `0` and 80-column `mandoc | col -b` renders cleanly.

### Task 2: Embed & Install `ansipath.1` in Go Installer, Nix Packaging & CI (`v0.3.0`)
- **Files**: `main.go`, `internal/install/install.go`, `internal/install/install_test.go`, `internal/app/app.go`, `internal/app/app_test.go`, `package.nix`, `.github/workflows/ci.yml`, `README.md`
- **Tests First**: Add failing TDD tests verifying `Target.ManPath` resolution and atomic `ansipath.1` installation in `install_test.go` and `app_test.go`.
- **Done When**: All Go, shell, and `mandoc` checks pass and version is bumped to `0.3.0`.

### Task 3: Merge `feat/manpages`, Tag `v0.3.0`, Push & Close Issues
- **Done When**: Fast-forward merged into `main`, worktree/branch cleaned up, `v0.3.0` pushed, and GitHub issues closed.
