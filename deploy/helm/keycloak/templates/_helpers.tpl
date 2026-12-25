{{/* Labels that select the pod. */}}
{{- define "keycloak.selectorLabels" -}}
app.kubernetes.io/name: {{ .Release.Name }}
app.kubernetes.io/component: identity-provider
{{- end }}

{{/* Labels of every resource. */}}
{{- define "keycloak.commonLabels" -}}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/part-of: merch-store
{{- end }}
