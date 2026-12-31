---
description: "Task list template for ansipath feature implementation"
---

# Tasks: [FEATURE NAME]

**Input**: Design documents from `specs/[###-feature-name]/`
**Prerequisites**: `spec.md`, `plan.md`

## Verification Gate (Every Task)

```sh
test -z "$(gofmt -l .)" && go vet ./... && go test -v -race ./... && sh shell_helpers/pathmunge_test.sh && sh shell_helpers/whichfunc_test.sh && CGO_ENABLED=0 go build -trimpath -o ansipath .
```

## Vertical-Slice Tasks

### Task 1: [Concise Vertical Slice Title]
- **Files**: `internal/<pkg>/<file>.go`, `internal/<pkg>/<file>_test.go`
- **Tests First**: Write failing test(s) covering acceptance scenario / edge case.
- **Implementation**: Implement minimal code to pass tests.
- **Done When**: Full verification gate passes with zero warnings.

### Task 2: [Shell Helper / Integration Slice]
- **Files**: `shell_helpers/<helper>.sh`, `shell_helpers/<helper>_test.sh`
- **Tests First**: Add failing POSIX/Bash/Zsh test case(s).
- **Implementation**: Update helper while preserving POSIX compatibility and unsetting `ansipath_*` vars.
- **Done When**: Full verification gate passes across `sh`, `bash`, and `zsh`.

### Task N: Docstrings & Final Polish
- **Files**: Updated Go packages and shell helpers
- **Implementation**: Ensure exported Go symbols and shell functions have accurate doc comments; run full verification gate.
