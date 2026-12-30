{{- define "warden.fullname" -}}
{{- if contains .Chart.Name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{- define "warden.selectorLabels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "warden.labels" -}}
{{ include "warden.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{- end -}}

{{- define "warden.image" -}}
{{- if .Values.image.digest -}}
{{ .Values.image.repository }}@{{ .Values.image.digest }}
{{- else -}}
{{ .Values.image.repository }}:{{ .Values.image.tag | default .Chart.AppVersion }}
{{- end -}}
{{- end -}}

{{/* GOMEMLIMIT: 85% of the memory limit, in MiB (Mi or Gi limits). */}}
{{- define "warden.gomemlimit" -}}
{{- $l := toString .Values.resources.limits.memory -}}
{{- $mi := 0 -}}
{{- if not (regexMatch "^[0-9]+(Mi|Gi)$" $l) -}}
{{- fail (printf "resources.limits.memory must be a whole number of Mi or Gi (for GOMEMLIMIT), e.g. 1536Mi, not %q" $l) -}}
{{- end -}}
{{- if hasSuffix "Gi" $l -}}{{- $mi = mul (trimSuffix "Gi" $l | int) 1024 -}}
{{- else if hasSuffix "Mi" $l -}}{{- $mi = trimSuffix "Mi" $l | int -}}
{{- else -}}{{- fail "resources.limits.memory must be in Mi or Gi (for GOMEMLIMIT)" -}}
{{- end -}}
{{- div (mul $mi 85) 100 -}}MiB
{{- end -}}

{{- define "warden.githubSecret" -}}
{{- .Values.fix.existingSecret | default (printf "%s-github" (include "warden.fullname" .)) -}}
{{- end -}}

{{/* The Secret holding the API token (key "token"). */}}
{{- define "warden.apiSecret" -}}
{{- (.Values.api | default dict).existingSecret | default (printf "%s-api" (include "warden.fullname" .)) -}}
{{- end -}}

{{/* Warden's own alerts, shared by the PrometheusRule and the VMRule. */}}
{{- define "warden.alertRules" -}}
- alert: WardenDown
  expr: absent(up{namespace="{{ .Release.Namespace }}", service="{{ include "warden.fullname" . }}"} == 1)
  for: 10m
  labels:
    severity: warning
  annotations:
    summary: "Warden is down: alerts are not being investigated"
    description: "No healthy Warden /metrics target for 10m. Alerts still reach their receivers, without evidence bundles. Check the Warden pod in namespace {{ .Release.Namespace }}."
- alert: WardenNotifyFailing
  expr: increase(warden_journal_events_total{kind="notify.error"}[1h]) > 2
  labels:
    severity: warning
  annotations:
    summary: "Warden can't push investigation digests"
    description: "Bundles are still journaled (/console). Check the ntfy server in notify.ntfy.url."
- alert: WardenRejectingAlerts
  expr: increase(warden_alerts_unauthorized_total[15m]) > 0
  labels:
    severity: warning
  annotations:
    summary: "Warden is refusing alerts: missing or wrong API token"
    description: "Those alerts are not investigated. Alertmanager's receiver must send the token in Secret {{ include "warden.apiSecret" . }} (key token). If it already does, something else is posting to /alerts."
- alert: WardenSkippingAlerts
  expr: increase(warden_journal_events_total{kind="alert.skipped"}[1h]) > 5
  labels:
    severity: warning
  annotations:
    summary: "Warden is skipping alerts (daily cap, full queue or disabled)"
    description: "An alert storm or a stuck investigation. Skips are journaled with the reason; raise warden.dailyCap only if the storm is real."
{{- end -}}
