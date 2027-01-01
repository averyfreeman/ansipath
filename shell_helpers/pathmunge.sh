#!/bin/sh

# pathmunge.sh - POSIX shell helper for safely mutating $PATH in the current shell.
#
# This helper must be sourced rather than executed because a child process
# cannot modify its parent shell's environment. Compatible with /bin/sh, bash,
# and zsh, and leaves no ansipath_* variables behind in the caller's shell.

# pathmunge <prepend|append|remove> <directory_path>
#
# Mutates and exports PATH in the current shell while preserving logical symlink
# paths and avoiding duplicate or missing entries.
#
# Exit codes:
#   0 - Directory added to PATH (prepend or append)
#   1 - Invalid arguments or action keyword
#   2 - Target directory does not exist (prepend or append)
#   3 - Directory is already present in PATH (prepend or append)
#   4 - One matching occurrence removed from PATH (remove)
#   5 - Directory was not found in PATH (remove)
pathmunge() {
    if [ "$#" -ne 2 ]; then
        echo "Usage: pathmunge <prepend|append|remove> <directory_path>" >&2
        return 1
    fi

    if command -v varmunge >/dev/null 2>&1; then
        varmunge PATH "$1" "$2"
        return "$?"
    fi

    ansipath_action=$1
    ansipath_target=$2
    case "$ansipath_action" in
        prepend|append|remove) ;;
        *)
            echo "pathmunge error: Invalid keyword '$ansipath_action'." >&2
            echo "Must be one of: prepend, append, remove" >&2
            unset ansipath_action ansipath_target
            return 1
            ;;
    esac

    # Strip redundant trailing slashes while keeping "/" intact.
    ansipath_path=$ansipath_target
    while :; do
        case "$ansipath_path" in
            /|""|*[!/]) break ;;
            */) ansipath_path=${ansipath_path%/} ;;
        esac
    done

    # Normalize relative or dot-containing existing directories logically
    # (pwd -L) so symlinks such as /tmp, Nix profiles, and Homebrew kegs are
    # preserved rather than resolved to physical store paths.
    if [ "$ansipath_action" != remove ] && [ -d "$ansipath_path" ]; then
        case "$ansipath_path" in
            /*)
                case "$ansipath_path" in
                    */.|*/..|*/./*|*/../*)
                        ansipath_norm=$(CDPATH= cd -L -- "$ansipath_path" 2>/dev/null && pwd -L) && ansipath_path=$ansipath_norm
                        ;;
                esac
                ;;
            *)
                ansipath_norm=$(CDPATH= cd -L -- "$ansipath_path" 2>/dev/null && pwd -L) && ansipath_path=$ansipath_norm
                ;;
        esac
        while :; do
            case "$ansipath_path" in
                /|""|*[!/]) break ;;
                */) ansipath_path=${ansipath_path%/} ;;
            esac
        done
    fi

    if [ "$ansipath_action" = remove ]; then
        ansipath_match=$ansipath_path
        ansipath_pass=1
        ansipath_found=0
        while :; do
            ansipath_removed=0
            ansipath_new_path=
            ansipath_remaining=${PATH-}
            while :; do
                case "$ansipath_remaining" in
                    *:*)
                        ansipath_entry=${ansipath_remaining%%:*}
                        ansipath_remaining=${ansipath_remaining#*:}
                        ansipath_done=0
                        ;;
                    *)
                        ansipath_entry=$ansipath_remaining
                        ansipath_remaining=
                        ansipath_done=1
                        ;;
                esac

                if [ -n "$ansipath_entry" ]; then
                    if [ "$ansipath_removed" -eq 0 ] && [ "$ansipath_entry" = "$ansipath_match" ]; then
                        ansipath_found=1
                        ansipath_removed=1
                    elif [ -n "$ansipath_new_path" ]; then
                        ansipath_new_path=$ansipath_new_path:$ansipath_entry
                    else
                        ansipath_new_path=$ansipath_entry
                    fi
                fi

                if [ "$ansipath_done" -eq 1 ]; then
                    break
                fi
            done

            if [ "$ansipath_found" -eq 1 ] || [ "$ansipath_pass" -eq 2 ]; then
                break
            fi

            # Fallback: if the literal normalized path was not found and the
            # target exists as a directory, try matching its physical path.
            if [ -d "$ansipath_target" ]; then
                ansipath_phys=$(CDPATH= cd -- "$ansipath_target" 2>/dev/null && pwd -P) || ansipath_phys=
                while :; do
                    case "$ansipath_phys" in
                        /|""|*[!/]) break ;;
                        */) ansipath_phys=${ansipath_phys%/} ;;
                    esac
                done
                if [ -n "$ansipath_phys" ] && [ "$ansipath_phys" != "$ansipath_path" ]; then
                    ansipath_match=$ansipath_phys
                    ansipath_pass=2
                    continue
                fi
            fi
            break
        done

        if [ "$ansipath_found" -eq 0 ]; then
            ansipath_rc=5
        else
            PATH=$ansipath_new_path
            export PATH
            ansipath_rc=4
        fi
        set -- "$ansipath_rc"
        unset ansipath_action ansipath_target ansipath_path ansipath_norm \
            ansipath_match ansipath_pass ansipath_phys ansipath_found \
            ansipath_removed ansipath_new_path ansipath_remaining \
            ansipath_entry ansipath_done ansipath_rc
        return "$1"
    fi

    if [ ! -d "$ansipath_path" ]; then
        echo "pathmunge warning: Directory '$ansipath_path' does not exist. Skipping." >&2
        unset ansipath_action ansipath_target ansipath_path ansipath_norm
        return 2
    fi

    case ":${PATH-}:" in
        *:"$ansipath_path":*)
            unset ansipath_action ansipath_target ansipath_path ansipath_norm
            return 3
            ;;
    esac

    if [ "$ansipath_action" = append ]; then
        if [ -n "${PATH-}" ]; then
            PATH=$PATH:$ansipath_path
        else
            PATH=$ansipath_path
        fi
    else
        if [ -n "${PATH-}" ]; then
            PATH=$ansipath_path:$PATH
        else
            PATH=$ansipath_path
        fi
    fi
    export PATH
    unset ansipath_action ansipath_target ansipath_path ansipath_norm
    return 0
}

# report_pathmunge_status <status_code> <path_name>
#
# Prints a human-readable summary corresponding to a pathmunge exit code.
report_pathmunge_status() {
    case "$1" in
        0) echo "Success: Added '$2' to \$PATH." ;;
        2) echo "Error 2: Directory '$2' does not exist." >&2 ;;
        3) echo "Notice: '$2' is already present in \$PATH." ;;
        4) echo "Success: Removed '$2' from \$PATH." ;;
        5) echo "Notice: '$2' was not found in \$PATH." ;;
        *) echo "Error 1: pathmunge failed for unknown reasons on '$2'." >&2 ;;
    esac
}
