{{- define "infinityRulesMcp.name" -}}
{{- printf "%s-%s" .Release.Name (default "infinity-rules-mcp" .Values.deployment.name) | trunc 50 | trimSuffix "-" -}}
{{- end -}}

{{- define "infinityRulesMcp.selectorLabels" -}}
app.kubernetes.io/name: infinity-rules-mcp
app.kubernetes.io/instance: {{ .Release.Name | quote }}
{{- end -}}

{{- define "infinityRulesMcp.labels" -}}
{{ include "infinityRulesMcp.selectorLabels" . }}
app.kubernetes.io/component: mcp
app.kubernetes.io/managed-by: {{ .Release.Service | quote }}
{{- end -}}

{{- define "infinityRulesMcp.serviceAccountName" -}}
{{- if .Values.serviceAccount.create -}}
{{- default (include "infinityRulesMcp.name" .) .Values.serviceAccount.name -}}
{{- else -}}
{{- .Values.serviceAccount.name -}}
{{- end -}}
{{- end -}}

{{- define "infinityRulesMcp.minReplicas" -}}
{{- if .Values.autoscaling.enabled }}{{ .Values.autoscaling.minReplicas | int }}{{ else }}{{ .Values.replicas | int }}{{ end -}}
{{- end -}}

{{- define "infinityRulesMcp.hasRegistrySecret" -}}
{{- with .Values.docker.registry }}{{ if or .url .username .password }}true{{ end }}{{ end -}}
{{- end -}}

{{/* Host name of auth.publicUrl, used for the Ingress rule and TLS host. */}}
{{- define "infinityRulesMcp.publicHost" -}}
{{- (urlParse (toString .Values.auth.publicUrl)).hostname | lower -}}
{{- end -}}

{{- define "infinityRulesMcp.env" -}}
{{- $v := .Values -}}
- name: SERVER_PORT
  value: {{ $v.service.targetPort | quote }}
- name: PEGA_SKILLS_PATH
  value: "/opt/infinity-skills"
- name: PEGA_INBOUND_AUTH
  value: "bearer"
- name: PEGA_TOKEN_MODE
  value: "passthrough"
- name: MCP_PUBLIC_URL
  value: {{ trimSuffix "/" (toString $v.auth.publicUrl) | quote }}
- name: PEGA_ALLOWED_HOSTS
  value: {{ join "," $v.allowedHosts | quote }}
{{- with $v.auth.audiences }}
- name: PEGA_TOKEN_AUDIENCES
  value: {{ join "," . | quote }}
{{- end }}
{{- with $v.infinityVersion }}
- name: PEGA_INFINITY_VERSION
  value: {{ . | quote }}
{{- end }}
- name: SERVER_MAX_HTTP_REQUEST_HEADER_SIZE
  value: "16KB"
{{- with $v.proxy }}
{{- if .host }}
- name: HTTP_PROXY_HOST
  value: {{ .host | quote }}
- name: HTTP_PROXY_PORT
  value: {{ .port | int | toString | quote }}
{{- with .noProxy }}
- name: NO_PROXY
  value: {{ join "|" . | quote }}
{{- end }}
{{- with .credentialsSecret }}
{{- if .name }}
- name: HTTP_PROXY_USERNAME
  valueFrom:
    secretKeyRef:
      name: {{ .name | quote }}
      key: {{ .usernameKey | quote }}
- name: HTTP_PROXY_PASSWORD
  valueFrom:
    secretKeyRef:
      name: {{ .name | quote }}
      key: {{ .passwordKey | quote }}
{{- end }}
{{- end }}
{{- end }}
{{- end }}
{{- with $v.trustStore }}
{{- if .secretName }}
{{- $options := printf "-Djavax.net.ssl.trustStore=/opt/mcp/truststore/%s" .key }}
{{- if .passwordKey }}
{{- /* Kubernetes expands $(MCP_TRUSTSTORE_PASSWORD) because it is declared before JDK_JAVA_OPTIONS. */}}
{{- $options = print $options " -Djavax.net.ssl.trustStorePassword=$(MCP_TRUSTSTORE_PASSWORD)" }}
- name: MCP_TRUSTSTORE_PASSWORD
  valueFrom:
    secretKeyRef:
      name: {{ .secretName | quote }}
      key: {{ .passwordKey | quote }}
{{- end }}
- name: JDK_JAVA_OPTIONS
  value: {{ $options | quote }}
{{- end }}
{{- end }}
- name: POD_NAMESPACE
  valueFrom:
    fieldRef:
      fieldPath: metadata.namespace
