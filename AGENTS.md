# Agent Directives (`ansipath`)

Project-wide conventions for coding agents working in this repository.

## Core Architecture & Vocabulary
- Canonical user overview and CLI reference live in [README.md](README.md).
- Formal feature specifications live in `specs/`; Spec Kit constitution and tailored templates live in `.specify/`; Architecture Decision Records live in `docs/adr/`.
- Go application code lives in `main.go` and `internal/{app,install,palette,pathview,shellinit,xdg}/`.
- Embedded assets live in `palettes/*.json`, `shell_helpers/*.sh`, and `man/man1/*.1` (embedded via `//go:embed` in `main.go`).
- Nix flake packaging and system/Home Manager modules live in `flake.nix`, `package.nix`, and `nix/modules/`.
- Publishing channels (GitHub Pages docs site in `docs/`, `mkdocs.yml`, `.github/workflows/docs.yml`) are decoupled from the core application specification and belong in dedicated docs specs.
- Companion plugins: `spec-bbq` (Spec Kit + Brownfield workflows), `task-runner` (`to-tickets`, `run-tasks`), and `spit-roast` (docstrings, blueprints, and documentation publishing).

## Toolchain & Verification Gates
- Keep `ansipath` a single portable Go binary with zero external runtime dependencies beyond standard Unix utilities and POSIX `/bin/sh`.
- Keep `shell_helpers/*.sh` strictly POSIX `/bin/sh` compatible (tested under `sh`, `bash`, and `zsh`) and leave zero leaked `ansipath_*` variables in the caller's shell.
- Keep shell-init edits atomic, idempotent, symlink-safe, and non-destructive (never create missing rc files).
- Invoke Spec Kit via the pinned `spec-bbq` CLI (`uv run --locked --project ~/.agents/plugins/spec-bbq specify ...`) rather than adding Python/uv tooling to this repository.
- Before claiming any task complete, run and confirm zero errors:
  ```bash
  test -z "$(gofmt -l .)" && go vet ./... && go test -v -race ./... && sh shell_helpers/varmunge_test.sh && sh shell_helpers/pathmunge_test.sh && sh shell_helpers/whichfunc_test.sh && mandoc -Tlint -Wwarning man/man1/ansipath.1 && CGO_ENABLED=0 go build -trimpath -o ansipath .
  ```

## Mandatory Task, Worktree, Merge & Semver Release Workflow
All feature work, architectural changes, shell-helper updates, and bug fixes in this repository MUST follow this workflow (except brownfield Spec Kit migration passes, which write only Spec Kit artifacts on the current branch without modifying application code):
1. **Plan & Ticket (`/task-runner:to-tickets`):** Slice approved work into dependency-ordered vertical-slice tasks in `specs/<NNN>-<slug>/tasks.md` (`### Task N:` blocks) and publish matching GitHub issues (`gh issue create`) in dependency order for a complete public audit trail.
2. **Isolate (Git Worktree):** Create a dedicated git worktree and branch before editing code:
   ```bash
   git worktree add .worktrees/feat-<slug> -b feat/<slug>
   ```
3. **Execute (`/task-runner:run-tasks`):** Initialize and execute the queue task-by-task inside the worktree using `task_queue.py` with TDD verification (`test -z "$(gofmt -l .)" && go vet ./... && go test -v -race ./... && sh shell_helpers/pathmunge_test.sh && sh shell_helpers/whichfunc_test.sh && CGO_ENABLED=0 go build -trimpath -o ansipath .`) and atomic commits per task.
4. **Merge & Clean Up:** Once all tasks and verification gates pass, fast-forward merge the feature branch back into `main` and remove the temporary worktree and feature branch.
5. **Release Tagging (Conventional Semver):** Tag releases on `main` using annotated conventional semver (`vMAJOR.MINOR.PATCH` — `PATCH` for bugfixes/small polish, `MINOR` for new features):
   ```bash
   git tag -a vX.Y.Z -m "Release vX.Y.Z: <concise summary>"
   git push origin main --tags
   ```
6. **Close Audit Trail:** Close all corresponding GitHub issues referencing the merged commit and release tag.
