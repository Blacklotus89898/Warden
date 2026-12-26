#!/usr/bin/env bash
# Exercise the real up loop with no cluster, network, or host configuration.
set -euo pipefail
cd "$(dirname "$0")"
tmp=$(mktemp -d)
trap 'rm -f "$tmp/warden-quickstart.id" "$tmp/count" "$tmp/out"; rmdir "$tmp"' EXIT
export TMPDIR="$tmp" QUICKSTART_NO_FORWARD=1 QUICKSTART_TIMEOUT=1
docker() { :; }
helm() { :; }
kind() { echo warden-quickstart; }
sleep() { exit 9; } # stop immediately if up keeps polling
kubectl() {
  [[ "$*" == *"--raw"* ]] || return 0
  if [[ ! -f "$TMPDIR/count" ]]; then
    touch "$TMPDIR/count"
    echo "$BEFORE"
  else
    echo "$AFTER"
  fi
}
export -f docker helm kind kubectl sleep
old='{"ID":"old","Alert":"QuickstartContainerOOMKilled","Namespace":"shop"}'
new='{"Namespace":"shop","Alert":"QuickstartContainerOOMKilled","ID":"new"}'
other='{"ID":"other","Alert":"QuickstartContainerOOMKilled","Namespace":"inventory"}'
run() {
  rm -f "$tmp/count" "$tmp/warden-quickstart.id"
  BEFORE="$1" AFTER="$2" QUICKSTART_REQUIRE_NEW="$3" bash -c '
    for stub in docker helm kind kubectl sleep; do
      declare -F "$stub" >/dev/null || exit 99
    done
    source ./quickstart.sh up --from-release
  ' >"$tmp/out" 2>&1
}
if run "[$old]" "[$old]" 1; then echo "stale ID accepted"; exit 1; fi
grep -q 'waiting for the first investigation' "$tmp/out"
run '[]' "[$new]" 1
grep -q 'investigated: new' "$tmp/out"
run "[$old]" "[$other,$new,$old]" 1
[[ $(cat "$tmp/warden-quickstart.id") == new ]]
run "[$old]" "[$old]" 0
grep -q 'reusing existing investigation: old' "$tmp/out"
if run 'invalid' "[$new]" 1; then echo "invalid baseline accepted"; exit 1; fi
grep -q 'cannot read investigation baseline' "$tmp/out"
if run '[]' "[$other]" 1; then echo "wrong namespace accepted"; exit 1; fi
grep -q 'waiting for the first investigation' "$tmp/out"
echo "quickstart selection passed"
