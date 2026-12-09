{{- define  "pega.deployment.replicas" -}}
{{- $hpaEnabled := false }}
{{- if .node.hpa }}{{- if .node.hpa.enabled }}{{- $hpaEnabled = true }}{{- end }}{{- end }}
{{- if not $hpaEnabled }}
# Replicas specify the number of copies for {{ .node.name }} when HPA is not in use
replicas: {{ .node.replicas }}
{{- end }}
{{- end }}