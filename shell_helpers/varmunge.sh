#!/bin/sh

# varmunge.sh - POSIX shell helper for safely mutating any colon-separated
# path-list environment variable (PATH, MANPATH, XDG_DATA_DIRS, PKG_CONFIG_PATH,
# LD_LIBRARY_PATH, FPATH, etc.) in the current shell.
#
# Must be sourced rather than executed because a child process cannot mutate
# its parent shell's environment. Compatible with /bin/sh, bash, and zsh, and
# leaves zero ansipath_* variables behind in the caller's shell.

# varmunge <VAR_NAME> <prepend|append|remove> <directory_path>
#
# Mutates and exports VAR_NAME in the current shell while validating the
# variable identifier, preserving logical symlink paths, and avoiding duplicate
# or missing directory entries.
#
# Exit codes:
#   0 - Directory added to VAR_NAME (prepend or append)
#   1 - Invalid arguments, variable identifier, or action keyword
#   2 - Target directory does not exist (prepend or append)
#   3 - Directory is already present in VAR_NAME (prepend or append)
#   4 - One matching occurrence removed from VAR_NAME (remove)
#   5 - Directory was not found in VAR_NAME (remove)
varmunge() {
    if [ "$#" -ne 3 ]; then
        echo "Usage: varmunge <VAR_NAME> <prepend|append|remove> <directory_path>" >&2
        return 1
    fi

    ansipath_var=$1
    ansipath_action=$2
    ansipath_target=$3

    # Reject any non-identifier variable name before eval (injection safety).
    case "$ansipath_var" in
        ""|[!A-Za-z_]*|*[!A-Za-z0-9_]*)
            echo "varmunge error: Invalid variable name '$ansipath_var'." >&2
            unset ansipath_var ansipath_action ansipath_target
            return 1
            ;;
    esac

    case "$ansipath_action" in
        prepend|append|remove) ;;
        *)
            echo "varmunge error: Invalid keyword '$ansipath_action'." >&2
            echo "Must be one of: prepend, append, remove" >&2
            unset ansipath_var ansipath_action ansipath_target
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
    # (pwd -L) so symlinks such as /tmp, Nix profiles, and Homebrew kegs stay
    # intact.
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

    # Safe indirect read: ansipath_var is strictly [A-Za-z_][A-Za-z0-9_]*.
    eval "ansipath_cur=\${$ansipath_var-}"

    if [ "$ansipath_action" = remove ]; then
        ansipath_match=$ansipath_path
        ansipath_pass=1
        ansipath_found=0
        while :; do
            ansipath_removed=0
            ansipath_new_val=
            ansipath_remaining=$ansipath_cur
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
                    elif [ -n "$ansipath_new_val" ]; then
                        ansipath_new_val=$ansipath_new_val:$ansipath_entry
                    else
                        ansipath_new_val=$ansipath_entry
                    fi
                fi

                if [ "$ansipath_done" -eq 1 ]; then
                    break
                fi
            done

            if [ "$ansipath_found" -eq 1 ] || [ "$ansipath_pass" -eq 2 ]; then
                break
            fi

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
            eval "$ansipath_var=\$ansipath_new_val"
            export "$ansipath_var"
            ansipath_rc=4
        fi
        set -- "$ansipath_rc"
        unset ansipath_var ansipath_action ansipath_target ansipath_path \
            ansipath_norm ansipath_cur ansipath_match ansipath_pass \
            ansipath_phys ansipath_found ansipath_removed ansipath_new_val \
            ansipath_remaining ansipath_entry ansipath_done ansipath_rc
        return "$1"
    fi

    if [ ! -d "$ansipath_path" ]; then
        echo "varmunge warning: Directory '$ansipath_path' does not exist. Skipping." >&2
        unset ansipath_var ansipath_action ansipath_target ansipath_path ansipath_norm ansipath_cur
        return 2
    fi

    case ":${ansipath_cur}:" in
        *:"$ansipath_path":*)
            unset ansipath_var ansipath_action ansipath_target ansipath_path ansipath_norm ansipath_cur
            return 3
            ;;
    esac

    if [ "$ansipath_action" = append ]; then
        if [ -n "$ansipath_cur" ]; then
            ansipath_new_val=$ansipath_cur:$ansipath_path
        else
            ansipath_new_val=$ansipath_path
        fi
    else
        if [ -n "$ansipath_cur" ]; then
            ansipath_new_val=$ansipath_path:$ansipath_cur
        else
            ansipath_new_val=$ansipath_path
        fi
    fi
    eval "$ansipath_var=\$ansipath_new_val"
    export "$ansipath_var"
    unset ansipath_var ansipath_action ansipath_target ansipath_path \
        ansipath_norm ansipath_cur ansipath_new_val
    return 0
}

# report_varmunge_status <status_code> <var_name> <path_name>
#
# Prints a human-readable summary corresponding to a varmunge exit code.
report_varmunge_status() {
    case "$1" in
        0) echo "Success: Added '$3' to \$$2." ;;
        2) echo "Error 2: Directory '$3' does not exist." >&2 ;;
        3) echo "Notice: '$3' is already present in \$$2." ;;
        4) echo "Success: Removed '$3' from \$$2." ;;
        5) echo "Notice: '$3' was not found in \$$2." ;;
        *) echo "Error 1: varmunge failed for unknown reasons on '$2' ('$3')." >&2 ;;
    esac
}
