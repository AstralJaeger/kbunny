# ingress-nginx

This project was scaffolded by `kbunny`.

## Structure

- `base/`: Base configuration (helm).
- `components/namespace/`: Namespace definition.
- `overlays/`: Environment-specific overlays.

## Labels

Common labels applied:
- Owner (organization.fronius.com/owner): sae-cs-dp
- Team (organization.fronius.com/team): cloud-developer-platform
- Service (runtime.fronius.com/service): ingress-nginx
- Tier (runtime.fronius.com/service): 0

## Usage

To build an overlay:

```bash
kustomize build overlays/<overlay>
```
