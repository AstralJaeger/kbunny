---
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

resources:
- ./manifests/rendered.manifests.yaml

labels:
- includeTemplates: true
  pairs:
    {{ index .LabelKeys "owner" }}: {{ .Owner }}
    {{ index .LabelKeys "team" }}: {{ .Team }}
    {{ index .LabelKeys "service" }}: {{ .Service }}
    {{ index .LabelKeys "tier" }}: "{{ .Tier }}"
