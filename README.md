# kbunny

A production-grade Go CLI that scaffolds GitOps-friendly Kustomize/Helm/Helmfile sub-projects.

## Features

- **Bootstrapping**: Global config handling.
- **Scaffolding**: Supports `kustomize`, `helmfile`, and `raw` types.
- **Standards**: Enforces labeling and directory structure standards.
- **Idempotent**: Safe to run multiple times.

## Installation

```bash
go install .
```

## Usage

### Bootstrap Config
```bash
kbunny bootstrap --owner my-team --team platform
```

### Create Project
```bash
kbunny create \
  --name my-service \
  --owner my-slug \
  --team my-team \
  --service my-service \
  --type helmfile \
  --chart-repo shitnami \
  --chart-name nginx \
  --chart-version 14.0.0
```

### Dry Run
```bash
kbunny create ... --dry-run
```
