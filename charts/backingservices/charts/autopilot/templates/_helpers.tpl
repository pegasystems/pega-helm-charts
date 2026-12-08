{{- /*
imagePullSecret
backingservicesRegistrySecret
deploymentName
tlssecretsnippet
backingservices.gke.backendConfig
podAffinity
tolerations
are copied from backingservices/templates/_supplemental.tpl because helm lint requires
charts to render standalone. See: https://github.com/helm/helm/issues/11260 for more details.
*/}}

{{- define "imagePullSecret" }}
{{- printf "{\"auths\": {\"%s\": {\"auth\": \"%s\"}}}" .Values.docker.registry.url (printf "%s:%s" .Values.docker.registry.username .Values.docker.registry.password | b64enc) | b64enc }}
{{- end }}

{{- define "backingservicesRegistrySecret" }}
{{- $depName := printf "%s" (include "deploymentName" (dict "root" .root "defaultname" .defaultname )) -}}
{{- $depName -}}-registry-secret
{{- end }}

{{- define "deploymentName" }}{{ $deploymentNamePrefix := .defaultname }}{{ if (.root.deployment) }}{{ if (.root.deployment.name) }}{{ $deploymentNamePrefix = .root.deployment.name }}{{ end }}{{ end }}{{ if (.root.name) }}{{ $deploymentNamePrefix = .root.name }}{{ end }}{{ $deploymentNamePrefix }}{{- end }}

{{- define "tlssecretsnippet" -}}
tls:
- hosts:
  - {{ include "domainName" (dict "node" .node) }}
  secretName: {{ .node.ingress.tls.secretName }}
{{- end -}}

{{- define "domainName" }}
  {{- if .node.ingress -}}
  {{- if .node.ingress.domain -}}
    {{ .node.ingress.domain }}
  {{- end -}}
  {{- else if .node.service.domain -}}
    {{ .node.service.domain }}
  {{- end -}}
{{- end }}

{{- define "podAffinity" }}
{{- if .affinity }}
affinity:
{{- toYaml .affinity | nindent 2 }}
{{- end }}
{{ end }}

{{- define "tolerations" }}
{{- if .tolerations }}
tolerations:
{{- toYaml .tolerations | nindent 2 }}
{{- end }}
{{ end }}

{{/*
Validates and returns the OAuth public key URL when auth is enabled.
Fails render if authEnabled is true but oauthPublicKeyURL is not set.
*/}}
{{- define "autopilot.oauthPublicKeyUrl" -}}
{{- if .Values.authEnabled }}
    {{- if .Values.oauthPublicKeyURL }}
    {{- .Values.oauthPublicKeyURL | quote }}
    {{- else }}
    {{- fail "A valid entry is required for oauthPublicKeyURL when authEnabled is true. Set oauthPublicKeyURL to the IdP public key endpoint so the Autopilot service can validate incoming tokens from Pega Infinity." | quote }}
    {{- end }}
{{- end }}
{{- end }}

{{/*
Autopilot secret name - uses pre-existing secret or auto-generated one
*/}}
{{- define "autopilot.credentialsSecretName" -}}
{{- if .Values.providerCredentialsSecret -}}
{{- .Values.providerCredentialsSecret -}}
{{- else -}}
{{- $depName := include "deploymentName" (dict "root" .Values "defaultname" "autopilot") -}}
{{- printf "%s-provider-credentials" $depName -}}
{{- end -}}
{{- end -}}