- name: POD_NAME
  valueFrom:
    fieldRef:
      fieldPath: metadata.name
{{- range $v.extraEnv }}
- name: {{ .name | quote }}
  {{- if hasKey . "valueFrom" }}
  valueFrom:
    {{- toYaml .valueFrom | nindent 4 }}
  {{- else }}
  {{- $value := get . "value" }}
  value: {{ if kindIs "invalid" $value }}""{{ else }}{{ toString $value | quote }}{{ end }}
  {{- end }}
{{- end }}
{{- end -}}

{{/* Fails rendering on unsafe or inconsistent values. Called from the Deployment, which renders only when enabled. */}}
{{- define "infinityRulesMcp.validate" -}}
{{- $v := .Values -}}
{{- $prefix := "infinity-rules-mcp: " -}}
{{- $hostPattern := `[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*` -}}

{{- /* V1 */ -}}
{{- $image := trim (toString $v.docker.image) -}}
{{- if or (not $image) (contains "YOUR_" $image) -}}
{{- fail (print $prefix "docker.image is required, for example registry.example.com/infinity-rules-skills-mcp:<version>") -}}
{{- end -}}
{{- if not (contains "@sha256:" $image) -}}
{{- $lastSegment := last (splitList "/" $image) -}}
{{- if or (not (contains ":" $lastSegment)) (hasSuffix ":latest" $lastSegment) -}}
{{- fail (print $prefix "docker.image must use a release-pinned tag or digest, not latest") -}}
{{- end -}}
{{- end -}}

{{- /* V2 */ -}}
{{- if not (regexMatch `^https://(\[[0-9A-Fa-f:.]+\]|[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?)(:[0-9]{1,5})?/?$` (toString $v.auth.publicUrl)) -}}
{{- fail (print $prefix "auth.publicUrl must be an https URL without a path, for example https://mcp.example.com") -}}
{{- end -}}

{{- /* V3 */ -}}
{{- if or (not $v.allowedHosts) (not (kindIs "slice" $v.allowedHosts)) -}}
{{- fail (print $prefix "allowedHosts must list the Pega host names callers may target") -}}
{{- end -}}
{{- range $v.allowedHosts -}}
{{- if not (regexMatch (printf `^(\*\.)?%s$` $hostPattern) (toString .)) -}}
{{- fail (printf "%sallowedHosts entry %q must be a host name or *.domain, without a scheme, port or path" $prefix (toString .)) -}}
{{- end -}}
{{- end -}}

{{- /* V4 */ -}}
{{- if and $v.auth.audiences (not (kindIs "slice" $v.auth.audiences)) -}}
{{- fail (print $prefix "auth.audiences must be a list") -}}
{{- end -}}
{{- range $v.auth.audiences -}}
{{- if not (kindIs "string" .) -}}
{{- fail (print $prefix "auth.audiences entries must be quoted strings, for example \"12345678901234567890\"") -}}
{{- end -}}
{{- if not (regexMatch `^[^,\s]+$` .) -}}
{{- fail (print $prefix "auth.audiences entries must not be empty or contain commas or whitespace") -}}
{{- end -}}
{{- end -}}

{{- /* V5 */ -}}
{{- if $v.ingress.enabled -}}
{{- $publicHost := include "infinityRulesMcp.publicHost" . -}}
{{- if or (not (regexMatch (printf `^%s$` $hostPattern) $publicHost)) (regexMatch `^[0-9.]+$` $publicHost) -}}
{{- fail (print $prefix "auth.publicUrl must use a DNS name, not an IP address, when ingress is enabled") -}}
{{- end -}}
{{- end -}}

{{- /* V6 */ -}}
{{- with $v.trustStore -}}
{{- if or (and .passwordKey (not .secretName)) (and .secretName (not .key)) -}}
{{- fail (print $prefix "trustStore.passwordKey requires trustStore.secretName, and trustStore.secretName requires trustStore.key") -}}
{{- end -}}
{{- end -}}

{{- /* V7 */ -}}
{{- with $v.proxy -}}
{{- if and .host (or (lt (int .port) 1) (gt (int .port) 65535)) -}}
{{- fail (print $prefix "proxy.port must be between 1 and 65535 when proxy.host is set") -}}
{{- end -}}
{{- if and .credentialsSecret.name (not .host) -}}
{{- fail (print $prefix "proxy.credentialsSecret requires proxy.host") -}}
{{- end -}}
{{- end -}}

