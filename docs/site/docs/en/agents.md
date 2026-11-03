# Agents

The CLI includes a small agent registry. Registry status describes that CLI module's adapter entry; it does not guarantee that provider login, image pulls, or an end-to-end VM session work on the current checkout. The daemon runtime currently lacks exec/PTY support, so the run commands below document CLI grammar rather than a verified workflow.

## Registry status

| Status | Meaning |
|---|---|
| Available | The CLI has a pinned image or command and release-tag evidence exists for the listed path |
| Preview | An image or command is registered, but end-to-end behavior or authentication is incomplete |
| Unsupported | The CLI rejects the agent because its image or integration contract is not available |

The current embedded registry includes:

| Agent | Status | Notes |
|---|---|---|
| `shell` | Available in the registry | The CLI entry points to `/bin/sh`; current daemon exec/PTY gap prevents a verified session |
| `kimi` | Available in the registry | Uses a pinned public image; earlier released-tag E2E evidence does not validate this checkout |
| `codex` | Available in the registry | A Docker-enabled profile is associated with the image; nested Docker and interactive guest execution are blocked in current source |
| `gemini`, `opencode`, `dsh` | Preview | Runtime, authentication, or web workflow is not fully qualified |
| `claude`, `copilot`, `devin`, `docker-agent`, `droid`, `kiro` | Preview | Image entries exist; agent authentication and full lifecycle validation are incomplete |
| `cline`, `cursor` | Unsupported | The CLI rejects these entries |

The registry changes with the CLI module. Inspect `lsbx run --help` and the embedded `internal/agent/registry.yaml` from the version you use.

## CLI command shape

The documented command shape for an interactive shell is:

```sh
lsbx run shell .
```

The CLI also accepts a detached invocation:

```sh
lsbx run --detach --name review kimi .
lsbx ls
lsbx exec -it review /bin/sh
```

Agent arguments follow `--`:

```sh
lsbx run shell . -- -c 'printf "ready\n"'
```

`run`'s CLI grammar defines create-or-reuse, start, and attach; the current runtime backend lacks exec/PTY, so that lifecycle is not available end to end. The current directory is the default workspace. `--detach` returns after startup, while `create` creates without attaching. The CLI README describes only the shell adapter as implemented; other entries are preview or unsupported. `--image` selects a custom image. These examples do not establish a working guest session.

## Authentication

Provider sign-in is separate from Lickren's Docker account sign-in. Some preview agents do not have a validated provider credential path. Do not assume that `lsbx login` authenticates an AI agent; that command signs in to Docker. See [credentials and sign-in](credentials.md) for current credential scopes.

## Current limits

Only the shell path is described as fully implemented in the CLI README. Agent registry entries do not establish platform support or security qualification. See [system requirements](requirements.md) and the [security guide](security.md) before selecting an agent.
