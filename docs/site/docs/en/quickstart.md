# Quick start

This guide builds the local CLI and daemon and starts the state-only control plane. Lickren is pre-alpha. Current source does not yet provide a verified end-to-end interactive VM session: the daemon runtime backend still lacks exec/PTY support. Do not interpret the commands below as a working agent session.

## Requirements

- macOS on Apple silicon for the validated native VM path.
- Go 1.27 and the Lickren module checkouts for a source build.
- `containerd`, `ctr`, `libkrun`, the patched nerdbox shim and guest image, `mkfs.erofs`, and the policy-enabled `gvproxy` build.
- A local daemon binary and CLI binary built from compatible tagged module versions.

The repository's development bundle builds CLI and daemon binaries, but does not install a system service or provision VM runtime artifacts. The validated native VM path targets macOS ARM64, but current source limitations prevent a verified interactive guest workflow. This guide does not install a packaged app or prepare a production-ready machine. Runtime artifacts require exact pinned inputs and explicit paths; the build does not download unpinned dependencies automatically.

## Start the daemon

For a state-only development session:

```sh
sandboxesd \
  --state "$HOME/.sandboxes" \
  --socket "$HOME/.sandboxes/sandboxesd.sock"
```

The daemon owns the state directory and local socket. It refuses to replace an existing socket path. This invocation is for state-only development and does not start a VM backend by itself. To use the VM backend, configure the explicit containerd, gateway, image, and guest helper paths documented by the runtime and daemon modules. Do not point the daemon at a socket or state directory owned by another installation.

In another terminal, point the CLI at the same socket:

```sh
lsbx --socket "$HOME/.sandboxes/sandboxesd.sock" ls
```

## Check the local control plane

```sh
lsbx --socket "$HOME/.sandboxes/sandboxesd.sock" ls
lsbx --socket "$HOME/.sandboxes/sandboxesd.sock" diagnose
```

This confirms that the CLI can reach the local daemon and inspect its control-plane state. It does not boot a guest or validate VM isolation. The `run`, `exec`, and TTY workflow remains unavailable until runtime exec/PTY support and a live acceptance run are complete. Follow the [architecture](architecture.md) and [security](security.md) pages for the current boundary and open validation work.

## Where to go next

Read the [requirements](requirements.md) before building runtime components. See the [CLI reference](cli.md) for command syntax, [workspaces](workspaces.md), [networking](networking.md), and [credentials](credentials.md). The [Docker guide](docker.md) explains why account sign-in and guest Docker are separate. Read the [security model](security.md) before connecting a project or storing credentials.
