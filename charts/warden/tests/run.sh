#!/usr/bin/env bash
# Chart checks: lint, render with each value set, schema-validate, assert the
# safe defaults, the refusal guards, and that the ClusterRole is exactly the
# golden read-only rules. Needs helm, kubeconform and yq (mikefarah v4).
set -euo pipefail
export MSYS_NO_PATHCONV=1 # Git Bash: keep --set values like /kb as written
cd "$(dirname "$0")/../../.."
chart=charts/warden
tests=$chart/tests
fails=0
fail() { echo "FAIL: $*"; fails=$((fails + 1)); }
render() { helm template warden "$chart" -n warden "$@"; }
# doc <rendered> <kind> [name]: one rendered object as YAML.
doc() { yq "select(.kind == \"$2\")" <<<"$1"; }
env_of() { yq "select(.kind == \"Deployment\") | .spec.template.spec.containers[0].env[] | select(.name == \"$2\") | .value" <<<"$1"; }

helm lint "$chart" --strict >/dev/null || fail "helm lint"

for v in "" $tests/values-*.yaml; do
  out=$(render ${v:+-f "$v"}) || { fail "render ${v:-defaults}"; continue; }
  kubeconform -strict -ignore-missing-schemas -summary <<<"$out" >/dev/null || fail "kubeconform ${v:-defaults}"
done

def=$(render)
[ "$(env_of "$def" WARDEN_LOCAL_USER)" = admin ] || fail "defaults: WARDEN_LOCAL_USER=admin"
[ "$(env_of "$def" WARDEN_KUMA_URL)" = off ] || fail "defaults: WARDEN_KUMA_URL=off"
[ "$(env_of "$def" WARDEN_VM_URL)" = "http://kube-prometheus-stack-prometheus.monitoring.svc:9090" ] || fail "defaults: WARDEN_VM_URL"
[ -z "$(env_of "$def" WARDEN_AUTH_JWKS_URL)" ] || fail "defaults: no JWKS"
[ "$(env_of "$def" GOMEMLIMIT)" = 217MiB ] || fail "defaults: GOMEMLIMIT 217MiB, got $(env_of "$def" GOMEMLIMIT)"
for k in Secret Ingress NetworkPolicy; do [ -z "$(doc "$def" $k)" ] || fail "defaults: no $k"; done
[ "$(yq 'select(.kind == "Deployment") | .spec.strategy.type' <<<"$def")" = Recreate ] || fail "defaults: Recreate"
[ "$(yq 'select(.kind == "Deployment") | .spec.template.spec.containers[0].securityContext.readOnlyRootFilesystem' <<<"$def")" = true ] || fail "defaults: read-only root fs"

fixr=$(render -f $tests/values-fix-servicemonitor.yaml)
[ "$(env_of "$fixr" WARDEN_FIX_ENABLED)" = true ] || fail "fix: WARDEN_FIX_ENABLED"
[ -n "$(env_of "$fixr" WARDEN_FIX_TOKEN_FILE)" ] || fail "fix: token file"
[ "$(yq 'select(.kind == "Deployment") | .spec.template.spec.volumes[] | select(.secret) | .secret.secretName' <<<"$fixr")" = my-gh ] || fail "fix: Secret my-gh mounted"
[ -z "$(doc "$fixr" Secret)" ] || fail "fix: existingSecret must not render a Secret"
[ -n "$(doc "$fixr" ServiceMonitor)" ] || fail "fix: ServiceMonitor"

oidc=$(render -f $tests/values-oidc-ingress.yaml)
[ -n "$(doc "$oidc" Ingress)" ] || fail "oidc: Ingress"
[ -n "$(env_of "$oidc" WARDEN_AUTH_JWKS_URL)" ] || fail "oidc: JWKS"
[ -z "$(env_of "$oidc" WARDEN_LOCAL_USER)" ] || fail "oidc: no local user"

err=$(render --set ingress.enabled=true 2>&1 >/dev/null) && fail "guard: local+ingress rendered"
grep -q 'auth.mode=local is port-forward only' <<<"$err" || fail "guard message (local+ingress): $err"
err=$(render --set fix.enabled=true 2>&1 >/dev/null) && fail "guard: fix without repo rendered"
grep -q 'fix.repo' <<<"$err" || fail "guard message (fix): $err"

