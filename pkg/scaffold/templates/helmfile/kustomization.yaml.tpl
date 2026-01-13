---
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

resources:
- ./manifests/rendered.manifests.yaml

labels:
- includeTemplates: true
  pairs:
    {{- range .Labels }}
    {{ .Key }}: "{{ index $.LabelValues .Name }}"
    {{- end }}
    {{- range $k, $v := .ExtraLabels }}
    {{ $k }}: "{{ $v }}"
    {{- end }}
