# Local sbx behavior comparison — 2026-11-16

Compared the locally installed Docker `sbx v0.50.1` (`ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`) with Rheic daemon main `47021039fe64f45cfc5aaa2b9ec4cf25b288e324`, CLI main `13af4e84e45edd87e1887be2ca66b152da9130fe` plus the create-argument fix in [CLI PR #84](https://github.com/rheic/sandboxes-cli/pull/84). Tests ran on macOS ARM64 using separately owned temporary workspaces and uniquely named test sandboxes. The original used its existing daemon and the `shell` agent's Docker image; Rheic used an isolated daemon and containerd plus a generic `buildpack-deps:bookworm-scm` image with no agent. Both test sandboxes and owned temporary environments were removed. These are different images and profiles, so this is a limited lifecycle comparison, not full behavioral or security parity.

| Scenario | Docker sbx | Rheic |
| --- | --- | --- |
| Create a sandbox with one writable workspace | Success | Success |
| Exec and read a synthetic workspace file | Success; default working directory is the host workspace path | Success; default working directory is the host workspace path |
| Exec command that exits 17 | CLI exits 17 | CLI exits 17 |
| Exec with environment override | `synthetic` | `synthetic` |
| Exec with `/tmp` working directory | `/tmp` | `/tmp` |
| Exec missing absolute executable | Exit 127; OCI diagnostic on stdout | Exit 125 before runtime PR #52; exit 127 and same diagnostic in live retest with fix |
| Copy a synthetic file host → guest → host | Both commands succeed | Host → guest succeeded; guest → host failed with a closed pipe before CLI PR #85, and both commands succeeded in live retest with fix |
| `cp SRC DST -L` argument parsing | Parses the option after paths | Rejected as usage before CLI PR #85; the parsing fix is merged and covered by a test |
| Stop, then exec | Starts sandbox and executes command | Starts sandbox and executes command |
| Remove the owned sandbox with force | Success | Success |
| `create` flags after workspace positionals | Documented and supported | Failed before PR #84; fixed CLI passed argument parsing and was used for the test above |
| Agent `create` with primary workspace `:ro` | Rejected with exit 1 | Agentless mode accepted it and blocked guest writes; PR #87 aligns agent `create` while retaining the agentless extension |

Rheic's `shell` agent selects its Docker profile even when an image is overridden. An attempted comparison with a generic image failed to start that profile because the image did not provide `dockerd`; it is not evidence that the standard Docker-capable shell image fails. The successful Rheic lifecycle test therefore used the no-agent mode. A subsequent same-image Docker-profile comparison is described below.

The checked CLI help also exposes scope differences: Docker `sbx` includes cloud commands and complete policy approval/refresh/reset surfaces; Rheic explicitly reports cloud move/TTL/volumes unavailable, and policy approval/refresh/reset unimplemented. Rheic's `setup` is a read-only readiness check and its `skills` commands manage a local store. Help output establishes the advertised interface only; it does not verify all underlying behavior.

Not tested in this comparison: network and file policy enforcement, security boundaries, private registry authentication, clone mode, MCP, kit lifecycle, ports, TUI, interactive sessions, agent authentication, resource limits, crash recovery, other operating systems, or cloud. The retest used local runtime and CLI changes, now merged in runtime PR #52 and CLI PR #85. Daemon PR #117 updates its runtime dependency; new binaries are still needed. Those remain subject to the release and security gates in `PLAN.md`.

## Repeatable lifecycle comparison

`scripts/compare-sbx-lifecycle.py --candidate /path/to/rsbx --candidate-socket /path/to/isolated/daemon.sock` runs the reference `sbx` and candidate sequentially. It uses unique sandbox names and synthetic files, checks exit codes and file roundtrip, and removes only sandboxes whose creation succeeded. The candidate daemon must be started separately in an isolated test environment. A failed or timed-out create can leave a partial sandbox; the report includes its unique name for inspection. The harness was also run end to end against both real implementations using the same shell image and an experimental locally built kernel. The comparison failed on workspace access; all other harness steps succeeded.

## Same-image workspace finding

In an isolated macOS ARM64 test using the same shell image and an experimental kernel, the reference agent (UID 1000) read a host workspace with mode 0700; Rheic returned permission denied. A second probe found the original presents the workspace owner as UID 1000 to the agent, whereas Rheic exposes host UID 501/GID 20. With mode 0755 the Rheic agent could read but could not write. Changing host permissions is not a fix. The experimental kernel allowed Docker info/version, but a container workload and guest egress were not tested. The source patch is under review in [runtime #53](https://github.com/rheic/sandboxes-runtime/pull/53); no released kernel or full parity is claimed.

A subsequent proof using libkrun's `LinuxSimplified` virtiofs semantics passed the same-image lifecycle harness, including access to a 0700 workspace. A separate read-only workspace rejected writes from both agent and root with EROFS. This proof shim applies the change to all bind mounts, including internal helpers, and must not be shipped as-is; production work needs trusted workspace-only selection and regression tests. Neither test proves guest isolation across users or other backends.