err=$(render --set auth.mode=bogus 2>&1 >/dev/null) && fail "schema: auth.mode=bogus rendered"
err=$(render --set imagee.tag=x 2>&1 >/dev/null) && fail "schema: unknown key imagee rendered"

# Final-review fixes.
err=$(render --set resources.limits.memory=1.5Gi 2>&1 >/dev/null) && fail "guard: decimal memory limit rendered (GOMEMLIMIT would be wrong)"
grep -q 'whole number' <<<"$err" || fail "guard message (memory): $err"
[ "$(env_of "$def" WARDEN_FIX_CEILING)" = 2Gi ] || fail "defaults: WARDEN_FIX_CEILING exported with fix off"
for k in WARDEN_FIX_REPO WARDEN_FIX_FOLDERS WARDEN_FIX_RULES WARDEN_FIX_DAILY_CAP WARDEN_FIX_CEILING; do
  [ -n "$(env_of "$fixr" $k)" ] || fail "fix: $k set"
done
mnt=$(yq 'select(.kind == "Deployment") | .spec.template.spec.containers[0].volumeMounts[] | select(.name == "github") | .mountPath' <<<"$fixr")
[ "$mnt/token" = "$(env_of "$fixr" WARDEN_FIX_TOKEN_FILE)" ] || fail "fix: token file is inside the Secret mount ($mnt)"
tok=$(render --set fix.enabled=true --set fix.repo=a/b --set fix.token=x)
[ "$(yq 'select(.kind == "Secret") | .metadata.name' <<<"$tok")" = warden-github ] || fail "fix.token: Secret warden-github rendered"
lab=$(render --set serviceMonitor.enabled=true --set prometheusRule.enabled=true --set serviceMonitor.labels.release=kps --set prometheusRule.labels.release=kps)
[ "$(yq 'select(.kind == "ServiceMonitor") | .metadata.labels.release' <<<"$lab")" = kps ] || fail "serviceMonitor.labels applied"
[ "$(yq 'select(.kind == "PrometheusRule") | .metadata.labels.release' <<<"$lab")" = kps ] || fail "prometheusRule.labels applied"
err=$(render --set prometheusRule.enabled=true 2>&1 >/dev/null) && fail "guard: PrometheusRule without ServiceMonitor rendered (WardenDown would always fire)"
grep -q 'serviceMonitor.enabled' <<<"$err" || fail "guard message (rule without scrape): $err"
err=$(render --set vmRule.enabled=true 2>&1 >/dev/null) && fail "guard: VMRule without VMServiceScrape rendered"
grep -q 'vmServiceScrape.enabled' <<<"$err" || fail "guard message (vmrule): $err"

# Knowledge-base folders: extraVolumes + extraVolumeMounts reach the pod.
kb=$(render --set kb.roots=/kb --set 'extraVolumes[0].name=kb' --set 'extraVolumes[0].configMap.name=runbooks' --set 'extraVolumeMounts[0].name=kb' --set 'extraVolumeMounts[0].mountPath=/kb')
[ "$(yq 'select(.kind == "Deployment") | .spec.template.spec.volumes[] | select(.name == "kb") | .configMap.name' <<<"$kb")" = runbooks ] || fail "extraVolumes: kb volume"
[ "$(yq 'select(.kind == "Deployment") | .spec.template.spec.containers[0].volumeMounts[] | select(.name == "kb") | .mountPath' <<<"$kb")" = /kb ] || fail "extraVolumeMounts: /kb mount"
[ "$(env_of "$kb" WARDEN_KB_ROOTS)" = /kb ] || fail "kb.roots: WARDEN_KB_ROOTS"

diff <(yq -o=json '.rules' $tests/clusterrole.golden.yaml) \
     <(yq -o=json 'select(.kind == "ClusterRole") | .rules' <<<"$def") || fail "ClusterRole differs from the golden read-only rules"

if [ "$fails" -gt 0 ]; then echo "$fails check(s) failed"; exit 1; fi
echo "chart: all checks passed"
