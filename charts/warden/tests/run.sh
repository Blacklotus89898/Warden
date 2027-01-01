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
[ -z "$(doc "$def" Ingress)" ] || fail "defaults: no Ingress"

# API token: on by default, from a Secret mounted as a file.
api_secret() { yq 'select(.kind == "Deployment") | .spec.template.spec.volumes[] | select(.name == "api") | .secret.secretName' <<<"$1"; }
api_mount() { yq 'select(.kind == "Deployment") | .spec.template.spec.containers[0].volumeMounts[] | select(.name == "api") | .mountPath' <<<"$1"; }
[ "$(env_of "$def" WARDEN_API_TOKEN_FILE)" = "$(api_mount "$def")/token" ] || fail "defaults: WARDEN_API_TOKEN_FILE is inside the api mount"
[ "$(api_secret "$def")" = warden-api ] || fail "defaults: Secret warden-api mounted"
[ "$(yq 'select(.kind == "Secret") | .metadata.name' <<<"$def")" = warden-api ] || fail "defaults: only Secret warden-api rendered"
[ "$(yq 'select(.kind == "Secret") | .data.token | @base64d | length' <<<"$def")" = 40 ] || fail "defaults: generated token has 40 characters"
own=$(render --set api.token=my-own-token-0123)
[ "$(yq 'select(.kind == "Secret") | .data.token | @base64d' <<<"$own")" = my-own-token-0123 ] || fail "api.token: used as given"
ext=$(render --set api.existingSecret=my-api)
[ -z "$(doc "$ext" Secret)" ] || fail "api.existingSecret must not render a Secret"
[ "$(api_secret "$ext")" = my-api ] || fail "api.existingSecret: my-api mounted"
err=$(render --set api.token=short 2>&1 >/dev/null) && fail "schema: a short api.token rendered"
err=$(render --set api.token=my-own-token-0123 --set api.existingSecret=my-api 2>&1 >/dev/null) && fail "guard: api.token with api.existingSecret rendered"
grep -q 'pick one' <<<"$err" || fail "guard message (api token): $err"
# helm upgrade --reuse-values from a chart without the api key.
render --set api=null >/dev/null || fail "api=null (old values) must render"

# NetworkPolicy: on by default; an empty list admits nobody (a rule with an
# empty "from" would admit everybody).
np() { yq -o=json -I=0 "select(.kind == \"NetworkPolicy\") | .spec.ingress$2" <<<"$1"; }
[ "$(np "$def" '[0].from[].namespaceSelector.matchLabels["kubernetes.io/metadata.name"]')" = '"monitoring"' ] || fail "defaults: NetworkPolicy admits monitoring only"
[ "$(np "$(render --set 'networkPolicy.allowedNamespaces=null')" '')" = '[]' ] || fail "networkPolicy: null list admits nobody"
[ "$(np "$(render --set-json 'networkPolicy.allowedNamespaces=[]')" '')" = '[]' ] || fail "networkPolicy: empty list admits nobody"
[ -z "$(doc "$(render --set networkPolicy.enabled=false)" NetworkPolicy)" ] || fail "networkPolicy.enabled=false: none"
[ "$(yq 'select(.kind == "Deployment") | .spec.strategy.type' <<<"$def")" = Recreate ] || fail "defaults: Recreate"
[ "$(yq 'select(.kind == "Deployment") | .spec.template.spec.containers[0].securityContext.readOnlyRootFilesystem' <<<"$def")" = true ] || fail "defaults: read-only root fs"

fixr=$(render -f $tests/values-fix-servicemonitor.yaml)
[ "$(env_of "$fixr" WARDEN_FIX_ENABLED)" = true ] || fail "fix: WARDEN_FIX_ENABLED"
[ -n "$(env_of "$fixr" WARDEN_FIX_TOKEN_FILE)" ] || fail "fix: token file"
[ "$(yq 'select(.kind == "Deployment") | .spec.template.spec.volumes[] | select(.name == "github") | .secret.secretName' <<<"$fixr")" = my-gh ] || fail "fix: Secret my-gh mounted"
[ "$(yq 'select(.kind == "Secret") | .metadata.name' <<<"$fixr")" = warden-api ] || fail "fix: existingSecret must not render a GitHub Secret"
[ -n "$(doc "$fixr" ServiceMonitor)" ] || fail "fix: ServiceMonitor"

