{{- define "vectorStore.name" -}}
{{- printf "%s-%s" .Release.Name .Values.deployment.name | trunc 50 | trimSuffix "-" -}}
{{- end -}}

{{- define "vectorStore.providerSecret" -}}
{{- default (printf "%s-provider" (include "vectorStore.name" .)) .Values.providerCredentialsSecret -}}
{{- end -}}

{{- define "vectorStore.labels" -}}
app.kubernetes.io/name: {{ .Values.deployment.name | quote }}
app.kubernetes.io/instance: {{ .Release.Name | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service | quote }}
{{- end -}}
