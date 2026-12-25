{{- define "terrakube.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "terrakube.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- $name := default .Chart.Name .Values.nameOverride -}}
{{- if contains $name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{- define "terrakube.labels" -}}
app.kubernetes.io/name: {{ include "terrakube.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{- end -}}

{{- define "terrakube.selectorLabels" -}}
app.kubernetes.io/name: {{ include "terrakube.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "terrakube.image" -}}
{{- $image := index .root.Values.image .service -}}
{{- printf "%s:%s" $image.repository (default .root.Chart.AppVersion $image.tag) -}}
{{- end -}}

{{- define "terrakube.s3Endpoint" -}}
{{- if .Values.minio.enabled -}}
http://{{ include "terrakube.fullname" . }}-minio:9000
{{- else -}}
{{- required "storage.s3.endpoint is required when minio.enabled is false" .Values.storage.s3.endpoint -}}
{{- end -}}
{{- end -}}

{{- define "terrakube.secretName" -}}
{{- required "existingSecret is required; the chart never creates application secrets" .Values.existingSecret -}}
{{- end -}}

{{/* Non-secret environment every service shares. */}}
{{- define "terrakube.baseEnv" -}}
- name: TERRAKUBE_ENV
  value: {{ .Values.env.TERRAKUBE_ENV | quote }}
- name: TERRAKUBE_LOG_LEVEL
  value: {{ .Values.env.TERRAKUBE_LOG_LEVEL | quote }}
- name: TERRAKUBE_PUBLIC_URL
  value: {{ .Values.env.TERRAKUBE_PUBLIC_URL | quote }}
- name: TERRAKUBE_HOSTNAME
  value: {{ .Values.env.TERRAKUBE_HOSTNAME | quote }}
- name: TERRAKUBE_IMPORTER_ALLOWED_URL
  value: {{ .Values.env.TERRAKUBE_IMPORTER_ALLOWED_URL | quote }}
- name: TERRAKUBE_CORS_ORIGINS
  value: {{ .Values.env.TERRAKUBE_CORS_ORIGINS | quote }}
- name: TERRAKUBE_OTLP_ENDPOINT
  value: {{ .Values.env.TERRAKUBE_OTLP_ENDPOINT | quote }}
- name: TERRAKUBE_TERRAFORM_LOGIN_ENABLED
  value: {{ .Values.env.TERRAKUBE_TERRAFORM_LOGIN_ENABLED | quote }}
- name: TERRAKUBE_AUTO_MIGRATE
  value: "false"
{{- if .Values.dex.enabled }}
- name: TERRAKUBE_DEX_ENABLED
  value: "true"
- name: TERRAKUBE_DEX_ISSUER_URL
  value: {{ required "dex.issuerURL is required when dex.enabled" .Values.dex.issuerURL | quote }}
- name: TERRAKUBE_DEX_CLIENT_ID
  value: {{ .Values.dex.clientID | quote }}
- name: TERRAKUBE_DEX_AUDIENCE_VALIDATION
  value: {{ .Values.dex.audienceValidation | quote }}
{{- end }}
{{- if .Values.redis.enabled }}
- name: TERRAKUBE_REDIS_URL
  value: redis://{{ include "terrakube.fullname" . }}-redis:6379/0
{{- end }}
{{- end -}}

{{/* Storage environment; local mode also needs the shared volume mount. */}}
{{- define "terrakube.storageEnv" -}}
- name: TERRAKUBE_STORAGE_TYPE
  value: {{ .Values.storage.type | quote }}
{{- if eq .Values.storage.type "s3" }}
- name: TERRAKUBE_STORAGE_S3_BUCKET
  value: {{ .Values.minio.bucket | quote }}
- name: TERRAKUBE_STORAGE_S3_ENDPOINT
  value: {{ include "terrakube.s3Endpoint" . | quote }}
- name: TERRAKUBE_STORAGE_S3_REGION
  value: {{ .Values.storage.s3.region | quote }}
- name: TERRAKUBE_STORAGE_S3_USE_PATH_STYLE
  value: {{ .Values.storage.s3.usePathStyle | quote }}
{{- else }}
- name: TERRAKUBE_STORAGE_LOCAL_PATH
  value: /data
{{- end }}
{{- end -}}

{{/* Wait for a bundled PostgreSQL before a one-shot Job or workload starts. */}}
{{- define "terrakube.waitForPostgres" -}}
- name: wait-for-postgres
  image: {{ .Values.postgres.image }}
  command:
    - sh
    - -c
    - until pg_isready -h {{ include "terrakube.fullname" . }}-postgres -p 5432 -U {{ .Values.postgres.user }}; do sleep 2; done
{{- end -}}

{{/* Every workload waits for Postgres, then runs the idempotent migrator before
starting. The migrator takes an advisory lock, so concurrent pods are safe. */}}
{{- define "terrakube.initContainers" -}}
{{- if .Values.postgres.enabled }}
{{- include "terrakube.waitForPostgres" . }}
{{- end }}
- name: migrate
  image: {{ include "terrakube.image" (dict "root" . "service" "migrate") }}
  imagePullPolicy: {{ .Values.image.pullPolicy }}
  envFrom:
    - secretRef:
        name: {{ include "terrakube.secretName" . }}
  env:
    {{- include "terrakube.baseEnv" . | nindent 4 }}
{{- end -}}
