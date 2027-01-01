---
status: accepted
---

# Use a thin `ansipath()` shell wrapper shim for parent-shell environment mutations

## Context

Users expect ergonomic subcommands such as `ansipath prepend /opt/bin`, `ansipath append /opt/bin`, `ansipath remove /opt/bin`, `ansipath varmunge MANPATH prepend ~/.local/share/man`, and `ansipath remove-dupes` to update their active shell environment directly without wrapping every call in `eval "$(...)"`.

On Unix-like operating systems, environment variables live inside the parent shell process. A compiled Go child process (or any subprocess it spawns) cannot mutate the parent shell's `$PATH` or other exported variables directly.

## Decision

1. **Provide a thin `ansipath()` shell wrapper function** inside the managed helper block (`ManagedBlock`) installed into Bash and Zsh startup files, alongside `varmunge.sh`, `pathmunge.sh`, and `whichfunc.sh`.
2. **Intercept only parent-mutating subcommands in the wrapper:**
   - `ansipath prepend|append|remove <DIR>` delegates to `pathmunge` in the current shell.
   - `ansipath varmunge <VAR> <prepend|append|remove> <DIR>` delegates to `varmunge` in the current shell.
   - `ansipath remove-dupes` (live default in `v0.4.0`) evaluates the shell-safe `export PATH=...` emitted by `"$ANSIPATH_BIN"`, while printing audit lines on `stderr` so interactive users see what changed; `--files` bypasses `eval` and runs interactively; `--all` runs `--files` interactively first and then applies live cleanup.
   - All other subcommands (`ansipath`, `palette`, `install`, `man-locate`, `audit`, `migrate`, `--help`, `--version`) pass directly through to `command "${ANSIPATH_BIN:-ansipath}" "$@"`.
3. **Keep matching Go subcommands usable outside the shim:** invoking the raw Go binary directly with `prepend`, `append`, `remove`, `varmunge`, or `remove-dupes` computes the exact mutated value, enforces identical validation and `0/1/2/3/4/5` status codes, and prints a shell-safe `export VAR='...'` line to `stdout` for scriptable `eval`.

## Consequences

- Interactive users get zero-`eval` live `$PATH` and `$VAR` mutations across Bash and Zsh with zero startup fork overhead for `pathmunge`/`varmunge`.
- Non-shim invocations (scripts, CI, `-tags noscripts` builds) remain completely functional and predictable.
- Switching bare `ansipath remove-dupes` from file-editing to live-environment cleanup is a deliberate breaking change introduced in `v0.4.0` (with file editing preserved via `--files`).
