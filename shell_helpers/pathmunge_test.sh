#!/bin/sh

set -eu

helper=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/pathmunge.sh
tmpdir_base=${TMPDIR:-/tmp}
tmpdir=$(mktemp -d "${tmpdir_base%/}/ansipath-pathmunge.XXXXXX")
trap 'rm -rf "$tmpdir"' EXIT

mkdir -p "$tmpdir/real_dir" "$tmpdir/extra_dir" "$tmpdir/cdpath_trap/sub"
ln -s "$tmpdir/real_dir" "$tmpdir/sym_dir"

run_case() {
    name=$1
    shift
    output=$("$@" -c '
. "$1"
root=$2
orig_path=$PATH

# 1. Remove removes one duplicate occurrence at a time with exit codes 4 and 5.
PATH=/a:/a:/a:/keep
pathmunge remove /a
s1=$?; p1=$PATH
pathmunge remove /a
s2=$?; p2=$PATH
pathmunge remove /a
s3=$?; p3=$PATH
pathmunge remove /a
s4=$?; p4=$PATH

# 2. Prepend/append preserve logical symlink paths and strip multiple trailing slashes.
PATH=$root/extra_dir
pathmunge prepend "$root/sym_dir///"
sp=$?; pp=$PATH
pathmunge append "$root/sym_dir"
sd=$?

# 3. Remove matches literal symlink path first, and falls back to physical path.
pathmunge remove "$root/sym_dir///"
sr1=$?; pr1=$PATH
PATH=$(CDPATH= cd -- "$root/real_dir" && pwd -P):$root/extra_dir
pathmunge remove "$root/sym_dir"
sr2=$?; pr2=$PATH

# 4. Missing directory returns 2; invalid action returns 1.
pathmunge append "$root/does_not_exist" 2>/dev/null
sm=$?
pathmunge bogus "$root/extra_dir" 2>/dev/null
sb=$?

# 5. Relative path normalization is immune to CDPATH.
CDPATH=$root/cdpath_trap
(
    cd "$root"
    PATH=$root/extra_dir
    pathmunge append "real_dir"
    printf "rel=%s|%s\n" "$?" "$PATH"
) > "$root/rel_out"
rel_out=$(PATH=$orig_path cat "$root/rel_out")

# 6. Zero leaked ansipath_* variables in caller shell.
leaked=$(PATH=$orig_path; set | grep "^ansipath_" || true)

printf "%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s\n" \
    "$p1" "$s1" "$p2" "$s2" "$p3" "$s3" "$p4" "$s4" \
    "$sp" "$pp" "$sd" "$sr1" "$pr1" "$sr2" "$pr2" "$sm" "$sb" "$leaked"
printf "%s\n" "$rel_out"
' shell "$helper" "$tmpdir")

    want_line1="/a:/a:/keep|4|/a:/keep|4|/keep|4|/keep|5|0|$tmpdir/sym_dir:$tmpdir/extra_dir|3|4|$tmpdir/extra_dir|4|$tmpdir/extra_dir|2|1|"
    want_line2="rel=0|$tmpdir/extra_dir:$(CDPATH= cd -L -- "$tmpdir/real_dir" && pwd -L)"
    expected="$want_line1
$want_line2"
    if [ "$output" != "$expected" ]; then
        echo "$name: mismatch" >&2
        echo "got:" >&2
        printf '%s\n' "$output" >&2
        echo "want:" >&2
        printf '%s\n' "$expected" >&2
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
