# CLI reference

The canonical user-facing executable is `lsbx`. Most commands accept `--socket PATH`; `SANDBOXES_SOCKET` can set the same default for a shell session.

> **Pre-alpha implementation note:** this page documents the CLI interface. The current daemon runtime backend does not yet support exec/PTY, so `run`, `exec`, and attach flows are not a verified interactive guest workflow. Use the state-only control-plane checks in the [quick start](quickstart.md); see [architecture](architecture.md) for the implementation boundary.

## Create and run

```sh
lsbx run shell .
lsbx run --detach --name api --cpus 2 --memory 2g shell .
lsbx create --name api shell . /path/to/docs:ro
```

The CLI grammar defines `run` as create-or-reuse, start, and attach. The runtime backend currently lacks exec/PTY, so that end-to-end lifecycle is unavailable. The current directory is the default workspace. `--detach` returns after startup; `create` creates without attaching. The CLI README describes only the shell adapter as implemented; other agent support is marked preview or unsupported.

## Inspect and control

```sh
lsbx ls
lsbx get api
lsbx start api
lsbx stop api
lsbx exec -it api /bin/sh
lsbx rm --force api
```

`ls` lists sandboxes; `get` shows a sandbox's details; `ports` reports published ports. `start`, `stop`, and `rm` accept multiple sandbox names. Destructive removal prompts for confirmation unless `--force` is supplied. `rm --all` removes every sandbox, so inspect the list first.

## Workspaces and files

```sh
lsbx run shell . /path/to/reference:ro
lsbx cp ./input.txt api:/tmp/input.txt
lsbx cp api:/tmp/output.txt ./output.txt
```

A workspace ending in `:ro` is mounted read-only. `cp` transfers regular files and directory trees. Guest paths must be absolute. The implementation rejects traversal and unsupported file types; source symlinks are rejected unless link following is explicitly enabled.

Workspace paths are host paths. Only add directories the agent needs. A writable workspace lets guest processes change those host files; `:ro` prevents writes through that mount but does not hide files inside the guest image.

## Environment and secrets

```sh
lsbx exec -e MODE=debug api env
lsbx secret set openai --sandbox api
lsbx secret ls
lsbx secret rm openai --sandbox api
```

Use `-e KEY=VALUE` for a session override. Values passed on a command line may be visible in host process arguments; do not pass secrets that way. `lsbx secret` stores provider values in the host credential vault and keeps them out of SQLite and logs. Secret references are resolved by the daemon for supported commands. The service proxy flow is still pre-alpha and fail-closed; read the [security model](security.md) before enabling it. The Docker account flow is separate and is described in [Docker and Lickren](docker.md).

On upgrade, existing settings are read from the previous `~/.config/klorq/settings.toml` path when no Lickren settings file exists. Existing credentials remain readable from the previous OS keychain namespace; saving a credential under the new namespace removes its old entry.

## Network and ports

```sh
lsbx run --publish 127.0.0.1:8080:3000 shell .
lsbx ports api
lsbx policy ls api
```

The default egress policy is deny. Explicit policy supports IPv4 CIDR and domain targets where the configured gateway supports them. Port publishing is limited to host loopback addresses; public host bindings are rejected. A successful `--publish` setup does not grant the guest outbound access. Configure only the egress destinations the workload needs.

## Docker

The CLI accepts `--docker`, but the nested Docker Engine profile is blocked in the current runtime source because the former implementation used overly broad guest cgroup access and capabilities. Do not rely on `docker` commands inside a sandbox with the current checkout. `lsbx login` stores Docker account authorization on the host; it does not forward registry credentials into the guest. Read the [Docker guide](docker.md) for the current status and history.

## Get exact options

Use the binary's built-in help for the version you installed:

```sh
lsbx --help
lsbx run --help
lsbx policy --help
```

The CLI is pre-alpha, so flags and behavior can change between releases. Check installed-binary help before relying on a command.
