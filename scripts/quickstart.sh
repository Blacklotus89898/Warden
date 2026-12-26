#!/usr/bin/env bash
# Warden in ten minutes, on a throwaway kind cluster.
#
#   scripts/quickstart.sh up [--from-release]   create, install, wait for the first investigation
#   scripts/quickstart.sh status                pods and the latest investigation
#   scripts/quickstart.sh down                  delete the cluster
#
# It installs kube-prometheus-stack and Warden, then a "cart" app that runs out
# of memory, and waits until Warden has investigated the alert. Every kubectl
# and helm call names the kind cluster's context: your current context and
# other clusters are never read or changed.
#
# Needs docker, kind, kubectl, helm and jq. From a checkout it builds Warden's
# image locally (your code); --from-release installs the published chart.
# Env: QUICKSTART_TIMEOUT (seconds, default 600), QUICKSTART_NO_FORWARD=1
# (skip the final port-forward, for CI).
set -euo pipefail
export MSYS_NO_PATHCONV=1 # Git Bash on Windows: keep /api/... paths as written

CLUSTER=warden-quickstart
CTX=kind-$CLUSTER
CHART=oci://ghcr.io/blacklotus89898/charts/warden
KPS_VERSION=96.9.5
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
TIMEOUT=${QUICKSTART_TIMEOUT:-600}

k() { kubectl --context "$CTX" "$@"; }
h() { helm --kube-context "$CTX" "$@"; }
say() { printf '\n==> %s\n' "$*"; }

preflight() {
  local missing=0
  for t in docker kind kubectl helm jq; do
    if ! command -v "$t" >/dev/null 2>&1; then
      case $t in
        docker) url=https://docs.docker.com/get-docker/ ;;
        kind) url=https://kind.sigs.k8s.io/docs/user/quick-start/#installation ;;
        kubectl) url=https://kubernetes.io/docs/tasks/tools/ ;;
        helm) url=https://helm.sh/docs/intro/install/ ;;
        jq) url=https://jqlang.github.io/jq/download/ ;;
      esac
      echo "missing: $t (install: $url)"
      missing=1
    fi
  done
  [ "$missing" = 0 ] || exit 1
  docker info >/dev/null 2>&1 || { echo "docker is installed but not running"; exit 1; }
}

# investigations: the list from the console's API (local mode: one user, no
# sign-in), through the API server's service proxy. /investigations needs the
# API token, and that proxy drops Authorization headers.
investigations() { k get --raw "/api/v1/namespaces/warden/services/warden:8080/proxy/console/api/investigations" 2>/dev/null; }
demo_ids() {
  investigations | jq -ces '
    if length != 1 or (.[0] | type) != "array" then error("expected investigation list")
    else [.[0][] | select(.alert == "QuickstartContainerOOMKilled" and .namespace == "shop")
          | .id | select(type == "string" and length > 0)] end'
}

up() {
  local from_release=0
  [ "${1:-}" = "--from-release" ] && from_release=1
  preflight

  if kind get clusters 2>/dev/null | grep -qx "$CLUSTER"; then
    say "cluster $CLUSTER exists: reusing it"
  else
    say "creating kind cluster $CLUSTER"
    kind create cluster --name "$CLUSTER" --wait 120s
  fi

  # One token, in Warden's namespace and in Alertmanager's. Kept on a rerun.
  local ns token
  for ns in monitoring warden; do
    k get namespace "$ns" >/dev/null 2>&1 || k create namespace "$ns" >/dev/null
  done
  if ! k -n warden get secret warden-token >/dev/null 2>&1; then
    token=$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')
    for ns in monitoring:warden-api warden:warden-token; do
      printf 'apiVersion: v1\nkind: Secret\nmetadata: {name: %s, namespace: %s}\nstringData: {token: "%s"}\n' \
        "${ns#*:}" "${ns%%:*}" "$token" | k apply -f - >/dev/null
    done
  fi

  say "installing kube-prometheus-stack $KPS_VERSION (the big download)"
  h repo add prometheus-community https://prometheus-community.github.io/helm-charts --force-update >/dev/null
  h upgrade --install kps prometheus-community/kube-prometheus-stack --version "$KPS_VERSION" \
    -n monitoring --create-namespace -f "$HERE/quickstart/kps-values.yaml" --wait --timeout 10m

  if [ "$from_release" = 1 ]; then
    say "installing Warden from the published chart"
    local token_args=()
    # Charts up to 0.3.0 have no API token.
    if helm show values "$CHART" | tr -d '\r' | grep '^api:' >/dev/null; then
      token_args=(--set api.existingSecret=warden-token)
    fi
    h upgrade --install warden "$CHART" ${token_args[@]+"${token_args[@]}"} \
      -n warden --create-namespace --wait --timeout 5m
  else
    say "building Warden from this checkout"
    docker build -q -t warden:dev "$ROOT" >/dev/null
    kind load docker-image warden:dev --name "$CLUSTER"
    say "installing Warden from charts/warden"
    h upgrade --install warden "$ROOT/charts/warden" -n warden --create-namespace \
      --set image.repository=warden --set image.tag=dev --set image.pullPolicy=Never \
      --set api.existingSecret=warden-token \
      --wait --timeout 5m
    # A rebuilt dev image keeps its tag: restart so a rerun runs the new one.
    k -n warden rollout restart deployment/warden >/dev/null
    k -n warden rollout status deployment/warden --timeout 120s >/dev/null
  fi

  local before current
  if ! before=$(demo_ids); then
    echo "cannot read investigation baseline: check Warden readiness and retry"
    exit 1
  fi
  say "starting the demo app (cart runs out of memory)"
  k apply -f "$HERE/quickstart/demo.yaml" >/dev/null

  say "waiting for Warden's first investigation (up to ${TIMEOUT}s)"
  local start=$SECONDS id=""
  while [ $((SECONDS - start)) -lt "$TIMEOUT" ]; do
    if current=$(demo_ids); then
      id=$(jq -r --argjson before "$before" '(. - $before)[0] // empty' <<<"$current")
      if [ -n "$id" ]; then
        echo "  investigated: $id"
        break
      fi
      if [ "${QUICKSTART_REQUIRE_NEW:-0}" != 1 ]; then
        id=$(jq -r '.[0] // empty' <<<"$current")
        if [ -n "$id" ]; then
          echo "  reusing existing investigation: $id"
          break
        fi
      fi
    fi
    printf '  waiting for the first investigation… (%ss)\n' $((SECONDS - start))
    sleep 10
  done
  if [ -z "$id" ]; then
    echo "no investigation after ${TIMEOUT}s: run '$0 status' and see docs/quickstart.md (Troubleshooting)"
    exit 1
  fi
  echo "$id" > "${TMPDIR:-/tmp}/warden-quickstart.id"

  if [ -z "${QUICKSTART_NO_FORWARD:-}" ]; then
    say "open http://localhost:8080/console#/inv/$id"
    echo "  (port-forward running; Ctrl-C stops it. '$0 down' deletes everything.)"
    k -n warden port-forward svc/warden 8080:8080
  fi
}

status() {
  k get pods -n warden
  k get pods -n shop
  echo
  investigations | head -c 600 || echo "Warden's API is not answering"
  echo
}

down() {
  kind delete cluster --name "$CLUSTER"
}

case "${1:-}" in
  up) shift; up "$@" ;;
  status) status ;;
  down) down ;;
  *) echo "usage: $0 up [--from-release] | status | down"; exit 2 ;;
esac
