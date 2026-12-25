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

{{/* Non-secret environment for one workload: shared env, derived Dex/Redis
settings and optional per-component overrides. Secrets stay in existingSecret. */}}
{{- define "terrakube.baseEnv" -}}
{{- $root := .root -}}
{{- $env := deepCopy ($root.Values.env | default dict) -}}
{{- $_ := set $env "TERRAKUBE_AUTO_MIGRATE" "false" -}}
{{- if $root.Values.dex.enabled -}}
{{- $_ := set $env "TERRAKUBE_DEX_ENABLED" "true" -}}
{{- $_ := set $env "TERRAKUBE_DEX_ISSUER_URL" (required "dex.issuerURL is required when dex.enabled" $root.Values.dex.issuerURL) -}}
{{- $_ := set $env "TERRAKUBE_DEX_CLIENT_ID" $root.Values.dex.clientID -}}
{{- $_ := set $env "TERRAKUBE_DEX_AUDIENCE_VALIDATION" ($root.Values.dex.audienceValidation | toString) -}}
{{- end -}}
{{- if $root.Values.redis.enabled -}}
{{- $_ := set $env "TERRAKUBE_REDIS_URL" (printf "redis://%s-redis:6379/0" (include "terrakube.fullname" $root)) -}}
{{- end -}}
{{- if .component -}}
{{- $componentValues := index $root.Values .component | default dict -}}
{{- $overrides := $componentValues.env | default dict -}}
{{- $env = mergeOverwrite $env (deepCopy $overrides) -}}
{{- end -}}
{{- range $name, $value := $env }}
- name: {{ $name }}
  value: {{ $value | quote }}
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
    {{- include "terrakube.baseEnv" (dict "root" .) | nindent 4 }}
{{- end -}}
