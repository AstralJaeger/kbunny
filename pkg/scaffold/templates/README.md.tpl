# {{ .Name }}

This project was scaffolded by `kbunny`.

## Structure

- `base/`: Base configuration ({{ .Type }}).
- `components/namespace/`: Namespace definition.
- `overlays/`: Environment-specific overlays.

## Labels

Common labels applied:
{{- range .Labels }}
- {{ .Name }} ({{ .Key }}): {{ index $.LabelValues .Name }}
{{- end }}

## Usage

To build an overlay:

```bash
kustomize build overlays/<overlay>
```
