# {{ .Name }}

This project was scaffolded by `kbunny`.

## Structure

- `base/`: Base configuration ({{ .Type }}).
- `components/namespace/`: Namespace definition.
- `overlays/`: Environment-specific overlays.

## Labels

Common labels applied:
- Owner ({{ index .LabelKeys "owner" }}): {{ .Owner }}
- Team ({{ index .LabelKeys "team" }}): {{ .Team }}
- Service ({{ index .LabelKeys "service" }}): {{ .Service }}
- Tier ({{ index .LabelKeys "service" }}): {{ .Tier }}

## Usage

To build an overlay:

```bash
kustomize build overlays/<overlay>
```
