apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

commonLabels:
  {{ index .LabelKeys "owner" }}: {{ .Owner }}
  {{ index .LabelKeys "team" }}: {{ .Team }}
  {{ index .LabelKeys "service" }}: {{ .Service }}
  {{ index .LabelKeys "tier" }}: "{{ .Tier }}"
{{- range $key, $value := .ExtraLabels }}
  {{ $key }}: {{ $value }}
{{- end }}

resources: []
