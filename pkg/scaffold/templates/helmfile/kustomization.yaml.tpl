apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

# Note: This Kustomize file accompanies the Helmfile.
# It applies labels to any resources generated or allows for additional patching.

commonLabels:
  {{ index .LabelKeys "owner" }}: {{ .Owner }}
  {{ index .LabelKeys "team" }}: {{ .Team }}
  {{ index .LabelKeys "service" }}: {{ .Service }}
  {{ index .LabelKeys "tier" }}: "{{ .Tier }}"
