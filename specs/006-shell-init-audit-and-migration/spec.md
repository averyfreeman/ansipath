# Feature Specification: Shell-Init Audit & Interactive `PATH`/`varmunge` Consolidation

**Feature Branch**: `feat/audit-and-migrate`
**Created**: 2026-12-31
**Status**: Active
**Milestone**: 4 of 4 (`v0.4.0`)

## Requirements

- **FR-001 (`ansipath audit`):** Read-only inspection of system PATH sources (macOS `/etc/paths`, `/etc/paths.d/*`, `/etc/zprofile`, `/etc/zshrc`, `/etc/profile`; Linux `/etc/environment`, `/etc/profile`, `/etc/profile.d/*.sh`, `/etc/bash.bashrc`, `/etc/zprofile`, `/etc/zshrc`) and user Bash/Zsh startup files. Reports `file:line` origins, system-vs-user duplicates, user-vs-user duplicates, dead/non-directory paths, and colon-separated `varmunge` opportunities.
- **FR-002 (`ansipath migrate --path`):** Consolidates unconditional top-level user `PATH` assignments into a single managed `pathmunge` block (`# >>> ansipath managed PATH >>>` ... `# <<< ansipath managed PATH <<<`) in the shell-optimized primary startup file (`.zprofile` for Zsh, `.bash_profile`/`.profile` for Bash, falling back to `.zshrc`/`.bashrc`), deduplicating against system PATH and keeping conditional/function-scoped guards rewritten in place (never hoisted). Prompts `Apply changes? [y/N]` before atomic writes.
- **FR-003 (`ansipath migrate --vars`):** Consolidates unconditional top-level colon-separated path-list variable assignments (`MANPATH`, `XDG_DATA_DIRS`, `PKG_CONFIG_PATH`, `LD_LIBRARY_PATH`, `FPATH`, etc. or self-anchored `$VAR:` lists) into a managed `varmunge` block (`# >>> ansipath managed vars >>>` ... `# <<< ansipath managed vars <<<`) with `[y/N]` confirmation, leaving scalar `export KEY=VALUE` assignments untouched.
