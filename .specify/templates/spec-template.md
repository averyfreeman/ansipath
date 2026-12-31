# Feature Specification: [FEATURE NAME]

**Feature Branch**: `[###-feature-name]`

**Created**: [DATE]

**Status**: Draft

**Input**: User description: "$ARGUMENTS"

## Scope Boundary

- **In scope**: [Go CLI packages / shell helpers / embedded palettes / Nix packaging affected]
- **Out of scope**: [Explicit exclusions, e.g., GitHub Pages documentation site]

## User Scenarios & Testing *(mandatory)*

### User Story 1 - [Brief Title] (Priority: P1)

[Describe this user journey in plain language.]

**Why this priority**: [Value and priority rationale.]

**Independent Test**: [Exact command or test verifying this slice independently.]

**Acceptance Scenarios**:

1. **Given** [initial state], **When** [command or shell action], **Then** [expected stdout/stderr/exit code/file effect]

---

### Edge Cases

- [Empty/missing environment variables, symlinks, non-TTY vs TTY, invalid syntax, `sudo` ownership]

## Requirements *(mandatory)*

### CLI & Shell Contracts

- **FR-001**: System MUST [specific CLI or shell-helper behavior]
- **FR-002**: System MUST [stdout/stderr/exit-code contract]

### Key Entities *(if applicable)*

- **[Entity]**: [Domain meaning and invariants]

## Success Criteria *(mandatory)*

- **SC-001**: `go test -v -race ./...` and `shell_helpers/*_test.sh` cover all acceptance scenarios and edge cases.
- **SC-002**: [Observable user-facing verification outcome]

## Assumptions

- Target platforms are Unix-like systems (Linux and macOS) running POSIX `/bin/sh`, Bash, or Zsh.
