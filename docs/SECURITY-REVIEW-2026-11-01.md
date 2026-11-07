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

- the 2026-11-01 baseline had no validated guest-to-host proxy route; the
  2026-11-02 P-04 follow-up now validates a per-sandbox Unix/vsock channel on
  owned VMs, with cross-VM denial and fail-closed controls;
- explicit `${secret:service}` env injection exposes the value to the target
  guest process (and guest root can read `/proc/<pid>/environ`); this remains a
  separate explicit path with a weaker guarantee than `${proxy:service}`;
- the broker guest identity/vsock boundary still needs independent review;
  per-request audit and HTTP method/path policy are not implemented;
- Go strings cannot be reliably zeroized; `clear` is best effort;
- no OAuth service secrets, `--ref`/`--command`, or revocation audit;
- no independent review of the keychain/ACL boundary.

## P-04 follow-up, 2026-11-02

The feature branches now validate the host-backed `${proxy:service}` channel on
an owned macOS ARM64 VM. Evidence covers controlled upstream access, cross-VM
denial, credential revoke, broker shutdown, daemon SIGKILL, and loss/restart of
the owned containerd process group with persistent-state recovery. Details,
artifact identities and raw evidence hashes are in `PLAN.md` under P-04. Synthetic
resolver controls cover public-IP pinning, mixed/private DNS deny, resolver
failure and TLS hostname verification. Synthetic OAuth controls cover expiry,
persisted rotation, `invalid_grant` cleanup, transient-failure retention and
response redaction.

Current residuals:

- the host broker uses a per-sandbox Unix socket and per-sandbox token; cross-VM
  deny and fail-closed behavior have live controls, while an independent review
  of the guest identity and vsock boundary remains required;
- HTTP method/path/query scopes, response-size limits and per-request audit are
  absent;
- service API credentials are opaque provider values; OAuth account token
  expiry/refresh is not wired into this service-secret proxy;
- OS/power crash consistency, production DNS/TLS egress, real-provider OAuth
  behavior, and cross-platform behavior remain unverified;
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

## Follow-up findings, 2026-11-03

This remains an internal review. Two concrete fail-closed gaps now have
reproducers and need owner decisions before a code-contract change:

- **P-04 IPv6 destination filtering.** The broker's `isPublicUnicast` accepts
  `3fff::1`, `5f00::1`, and `4000::1`; the first two are special-purpose or
  non-globally-reachable ranges, while the third lies outside the currently
  allocated `2000::/3` global-unicast range. The repro also confirms rejection
  of `2001:db8::1` and acceptance of a public IPv6 positive control. This can
  widen service-proxy egress. Reproducer:
  `/private/tmp/quoiner-m7-ipv6-review-repro-20261103.log`, SHA-256
  `ca25221cb9c7de882d3da783182e0b22b27990b94d97c80f06b39013dd2a7b4e`.
- **D6 Docker volume path validation.** `ensureDockerVolume` accepts an
  existing symlink or hard link at the sandbox-derived `.ext4` path and
  returns the unrelated synthetic host file as a writable VM disk. Reproducer:
  `/private/tmp/quoiner-m7-d6-volume-review-repro-20261103.log`, SHA-256
  `c6a985530ac7bea23f5d34656b09fd01c93d3278961feb6772c885deaeed46d6`.

Both findings have been disclosed to the owner for a fix-versus-contract
decision. Until then, do not describe P-04 or D6 as security-reviewed or M7
complete. No security-contract change has been made for either finding.

The new Windows daemon/SDK/CLI branches received a limited source inspection of
named-pipe ACLs, private state-directory checks, reparse-point rejection, and
exclusive lock handling. No additional finding was identified in that read;
this is not Windows runtime evidence or independent review. The latest local
Windows-target build/vet/test-compile/lint/vulnerability results and their
limitations are recorded in `PLAN.md`.

The native runtime source verifier had additional supply-chain bypasses: index
`skip-worktree`/`assume-unchanged` flags, Git worktree redirection, inherited
Git environment, configured filters, and ignored submodules could make `git
status` report clean while the build copied different source. Runtime PR #20
now binds checks to the copied worktree, sanitizes Git environment/config,
rejects hidden index flags and local filters, and rejects undeclared submodules.
Five synthetic old/new replays show the previous verifier accepted each case
and the updated one rejects each; a separate regression covers the filter
configuration. The two exact manifest-pinned upstream trees pass the updated
verifier. Commits `aaa3117` and `b7e2c7c` are pushed to PR #20; the latest
head `b7e2c7c` passed hosted CI run
[41539377723](https://github.com/quoiner/sandboxes-runtime/actions/runs/41539377723).
Raw replay, exact-source validation, and local gate evidence are in `PLAN.md`.
This closes only the identified source-verification paths; clean-room builds,
artifact signatures/provenance, and independent review remain open.
