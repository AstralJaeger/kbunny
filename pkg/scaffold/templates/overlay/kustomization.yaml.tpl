---
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

namespace: {{ .Namespace }}

resources:
  - ../../base

components:
  - ../../components/namespace

# Add patches here
# patches:
#   - path: patch.yaml
