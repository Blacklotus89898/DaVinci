#!/usr/bin/env sh
# Keep a sparse clone of each repo's main with only its CallTree pages
# (docs/calltree/kb), and mount each one read-only through KB_MOUNTS as
# code-<name>. Repos come from code-maps.txt: one name=owner/repo per line.
# Other mounts (csus=…, code-local-* from the map-repo skill) are kept.
#
#   sh scripts/code-maps.sh
set -eu
root=${CODE_MAPS_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}
base=${CODE_MAPS_URL:-https://github.com/}
list="$root/code-maps.txt"
env="$root/knowledge.env"
[ -f "$list" ] || { echo "code-maps: no $list (see code-maps.txt.example)"; exit 0; }
[ -f "$env" ] || { echo "code-maps: no $env — run scripts/setup.sh first"; exit 1; }

changed=0
mounts=""
while IFS= read -r line || [ -n "$line" ]; do
  line=$(printf '%s' "$line" | tr -d '\r' | sed 's/#.*//; s/^[[:space:]]*//; s/[[:space:]]*$//')
  [ -n "$line" ] || continue
  name=${line%%=*}
  repo=${line#*=}
  case "$name" in
    ''|-*|*[!a-z0-9-]*) echo "code-maps: bad name '$name' (lowercase a-z 0-9 -), skipped"; continue ;;
  esac
  dir="$root/code-maps/$name"
  if [ -d "$dir/.git" ]; then
    before=$(git -C "$dir" rev-parse HEAD)
    git -C "$dir" pull -q --ff-only || { echo "code-maps: $name: pull failed, kept the old copy"; }
    [ "$(git -C "$dir" rev-parse HEAD)" = "$before" ] || changed=1
  else
    mkdir -p "$root/code-maps"
    if git clone -q --depth 1 --filter=blob:none --sparse --branch main "$base$repo" "$dir" 2>/dev/null; then
      git -C "$dir" sparse-checkout set --no-cone 'docs/calltree/kb/'  # no leading /: Git Bash would rewrite it as a Windows path
      changed=1
    else
      echo "code-maps: $name: could not clone $base$repo, skipped"
      rm -rf "$dir"
      continue
    fi
  fi
  if [ ! -d "$dir/docs/calltree/kb" ]; then
    echo "code-maps: $name: no docs/calltree/kb on main yet, skipped"
    continue
  fi
  mounts="$mounts;code-$name=code-maps/$name/docs/calltree/kb"
done < "$list"

# Read the value as the loader does: trimmed, one pair of surrounding quotes dropped.
old=$(sed -n 's/^KB_MOUNTS=//p' "$env" | tr -d '\r' | tail -n 1 | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//' \
  -e 's/^"\(.*\)"$/\1/' -e "s/^'\\(.*\\)'\$/\\1/")
kept=$(printf '%s' "$old" | tr ';' '\n' | awk -F= 'NF && ($1 !~ /^code-/ || $1 ~ /^code-local-/)' | paste -sd ';' -)
new=$(printf '%s%s' "$kept" "$mounts" | sed 's/^;//')
sorted() { printf '%s' "$1" | tr ';' '\n' | grep . | sort; }
# Same entries in another order (a hand edit) count as unchanged.
if [ "$(sorted "$new")" != "$(sorted "$old")" ]; then
  tmp="$env.tmp"
  if grep -q '^KB_MOUNTS=' "$env"; then
    # Through the environment, not awk -v, which would turn C:\team into C:<tab>eam.
    KB_LINE="KB_MOUNTS=$new" awk '/^KB_MOUNTS=/ { print ENVIRON["KB_LINE"]; next } { print }' "$env" > "$tmp"
  else
    cp "$env" "$tmp" && printf 'KB_MOUNTS=%s\n' "$new" >> "$tmp"
  fi
  mv "$tmp" "$env"
  changed=1
fi
if [ "$changed" = 1 ]; then echo "code-maps: updated — restart the session to re-index"; else echo "code-maps: up to date"; fi