{{- /* V8 */ -}}
{{- with $v.docker.registry -}}
{{- if and (or .url .username .password) (not (and .url .username .password)) -}}
{{- fail (print $prefix "docker.registry requires url, username and password together") -}}
{{- end -}}
{{- end -}}

{{- /* V9: names are compared without separators, as Spring relaxed binding treats them. */ -}}
{{- $managed := list "SERVER_PORT" "PEGA_SKILLS_PATH" "PEGA_INBOUND_AUTH" "PEGA_TOKEN_MODE" "MCP_PUBLIC_URL" "PEGA_ALLOWED_HOSTS" "PEGA_TOKEN_AUDIENCES" "PEGA_INFINITY_VERSION" "SERVER_MAX_HTTP_REQUEST_HEADER_SIZE" "HTTP_PROXY_HOST" "HTTP_PROXY_PORT" "HTTP_PROXY_USERNAME" "HTTP_PROXY_PASSWORD" "NO_PROXY" "MCP_TRUSTSTORE_PASSWORD" "JDK_JAVA_OPTIONS" "POD_NAMESPACE" "POD_NAME" "PEGA_BASE_URL" "PEGA_ALLOW_INSECURE_HTTP" "PEGA_HTTP_TRUST_ALL_TLS" "PEGA_TOKEN_ISSUER_TEMPLATE" "SPRING_PROFILES_ACTIVE" "SPRING_APPLICATION_JSON" "JAVA_TOOL_OPTIONS" "_JAVA_OPTIONS" -}}
{{- $managedPrefixes := list "PEGA_RESOURCE_SERVER" "PEGA_EXCHANGE" "PEGA_HTTP_PROXY" "PEGA_VAULT" "MANAGEMENT" "SPRING_CONFIG" -}}
{{- if and $v.extraEnv (not (kindIs "slice" $v.extraEnv)) -}}
{{- fail (print $prefix "extraEnv must be a list of environment variables") -}}
{{- end -}}
{{- range $v.extraEnv -}}
{{- if not (and (kindIs "map" .) .name) -}}
{{- fail (print $prefix "extraEnv entries must have a name") -}}
{{- end -}}
{{- $name := .name -}}
{{- $normalized := regexReplaceAll "[^A-Z0-9]" (upper (toString $name)) "" -}}
{{- range $managed -}}
{{- if eq $normalized (regexReplaceAll "[^A-Z0-9]" . "") -}}
{{- fail (printf "%sextraEnv %s is managed by the chart or not allowed" $prefix $name) -}}
{{- end -}}
{{- end -}}
{{- range $managedPrefixes -}}
{{- if hasPrefix (regexReplaceAll "[^A-Z0-9]" . "") $normalized -}}
{{- fail (printf "%sextraEnv %s is managed by the chart or not allowed" $prefix $name) -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{- /* V10 */ -}}
{{- if and $v.networkPolicy.enabled (or (not $v.networkPolicy.ingressFrom) (not $v.networkPolicy.egressTo)) -}}
{{- fail (print $prefix "networkPolicy.ingressFrom and networkPolicy.egressTo must not be empty when networkPolicy is enabled") -}}
{{- end -}}

{{- /* V11 */ -}}
{{- with $v.autoscaling -}}
{{- if and .enabled (or (lt (int .minReplicas) 1) (lt (int .maxReplicas) (int .minReplicas))) -}}
{{- fail (print $prefix "autoscaling requires 1 <= minReplicas <= maxReplicas") -}}
{{- end -}}
{{- end -}}

{{- /* V12: the Autopilot chart's built-in MCP uses this name. */ -}}
{{- if eq (include "infinityRulesMcp.name" .) "infinity-rules-mcp-service" -}}
{{- fail (print $prefix "the resource name infinity-rules-mcp-service is used by the Autopilot chart; change deployment.name") -}}
{{- end -}}

{{- /* V13 */ -}}
{{- range $key := list "app.kubernetes.io/name" "app.kubernetes.io/instance" -}}
{{- if hasKey $v.podLabels $key -}}
{{- fail (printf "%spodLabels must not set %s" $prefix $key) -}}
{{- end -}}
{{- end -}}
{{- end -}}
