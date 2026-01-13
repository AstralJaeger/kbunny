{{- if not .IsOCI }}
repositories:
  - name: {{ .ChartRepoName }}
    url: {{ .ChartRepoURL }}
{{- end }}

releases:
  - name: {{ .Name }}
    namespace: {{ .Namespace }}
    chart: {{ if .IsOCI }}{{ .ChartName }}{{ else }}{{ .ChartRepoName }}/{{ .ChartName }}{{ end }}
    version: {{ .ChartVersion }}
    values:
      - values.yaml
