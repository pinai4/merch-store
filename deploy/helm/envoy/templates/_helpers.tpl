{{/* Labels that select the pod. */}}
{{- define "envoy.selectorLabels" -}}
app.kubernetes.io/name: {{ .Release.Name }}
app.kubernetes.io/component: gateway
{{- end }}

{{/* Labels of every resource. */}}
{{- define "envoy.commonLabels" -}}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/part-of: merch-store
{{- end }}
