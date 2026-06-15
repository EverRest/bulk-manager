{{- define "mbm.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "mbm.fullname" -}}
{{- printf "%s-%s" .Release.Name (include "mbm.name" .) | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "mbm.labels" -}}
app.kubernetes.io/name: {{ include "mbm.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}
