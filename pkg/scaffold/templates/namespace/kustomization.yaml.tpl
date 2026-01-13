---
apiVersion: kustomize.config.k8s.io/v1alpha1
kind: Component

resources:
  - namespace.yaml

labels:
- includeTemplates: true
  pairs:
    {{ index .LabelKeys "owner" }}: {{ .Owner }}
    {{ index .LabelKeys "team" }}: {{ .Team }}
    {{ index .LabelKeys "service" }}: {{ .Service }}
    {{ index .LabelKeys "tier" }}: "{{ .Tier }}"
