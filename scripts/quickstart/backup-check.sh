#!/usr/bin/env bash
# Backup rehearsal on the quickstart cluster (after `scripts/quickstart.sh up`):
# turn on the chart's backup CronJob, run it once, then open the copy it wrote
# in a fresh pod and check it holds the same events. CI runs it; so can you.
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
CTX=${CTX:-kind-warden-quickstart}
k() { kubectl --context "$CTX" "$@"; }
say() { printf '==> %s\n' "$*"; }

say "a PVC for the copies"
k -n warden apply -f - >/dev/null <<'EOF'
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: warden-copies
spec:
  accessModes: [ReadWriteOnce]
  resources:
    requests:
      storage: 256Mi
EOF

say "backup on (helm upgrade --reuse-values)"
helm --kube-context "$CTX" upgrade warden "$ROOT/charts/warden" -n warden --reuse-values \
  --set backup.enabled=true --set backup.existingClaim=warden-copies --wait --timeout 3m >/dev/null

say "run the backup once"
k -n warden delete job warden-backup-check --ignore-not-found >/dev/null
k -n warden create job warden-backup-check --from=cronjob/warden-backup >/dev/null
k -n warden wait --for=condition=complete job/warden-backup-check --timeout=180s >/dev/null
log=$(k -n warden logs job/warden-backup-check)
echo "$log"
copy=$(sed -n 's/.* to=\([^ ]*\) .*/\1/p' <<<"$log")
events=$(sed -n 's/.* events=\([0-9]*\).*/\1/p' <<<"$log")
[ -n "$copy" ] && [ "${events:-0}" -gt 0 ] || { echo "backup wrote no copy, or an empty one"; exit 1; }

say "restore check: open $copy in a fresh pod"
image=$(k -n warden get deploy warden -o jsonpath='{.spec.template.spec.containers[0].image}')
k -n warden delete pod warden-restore-check --ignore-not-found >/dev/null
k -n warden apply -f - >/dev/null <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: warden-restore-check
spec:
  restartPolicy: Never
  automountServiceAccountToken: false
  securityContext:
    runAsNonRoot: true
    runAsUser: 65532
    runAsGroup: 65532
    seccompProfile: {type: RuntimeDefault}
  containers:
    - name: check
      image: $image
      imagePullPolicy: IfNotPresent
      # A second checked copy of the first: it must open, pass the integrity check and count the same events.
      args: ["-db", "$copy", "-snapshot", "/tmp/restored.db"]
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities: {drop: [ALL]}
      volumeMounts:
        - {name: backup, mountPath: /backup}
        - {name: tmp, mountPath: /tmp}
  volumes:
    - name: backup
      persistentVolumeClaim: {claimName: warden-copies}
    - name: tmp
      emptyDir: {}
EOF
k -n warden wait --for=jsonpath='{.status.phase}'=Succeeded pod/warden-restore-check --timeout=120s >/dev/null
restored=$(k -n warden logs warden-restore-check)
echo "$restored"
got=$(sed -n 's/.* events=\([0-9]*\).*/\1/p' <<<"$restored")
[ "$got" = "$events" ] || { echo "restored copy has $got events, backup reported $events"; exit 1; }
k -n warden delete pod warden-restore-check >/dev/null
say "backup and restore check passed: $events events"
