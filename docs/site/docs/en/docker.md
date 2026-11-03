# Docker and Lickren

Lickren currently has two separate Docker-related features: Docker account sign-in on the host, and an experimental option for running Docker Engine inside a sandbox. They are different features. Signing in does not make a guest Docker daemon available.

## Current status

**Nested Docker Engine is blocked in the current source checkout.** The runtime build notes document why: the earlier cgroup and capability patch gave every workload broad guest capabilities and writable access to the guest cgroup filesystem. That patch was removed. Do not use `--docker` as a security boundary or rely on nested `docker` commands until a guest-scoped, least-privilege design has passed review and tests.

Older released module versions have recorded live tests for Docker Engine 29.9.2, `docker run --rm hello-world`, persistent storage, and stop/start. Those results describe that historical build and its profile; they do not validate the current checkout or close the remaining security review. See the [project plan](https://github.com/lickren/sandboxes/blob/main/PLAN.md) for the evidence and open work.

## Docker account sign-in

The CLI can store Docker account authorization through the local daemon. This is account sign-in only; guest image pulls through a credential broker are not currently available. Registry traffic is also subject to the sandbox's network policy, which denies egress by default.

For browser-based device authorization:

```sh
lsbx login
```

The CLI prints a verification code and URL. Complete the authorization in your browser. For a Docker Hub personal access token (PAT), pass the token through standard input so it is not included in command arguments:

```sh
read -s DOCKER_PAT
printf '%s\n' "$DOCKER_PAT" | lsbx login --username YOUR_DOCKER_ID --password-stdin
unset DOCKER_PAT
```

`lsbx logout` asks for confirmation and stops running local sandboxes before removing the Docker account authorization. `lsbx logout --force` skips only the confirmation; it still stops running sandboxes. Read the prompt before confirming because running work is stopped.

## The `--docker` option

The CLI exposes `--docker` on create/run for an opt-in Docker workload profile. The current runtime source has removed the broad-privilege implementation and marks nested Docker blocked. The option's presence in CLI help is not evidence that the profile is safe or operational with the current runtime.

```sh
# Do not use this as a production workflow with the current runtime checkout.
lsbx run --docker shell .
```

The project will document a supported invocation here after the profile has a guest-only cgroup design, a minimal capability set, isolation tests, persistence and lifecycle checks, and independent security review. The current runtime backend also lacks exec/PTY support, so there is no verified interactive guest workflow to recommend yet.

## How this differs from Docker Sandboxes

Docker Sandboxes provides its own agent-oriented sandbox workflow and Docker Engine integration. Lickren is a separate project with a local microVM runtime. It does not currently claim feature parity with Docker Sandboxes. In particular, guest Docker, registry credential forwarding, and production security qualification remain incomplete in the current source. Check the [security model](security.md) and current [plan](https://github.com/lickren/sandboxes/blob/main/PLAN.md) before relying on a feature.

## Related guides

- [Quick start](quickstart.md) — build the tools and inspect the state-only control plane.
- [CLI reference](cli.md) — command syntax, workspaces, networking, and secrets.
- [Security model](security.md) — trust boundaries and known limitations.
