# Kits

A kit is a local YAML file or Docker v2 directory containing `spec.yaml` (or `spec.yml`) that groups an agent or image with sandbox configuration. Current kits are unsigned local files; treat them as executable configuration and inspect them before use.

## Inspect and apply

```sh
bourn kit inspect ./kit.yaml
bourn kit ls
bourn run --kit ./kit.yaml .
```

The available commands and fields depend on the CLI version. The CLI registry and `bourn --help` are authoritative for an installed build.

## Minimal example

```yaml
apiVersion: gyrel.dev/v1alpha1
kind: Kit
metadata:
  name: review
spec:
  agent: shell
  policy_profile: deny-all
  mounts:
    - path: /reference
      read_only: true
  workspace:
    seed: https://github.com/example/project.git
```

The kit needs an `agent` or an `image`. The parser accepts `policy_profile` values `deny-all`, `balanced`, and `sbx-compat` (the alias for `allow-all`). Omit the field to inherit the daemon default, which is `allow-all` unless configured otherwise. A workspace seed is cloned into a local cache once; lifecycle hooks are disabled for this path. Use a real repository URL only after reviewing the source and the resulting workspace.

Kits declare `apiVersion: gyrel.dev/v1alpha1`. A kit that still declares the old `rheic.dev/v1alpha1` loads with a deprecation warning; update the field before the old group is removed.

## Current limits

- The parser accepts a strict subset of Docker Kits v2 `spec.yaml` sandboxes and nested OAuth fields. Only the built-in `openai` OAuth declaration is currently runnable: it uses the daemon's fixed `api.openai.com` route. Generic OAuth declarations are rejected by the daemon at create time until host TLS interception, per-service routing, guest credential-file setup and lifecycle cleanup are implemented.
- The built-in `bourn run codex` path checks a stored API key first and otherwise uses host-side OpenAI OAuth. Docker kit schema acceptance does not imply Docker runtime parity; remote kits, mixins and signature verification are not implemented.
- Kits are local YAML; OCI distribution and signature verification are not implemented.
- A non-empty MCP allowlist is rejected rather than silently ignored.
- Kit configuration does not make preview agents or blocked runtime features suitable for production.
- Inspect the rendered configuration and verify mount paths and network policy before running it.
