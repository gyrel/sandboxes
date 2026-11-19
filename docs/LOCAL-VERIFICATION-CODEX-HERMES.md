# Local verification: Codex and Hermes

This recipe verifies a locally assembled Rheic alpha bundle on macOS arm64 with
two agents:

- **Codex** is a built-in preview agent (`rsbx agents ls`).
- **Hermes Agent** is not in the built-in registry. It is verified as a custom
  image inside a `shell` sandbox, so the workflow does not claim Hermes parity.

Bundle under test:

| Component | Version | Source |
|---|---|---|
| `rsbx` | `v0.0.62` | `rheic/sandboxes-cli` release |
| `sandboxesd` | `v0.0.70` | `rheic/sandboxes-daemon` release |
| `gvproxy` | runtime `v0.0.37` | local build from the pinned egress-policy patch |

The bundle is unsigned and has no aggregate provenance attestation. Verify the
per-file checksums before running anything.

## 1. Verify the bundle

```sh
cd rheic-alpha-20261119
shasum -a 256 -c SHA256SUMS
python3 /path/to/sandboxes/scripts/verify-alpha-package.py .
./bin/rsbx version          # rsbx version v0.0.62
./bin/sandboxesd -version   # 0.0.70
```

Expected: all checksums `OK`, the verifier reports 13 regular files and 0
symlinks, and both versions match the table.

## 2. Start the daemon

State-only mode (no VM, useful for CLI/daemon checks):

```sh
./bin/sandboxesd \
  --state /private/tmp/rheic-local/state \
  --socket /private/tmp/rheic-local/daemon.sock
```

Full agent mode needs containerd plus the nerdbox shim, kernel, rootfs and
libkrun assets for the host. Point the daemon at the host runtime:

```sh
./bin/sandboxesd \
  --state "$HOME/.sandboxes" \
  --socket "$HOME/.sandboxes/sandboxesd.sock" \
  --containerd /path/to/containerd.sock \
  --gvproxy "$PWD/bin/gvproxy" \
  --allow-unmanaged-runtime
```

`--allow-unmanaged-runtime` is the explicit local-evaluation opt-in from
finding 5. For a managed run, pass `--artifact-digests` and one
`--runtime-artifact name=absolute-path` per artifact instead; the daemon then
verifies the manifest, patch digests and artifacts before every create/start.

Common preflight:

```sh
export SOCKET="$HOME/.sandboxes/sandboxesd.sock"
./bin/rsbx --socket "$SOCKET" diagnose
./bin/rsbx --socket "$SOCKET" agents ls
./bin/rsbx --socket "$SOCKET" policy profile
```

Expected: `diagnose` reports the daemon version and no failed checks; `agents ls`
shows `codex` as `preview`. `hermes` appears only after the custom registry is
configured in section 4.2.

## 3. Codex use case

### 3.1 Authenticate

Host-brokered OpenAI OAuth:

```sh
./bin/rsbx --socket "$SOCKET" secret set openai --oauth
```

Or an API key, passed on stdin so it is not in shell history:

```sh
printf '%s' "$OPENAI_API_KEY" | ./bin/rsbx --socket "$SOCKET" secret set openai
./bin/rsbx --socket "$SOCKET" secret ls
```

Expected: `openai` is listed globally. The secret value must not be printed.

Do not use `--command` for this check: the released daemon has no OS-backed
host-approval provider, so command sources fail closed by design. Use
`--oauth`, `--token`/stdin, or `--ref`.

### 3.2 Version smoke test

```sh
mkdir -p /private/tmp/rheic-codex-demo/project
cd /private/tmp/rheic-codex-demo/project
git init -q && printf '# demo\n' > README.md

/path/to/rheic-alpha-20261119/bin/rsbx --socket "$SOCKET" \
  run --name codex-smoke --new --rm codex . -- --version
```

Expected: the Codex version is printed, exit status 0, and `codex-smoke` is
removed by `--rm`. This proves image launch, agent argv handling and workspace
mount. It does not prove a model call.

### 3.3 Interactive task

```sh
/path/to/rheic-alpha-20261119/bin/rsbx --socket "$SOCKET" \
  run --name codex-dev codex .
```

Ask Codex to make a small change, for example:

> Add a `VERSION` file containing `0.0.1` and update README.md with one usage line.

Exit Codex, then verify the host workspace changed:

```sh
test -f VERSION && cat VERSION
git diff -- README.md
```

Expected: the file appears in the host project because the workspace is bound.
Reattach with `rsbx run --name codex-dev codex .` or open a shell:

```sh
./bin/rsbx --socket "$SOCKET" exec -it codex-dev bash
```

### 3.4 Negative network control

```sh
./bin/rsbx --socket "$SOCKET" \
  run --name codex-deny --new --rm --policy-profile deny-all codex . -- --version
```

Expected: sandbox creation either succeeds and Codex fails to reach its API, or
the run exits non-zero; it must not silently reach the network. For a shell-level
control:

```sh
./bin/rsbx --socket "$SOCKET" \
  create --name net-deny --policy-profile deny-all shell .
./bin/rsbx --socket "$SOCKET" exec net-deny curl -sS -m 5 https://api.openai.com
# expected non-zero / no response
./bin/rsbx --socket "$SOCKET" rm --force net-deny
```

### 3.5 Debug output leak check

```sh
./bin/rsbx --socket "$SOCKET" --debug \
  run --name codex-debug --new --rm codex . -- --version \
  > /private/tmp/rheic-codex-debug.out 2> /private/tmp/rheic-codex-debug.log

grep -E 'sk-|OPENAI_API_KEY|api_key|Authorization' /private/tmp/rheic-codex-debug.log
# expected: no matches
```

