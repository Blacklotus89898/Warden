#!/usr/bin/env bash
# Publish a release: tag the Warden image as vX.Y.Z and push the Helm chart.
#
#   publish-chart.sh <tag> [--dry-run]
#
# Images are built per commit (build-image.yaml pushes :<sha>), and only when
# code changed, so the release reuses the nearest image at or before the tag:
# same digest, already scanned, no rebuild. If the tagged commit's own build
# is still running it waits for it (up to 15 minutes). Then it re-tags that
# image :<tag>, sets the chart's version/appVersion in this checkout (no
# commit) and pushes the chart to oci://ghcr.io/blacklotus89898/charts.
# If it fails after the release was created, fix the cause and rerun it by
# hand: publish-chart.sh vX.Y.Z (with GH_TOKEN and registry logins).
#
# Owner, once: the first push creates the charts/warden package PRIVATE on
# GHCR. Flip it to public (package settings) or `helm install` from the OCI
# URL fails for everyone else. The release job warns while it is private.
# Expects GH_TOKEN for gh and a docker login to ghcr.io. --dry-run prints the
# commands instead of running them.
set -euo pipefail

tag=${1:?usage: publish-chart.sh <tag> [--dry-run]}
dry=0
[ "${2:-}" = "--dry-run" ] && dry=1
repo=ghcr.io/blacklotus89898/warden
charts=oci://ghcr.io/blacklotus89898/charts
ver=${tag#v}

run() { if [ "$dry" = 1 ]; then echo "+ $*"; else "$@"; fi; }

# A commit's own image build (build-image.yaml runs only when code changed,
# so there may be none). Wait while one runs; refuse if it failed or outlasts
# the wait, or if gh can't tell. The walk below calls this for every commit
# it reaches, so it never skips past an image that is still being built
# (the tag often sits on a [skip ci] call-graph commit above the real one).
tries=${PUBLISH_WAIT_TRIES:-30}
pause=${PUBLISH_WAIT_SECONDS:-30}
wait_build() {
  local c=$1 runs i
  for i in $(seq 1 "$tries"); do
    if ! runs=$(gh run list -w build-image.yaml -c "$c" --json status,conclusion); then
      echo "can't list the image builds of $c: not publishing $tag" >&2
      exit 1
    fi
    if [ "$(jq '[.[] | select(.status != "completed")] | length' <<<"$runs")" = 0 ]; then break; fi
    if [ "$i" = "$tries" ]; then
      echo "the image build of $c is still running after the wait: rerun publish-chart.sh $tag when it is done" >&2
      exit 1
    fi
    echo "waiting for the image build of $c…"
    sleep "$pause"
  done
  if [ "$(jq '[.[] | select(.conclusion != "success" and .conclusion != "skipped")] | length' <<<"$runs")" != 0 ]; then
    echo "the image build of $c failed: fix it, then run publish-chart.sh $tag" >&2
    exit 1
  fi
}
sha=$(git rev-parse --verify -q "$tag^{commit}" || git rev-parse HEAD)

# The nearest image at or before the tag. "Not found" means keep walking;
# any other registry error stops the release.
image=""
for c in $(git rev-list --max-count=50 "$sha"); do
  wait_build "$c"
  if err=$(docker buildx imagetools inspect "$repo:$c" 2>&1 >/dev/null); then
    image="$repo:$c"
    break
  fi
  if ! grep -qiE 'not found|manifest unknown' <<<"$err"; then
    echo "registry error inspecting $repo:$c: $err" >&2
    exit 1
  fi
done
if [ -z "$image" ]; then
  echo "no warden image for $tag or its 50 ancestors" >&2
  exit 1
fi
echo "image: $image"

run docker buildx imagetools create -t "$repo:$tag" "$image"
run yq -i ".version = \"$ver\" | .appVersion = \"$tag\"" charts/warden/Chart.yaml
run helm package charts/warden
run helm push "warden-$ver.tgz" "$charts"
echo "published chart warden $ver (image $repo:$tag)"

# Warn (not fail) while the chart package is private: anonymous pulls fail.
if [ "$dry" = 0 ] && ! curl -fsS -o /dev/null "https://ghcr.io/token?scope=repository:blacklotus89898/charts/warden:pull"; then
  echo "::warning::ghcr.io/blacklotus89898/charts/warden is not public: helm install from the OCI URL fails for others. Make the package public in its GHCR settings."
fi
