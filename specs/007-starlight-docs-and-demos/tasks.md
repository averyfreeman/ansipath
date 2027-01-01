# Tasks: Specification 007 (`v0.4.1`)

### Task 1: Blueprint, Hygiene & Fixture-Backed `asciinema` Demos (#9)
- `docs/blueprints/README.md`, `.gitignore`, remove legacy MkDocs files, record `site/public/demos/*.{cast,png}`

### Task 2: Astro Starlight Site, `<CommandDemo>` & Unified Command Reference (#10)
- `site/package.json`, `site/astro.config.mjs`, `site/src/components/CommandDemo.astro`, `site/src/content/docs/**/*`

### Task 3: Pages Workflow, Local Verification, `v0.4.1` Release & Deploy (#11)
- `.github/workflows/docs.yml`, `internal/app/app.go` (`0.4.1`), `package.nix` (`0.4.1`), `CHANGELOG.md`, merge, tag `v0.4.1`, verify Pages deploy