Expected debug events: `command.start`, `run.prepare`, `client.connect`,
`run.sandbox`, `run.attach`, `command.finish`. Arguments, workspace paths,
sandbox names and credentials must not appear.

### 3.6 Cleanup

```sh
./bin/rsbx --socket "$SOCKET" rm --force codex-dev
```

## 4. Hermes use case (custom image)

Hermes Agent is installed by its official POSIX installer
(<https://hermes-agent.nousresearch.com/docs/getting-started/installation>).
Because it is not a built-in Rheic agent, package it as a local image and run it
through a `shell` sandbox.

### 4.1 Build a local Hermes image

`Dockerfile.hermes`:

```dockerfile
FROM debian:bookworm-slim

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      ca-certificates curl git libatomic1 xz-utils \
 && rm -rf /var/lib/apt/lists/*

RUN useradd --create-home --shell /bin/bash hermes
USER hermes
ENV HOME=/home/hermes
ENV PATH=/home/hermes/.local/bin:$PATH

# Official installer; non-interactive skips prompts.
RUN curl -fsSL https://hermes-agent.nousresearch.com/install.sh \
      | bash -s -- --non-interactive

WORKDIR /workspace
CMD ["bash", "-l"]
```

Build it on the host (network is needed only for the build):

```sh
docker build -f Dockerfile.hermes -t rheic/hermes-sandbox:local .
```

### 4.2 Register Hermes as a custom agent

```sh
mkdir -p "${XDG_CONFIG_HOME:-$HOME/.config}/rheic"
cat > "${XDG_CONFIG_HOME:-$HOME/.config}/rheic/agents.yaml" <<'YAML'
agents:
  - name: hermes
    image: rheic/hermes-sandbox:local
    command: ["hermes"]
    status: preview
    notes: local Hermes image, provider login stays in the guest
YAML
chmod 600 "${XDG_CONFIG_HOME:-$HOME/.config}/rheic/agents.yaml"

./bin/rsbx --socket "$SOCKET" agents ls | grep hermes
```

Expected: `hermes` appears as `preview` next to the built-ins. The registry is a
host-owned file; it cannot shadow a built-in name, and `available` entries must
pin the image with `@sha256:`. `preview` intentionally allows a mutable local
tag such as `rheic/hermes-sandbox:local`.

### 4.3 Create and inspect the sandbox

```sh
mkdir -p /private/tmp/rheic-hermes-demo/project
cd /private/tmp/rheic-hermes-demo/project

/path/to/rheic-alpha-20261119/bin/rsbx --socket "$SOCKET" \
  create --name hermes-dev hermes .

./bin/rsbx --socket "$SOCKET" exec hermes-dev hermes --version
./bin/rsbx --socket "$SOCKET" exec hermes-dev hermes doctor
```

Expected: the version prints; `hermes doctor` reports installation/storage
status. A provider warning is expected until setup is done and does not indicate
a sandbox failure.

### 4.4 Configure the provider inside the guest

Hermes credentials are **not** host-brokered in this integration. Keep them in
the guest and never pass them through `rsbx run -e` or shell history:

```sh
./bin/rsbx --socket "$SOCKET" exec -it hermes-dev bash
# inside the sandbox:
hermes setup          # or: hermes model
hermes doctor
```

The interactive setup can use Nous Portal or a provider key. Do not copy host
`~/.hermes` into the workspace or commit it.

### 4.5 Run a task and verify the host workspace

```sh
./bin/rsbx --socket "$SOCKET" run hermes .
# or attach to the named sandbox:
./bin/rsbx --socket "$SOCKET" exec -it hermes-dev bash
# inside the sandbox, from /workspace:
hermes
```

Ask Hermes to create `/workspace/HERMES-RESULT.md` with a short summary. Exit,
then verify on the host:

```sh
test -f HERMES-RESULT.md && cat HERMES-RESULT.md
```

Expected: the file is visible in the host project. If it is not, check that the
workspace path was passed to `create`/`run` and that the mount is not read-only.

### 4.6 Negative network and filesystem controls

```sh
./bin/rsbx --socket "$SOCKET" \
  create --name hermes-deny --policy-profile deny-all hermes .

./bin/rsbx --socket "$SOCKET" exec hermes-deny \
  curl -sS -m 5 https://hermes-agent.nousresearch.com
# expected non-zero / no response
```

Read-only workspace check:

```sh
./bin/rsbx --socket "$SOCKET" \
  create --name hermes-ro --deny-write . hermes .
./bin/rsbx --socket "$SOCKET" exec hermes-ro -- \
  sh -c 'printf x > /workspace/forbidden'   # expected failure
```

### 4.7 Cleanup

```sh
./bin/rsbx --socket "$SOCKET" rm --force hermes-dev hermes-deny hermes-ro
```

## 5. What this proves

Positive controls:

- bundle checksums and component versions;
- daemon/CLI RPC and `diagnose`;
- built-in Codex image launch, argv handling, workspace bind and cleanup;
- custom Hermes image launch, guest-only provider setup and workspace write;
- structured debug output without arguments, paths, names or secrets.

Negative controls:

- `deny-all` blocks guest egress;
- read-only workspace rejects writes;
- command secret sources fail closed without a host approval provider.

Not proven by this recipe: model quality, full Codex authentication parity,
Hermes as a built-in agent, signed runtime manifests, native Linux/rootless
behavior, or cross-VM isolation. Record the exact bundle archive SHA-256 and the
daemon/CLI versions with any result.
