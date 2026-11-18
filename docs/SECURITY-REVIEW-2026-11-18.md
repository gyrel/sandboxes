# Security review — 2026-11-18

This is a model-assisted, selective source review, not a completed independent
security audit. Findings are scoped to the local checkouts listed below. No
live-VM exploit, full CI, fuzz or race matrix was run for this review. Severity
depends on the stated threat model and prerequisites.

## Findings

### 1. Host-loopback NAT may survive an egress-policy change

**Priority:** high; source-derived hypothesis, live reproduction needed.

The runtime's `build/patches/gvproxy-egress-policy-v2.patch` builds the NAT
translation table at service startup (`addServices` / `parseNATTable`). An
exact-host allow can enable a translation from the guest-visible host-services
address to host loopback. The SIGHUP and HTTP reload paths update the egress
policy, but the inspected paths do not rebuild that translation table.

Possible scenario: start with an exact allow for `192.168.127.254:8443`, then
replace it with a broad `0.0.0.0/0` allow. The old translation may remain while
the new policy permits other ports on host loopback. This is an inference from
source, not a demonstrated VM escape or a live-tested exploit.

**Fix example:** evaluate host-services authorization against the current
policy revision for each connection, or atomically update NAT and policy as one
operation. Revoke affected active flows on policy changes. Add a controlled
integration test for exact-host allow → broad allow → deny, with separate port
and existing-flow positive and negative controls.

### 2. Secret-source API can persist and execute host shell commands without host consent

**Priority:** high when a caller has access to the local daemon API. Previously
recorded as B2 in `PLAN.md` and `docs/REVIEW-2026-11-15.md`.

`sandboxes-daemon/internal/server/secret.go` passes `source.Command` to the
service; `internal/servicesecrets/source.go` invokes the host shell and stores
the source in the vault for later resolution. `NoVerify` can defer its first
execution. The daemon socket has local access controls; this finding does not
establish privilege escalation beyond the daemon user's authority. It does
expose persistent host execution without the separately granted host approval
required by the project's host-command security invariant.

**Fix example:** require a host-side approval bound to the exact command,
credential scope and requested action before storing or executing it. Reject
when approval is unavailable; `NoVerify` must not bypass consent. Test denied,
approved, changed-command and revoked approvals, plus process-group cleanup.

### 3. Secret proxy does not use its peer-checking listener

**Priority:** medium, conditional on another UID obtaining access to the Unix
socket. Confirmed by source inspection.

`sandboxes-daemon/internal/secretproxy/proxy.go` assigns a
`peerCheckingListener` to `p.listener` but passes the original `listener` to
`srv.Serve`. Therefore the peer UID check and rejection counter are bypassed.
The private socket directory and socket permissions provide independent
protection. If a foreign peer nevertheless reaches the socket, the bootstrap
endpoint returns a route token and the peer may use the sandbox's proxy route;
this does not itself establish disclosure of the underlying host credential.

**Fix example:**

```go
p.listener = newPeerCheckingListener(listener, &p.rejectedPeers)
go func() { _ = srv.Serve(p.listener) }()
```

Add an integration test through `StartUnixRoutes` that rejects a foreign UID,
increments the counter and accepts the same UID. Existing unit tests exercise
the wrapper directly and do not catch the wiring error.

### 4. An unverifiable Unix peer is accepted

**Priority:** medium, subject to the same socket-access prerequisites.

The `peerCheckingListener.Accept` implementation in `internal/secretproxy/proxy.go`
accepts when peer UID lookup returns `ok == false`. On supported Unix
platforms that can also mean the credential syscall failed. The current unit
test explicitly expects acceptance. This remains relevant after finding 3 is
fixed.

**Fix example:** on Linux and Darwin close and count connections when UID lookup
fails or the UID differs. Treat transports with a different authentication model
separately, with explicit platform-specific policy. Test both lookup failure
and the same-UID positive control.

### 5. Runtime artifact provenance is not enforced end to end

**Priority:** high if an attacker can modify installation artifacts or their
paths. This is a known open provenance risk in `PLAN.md`.

`sandboxes-daemon/cmd/sandboxesd/main.go` constructs the runtime backend without
artifact-verification options. `sandboxes-runtime/ctr/backend.go` documents
that this selects unmanaged host-provided mode and skips its verifier. Guest
helper validation in `sandboxes-daemon/internal/service/secret_proxy.go` checks
ELF structure, executable permissions and architecture, but does not
authenticate the artifact. A file can also change between path validation and
later use. The review did not establish that the standard install directory is
writable by an attacker.

**Fix example:** require a trusted signed manifest and artifact digests for a
managed installation, verify before launch, and bind execution or mounting to
the verified immutable artifact. Make unmanaged mode explicit. Test modified
files, a modified manifest, and substitution between verification and use,
with a valid-artifact positive control.

