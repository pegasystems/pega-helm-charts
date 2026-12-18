{{- define "pega.installer.environment.config" -}}
data:
  # Temporary password for administrator@pega.com that is used to install Pega Platform
  ADMIN_PASSWORD: {{ .Values.adminPassword }}
  # Database Type for installation
  DB_TYPE: {{ .Values.global.jdbc.dbType }}
  # JDBC URL of the DB where Pega is installed
  JDBC_URL: {{ .Values.global.jdbc.url }}
  # Class name of the DB's JDBC driver
  JDBC_CLASS: {{ .Values.global.jdbc.driverClass }}
{{- if and .Values.global.jdbc.driverUri (eq (include "usesICDownload" .) "false")}}
  # URI that the JDBC driver can be downloaded from
  JDBC_DRIVER_URI: {{ .Values.global.jdbc.driverUri }}
{{- end }}
  # Rules schema of the Pega installation
  RULES_SCHEMA: {{ .Values.global.jdbc.rulesSchema }}
  # Data schema of the Pega installation
  DATA_SCHEMA: {{ .Values.global.jdbc.dataSchema }}
{{- if .Values.global.jdbc.customerDataSchema }}
  # CustomerData schema of the Pega installation
  CUSTOMERDATA_SCHEMA: {{ .Values.global.jdbc.customerDataSchema }}
{{- end }}
{{- if .Values.global.jdbc.connectionProperties }}
  # JDBC custom connection properties
  JDBC_CUSTOM_CONNECTION: {{ .Values.global.jdbc.connectionProperties }}
{{- end }}
{{- if .Values.multitenant_system }}
  # Whether this is a Multitenant System ('true' if yes, 'false' if no)
  MT_SYSTEM: {{ .Values.multitenant_system | quote}}
{{- end }}
  # UDF generation will be skipped if this property is set to true
  BYPASS_UDF_GENERATION: {{ .Values.bypassUdfGeneration | quote}}
{{- if .Values.exposeNumOfThreads }}
  # Number of threads for the expose columns operation
  EXPOSE_NUM_OF_THREADS: {{ .Values.exposeNumOfThreads | quote }}
{{- end }}
  # Z/OS SITE-SPECIFIC PROPERTIES FILE
  ZOS_PROPERTIES: {{ .Values.zos.zosProperties }}
{{- if .Values.zos.db2zosUdfWlm }}
  # Specify the workload manager to load UDFs into db2zos
  DB2ZOS_UDF_WLM: {{ .Values.zos.db2zosUdfWlm}}
{{- end }}
{{- if and (ne (include "distributionKitUrl" .) "") (eq (include "usesKitICDownload" .) "false") }}
  # Distribution kit URL
  DISTRIBUTION_KIT_URL: {{ include "distributionKitUrl" . }}
{{- end }}
{{- if .Values.bypassLoadEngineClasses }}
  # Bypass loading engine classes into database during installation
  BYPASS_LOAD_ENGINE_CLASSES: {{ .Values.bypassLoadEngineClasses | quote }}
{{- end }}
{{- if .Values.bypassLoadAssembledClasses }}
  # Bypass loading assembly classes into database during installation
  BYPASS_LOAD_ASSEMBLED_CLASSES: {{ .Values.bypassLoadAssembledClasses | quote }}
{{- end }}
  # Enable ssl verification for jdbc driver download
  ENABLE_CUSTOM_ARTIFACTORY_SSL_VERIFICATION: {{ .Values.global.customArtifactory.enableSSLVerification | quote }}
  # Custom JVM arguments for the installer
  CUSTOM_JVM_ARGS: {{ .Values.customJVMArgs | quote }}
  PEGA_DEPLOY_JVM_OPTS: {{ printf "-Xmx2048m %s" .Values.customJVMArgs | trim | quote }}
{{- if .Values.global.fips140_3Mode }}
  FIPS_140_3_MODE: {{ .Values.global.fips140_3Mode | quote }}
{{- end }}
{{- if .Values.global.highlySecureCryptoModeEnabled }}
  HIGHLY_SECURE_CRYPTO_MODE_ENABLED: "true"
{{- end }}
  DEFAULT_MAX_HEAP_SIZE: {{ include "installerDefaultMaxHeapSize" . }}
{{- if .Values.advancedSettings }}
  ADVANCED_SETTINGS: |-
{{- range .Values.advancedSettings }}
    {{ .name }}={{ .value }}
{{- end }}
{{ end }}
{{- end -}}