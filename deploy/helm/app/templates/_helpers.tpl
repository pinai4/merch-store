{{/* Labels that select the pods of the component, without those of its seed. */}}
{{- define "app.selectorLabels" -}}
app.kubernetes.io/name: {{ .Release.Name }}
app.kubernetes.io/component: app
{{- end }}

{{/* Labels of every resource, without the component. */}}
{{- define "app.commonLabels" -}}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/part-of: merch-store
{{- end }}

{{/* The images set a numeric non-root user, which runAsNonRoot checks. */}}
{{- define "app.podSecurityContext" -}}
runAsNonRoot: true
seccompProfile:
  type: RuntimeDefault
{{- end }}

{{- define "app.containerSecurityContext" -}}
allowPrivilegeEscalation: false
readOnlyRootFilesystem: true
capabilities:
  drop: [ALL]
{{- end }}

{{/* The Secrets as items of envFrom; empty without any. */}}
{{- define "app.secretRefs" -}}
{{- range $i, $name := .Values.secrets }}
{{- if $i }}{{ "\n" }}{{ end -}}
- secretRef:
    name: {{ $name }}
{{- end }}
{{- end }}

{{/* What a probe calls. */}}
{{- define "app.probeHandler" -}}
{{- if eq .Values.probe.type "grpc" -}}
grpc:
  port: {{ .Values.port }}
{{- else -}}
httpGet:
  path: {{ .Values.probe.path }}
  port: {{ .Values.port }}
{{- end }}
{{- end }}
