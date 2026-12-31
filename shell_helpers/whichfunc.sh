#!/bin/sh

# whichfunc.sh - POSIX shell wrapper around the system `which` executable.
#
# Forwards all arguments to `command which`. When a command lookup fails
# (exit status 1), writes the failure banner and colorized `$PATH` output from
# `ansipath` to stderr so stdout remains clean for command substitution.
# Compatible with /bin/sh, bash, and zsh, and leaves no ansipath_* variables
# behind in the caller's shell.

if command -v unalias >/dev/null 2>&1; then
    unalias which 2>/dev/null || :
fi

# which [options] <command...>
#
# Wraps the system `which` binary while forwarding all flags and arguments.
# On lookup failure (exit 1), prints diagnostic `$PATH` output via `ansipath`
# to stderr (unless `-s` silent mode was requested) and preserves exit status.
which() {
    if [ "$#" -eq 0 ]; then
        command which
        return "$?"
    fi

    ansipath_silent=0
    ansipath_end_opts=0
    ansipath_query=
    for ansipath_arg in "$@"; do
        if [ "$ansipath_end_opts" -eq 0 ]; then
            case "$ansipath_arg" in
                --)
                    ansipath_end_opts=1
                    continue
                    ;;
                -s)
                    ansipath_silent=1
                    continue
                    ;;
                -*)
                    case "$ansipath_arg" in
                        -*s*) ansipath_silent=1 ;;
                    esac
                    continue
                    ;;
            esac
        fi
        if [ -n "$ansipath_query" ]; then
            ansipath_query="$ansipath_query $ansipath_arg"
        else
            ansipath_query=$ansipath_arg
        fi
    done

    ansipath_out=$(command which "$@" 2>/dev/null)
    ansipath_rc=$?
    if [ -n "$ansipath_out" ]; then
        printf '%s\n' "$ansipath_out"
    fi

    if [ "$ansipath_rc" -eq 1 ] && [ "$ansipath_silent" -eq 0 ]; then
        ansipath_real_which=$(command which which 2>/dev/null || printf '%s' "which")
        if [ -z "$ansipath_query" ]; then
            ansipath_query=$*
        fi
        printf '%s: no %s in:\n' "$ansipath_real_which" "$ansipath_query" >&2
        "${ANSIPATH_BIN:-ansipath}" >&2
    fi

    set -- "$ansipath_rc"
    unset ansipath_silent ansipath_end_opts ansipath_query ansipath_arg \
        ansipath_out ansipath_rc ansipath_real_which
    return "$1"
}