oidc=$(render -f $tests/values-oidc-ingress.yaml)
[ -n "$(doc "$oidc" Ingress)" ] || fail "oidc: Ingress"
# Only the pages: never /, /alerts, /investigations or /metrics.
paths=$(yq 'select(.kind == "Ingress") | .spec.rules[].http.paths[] | .pathType + " " + .path' <<<"$oidc" | sort | paste -sd, -)
[ "$paths" = "Exact /map,Exact /map.json,Exact /services.json,Prefix /console,Prefix /services" ] || fail "oidc: Ingress paths are $paths"
[ -n "$(env_of "$oidc" WARDEN_AUTH_JWKS_URL)" ] || fail "oidc: JWKS"
[ -z "$(env_of "$oidc" WARDEN_LOCAL_USER)" ] || fail "oidc: no local user"
[ "$(env_of "$oidc" WARDEN_AUTH_JWT_HEADER)" = X-Authentik-Jwt ] || fail "oidc: default JWT header"
[ "$(env_of "$oidc" WARDEN_AUTH_USER_CLAIM)" = preferred_username ] || fail "oidc: default user claim"
cf=$(render -f $tests/values-oidc-ingress.yaml --set auth.jwtHeader=Cf-Access-Jwt-Assertion --set auth.userClaim=email)
[ "$(env_of "$cf" WARDEN_AUTH_JWT_HEADER)" = Cf-Access-Jwt-Assertion ] || fail "oidc: jwtHeader"
[ "$(env_of "$cf" WARDEN_AUTH_USER_CLAIM)" = email ] || fail "oidc: userClaim"
render -f $tests/values-oidc-ingress.yaml --set 'auth.jwtHeader=X-Jwt: x' >/dev/null 2>&1 && fail "oidc: a jwtHeader with a colon accepted"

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
yq 'select(.kind == "Secret") | .metadata.name' <<<"$tok" | grep -qx warden-github || fail "fix.token: Secret warden-github rendered"
lab=$(render --set serviceMonitor.enabled=true --set prometheusRule.enabled=true --set serviceMonitor.labels.release=kps --set prometheusRule.labels.release=kps)
[ "$(yq 'select(.kind == "ServiceMonitor") | .metadata.labels.release' <<<"$lab")" = kps ] || fail "serviceMonitor.labels applied"
[ "$(yq 'select(.kind == "PrometheusRule") | .metadata.labels.release' <<<"$lab")" = kps ] || fail "prometheusRule.labels applied"
grep -q 'warden_alerts_unauthorized_total' <<<"$lab" || fail "prometheusRule: WardenRejectingAlerts"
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

# Journal retention: 90 days by default, 0 keeps everything.
[ "$(env_of "$def" WARDEN_RETENTION_DAYS)" = 90 ] || fail "defaults: WARDEN_RETENTION_DAYS=90"
[ "$(env_of "$(render --set journal.retentionDays=0)" WARDEN_RETENTION_DAYS)" = 0 ] || fail "journal.retentionDays=0 renders 0"
render --set journal.retentionDays=-1 >/dev/null 2>&1 && fail "journal.retentionDays=-1 accepted"

# Webhook: off by default; on, its URL comes from a Secret mounted as a file.
[ -z "$(env_of "$def" WARDEN_WEBHOOK_URL_FILE)" ] || fail "defaults: no webhook"
hook=$(render --set notify.webhook.existingSecret=team-hook --set notify.webhook.format=slack)
hook_mount=$(yq 'select(.kind == "Deployment") | .spec.template.spec.containers[0].volumeMounts[] | select(.name == "webhook") | .mountPath' <<<"$hook")
[ "$(env_of "$hook" WARDEN_WEBHOOK_URL_FILE)" = "$hook_mount/url" ] || fail "webhook: URL file inside its mount"
[ "$(env_of "$hook" WARDEN_WEBHOOK_FORMAT)" = slack ] || fail "webhook: format slack"
[ "$(yq 'select(.kind == "Deployment") | .spec.template.spec.volumes[] | select(.name == "webhook") | .secret.secretName' <<<"$hook")" = team-hook ] || fail "webhook: Secret team-hook mounted"
render --set notify.webhook.existingSecret=x --set notify.webhook.format=teams >/dev/null 2>&1 && fail "webhook format teams accepted"

# Backup: off by default; on, a CronJob copies the journal into its own PVC, on Warden's node.
[ -z "$(yq 'select(.kind == "CronJob") | .metadata.name' <<<"$def")" ] || fail "defaults: no backup CronJob"
bk=$(render -f $tests/values-backup.yaml)
bjob='select(.kind == "CronJob") | .spec.jobTemplate.spec.template.spec'
[ "$(yq "$bjob | .containers[0].args | join(\" \")" <<<"$bk")" = "-db /data/warden.db -snapshot-dir /backup -keep 14" ] || fail "backup: args"
[ "$(yq "$bjob | .volumes[] | select(.name == \"data\") | .persistentVolumeClaim.claimName" <<<"$bk")" = warden-journal ] || fail "backup: reads persistence.existingClaim"
[ "$(yq "$bjob | .volumes[] | select(.name == \"backup\") | .persistentVolumeClaim.claimName" <<<"$bk")" = warden-copies ] || fail "backup: writes backup.existingClaim"
[ "$(yq "$bjob | .affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[0].labelSelector.matchLabels.\"app.kubernetes.io/name\"" <<<"$bk")" = warden ] || fail "backup: affinity to the Warden pod"
[ "$(yq "$bjob | .affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution[0].topologyKey" <<<"$bk")" = kubernetes.io/hostname ] || fail "backup: same node as Warden"
[ "$(yq "$bjob | .automountServiceAccountToken" <<<"$bk")" = false ] || fail "backup: no service account token"
[ "$(yq 'select(.kind == "CronJob") | .spec.jobTemplate.spec.template.metadata.labels."app.kubernetes.io/name"' <<<"$bk")" = warden-backup ] || fail "backup: pod not selected by the Service"
err=$(render --set backup.enabled=true 2>&1 >/dev/null) && fail "guard: backup without existingClaim rendered"
grep -q 'backup.existingClaim' <<<"$err" || fail "guard message (backup): $err"
render --set backup.enabled=true --set backup.existingClaim=x --set backup.keep=0 >/dev/null 2>&1 && fail "backup.keep=0 accepted"

if [ "$fails" -gt 0 ]; then echo "$fails check(s) failed"; exit 1; fi
echo "chart: all checks passed"
