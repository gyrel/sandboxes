# Credentials and sign-in

Lickren has separate flows for Docker account authorization, registry credentials, and agent service secrets. They do not imply that credentials are available inside every guest.

## Docker account

```sh
lsbx login
lsbx logout
```

`login` uses Docker Hub device authorization and stores account credentials in the host vault. For headless use, `lsbx login --username USER --password-stdin` reads a Docker Hub personal access token from standard input. Do not put a token in shell history or command arguments.

`logout` may stop running local sandboxes before removing account credentials. It asks for confirmation; `--force` skips that prompt. Registry credentials added separately with `lsbx secret set --registry` are preserved. Docker account sign-in does not currently broker credentials into guest image pulls; see [Docker](docker.md).

## Service secrets

```sh
lsbx secret set openai --sandbox agent-task
lsbx secret ls
lsbx secret rm openai --sandbox agent-task
```

The interactive `set` command prompts without echo. Secrets are stored in the host OS credential vault; SQLite stores only non-secret metadata. A secret can be global or scoped to a sandbox. `lsbx exec -e KEY=${secret:openai} ...` requests resolution for supported execution paths. The service proxy remains pre-alpha and fail-closed; verify the current runtime before relying on it. Never print resolved values into logs.

For scripts, use `--token` only with a secret source that does not expose it in process arguments; prefer an interactive prompt or a protected standard-input flow where supported. `secret import --dry-run` previews host credential migration, and `secret import --all` imports eligible entries.

## Registry credentials

```sh
lsbx secret set --registry ghcr.io --username USER --password-stdin
lsbx secret ls
lsbx secret rm --registry ghcr.io
```

The password is read from standard input. Registry secrets are held on the host. Storing them does not by itself enable registry pulls from a guest. Avoid sharing a sandbox with a workload that should not use a scoped credential.

## What is not connected

`lsbx login` is Docker account sign-in, not sign-in for Codex, Claude, Gemini, or another agent provider. Provider secret storage and guest-side provider authentication are separate features; check the agent and runtime documentation for the current support status.
