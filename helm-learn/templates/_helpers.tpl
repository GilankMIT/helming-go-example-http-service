{{- define "hello-world-go.name" -}}
{{ .Chart.Name }}
{{- end }}

{{- define "hello-world-go.fullname" -}}
{{ printf "%s-%s" .Release.Name .Chart.Name }}
{{- end }}