## Scope and verification

Local revisions inspected: API `0ebc6a8`, CLI `2ffea46`, core `42a570a`,
daemon `61bf6d6`, gateway `fb3309e`, Go SDK `e83ba7e`, guest `0517fa1`,
runtime `94d327e`, and slogx `9f52052`. These are separate repositories on
different branches; some local checkouts are behind their remote tracking
branches. Results must not be assumed to describe newer commits or releases.

On macOS ARM64, fresh `GOWORK=off GOTOOLCHAIN=go1.27.4 go test -count=1 ./...`
passed in all nine local modules. `govulncheck ./...` with the same Go toolchain
reported no vulnerabilities in daemon, CLI, runtime, gateway and slogx. Four
`TestPeerCheckingListener` tests passed separately; they test the wrapper, not
its integration with the running server. These results are not evidence of VM
isolation or a complete audit.

The previous review's claims that org-policy evaluation and repository scope
checks were entirely absent, and that gateway audit was unbounded, were not
carried forward: the inspected current sources contain corresponding controls.
Their presence alone does not validate every scenario. No code or resources
were modified during this review.

## Resolution status — 2026-11-19

### Finding 1 — fixed in source, live acceptance pending

The pinned gvproxy patch now re-authorizes every TCP and UDP host-loopback
translation against the current egress-policy revision. Exact-host and
resolved-domain grants authorize the translation; `hostServicesEnabled` remains
the explicit host-wide opt-in. A later broad CIDR allow no longer inherits a
translation installed from an earlier exact-host allow. The patch was regenerated
from the current upstream base (`a1b221b`) to preserve the reproducible-rootfs
changes.

- PR: https://github.com/rheic/sandboxes-runtime/pull/60 (merged `0172cbf`)
- Release: `v0.0.37`, tag commit `19f30d4`
- Regression: `TestHostServicesAllowedRequiresCurrentExactGrant`
- Patched gvproxy build: SHA-256 `a3c2562052f576348a2916c61503fa5f3fd3c4d78cfe0c3806c8ca7a86759713`
- Still open: live exact-host allow → broad allow → deny control, existing-flow
  revocation, and rebuilding/staging the runtime payload from `v0.0.37`.

### Findings 3 and 4 — fixed and released

`StartUnixRoutes` now serves the `peerCheckingListener`, and Linux/Darwin reject
connections when POSIX peer credentials cannot be read. The rejected-peer counter
increments for both foreign-UID and unverifiable peers. Non-Unix transports keep
their platform ACL model.

- PR: https://github.com/rheic/sandboxes-daemon/pull/145 (merged `e048776`)
- Release: `v0.0.68`, tag commit `1e91ec7`
- Tests: listener wiring test, unverifiable-peer rejection test, same-owner
  positive control; full daemon race suite and hosted matrix green.
- Still open: a real foreign-UID end-to-end connection test, which needs a
  privileged multi-user harness.

### Finding 2 — fixed with a fail-closed approval gate

Persistent secret-source commands now require a trusted
`HostCommandApprovalProvider` before storage or execution. The request binds the
exact command, service, scope, and sandbox name; a missing provider or denied
approval fails closed before the command runs, and `NoVerify` cannot bypass it.
The stock daemon has no OS-backed provider, so command sources are rejected until
one is wired; reference-based sources are unchanged.

- PR: https://github.com/rheic/sandboxes-daemon/pull/147 (merged `41a688f`)
- Release: `v0.0.70`, tag commit `dc19e31`
- Tests: missing provider, denied approval, exact binding, marker-file negative
  control.
- Still open to use the feature: an OS-backed approval provider and CLI consent
  surface. Storing a command source without consent is no longer possible.

### Finding 5 — fixed for explicit mode and hash verification

The daemon no longer silently skips provenance. Managed mode requires
`--artifact-digests` plus at least one absolute `--runtime-artifact` path and
passes them to the runtime verifier before create/start; host-provided mode
requires the explicit `--allow-unmanaged-runtime` opt-in. The verifier checks the
manifest, patch digests, and every configured artifact on each launch.

- PR: https://github.com/rheic/sandboxes-daemon/pull/147 (merged `41a688f`)
- Release: `v0.0.70`, tag commit `dc19e31`
- Residual: the digest file is not signed, and execution is not cryptographically
  bound to an immutable artifact. A signed manifest/key distribution and
  substitution controls remain follow-up work.

### Release note

The `v0.0.69` tag was created before its changelog section and its release
workflow failed note extraction. It is superseded by `v0.0.70`, which carries the
same fixes and a valid release section.

### Review provenance

The owner states that the review was performed independently of the
implementation. The document itself describes a model-assisted, selective source
review rather than a completed human audit; that scope limit remains recorded.
