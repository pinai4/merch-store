{{/* Labels that select the pod. */}}
{{- define "postgres.selectorLabels" -}}
app.kubernetes.io/name: {{ .Release.Name }}
app.kubernetes.io/component: database
{{- end }}

{{/* Labels of every resource. */}}
{{- define "postgres.commonLabels" -}}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/part-of: merch-store
{{- end }}
