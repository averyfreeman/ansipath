#!/bin/sh

set -eu

dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
varmunge_helper="$dir/varmunge.sh"
pathmunge_helper="$dir/pathmunge.sh"
tmpdir_base=${TMPDIR:-/tmp}
tmpdir=$(mktemp -d "${tmpdir_base%/}/ansipath-varmunge.XXXXXX")
trap 'rm -rf "$tmpdir"' EXIT

mkdir -p "$tmpdir/man1" "$tmpdir/man2"
ln -s "$tmpdir/man1" "$tmpdir/man_sym"

run_case() {
    name=$1
    shift
    output=$("$@" -c '
. "$1"
. "$2"
root=$3

# 1. Prepend & append on custom colon-separated variable (MANPATH), preserving symlinks.
MANPATH=$root/man2
varmunge MANPATH prepend "$root/man_sym///"
s1=$?; v1=$MANPATH
varmunge MANPATH append "$root/man_sym"
s2=$?
varmunge MANPATH remove "$root/man_sym"
s3=$?; v3=$MANPATH
varmunge MANPATH remove "$root/man_sym"
s4=$?

# 2. Reject invalid / injection variable names with exit 1.
varmunge "BAD;NAME" append "$root/man1" 2>/dev/null
s_bad=$?
varmunge "123BAD" append "$root/man1" 2>/dev/null
s_num=$?

# 3. pathmunge delegates cleanly to varmunge PATH when both are sourced.
orig_path=$PATH
PATH=$root/man2
pathmunge prepend "$root/man1"
sp=$?; vp=$PATH
PATH=$orig_path

# 4. Zero leaked ansipath_* variables.
leaked=$(set | grep "^ansipath_" || true)

printf "%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s\n" \
    "$s1" "$v1" "$s2" "$s3" "$v3" "$s4" "$s_bad" "$s_num" "$sp" "$vp" "$leaked"
' shell "$varmunge_helper" "$pathmunge_helper" "$tmpdir")

    expected="0|$tmpdir/man_sym:$tmpdir/man2|3|4|$tmpdir/man2|5|1|1|0|$tmpdir/man1:$tmpdir/man2|"
    if [ "$output" != "$expected" ]; then
        echo "$name: mismatch" >&2
        echo "got:  $output" >&2
        echo "want: $expected" >&2
        exit 1
    fi
}

run_case sh /bin/sh

if command -v bash >/dev/null 2>&1; then
    run_case bash bash --noprofile --norc
fi

if command -v zsh >/dev/null 2>&1; then
    run_case zsh zsh -f
fi
