# ADR-0009: Crash-safe create journal and ownership-verified recovery (runtime)

Status: Accepted (2026-11-24; owner: full scope incl. Network ownership tokens in one implementation train; markers allowed inside containerd bundle dirs, GC-tolerance verified via fault tests)
Requirement: P0.6 / GOV journal item (PLAN §5.1 P0.6, §5.6 item 2)
Deciders: architect session; owner approval required before implementation slice.

## Context

Daemon-level crash-safe create exists (daemon #111), but the runtime layer starts
containers/networks/FIFOs before any durable operation record survives a crash.
Restart recovery today removes stale sockets/PIDs by pathname checks; with the
P0.4 same-UID boundary unresolved, pathname-only removal is a known hazard.
A codex audit of the current code established:

- `ctr/backend.go create()` performs: id/generation allocation → run dir/FIFO dir →
  `startCreateNetwork` → spec assembly → proxy/skills validation → `client.Run`.
  Failures after `startCreateNetwork` but before `Run` now cannot leak the network
  (PR #85 reordered validation first), but resources created before the crash point
  (network, run-dir, FIFOs, container) have no durable record of intent.
- `runtime.Network` interface exposes Start/Stop only: no owner token, no enumeration
  of live attachments, no `Recover`.
- There is no `Recover(ctx, stateDir)` entry point in the runtime backend; the daemon
  reconciles from SQLite sandbox rows, not from on-disk runtime artifacts.

## Decision (proposal)

1. **Journal record per create attempt.** Before creating any external resource,
   the runtime writes `<stateDir>/journal/create-<id>.json` (atomic temp+fsync+rename
   + dir fsync): `{schema:1, id:<opaque create-id>, token:<crypto/rand 128bit>,
   phase:<pending|network|run|done>, resources:[{kind,native-id,path,marked:bool}],
   started_at}`. Phase transitions append via rewrite+rename. `done` removes the
   journal last, after all external resources are confirmed attached to the handle.
2. **Marker files as ownership proof.** Every filesystem resource the create path
   leaves behind (run-dir entries, FIFO dir, socket paths) receives a sibling marker
   `<name>.rheic-token` (0600) containing the journal token, written BEFORE the
   resource is exposed. Recovery deletes a resource only when its marker exists, is
   readable, matches the journal token, and the path resolves (openat, descriptor-
   relative, no symlink traversal) inside the runtime state/run roots.
3. **Network ownership token.** Extend `runtime.Network` with
   `Attach(ctx, id, token) (Attachment, error)` / `Owned(ctx, id) bool` semantics
   (naming TBD): the attachment carries the token so recovery can enumerate and stop
   only attachments this runtime created. Backends that cannot report ownership MUST
   return a distinct unsupported error (fail-closed: journal stays, operator notified;
   never blind-stop).
4. **Recover entry point.** `Backend.Recover(ctx) ([]Finding, error)` runs at daemon
   startup after containerd is up: for each journal, decide per phase — pending:
   remove marker-owned partials; network/run: stop/remove via owned handles;
   run: reconcile against containerd listing by label `rheic.create-id`;
   done-without-container: treat as leaked container, remove via the existing
   failed-create cleanup path with the same ownership checks. Findings are logged and
   persisted (count + ids, no paths) for daemon audit.
5. **Stale socket/PID hardening.** Replace pathname-based removal with: same-dir
   marker check + uid check + pid liveness via start-time comparison
   (Linux `/proc/<pid>/stat`, macOS `sysctl KERN_PROC_PID`; no match ⇒ leave file,
   report `unsupported-platform-verify` and require operator action). Lstat, refuse
   symlinks, descriptor-relative unlinkat with O_DIRECTORY handles.
6. **Retention / bloat.** Journals older than N days that cannot be reconciled are
   surfaced in `rsbx diagnose` output, never auto-deleted without marker proof.

## Consequences

- Positive: crash between any create steps leaves a machine-checkable intent record;
  recovery is provably scoped to owned resources; strengthens (does not replace) the
  P0.4 decision, which remains open.
- Cost: journal I/O on create hot path (2–4 fsyncs; acceptable vs VM boot time);
  Network interface change touches gateway/libkrun/nerdbox adapters (follow-up PRs
  per backend; unsupported fallback keeps behavior fail-closed).
- Testing: fault matrix (kill at every phase) becomes implementable deterministically;
  fuzz on journal parser required (regression seeds kept in testdata).

## Open questions for the owner

1. Ship phase 1 (journal + marker + Recover for filesystem resources only, network
   left as FINDING-not-touched) first, or design network tokens up front?
   Recommendation: phase 1 first (unblocks P0.6 evidence), phase 2 network tokens.
2. Marker placement convention inside containerd bundle dirs (may be validated by
   containerd GC) — tolerate an extra file per resource dir?
