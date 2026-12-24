#!/usr/bin/env sh
# Test for scripts/code-maps.sh, against local bare repos (no network).
#   sh scripts/code-maps_test.sh
#   CODE_MAPS_CMD="pwsh -NoProfile -File scripts/code-maps.ps1" sh scripts/code-maps_test.sh
set -eu
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
run() { ${CODE_MAPS_CMD:-sh "$here/code-maps.sh"}; }
fail() { echo "FAIL: $*"; exit 1; }
g() { git -c user.name=t -c user.email=t@t -c init.defaultBranch=main "$@"; }

# Two remotes: "good" has docs/calltree/kb, "empty" has not.
for r in good empty; do
  g init -q "$tmp/src/$r"
  if [ "$r" = good ]; then mkdir -p "$tmp/src/$r/docs/calltree/kb" && echo "# good · code map" > "$tmp/src/$r/docs/calltree/kb/INDEX.md"; fi
  echo x > "$tmp/src/$r/README.md"
  g -C "$tmp/src/$r" add -A && g -C "$tmp/src/$r" commit -qm init
  mkdir -p "$tmp/remotes/t" && g clone -q --bare "$tmp/src/$r" "$tmp/remotes/t/$r"
done
u=$(cd "$tmp" && { pwd -W 2>/dev/null || pwd; })
export CODE_MAPS_URL="file:///${u#/}/remotes/" CODE_MAPS_ROOT="$tmp/dv"
mkdir -p "$tmp/dv"
printf 'good=t/good\n# a comment\nempty=t/empty\n' > "$tmp/dv/code-maps.txt"

# 1. Keeps csus and code-local-*, replaces other code-* entries, skips "empty".
printf 'LOG_LEVEL=warn\nKB_MOUNTS=csus=../x;code-old=y;code-local-z=w\n' > "$tmp/dv/knowledge.env"
out=$(run 2>&1)
grep -qx 'KB_MOUNTS=csus=../x;code-local-z=w;code-good=code-maps/good/docs/calltree/kb' "$tmp/dv/knowledge.env" \
  || fail "KB_MOUNTS: $(grep KB_MOUNTS "$tmp/dv/knowledge.env")"
grep -qx 'LOG_LEVEL=warn' "$tmp/dv/knowledge.env" || fail "other lines lost"
echo "$out" | grep -q 'code-maps: empty: no docs/calltree/kb on main yet, skipped' || fail "no skip message: $out"
echo "$out" | grep -q 'restart the session' || fail "no restart hint: $out"
[ -f "$tmp/dv/code-maps/good/docs/calltree/kb/INDEX.md" ] || fail "good not cloned"
[ ! -e "$tmp/dv/code-maps/good/README.md" ] || fail "clone is not sparse"

# 2. A second run with nothing new changes nothing and says so.
out=$(run 2>&1)
echo "$out" | grep -q 'restart the session' && fail "restart hint without a change: $out"

# 3. A new page on main arrives with the next run.
echo "## f" > "$tmp/src/good/docs/calltree/kb/a.go.md"
g -C "$tmp/src/good" add -A && g -C "$tmp/src/good" commit -qm page && g -C "$tmp/src/good" push -q "$tmp/remotes/t/good" main
out=$(run 2>&1)
[ -f "$tmp/dv/code-maps/good/docs/calltree/kb/a.go.md" ] || fail "pull did not bring the new page"
echo "$out" | grep -q 'restart the session' || fail "no restart hint after a pull: $out"

# 3b. Same mounts in a hand-edited order: left as they are, nothing to restart.
printf 'KB_MOUNTS=code-good=code-maps/good/docs/calltree/kb;code-local-z=w;csus=../x\n' > "$tmp/dv/knowledge.env"
out=$(run 2>&1)
grep -qx 'KB_MOUNTS=code-good=code-maps/good/docs/calltree/kb;code-local-z=w;csus=../x' "$tmp/dv/knowledge.env" \
  || fail "reordered: $(grep KB_MOUNTS "$tmp/dv/knowledge.env")"
echo "$out" | grep -q 'restart the session' && fail "restart hint for a reorder only: $out"

# 4. No KB_MOUNTS line: one is appended.
printf 'LOG_LEVEL=warn\n' > "$tmp/dv/knowledge.env"
run >/dev/null 2>&1
grep -qx 'KB_MOUNTS=code-good=code-maps/good/docs/calltree/kb' "$tmp/dv/knowledge.env" || fail "no line appended"

# 4b. A quoted setting with a Windows path: read as the loader reads it, backslashes kept.
printf '%s\n' 'KB_MOUNTS="csus=C:\team\knowledge;code-old=y"' > "$tmp/dv/knowledge.env"
run >/dev/null 2>&1
grep -qxF 'KB_MOUNTS=csus=C:\team\knowledge;code-good=code-maps/good/docs/calltree/kb' "$tmp/dv/knowledge.env" \
  || fail "quoted/backslash: $(grep KB_MOUNTS "$tmp/dv/knowledge.env")"
printf '%s\n' "KB_MOUNTS='csus=C:\x'" > "$tmp/dv/knowledge.env"
run >/dev/null 2>&1
grep -qxF 'KB_MOUNTS=csus=C:\x;code-good=code-maps/good/docs/calltree/kb' "$tmp/dv/knowledge.env" \
  || fail "single-quoted: $(grep KB_MOUNTS "$tmp/dv/knowledge.env")"

# 5. No knowledge.env: a hint, exit 1, nothing created.
rm "$tmp/dv/knowledge.env"
if run >/dev/null 2>&1; then fail "ran without knowledge.env"; fi
[ ! -e "$tmp/dv/knowledge.env" ] || fail "created knowledge.env"

echo "code-maps: all tests passed"
