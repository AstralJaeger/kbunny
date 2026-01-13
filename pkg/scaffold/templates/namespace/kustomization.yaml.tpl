---
apiVersion: kustomize.config.k8s.io/v1alpha1
kind: Component

resources:
  - namespace.yaml

labels:
- includeTemplates: true
  pairs:
    {{- range .Labels }}
    {{ .Key }}: "{{ index $.LabelValues .Name }}"
    {{- end }}
    {{- range $k, $v := .ExtraLabels }}
    {{ $k }}: "{{ $v }}"
    {{- end }}
