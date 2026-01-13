---
repositories:
  - name: {{ .ChartRepoName }}
    url: {{ .ChartRepoURL }}

releases:
  - name: {{ .Name }}
    namespace: {{ .Namespace }}
    chart: {{ .ChartRepoName }}/{{ .ChartName }}
    version: {{ .ChartVersion }}
    values:
      - values.yaml
