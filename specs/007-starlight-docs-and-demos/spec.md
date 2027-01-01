# Feature Specification: Astro Starlight Documentation Site & Merged Command Demos (`v0.4.1`)

**Feature Branch**: `feat/starlight-docs`
**Created**: 2026-12-31
**Status**: Active

## Overview

Replace `ansipath`'s legacy MkDocs site with a pnpm-managed Astro Starlight documentation site under `site/`, applying `spit-roast` `v0.7.0`'s merged terminal-application Command Reference layout (`skills/record-demos/resources/terminal-app-command-demos.md`): compact, dynamically-resizable `asciinema-player` (`fit: 'width'`) demonstrations on the **left** paired directly beside written command, sub-argument, and flag definitions on the **right** (no separate Demos section). Add `docs/blueprints/README.md`, update `.github/workflows/docs.yml`, release `v0.4.1`, and deploy live to `https://averyfreeman.github.io/ansipath/`.

## Requirements

- **FR-1 (Blueprint & Hygiene):** Add `docs/blueprints/README.md` matching `spit-roast`'s blueprint contract; replace `site/` in `.gitignore` with `site/node_modules/`, `site/dist/`, `site/.astro/`; remove legacy `mkdocs.yml` and MkDocs `docs/{index.md,installation.md,javascripts/,stylesheets/,screenshots/}` while preserving `docs/adr/` and `docs/blueprints/`.
- **FR-2 (Deterministic Fixture Demos):** Record 5 compact (`--cols 72 --rows 14`), zero-secret, fixture-backed `.cast` recordings with PNG posters under `site/public/demos/` (`render`, `palette`, `remove-dupes`, `munge`, `audit-migrate`).
- **FR-3 (Astro Starlight Site & Merged Command Reference):** Scaffold `site/` with `astro`, `@astrojs/starlight`, and `asciinema-player`, `site: 'https://averyfreeman.github.io'`, `base: process.env.DOCS_BASE ?? '/ansipath'`, `passthroughImageService()`, responsive `CommandDemo.astro` (**left:** resizable `asciinema-player` `fit: 'width'` + poster fallback; **right:** written command + sub-arguments/flags), unified Command Reference page (no separate Demos section), installation/build-variants guide, architecture/ADR page, and Go/shell API reference.
- **FR-4 (GitHub Pages Workflow & `v0.4.1` Release):** Update `.github/workflows/docs.yml` to run Go/shell tests + `pnpm --dir site install --frozen-lockfile` + `pnpm --dir site build` and deploy `site/dist` via GitHub Actions Pages; merge `feat/starlight-docs`, tag & push `v0.4.1`, verify live Pages deploy, and close issues `#9`–`#11`.
