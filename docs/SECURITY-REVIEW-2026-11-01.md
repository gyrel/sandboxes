# Internal security review 2026-11-01

Status: **internal review only**. This is not an independent security sign-off
and does not close the M7 gate.

Scope: D6 nested Docker profile, D4 service-secret storage and exec-time
references, domain-aware gateway policy, release supply chain.

## D6 privileged Docker profile

Controls:

- no host Docker socket and no host device passthrough;
- guest capabilities limited to `CAP_SYS_ADMIN`, `CAP_NET_ADMIN`, `CAP_NET_RAW`
  inside the owned VM;
- `/var/lib/docker` is a host-owned preformatted ext4 image under the daemon
  state directory, with a `sb_...`-derived path and a 512 MiB minimum;
- invalid/missing volume size or `mkfs.ext4` fails closed and removes partial
  files;
- image-label auto-detection only enables the profile for an already-present
  local image;
- the volume is removed with the sandbox; cleanup failure is reported.

Residual risks:

- `CAP_SYS_ADMIN` is powerful inside the VM and dockerd runs as guest root;
- the ext4 image is unencrypted on the host and has no per-file quota beyond
  the fixed image size;
- no independent review has reproduced the isolation claims;
- cross-platform (Linux KVM/Windows WHP) behavior is untested.

## D4 service secrets

Controls:

- values live only in the OS credential vault; SQLite holds a non-secret index;
- `List` never returns values; CLI avoids argv for the value;
- sandbox-scoped entries are removed with the sandbox;
- `${secret:service}` is expanded by the daemon at exec time, sandbox scope
  before global, missing secret fails closed;
- references are stripped from create-time env, so no sentinel is baked into
  runtime config or SQLite.

Residual risks:

- `${proxy:service}` is fail-closed: the host proxy exists and its header
  injection is unit-tested, but the pinned guest network has no reliable
  guest-to-host route for arbitrary loopback listeners;
- explicit `${secret:service}` env injection exposes the value to the target
  guest process (and guest root can read `/proc/<pid>/environ`); this remains
  the only working D4 injection path;
- the proxy, when transport is added, must pin guest identity and audit each
  request;
- Go strings cannot be reliably zeroized; `clear` is best effort;
- no OAuth service secrets, `--ref`/`--command`, or revocation audit;
- no independent review of the keychain/ACL boundary.

## P-04 follow-up, 2026-11-02

The feature branches now validate the host-backed `${proxy:service}` channel on
an owned macOS ARM64 VM. Evidence covers controlled upstream access, cross-VM
denial, credential revoke, broker shutdown, daemon SIGKILL, and loss/restart of
the owned containerd process group with persistent-state recovery. Details,
artifact identities and raw evidence hashes are in `PLAN.md` under P-04.

Current residuals:

- the host broker uses a per-sandbox Unix socket and per-sandbox token; cross-VM
  deny and fail-closed behavior have live controls, while an independent review
  of the guest identity and vsock boundary remains required;
- HTTP method/path/query scopes, response-size limits and per-request audit are
  absent;
- service API credentials are opaque provider values; OAuth account token
  expiry/refresh is not wired into this service-secret proxy;
- OS/power crash consistency, production DNS/TLS egress, and cross-platform
  behavior remain unverified;
- no independent security sign-off or formal PR review has been obtained.

The tests do not change this document's internal-review-only status or close the
M7 gate.

## Domain-aware gateway

Controls:

- domain rules require an explicit UDP DNS upstream;
- only matching DNS names are resolved; other names get REFUSED;
- returned addresses enter a bounded ten-minute cache;
- TCP/UDP connect checks protocol/port and deny rules win;
- every decision can be written to a JSONL audit log.

Residual risks:

- a direct-IP client that reuses an allowed address is not bound to the
  TLS SNI/HTTP Host; the P-02/P-03 bypass matrix is open;
- DoH/DoT/QUIC and IPv6 CIDR policy are not covered;
- no independent review of the DNS cache/rebinding behavior.

## Supply chain

`govulncheck` (GOWORK=off) reported no reachable vulnerabilities for all eight
modules. CycloneDX SBOMs and `go-licenses` reports were generated for every
module. `go-licenses` still reports `modernc.org/mathutil` as `Unknown` because
it misses the upstream LICENSE file; the BSD-3-Clause text is now recorded
manually in the daemon NOTICE (daemon v0.0.21).

Not closed: signed/notarized release artifacts, clean-room rootfs rebuild,
reproducible-build digest comparison, upgrade/rollback, and independent review.
