# Feature Specification: `Makefile`, `INSTALL.md` & Build Variants (`monochrome`, `noscripts`)

**Feature Branch**: `feat/makefile-build-tags`
**Created**: 2026-12-31
**Status**: Active
**Milestone**: 2 of 4 (`v0.4.0`)

## Requirements

- **FR-001 (`INSTALL.md`):** Rename `installation.md` to `INSTALL.md`, document `make build`, `make install`, `make man`, `make web-docs`, `make monochrome`, and `make no-scripts`, and update `.github/workflows/docs.yml` path trigger.
- **FR-002 (`Makefile`):** Provide standard `build`, `install`, `uninstall`, `test`, `man`, `web-docs`, `monochrome`, `no-scripts`, and `clean` targets honoring `PREFIX` and `DESTDIR`.
- **FR-003 (`-tags monochrome`):** Exclude `palettes/*.json` embeds at compile time, render plain monochrome output, and report monochrome-build status when `palette` commands are invoked.
- **FR-004 (`-tags noscripts`):** Exclude `shell_helpers/*.sh` embeds at compile time and skip helper deployment and shell-rc rewriting during `ansipath install` (installing binary + manpage only).
- **FR-005 (Composability & CI):** All 4 build tag combinations (`default`, `monochrome`, `noscripts`, `monochrome,noscripts`) MUST compile and pass tests in CI.
