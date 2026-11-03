# Kits

A kit is a local YAML file that groups an agent or image with a small amount of sandbox configuration. Current kits are unsigned local files; treat them as executable configuration and inspect them before use.

## Inspect and apply

```sh
lsbx kit inspect ./kit.yaml
lsbx kit ls
lsbx run --kit ./kit.yaml .
```

The available commands and fields depend on the CLI version. The CLI registry and `lsbx --help` are authoritative for an installed build.

## Minimal example

```yaml
apiVersion: lickren.dev/v1alpha1
kind: Kit
metadata:
  name: review
spec:
  agent: shell
  policy:
    profile: deny-all
  mounts:
    - path: /reference
      read_only: true
  workspace:
    seed: https://github.com/example/project.git
```

The kit needs an `agent` or an `image`. Supported policy profiles include `deny-all`, `balanced`, and `sbx-compat`. A workspace seed is cloned into a local cache once; lifecycle hooks are disabled for this path. Use a real repository URL only after reviewing the source and the resulting workspace.

## Current limits

- Kits are local YAML; OCI distribution and signature verification are not implemented.
- A non-empty MCP allowlist is rejected rather than silently ignored.
- Kit configuration does not make preview agents or blocked runtime features production-ready.
- Inspect the rendered configuration and verify mount paths and network policy before running it.
