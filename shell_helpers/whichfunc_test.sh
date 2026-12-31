#!/bin/sh

set -eu

helper=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/whichfunc.sh
tmpdir_base=${TMPDIR:-/tmp}
tmpdir=$(mktemp -d "${tmpdir_base%/}/ansipath-whichfunc.XXXXXX")
trap 'rm -rf "$tmpdir"' EXIT

fake_ansipath="$tmpdir/fake-ansipath"
cat <<'EOF' > "$fake_ansipath"
#!/bin/sh
printf 'FAKE_ANSIPATH_OUTPUT\n'
EOF
chmod 0755 "$fake_ansipath"

mkdir -p "$tmpdir/bin1" "$tmpdir/bin2"
cat <<'EOF' > "$tmpdir/bin1/demo_tool"
#!/bin/sh
exit 0
EOF
cat <<'EOF' > "$tmpdir/bin2/demo_tool"
#!/bin/sh
exit 0
EOF
chmod 0755 "$tmpdir/bin1/demo_tool" "$tmpdir/bin2/demo_tool"

run_case() {
    name=$1
    shift
    "$@" -c '
. "$1"
ANSIPATH_BIN=$2
root=$3
PATH="$root/bin1:$root/bin2:$PATH"
export PATH ANSIPATH_BIN

# 1. Found command prints path on stdout, empty stderr, exit 0.
out_found=$(which demo_tool 2>"$root/err_found")
rc_found=$?
err_found=$(cat "$root/err_found")
if [ "$rc_found" -ne 0 ] || [ "$out_found" != "$root/bin1/demo_tool" ] || [ -n "$err_found" ]; then
    echo "found check failed: rc=$rc_found out=$out_found err=$err_found" >&2
    exit 1
fi

# 2. Flags like -a are forwarded instead of dropped.
out_all=$(which -a demo_tool 2>"$root/err_all")
rc_all=$?
case "$out_all" in
    *"$root/bin1/demo_tool"*"$root/bin2/demo_tool"*) ;;
    *)
        echo "flag -a check failed: rc=$rc_all out=$out_all" >&2
        exit 1
        ;;
esac

# 3. Missing command keeps stdout empty, writes banner + ansipath to stderr, exits 1.
out_miss=$(which nonexistent_ansipath_cmd_xyz 2>"$root/err_miss")
rc_miss=$?
err_miss=$(cat "$root/err_miss")
if [ "$rc_miss" -ne 1 ] || [ -n "$out_miss" ]; then
    echo "missing stdout/rc check failed: rc=$rc_miss out=$out_miss" >&2
    exit 1
fi
case "$err_miss" in
    *"no nonexistent_ansipath_cmd_xyz in:"*"FAKE_ANSIPATH_OUTPUT"*) ;;
    *)
        echo "missing stderr check failed: err=$err_miss" >&2
        exit 1
        ;;
esac

# 4. Zero leaked ansipath_* variables in caller shell.
leaked=$(set | grep "^ansipath_" || true)
if [ -n "$leaked" ]; then
    echo "leaked variables: $leaked" >&2
    exit 1
fi
' shell "$helper" "$fake_ansipath" "$tmpdir"
}

run_case sh /bin/sh

if command -v bash >/dev/null 2>&1; then
    run_case bash bash --noprofile --norc
fi

if command -v zsh >/dev/null 2>&1; then
    run_case zsh zsh -f
fi
