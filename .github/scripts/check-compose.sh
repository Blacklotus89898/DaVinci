#!/usr/bin/env bash
# The docker-compose.yml people copy must start: valid for Docker Compose,
# every image pinned (no :latest), and no healthcheck calling a tool its
# image doesn't ship (ollama/ollama has no curl or wget).
set -euo pipefail
cd "$(dirname "$0")/../.."
fails=0
fail() { echo "FAIL: $*"; fails=$((fails + 1)); }

AUTH_TOKEN=ci docker compose -f docker-compose.yml config -q || fail "docker compose config rejects docker-compose.yml"
cfg=$(AUTH_TOKEN=ci docker compose -f docker-compose.yml config --format json 2>/dev/null || echo '{}')
for img in $(jq -r '.services[]?.image // empty' <<<"$cfg"); do
  case $img in
    *:latest | *:latest@*) fail "image $img: pin a version" ;;
    *:*) ;;
    *) fail "image $img: no tag" ;;
  esac
done
jq -e '.services.ollama.healthcheck.test | index("curl") or index("wget")' <<<"$cfg" >/dev/null &&
  fail "ollama healthcheck uses curl/wget, which the ollama image doesn't have"
if [ "$fails" -gt 0 ]; then echo "$fails check(s) failed"; exit 1; fi
echo "compose: all checks passed"