{{/*
Check if any inline credentials are provided
*/}}
{{- define "autopilot.hasInlineCredentials" -}}
{{- if or .Values.azure.endpoint .Values.azure.apiKey .Values.aws.accessKeyId .Values.vertex.credentials -}}
true
{{- else if .Values.customOpenAI.providers -}}
{{- range .Values.customOpenAI.providers -}}
{{- if .apiKey -}}
true
{{- end -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{/*
Check if any models config is provided (inline, existing configmap, or use default bundled file)
*/}}
{{- define "autopilot.hasCustomModels" -}}
{{- if and .Values.customModels (or .Values.customModels.existingConfigMap .Values.customModels.inline) -}}
true
{{- else if .Values.deployModelsConfigMap -}}
true
{{- end -}}
{{- end -}}

{{/*
Check if we need to create a ConfigMap (inline or default file, but NOT existing configmap)
*/}}
{{- define "autopilot.hasModelsConfig" -}}
{{- if and .Values.customModels .Values.customModels.inline -}}
true
{{- else if .Values.deployModelsConfigMap -}}
true
{{- end -}}
{{- end -}}

{{/*
Resolve the models ConfigMap name
*/}}
{{- define "autopilot.modelsConfigMapName" -}}
{{- if and .Values.customModels .Values.customModels.existingConfigMap -}}
{{- .Values.customModels.existingConfigMap -}}
{{- else -}}
{{- $depName := include "deploymentName" (dict "root" .Values "defaultname" "autopilot") -}}
{{- printf "%s-models" $depName -}}
{{- end -}}
{{- end -}}

{{/*
Check if any custom OpenAI providers are configured.
Returns "true" when the providers list is non-empty.
*/}}
{{- define "autopilot.hasCustomOpenAI" -}}
{{- if .Values.customOpenAI.providers -}}
true
{{- end -}}
{{- end -}}

{{/*
Resolve the Secret name that holds custom OpenAI API keys.
Uses customOpenAI.existingSecret when set; otherwise falls back to the
shared provider-credentials Secret (same Secret as Azure/AWS/Vertex keys).
*/}}
{{- define "autopilot.customOpenAISecretName" -}}
{{- if .Values.customOpenAI.existingSecret -}}
{{- .Values.customOpenAI.existingSecret -}}
{{- else -}}
{{- include "autopilot.credentialsSecretName" . -}}
{{- end -}}
{{- end -}}

{{/*
Convert a custom OpenAI creator alias to the upper-snake-case env var suffix.
e.g.  "openrouter"    → "OPENROUTER"
      "my-llm-server" → "MY_LLM_SERVER"
      "together.ai"   → "TOGETHER_AI"
Usage: {{ include "autopilot.creatorEnvSuffix" "openrouter" }}
*/}}
{{- define "autopilot.creatorEnvSuffix" -}}
{{- . | upper | replace "-" "_" | replace "." "_" -}}
{{- end -}}

{{/* Convert auth-profile names into stable environment variable suffixes. */}}
{{- define "autopilot.authProfileEnvSuffix" -}}
{{- . | upper | replace "-" "_" | replace "." "_" | replace " " "_" -}}
{{- end -}}

{{- define "autopilot.authSecretName" -}}
{{- if .Values.customOpenAI.authExistingSecret -}}
{{- .Values.customOpenAI.authExistingSecret -}}
{{- else -}}
{{- $depName := include "deploymentName" (dict "root" .Values "defaultname" "autopilot") -}}
{{- printf "%s-outbound-auth" $depName -}}
{{- end -}}
{{- end -}}

{{- define "autopilot.authSecretKey" -}}
{{- $suffix := include "autopilot.authProfileEnvSuffix" .profileName -}}
{{- if eq .field "clientSecret" -}}{{- printf "%s" (.profile.clientSecretKey | default (printf "CUSTOM_OPENAI_AUTH_%s_CLIENT_SECRET" $suffix)) -}}
{{- else if eq .field "privateKey" -}}{{- printf "%s" (.profile.privateKeyKey | default (printf "CUSTOM_OPENAI_AUTH_%s_PRIVATE_KEY" $suffix)) -}}
{{- else if eq .field "token" -}}{{- printf "%s" (.profile.tokenKey | default (printf "CUSTOM_OPENAI_AUTH_%s_TOKEN" $suffix)) -}}
{{- else if eq .field "apiKey" -}}{{- printf "%s" (.profile.apiKeyKey | default (printf "CUSTOM_OPENAI_AUTH_%s_API_KEY" $suffix)) -}}
{{- else if eq .field "username" -}}{{- printf "%s" (.profile.usernameKey | default (printf "CUSTOM_OPENAI_AUTH_%s_USERNAME" $suffix)) -}}
{{- else if eq .field "password" -}}{{- printf "%s" (.profile.passwordKey | default (printf "CUSTOM_OPENAI_AUTH_%s_PASSWORD" $suffix)) -}}
{{- end -}}
{{- end -}}

{{/* Build the non-secret JSON profile map consumed by the service. */}}
{{- define "autopilot.authProfilesJson" -}}
{{- $profiles := dict -}}
{{- range $name, $profile := .Values.customOpenAI.authProfiles -}}
  {{- $config := dict "type" $profile.type -}}
  {{- if eq $profile.type "oauth2" }}{{ $_ := set $config "type" "oauth2_client_credentials" }}{{ end -}}
  {{- if eq $profile.type "api_key" }}{{ $_ := set $config "type" "api_key" }}{{ end -}}
  {{- if eq $profile.type "static_api_key" }}{{ $_ := set $config "type" "static_api_key" }}{{ end -}}
  {{- if eq $profile.type "static_bearer" }}{{ $_ := set $config "type" "static_bearer" }}{{ end -}}
  {{- with $profile.tokenUrl }}{{ $_ := set $config "token_url" . }}{{ end -}}
  {{- with $profile.clientId }}{{ $_ := set $config "client_id" . }}{{ end -}}
  {{- with $profile.clientAuth }}{{ $_ := set $config "client_auth" . }}{{ end -}}
  {{- if not $profile.clientAuth }}{{ $_ := set $config "client_auth" "none" }}{{ end -}}
  {{- with $profile.grantType }}{{ $_ := set $config "grant_type" . }}{{ end -}}
  {{- with $profile.scopes }}{{ $_ := set $config "scopes" . }}{{ end -}}
  {{- with $profile.audience }}{{ $_ := set $config "audience" . }}{{ end -}}
  {{- with $profile.refreshBufferSeconds }}{{ $_ := set $config "refresh_buffer_seconds" . }}{{ end -}}
  {{- with $profile.privateKeyAlgorithm }}{{ $_ := set $config "private_key_algorithm" . }}{{ end -}}
  {{- if or (hasKey $profile "clientSecretKey") $profile.clientSecret (has $profile.clientAuth (list "client_secret_basic" "client_secret_post")) }}{{ $_ := set $config "client_secret_env" (printf "CUSTOM_OPENAI_AUTH_%s_CLIENT_SECRET" (include "autopilot.authProfileEnvSuffix" $name)) }}{{ end -}}
  {{- if or (hasKey $profile "privateKeyKey") $profile.privateKey (eq $profile.clientAuth "private_key_jwt") }}{{ $_ := set $config "private_key_env" (printf "CUSTOM_OPENAI_AUTH_%s_PRIVATE_KEY" (include "autopilot.authProfileEnvSuffix" $name)) }}{{ end -}}
  {{- if or (hasKey $profile "usernameKey") $profile.username }}{{ $_ := set $config "username_env" (printf "CUSTOM_OPENAI_AUTH_%s_USERNAME" (include "autopilot.authProfileEnvSuffix" $name)) }}{{ end -}}
  {{- if or (hasKey $profile "passwordKey") $profile.password }}{{ $_ := set $config "password_env" (printf "CUSTOM_OPENAI_AUTH_%s_PASSWORD" (include "autopilot.authProfileEnvSuffix" $name)) }}{{ end -}}
  {{- if or (hasKey $profile "tokenKey") $profile.token (eq $profile.type "static_bearer") }}{{ $_ := set $config "token_env" (printf "CUSTOM_OPENAI_AUTH_%s_TOKEN" (include "autopilot.authProfileEnvSuffix" $name)) }}{{ end -}}
  {{- if or (hasKey $profile "apiKeyKey") $profile.apiKey (has $profile.type (list "api_key" "static_api_key")) }}{{ $_ := set $config "api_key_env" (printf "CUSTOM_OPENAI_AUTH_%s_API_KEY" (include "autopilot.authProfileEnvSuffix" $name)) }}{{ end -}}
  {{- if $profile.header }}{{ $_ := set $config "header" $profile.header }}{{ end -}}
  {{- if $profile.tokenExchange }}
    {{- $_ := set $config "grant_type" "urn:ietf:params:oauth:grant-type:token-exchange" -}}
    {{- $_ := set $config "subject_token_type" ($profile.tokenExchange.subjectTokenType | default "urn:ietf:params:oauth:token-type:jwt") -}}
    {{- $_ := set $config "requested_token_type" ($profile.tokenExchange.requestedTokenType | default "urn:ietf:params:oauth:token-type:access_token") -}}
    {{- with $profile.tokenExchange.subjectTokenEnv }}{{ $_ := set $config "subject_token_env" . }}{{ end -}}
    {{- with $profile.tokenExchange.subjectTokenFile }}{{ $_ := set $config "subject_token_file" . }}{{ end -}}
  {{- end -}}
  {{- $_ := set $profiles $name $config -}}
{{- end -}}
{{- toJson $profiles -}}
{{- end -}}
