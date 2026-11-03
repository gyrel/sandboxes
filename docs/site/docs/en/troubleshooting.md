# Troubleshooting

Start with the exact binary version and its built-in help:

```sh
lsbx --help
lsbx diagnose
sandboxd --help
```

The daemon binary is named `sandboxesd`; use `sandboxesd --help` if the command above is not found.

## The CLI cannot connect

Point the CLI at the same local socket used by the daemon:

```sh
lsbx --socket "$HOME/.sandboxes/sandboxesd.sock" ls
```

Check that the daemon is running and that your account can access the socket. `SANDBOXES_SOCKET` can provide the default socket path. Do not replace an unknown socket or state directory.

## A sandbox does not start

A state-only daemon has no VM backend. Configure the matching containerd socket, runtime, guest image, shim, and helper paths required by the current platform build. Confirm that runtime artifacts are from the pinned build recipe and that their paths exist. On macOS, verify the shim and runtime libraries in the documented startup order.

## Network access fails

Guest egress defaults to deny. Check the sandbox policy, configured gateway, and DNS upstream. Add only the required destination rule. `lsbx policy check` evaluates stored policy inputs; it does not verify live packet enforcement by the gateway. See [Network and ports](networking.md).

## Docker sign-in worked, but guest pulls fail

Docker account authorization is stored on the host. Guest registry credential brokering is not currently connected to the runtime image pull path. See [Docker](docker.md).

## A name is already tied to another workspace

Use a new sandbox name for a different workspace, or inspect the existing sandbox with `lsbx get NAME`. Do not assume reusing a name switches the mounted host directory.

## Removing a sandbox did not remove host files

Sandbox removal does not delete the host workspace. Review and remove project files yourself after confirming their location; Lickren does not own arbitrary host directories.

For an unresolved issue, capture `lsbx diagnose` output after checking it for local paths or sensitive metadata, and include the exact module versions and platform. Never attach credentials or unredacted secrets.
