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

# Wait for the tagged commit's image build, if one is running.
sha=$(git rev-parse --verify -q "$tag^{commit}" || git rev-parse HEAD)
for _ in $(seq 1 30); do
  running=$(gh run list -w build-image.yaml -c "$sha" --json status -q '[.[] | select(.status != "completed")] | length' 2>/dev/null || echo 0)
  case "$running" in 0 | "" | "[]") break ;; esac
  echo "waiting for the image build of $sha…"
  sleep 30
done

image=""
for c in $(git rev-list --max-count=50 "$sha"); do
  if docker buildx imagetools inspect "$repo:$c" >/dev/null 2>&1; then
    image="$repo:$c"
    break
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
