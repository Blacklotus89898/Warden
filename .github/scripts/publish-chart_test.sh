#!/usr/bin/env bash
# Tests publish-chart.sh --dry-run with docker and gh replaced by shims: the
# image lookup walks back to the nearest ancestor that has an image, and
# fails loudly when none of the last 50 commits has one.
set -euo pipefail
script="$(cd "$(dirname "$0")" && pwd)/publish-chart.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fails=0
fail() { echo "FAIL: $*"; fails=$((fails + 1)); }

mkdir -p "$work/bin" "$work/repo"
# docker buildx imagetools inspect <ref>: succeeds only for $HAS_IMAGE;
# otherwise "not found", or $INSPECT_ERR (a registry error) when set.
cat >"$work/bin/docker" <<'SH'
#!/usr/bin/env bash
if [ "$1 $2 $3" = "buildx imagetools inspect" ]; then
  [ -n "${HAS_IMAGE:-}" ] && [ "$4" = "ghcr.io/blacklotus89898/warden:$HAS_IMAGE" ] && exit 0
  echo "ERROR: ${INSPECT_ERR:-$4: not found}" >&2
  exit 1
fi
echo "unexpected docker $*" >&2; exit 3
SH
# gh run list -w build-image.yaml -c <sha> …: prints $GH_RUNS (default: no
# runs), only for $GH_RUNS_FOR when that is set; exits 1 with GH_FAIL=1.
cat >"$work/bin/gh" <<'SH'
#!/usr/bin/env bash
[ -n "${GH_FAIL:-}" ] && { echo "gh: HTTP 502" >&2; exit 1; }
if [ -n "${GH_RUNS_FOR:-}" ] && [ "$6" != "$GH_RUNS_FOR" ]; then echo "[]"; exit 0; fi
echo "${GH_RUNS:-[]}"
SH
chmod +x "$work/bin/docker" "$work/bin/gh"

cd "$work/repo"
git init -q . && git config user.email t@example.com && git config user.name t
for i in 1 2 3; do git commit -q --allow-empty -m "c$i"; done
oldest=$(git rev-list --max-parents=0 HEAD)

out=$(PATH="$work/bin:$PATH" HAS_IMAGE=$oldest bash "$script" v9.9.9 --dry-run 2>&1) || fail "dry run exited non-zero: $out"
grep -q "image: ghcr.io/blacklotus89898/warden:$oldest" <<<"$out" || fail "did not pick the oldest commit's image: $out"
grep -q "helm push warden-9.9.9.tgz oci://ghcr.io/blacklotus89898/charts" <<<"$out" || fail "no helm push line: $out"
grep -q "imagetools create -t ghcr.io/blacklotus89898/warden:v9.9.9 ghcr.io/blacklotus89898/warden:$oldest" <<<"$out" || fail "no re-tag line: $out"

if out=$(PATH="$work/bin:$PATH" HAS_IMAGE= bash "$script" v9.9.9 --dry-run 2>&1); then
  fail "no image anywhere must fail"
fi
grep -q "no warden image for v9.9.9 or its 50 ancestors" <<<"$out" || fail "wrong message: $out"

# Fail loudly instead of tagging an older image as this release.
run() { PATH="$work/bin:$PATH" HAS_IMAGE=$oldest PUBLISH_WAIT_TRIES=2 PUBLISH_WAIT_SECONDS=0 "$@" bash "$script" v9.9.9 --dry-run 2>&1; }
if out=$(GH_FAIL=1 run env); then fail "gh error must fail: $out"; fi
grep -q "can't list the image builds" <<<"$out" || fail "gh error message: $out"
if out=$(run env GH_RUNS='[{"status":"completed","conclusion":"failure"}]'); then fail "failed build of the tagged commit must fail: $out"; fi
grep -q "image build of .* failed" <<<"$out" || fail "failed build message: $out"
if out=$(run env GH_RUNS='[{"status":"in_progress","conclusion":""}]'); then fail "build still running after the wait must fail: $out"; fi
grep -q "still running" <<<"$out" || fail "timeout message: $out"
if out=$(run env INSPECT_ERR="unauthorized: authentication required"); then fail "registry error must fail: $out"; fi
grep -q "unauthorized" <<<"$out" || fail "registry error message: $out"
out=$(run env GH_RUNS='[{"status":"completed","conclusion":"skipped"}]') || fail "a skipped build falls back to the ancestor: $out"

# The tag sits on a commit that built nothing (a [skip ci] call-graph
# commit) while its parent's image is still building: wait for the parent,
# never skip past it to an older image (v0.5.0 shipped without #52 that way).
parent=$(git rev-parse HEAD~1)
if out=$(run env GH_RUNS_FOR="$parent" GH_RUNS='[{"status":"in_progress","conclusion":""}]'); then fail "an ancestor's running build must be waited for: $out"; fi
grep -q "image build of $parent is still running" <<<"$out" || fail "ancestor timeout message: $out"
if out=$(run env GH_RUNS_FOR="$parent" GH_RUNS='[{"status":"completed","conclusion":"failure"}]'); then fail "an ancestor's failed build must stop the release: $out"; fi
grep -q "image build of $parent failed" <<<"$out" || fail "ancestor failed message: $out"

if [ "$fails" -gt 0 ]; then echo "$fails check(s) failed"; exit 1; fi
echo "publish-chart: all checks passed"
