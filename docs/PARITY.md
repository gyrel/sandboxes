# Historical baseline: ksbx v0.0.6 vs Docker sbx v0.50.1 (2026-10-31)

> This document is a dated audit of the 2026-10-31 artifacts. Its command name,
> release versions, findings, and “current complete audit” wording describe that
> snapshot only; they are not the current Rheic implementation or release
> status. The canonical CLI is now `rsbx`, and later releases changed many
> findings. For current implementation/validation status use [PLAN.md](PLAN.md)
> and [docs/EXECUTION-PLAN.md](docs/EXECUTION-PLAN.md). In particular, the
> historical state-only quickstart in this audit does not boot a VM; the current
> quick start documents the released macOS ARM64 VM path. Limited macOS ARM64
> VM-backed CLI lifecycle acceptance exists, while Windows WHP and Linux KVM
> remain unqualified. Do not use this historical audit by itself to claim parity.

## Scope and method

Released artifacts were tested side by side on macOS 27 ARM64:
`ksbx` v0.0.6 + `sandboxesd` v0.0.7 with the released patched gvproxy/nerdbox
runtime and `docker.io/library/alpine:3.22`; original `sbx` v0.50.1
(`ddb0268d…`) with its `docker/sandbox-templates:shell-docker` image. Tests used
only uniquely named owned sandboxes and temporary workspaces. `my-sandbox` was
not modified or removed. Raw outputs and a manifest are in
`/private/tmp/ksbx-parity-audit.LMdiIC/evidence/` (manifest SHA-256
`5db875a028ef6e95031020384a5501467320820f79009279fd55b91ecf671a81`).

This is a behavioral audit, not a claim that every command was exercised. Rows
marked **help surface** come from the installed help text; rows marked **live**
were reproduced with owned resources. The released ksbx already includes the
policy-check fix (single IPv4 destination; empty protocol defaults to TCP).

## Critical / security-relevant differences

| ID | Observed difference | Evidence |
|---|---|---|
| P-01 | **Default network policy is opposite.** `sbx policy ls` reports `local-policy` allowing all network, filesystem read and filesystem write; `sbx policy check network` returned `Allowed` for an arbitrary public IP. `ksbx` defaults to deny with no rules and returned `denied: default deny`. | `policy-defaults.txt`, `policy-compare.txt` |
| P-02 | **Default egress works in sbx and not in ksbx.** Owned sbx sandbox fetched `https://example.com`; owned ksbx sandbox failed DNS (`bad address 'example.com'`). | `internet.sbx.*`, `internet.ours.*` |
| P-03 | **Policy model is smaller.** sbx has global/sandbox network policies, filesystem rules, HTTP methods/paths, domains, wildcards, CIDRs, IPv4/IPv6 and rule IDs; ksbx stores only per-sandbox IPv4 CIDR/protocol/port allow/deny rules. | `policy-compare.txt`, `help-diff.txt` |
| P-04 | **Service secrets and broker are absent.** `sbx secret ls` shows global service secrets and OAuth configuration; ksbx is registry-credential-only and never injects a service secret or proxies authenticated API traffic. | `secret ls` live output; README/PLAN |
| P-05 | **Agent isolation differs.** ksbx supports only the shell agent on Alpine; sbx ships built-in agent templates (claude, codex, copilot, cursor, devin, docker-agent, droid, gemini, kiro, opencode, shell) with agent-specific images and tooling. | `help-diff.txt`, `defaults.txt` |
| P-06 | **Guest Docker Engine is absent.** sbx's shell template is Ubuntu with Python/curl and Docker-oriented tooling; ksbx's Alpine guest has BusyBox `nc`/`wget` and no Docker Engine. | `defaults.txt`, live probe |
| P-07 | **Default resources differ by an order of magnitude.** Owned sbx shell sandbox: 14 CPU / 18 GiB. Owned ksbx: 2 CPU / 1024 MiB. | `sbx-create.out`, `ls-compare.txt`, `defaults.txt` |

## High-impact behavioral differences

| ID | Observed difference | Evidence |
|---|---|---|
| P-10 | **`run -e` persistence.** `sbx run -d -e PARITY_BAKED=baked shell …` followed by `sbx exec … printf "$PARITY_BAKED"` prints `baked`; ksbx prints empty because `-e` applies only to the attached session and is lost with `--detach`. | `run-env.txt` |
| P-11 | **Run reuse/prompt.** sbx prompts to reuse an existing sandbox when no `--name` is given (and `--new` skips the prompt); ksbx always creates a new sandbox. In a non-TTY with stdin `/dev/null`, sbx stayed attached to the interactive shell, while ksbx exited 0 on stdin EOF. | live run comparison; `sbx run --help` |
| P-12 | **Single-file read-only workspaces.** sbx accepts `DIR DIR/hold.txt:ro` and holds that file out of the writable workspace; ksbx rejects it with `workspace … is not a directory`. | `single-file-ro.txt` |
| P-13 | **Run/create flags and images.** sbx supports `-p/--publish`, `-t/--template`, `-v/--volume`, `--new`, `-e` at create, and `--clone`; ksbx lacks these (it has `--publish` long-only, `--image`, `--cpus`, `--rm`, `--env-file`, `--allow-network`, `--deny-network`). | `help-diff.txt`, `surface.json` |
| P-14 | **Default/auto names and IDs.** sbx derives `shell-<workspace-basename>` and uses UUID sandbox IDs; ksbx uses `shell-<8 hex>` and `sb_<hex>`. | `defaults.txt`, live `run` |
| P-15 | **`exec` non-executable path.** `ksbx exec … /etc/passwd` exits 126; `sbx exec` exits 127 with the same OCI message. Missing executable is 127 in both. | `exec_notexec.json`, `exec_missing.json` |
| P-16 | **`exec` error stream.** ksbx writes the start-failure message to stderr; sbx writes it to stdout; both return 127 for a missing command. | `exec_missing.json` |
| P-17 | **`ports --unpublish` grammar.** sbx accepts a bare guest port (`--unpublish 8080`) and proceeds to resolve the sandbox/mapping; ksbx rejects it at parse time with `unpublish must be HOST:GUEST[/tcp]`. | live output; `help-diff.txt` |
| P-18 | **Port model/JSON/table.** sbx exposes `host_ip`, `host_port`, `sandbox_port`, protocol `tcp4`; ksbx exposes `host`, `guest`, protocol `tcp`. sbx supports host IPs, tcp6/udp6; ksbx is loopback-only tcp/udp. | `ports-*.out`, `ports-*.json` |
| P-19 | **Port operation UX.** sbx prints `Published 127.0.0.1:PORT -> GUEST/tcp4` and `Unpublish requested …`; ksbx prints only `updated ports for … (N)`. | `ports-eph.*`, `ports-unpub.*` |
| P-20 | **Policy command grammar.** sbx uses `policy allow|deny|rm network`, global or `--sandbox`, with domains/wildcards/rule IDs; ksbx uses `policy allow|deny|rm SANDBOX CIDR[:PORT]` and has no network subcommand/global default. | `policy-compare.txt`, `help-diff.txt` |
| P-21 | **Policy output.** sbx prints NETWORK/FILESYSTEM sections and rich JSON (`rules`, `policy_id`, `scope`, `resource_type`, `provenance`, `actions`); ksbx prints `No policy rules (default deny)` and an array of `{action,protocol,cidr,port}`. | `policy-compare.txt`, `policy-defaults.txt` |
| P-22 | **`ls` JSON/table.** ksbx adds `image`, `ports`, `allow`, `deny`, `cpus`, `memory_mib`, `generation`, `updated_at`; sbx emits only name/id/agent/status/last_used_at/workspaces/created_at/detached. Table headers/status symbols/mode formatting differ. | `ls-compare.txt`, `table-lifecycle.txt` |
| P-23 | **Lifecycle UX.** sbx has no `start` command (reattach/restart via `run --name`); ksbx has `start` and `wait`/`get` extras. `stop`/`rm` print human results in sbx, operation records in ksbx. | `table-lifecycle.txt`, `surface.json` |

## Medium/low differences

| ID | Observed difference | Evidence |
|---|---|---|
| P-30 | `ksbx --help` shows only the socket flag; subcommand help is empty for `create`, `create -h`, `prune`, `rm`; `completion --help` is treated as a shell name. sbx has full Cobra help for every command. | `help-diff.txt`, `surface.json` |
| P-31 | `version` prints `0.0.6`; `--format json`/`--json` are ignored. sbx prints version/revision and a client/server JSON object with API version. | `version.txt` |
| P-32 | `diagnose` reports 3 lines (socket/daemon/counts); sbx reports installation, platform, storage, connection, policy and 17 checks. | `diagnose.txt` |
| P-33 | `completion bash` is a 5-line static word list; sbx emits a 426-line Cobra completion script. | `completion.ours`, `completion.sbx` |
| P-34 | Invalid flag exits 2 in ksbx (`ksbx ls: flag provided…`) and 1 in sbx (`error: unknown flag…`, `try … --help`). Error quoting/prefixes differ; `get` is an extra ksbx command. | `surface.json`, `help-flags-errors.txt` |
| P-35 | `cp -L` outside a workspace is refused by both, but messages differ (`openat … path escapes from parent` vs a workspace-specific explanation). | `cp_follow_escape.json` |
| P-36 | `prune --dry-run` renders `ID/NAME/STATE`; sbx renders `Would remove N stopped sandboxes` with AGENT/STOPPED/WORKSPACE. | live prune output |
| P-37 | `cp` ownership/xattrs/sparse-file preservation was not established; ksbx extraction sanitizes modes/ownership and rejects symlinks/hardlinks/special files. | source/tests |
| P-38 | `secret ls` columns/scopes differ (registry-only vs service+registry); no `secret import`, `--ref`, `--command`, OAuth service secrets. | live output, help |
| P-39 | Missing command families: attach, move, ttl, daemon, mcp, reset, settings, template, tui, volume, env, kit, setup, skills. ksbx has no cloud/TUI surface. | `help-diff.txt`, `surface.json` |

## Behaviors that matched in this audit

- `exec` env (`-e`), host-env bare key, numeric user, user name, workdir, exit 42, missing command 127, SIGTERM 143.
- `cp` host→guest file into an existing guest directory, guest→host file, directory copy, existing-directory placement, `-L` safe link, and workspace escape refusal.
- Dynamic TCP port publish/unpublish and ephemeral allocation (both sides); ksbx additionally covers UDP, but schema differs.
- JSON core fields `name`, `id`, `agent`, `status`, `last_used_at`, `workspaces`, `created_at`, `detached` for `ls`.
- `create`/`run` mountless, workspace selection, `:ro` directory, `--name`, detach, stop/rm.
- `policy` per-sandbox live add/remove in ksbx works, but the policy model and default differ as above.

## Not established / not exercised

- Interactive TUI, PTY resize/signal forwarding, SSH, agent prompt UX.
- Agents/kits/templates/settings/mcp/volume/ttl/move/cloud.
- Guest Docker Engine, registry pull broker, service-secret proxy, filesystem policy, approvals.
- Cross-platform Linux behavior and M7 supply-chain/signing gates.

**Bottom line:** ksbx v0.0.6 is a working local sandbox CLI/runtime, but it is not behaviorally equivalent to sbx v0.50.1. The largest gaps are the opposite default network policy, missing service secrets/agents/kits/Docker Engine, different default resources/image, and divergent policy/ports/help/version/JSON contracts. The list above is the current complete audit (31 findings); it supersedes earlier partial parity claims.


---

# Parity fix checklist

Baseline: released `ksbx v0.0.6` / `sandboxesd v0.0.7` vs `sbx v0.50.1`.
Rule: each item needs a failing reproduction, a focused test, then a live check
where safe; no security weakening without an explicit decision.

## P0 — blockers / security-contract decisions

- [x] **P-01 default network policy**: D1=C implemented across API v0.0.6/core v0.0.6/SDK v0.0.7/daemon v0.0.11/CLI v0.0.11. Global `policy init allow-all|balanced|deny-all`, per-create `--policy-profile`, normalized profile stored in sandbox metadata and shown in `ls`/`get`. Filesystem policy remains open (P-03).
- [~] **P-02 default egress/DNS**: released CLI/daemon v0.0.19+ add strict `dns.upstream`, `default_policy_profile`, domain rules and DNS-bound egress. Released runtime v0.0.16 (refreshed gvproxy patch) enforces SNI-bound TLS authorization with TTL-aware policy DNS: A/AAAA go only through the configured upstream (TCP retry for truncated UDP), bounded CNAME chains, min-TTL binding expiry, stale-binding revocation, deny precedence and audit with stable reason + policy rule ID. ECH, domain-only UDP and overlapping domain deny + direct IP allow are rejected. Live owned-VM matrix 2026-11-01 (23 steps, controlled TLS/DNS fixtures): allowed domain + SNI → ALLOWED; unlisted name on the same IP → DENIED; unlisted DNS → NORESOLVE; TTL=2 expiry → DENIED then re-resolve → ALLOWED; rebind to 192.0.2.66 revoked the old binding then restored on switch-back; invalid TLS bytes, DoT/853 and UDP/443 returned 0 bytes; guest has no global IPv6. Audit lines carry `reason=flow-allowed|denied-by-rule|tls-name-denied` and the matched `rule=rul_…`. Evidence `/private/tmp/ksbx-egress-v3-evidence.b6c74987` (README + SHA256SUMS, patch `f16f2275…`). CNAME chains are covered live: an exact rule for `cname.example.test` resolved through a controlled `ttl.example.test` chain and the SNI probe was allowed with a rule-ID audit; a malformed ClientHello failed closed as `tls-hello-invalid`. A killed gateway is now detected: the daemon stops the sandbox, cleans stale sockets, and `start` + `exec` work again (gateway v0.0.10/daemon v0.0.27+). A failed create removes its partial container (runtime v0.0.17/daemon v0.0.28), so a retry does not hit "container already exists". Remaining: HTTP Host/method/path/query, ECH, DoH/DoT detection and IPv6 enforcement. Not a parity claim.

- [~] **P-03 policy model**: network v2 is implemented with domains/wildcards/globs, ports, global+sandbox scope, rule IDs, provenance and rich output; workspace filesystem read/write rules are reported and checkable (CLI v0.0.21), with read-only mounts enforced. IP literals are now stored as `/32` CIDR rules and rejected as domain rules in CLI, daemon, gateway and gvproxy, so an explicit IP deny cannot become a silently dead rule (CLI v0.0.32, daemon v0.0.26). `--deny-write PATH` adds read-only subpath mounts; HTTP method/path/query rules, global filesystem rules, IPv6 CIDRs and ECH remain open.

  Released gateway v0.0.8 and runtime v0.0.14 align `?` and character-class
  matching for covered domain patterns and reject UDP domain rules and
  overlapping domain denies/IP allows. Local `policy check` is still a rule simulation; it does not
  establish DNS bindings or inspect TLS traffic. This is not parity validation.
- [~] **P-04 service secrets/broker**: host-keychain storage, scopes, import/list/rm and cleanup are released. Direct `${secret:service}` guest environment expansion is rejected by merged CLI/daemon changes; use a supported host proxy route. Multi-service routes and DNS/CIDR, vault/index rollback, and removal-order fixes are merged in runtime PR #28, daemon PR #44, and CLI PR #41. Fixed-provider `--ref` and explicitly opted-in host-shell `--command` are implemented only in local API/SDK/daemon/CLI feature worktrees; fresh unit/race tests, two 30-second fuzz targets, build/vet/strict-lint and govulncheck evidence pass. PR CI/review and unpublished API/SDK v0.0.16 remain open; no provider-backed or owned-VM runtime acceptance, Windows runtime validation, or independent review is claimed. OAuth adapters, request-level audit and same-platform `sbx` comparison remain open.
- [~] **P-05 kimi agent image**: historical released-tag E2E passed with digest `sha256:b81684d2216bfa6b5a99872ee3917cf6e25e039bf5a61d47171ebcaaf0a46203`. The old `ghcr.io/rheic` path now returns `not found`; the same digest is available at `ghcr.io/quoiner/sandbox-kimi:0.43.0`. CLI PR #35 updates its registry and publication workflows; released CLI v0.0.12 still needs a follow-up release to consume the new path. Other agents remain preview/unsupported.
- [x] **P-06 guest Docker Engine (sbx-exact storage, final codex path)**: runtime v0.0.12 / daemon v0.0.16 / CLI v0.0.18. Ext4 block volume for `/var/lib/docker` (10 GiB default, `DOCKER_SANDBOXES_DOCKER_SIZE`, 512 MiB minimum), overlayfs, label auto-detect, volume delete. Live: `/dev/vdd` ext4 2 GiB, Docker 29.9.2 overlayfs, `docker run hello-world`, stop/start, cleanup PASS. Codex remains deny-all like sbx. Remaining: security review and broader image/kits.
- [x] **P-07 default resources**: released in daemon v0.0.10: CPU = logical host count (1..64), memory = 50% host (512 MiB..32 GiB); explicit overrides win. Live state-only: 14 CPU / 18432 MiB. Evidence `/private/tmp/ksbx-resource-evidence.gOwWAQ` manifest `15e3a23367dc7014ed7337853314af9b175ec47deafcf7e84247cf701f45e22f`.

## P1 — behavioral fixes suitable for the next local release

- [x] **P-10 `run -e` persistence**: released in API v0.0.5, SDK v0.0.6, runtime v0.0.8, daemon v0.0.9, CLI v0.0.8. Env is baked into the container spec (not SQLite), inherited by exec, survives stop/start; exec overrides win. Evidence `/private/tmp/ksbx-release-env-evidence.8KTKls` manifest `e65c1b90b0a280e1b476c87a2588a5a6d4405021991934dccee1ad3f27d8157f`.
- [x] **P-11 run reuse/prompt + non-TTY behavior**: implemented on branch `feature/parity-batch-2` (CLI). Auto-named runs derive `<agent>-<workspace-basename>`; an existing derived sandbox is reused (prompt on a terminal, deterministic reuse without one); `--new` always creates fresh. A non-terminal stdin such as `/dev/null` keeps the session attached instead of exiting on immediate EOF; pipes and redirected files still close on EOF. Live VM verified; evidence `/tmp/klorq-review/evidence` (`SHA256SUMS`, `2445ade1…`).
- [x] **P-12 single-file RO workspaces**: implemented in [CLI PR #4](https://github.com/QUOINER/sandboxes-cli/pull/4) (merged); `FILE:ro` accepted, `FILE`/`:rw` rejected; live VM verified read + `Read-only file system` write failure. Evidence `/private/tmp/ksbx-rofile-evidence.iKfiF2` manifest `cd4732de9e0c554daeb093a57573e1a1fd8ef206f4fdd4543360a76c6bbc76b0`.
- [~] **P-13 missing flags**: `-p/--publish` and `-t/--template` (alias for `--image`) implemented on `feature/parity-batch-2` for `create` and `run`; `--new` shipped with P-11. Remaining: `-v/--volume` and `--clone` (Docker sbx marks `-v` cloud-only; `--clone` needs git-clone runtime support) — documented local-subset gap.
- [~] **P-14 names/IDs**: auto-names now derive `<agent>-<workspace-basename>` on `feature/parity-batch-2` (live verified: `shell-ws-b2`). IDs remain `sb_<hex>` — decision recorded: keep the stable Rheic ID contract; sbx-compatible UUIDs remain open.
- [x] **P-15/P-16 exec exit/stream**: implemented in [runtime PR #7](https://github.com/QUOINER/sandboxes-runtime/pull/7) (merged); non-executable now 127 and start error goes to stdout. Live released VM recheck: `/etc/passwd` returned 127 and the OCI message was on stdout; evidence `/private/tmp/ksbx-release-env-evidence.8KTKls`.
- [x] **P-17/P-18/P-19 ports**: released. CLI v0.0.14 (SDK v0.0.8, daemon v0.0.13) supports loopback `HOST_IP`, `tcp/tcp4/tcp6/udp/udp4/udp6`, bracketed IPv6, ephemeral per loopback IP; non-loopback/public bind remains fail-closed. Live VM E2E: v4/v6 create-time TCP publish (released tags), plus prior dynamic UDP/TCP, ephemeral, stop/start, cleanup. Evidence `/private/tmp/ksbx-d7-release-evidence.ZlRSUr` manifest `a82e2a4b73ac88d7ff1836e9bfa418612af8585447e0bb3ff5e3f18e45368e19`; prior dynamic evidence `/tmp/klorq-d7-live-evidence-d7ports750bb965`.
- [~] **P-20/P-21 policy CLI/output**: released CLI v0.0.19 supports `policy allow|deny|rm|check network [--sandbox NAME]`, global rules, domains/wildcards/globs, IPv4 CIDR/port, deny-wins, live reapply, `rule_id`, `scope`, `resource_type`, `provenance` and table/JSON/YAML. Workspace filesystem rules and `--deny-write` are released in CLI v0.0.21–v0.0.26 with live E2E. Released API v0.0.11 / SDK v0.0.11 / gateway v0.0.9 / daemon v0.0.26 / CLI v0.0.32 route network checks through the daemon CheckPolicy RPC backed by the gateway matcher (deny precedence identical to enforcement, bare host defaults to 443, URL contributes host/port only, legacy grammar keeps explicit protocol). The check is still a simulation of stored rules, not a running-gateway decision; domain targets only match domain rules (a CIDR-only allow-all profile denies domain checks). Released-tag state-only smoke passed (global/sandbox allow, deny, missing-sandbox, port/protocol mismatch); a found bug (global profile rules ignored in sandbox-less check) was fixed in daemon v0.0.25. Evidence `/private/tmp/klorq-pc-smoke` manifest `9554e5634e1498b325e417a4808c186d91e4ee2edddb2abb184991022380b549` (daemon), `534276861fc2f0b54ca16c27d7146ec6d3d03161019c217f5455f08a3e9c9392` (ksbx), smoke log `2066f168b563ad2235ad459b861710cc5004d62c6445eca0db7f2bafbe76f1f0`. Full output/command compatibility, HTTP methods/paths and global filesystem rules remain open.
- [~] **P-22 ls JSON**: decision recorded on `feature/parity-batch-2`: keep the additive superset — every Docker sbx core field (`name`, `id`, `agent`, `status`, `last_used_at`, `workspaces`, `created_at`, `detached`) matches by name; Rheic-only fields (`image`, `ports`, `allow`, `deny`, `cpus`, `memory_mib`, `generation`, `updated_at`) stay for tooling.
- [x] **P-23 lifecycle UX**: `create` prints the sbx-style SANDBOX block plus `Created sandbox X`; `stop`/`rm` print `Stopped sandbox X` / `Removed sandbox X` per target in table format; `--format json|yaml` keeps machine operation records. Live VM verified.

## P2 — UX/contract polish

- [x] **P-30 help**: root/subcommand usage implemented in [CLI PR #5](https://github.com/QUOINER/sandboxes-cli/pull/5) (merged); verified with unit tests and built binary.
- [x] **P-31 version**: `version [--format text|json|yaml] [--json]` on `feature/parity-batch-2` with client `{version, revision}` and server `{state, version, api_version}` (new `GetVersion` RPC across api/sdk/daemon/cli; daemon reports `v0.0.9`, api `0.0.5`). Makefile injects the commit via ldflags. Live verified.
- [x] **P-32 diagnose**: sectioned report (INSTALLATION / CONNECTION / SANDBOXES / POLICY) with `--format json|yaml`, daemon version and API contract version. Live verified.
- [x] **P-33 completion**: generated per-command scripts for bash/zsh/fish/powershell (45-line bash script with subcommand and flag completion) replace the 5-line static list.
- [x] **P-34 errors/exit codes**: unknown flags exit 1 with `error: unknown flag: --x` + `  try: ksbx <cmd> --help` across all commands (including the hand-rolled `run` parser); other parse failures stay exit 2. Live verified.
- [x] **P-35 cp error text**: raw `path escapes from parent` refusals are wrapped with the sandbox workspace list and an explanation. Unit-tested.
- [x] **P-36 prune output**: `--dry-run` renders `Would remove N stopped sandboxes:` with a SANDBOX/AGENT/STOPPED/WORKSPACE table; the confirmed prune renders `Removed N stopped sandboxes:` with the same table. Live verified.
- [x] **P-37 cp metadata**: documented and tested sanitize contract (payload and permission bits preserved, setuid/setgid stripped; ownership/xattrs/times/sparse/links/specials dropped). See `docs/P-37-CP-METADATA.md`; not full metadata parity.
- [~] **P-38 secret surface**: service `set/ls/rm/import` and registry credentials share one host-keychain surface. `${secret:service}` is rejected because it exposes credentials to guest processes. `--ref` and explicit `--command` are implemented in unpublished local API/SDK/daemon/CLI worktrees; source tests, four-module race suites, fuzz, build/vet/lint and govulncheck pass. Same-version `secret set --help` comparison passed for implemented source/registry scope flags; `--registry-auth-endpoint` remains unsupported. No PR CI or provider-backed runtime acceptance has run. Generic OAuth, custom placeholders, same-platform runtime validation and independent security review remain open.
- [~] **P-39 missing command families**: `attach`, `settings`, `kit` (local, including host-side git workspace seeds), service-secret commands, `daemon status`, `template ls/inspect` and sandbox-only `reset` are released; cloud/UI families fail closed with an explicit reason. Functional `move/ttl/mcp/template/tui/volume/env/setup/skills` remain open; cloud commands stay blocked without a tenant.

## Verification recipe

```sh
# per module, released tags
GOWORK=off go test -race -count=1 ./...
GOWORK=off go vet ./...
GOWORK=off golangci-lint run ./...

# side-by-side smoke
./scripts/parity-smoke.sh   # to be added with the first fix
```

Every checked item: add raw output under a dated evidence directory, record the
binary hashes, remove owned sandboxes in `finally`, and update this checklist.


## Current fix batch (2026-10-31)

Released: CLI v0.0.8, runtime v0.0.8, daemon v0.0.9, API v0.0.5, SDK v0.0.6. CI green on release PRs; `main` CI checked separately.
- CLI PR #4 — P-12 single-file RO workspaces (live VM verified).
- CLI PR #5 — P-30 non-empty help.
- Runtime PR #7 — P-15/P-16 exec 127 + stdout start-error stream (live verified in runtime v0.0.8).

P-10, P-17/P-18/P-19 are released. P-05 kimi has a historical successful E2E, but its old registry path was removed by the organization rename; CLI PR #35 updates it to the current path. Next active workstream is D6 guest Docker Engine, then D2/D2b/D4. P-01/P-02 default network policy remains fail-closed; profiles are opt-in.

## Fix batch 2026-10-31 (second, unreleased)

Branch `feature/parity-batch-2` in sandboxes-api, sandboxes-go-sdk, sandboxes-daemon, sandboxes-cli. Not tagged/pushed; awaiting release decision.
- API: additive `SandboxService.GetVersion` RPC (proto + regenerated bindings + `version.SourceSHA256` refresh; `version.Version` aligned to the current tag 0.0.5).
- SDK: optional-provider `VersionService` with `VersionInfo{Version, APIVersion}` and bufconn fake tests.
- Daemon: `GetVersion` handler reporting daemon and contract versions.
- CLI: P-11 (reuse prompt, `--new`, non-TTY attach model), P-13 (`-p`, `-t`), P-14 (derived auto-names), P-20 (policy `network` grammar), P-23 (human lifecycle output), P-31 (version formats), P-32 (sectioned diagnose), P-33 (generated completion), P-34 (unknown-flag exit 1 + shared format), P-35 (cp escape context), P-36 (prune narrative).
- Verification: `gofmt`/`go vet`/`golangci-lint` 0 issues and `-race` tests green in all four modules; live VM side-by-side against sbx v0.50.1 passed for every fixed behavior. Evidence `/tmp/klorq-review/evidence/` with `SHA256SUMS`; binaries `ksbx f2fcf2b4…`, `sandboxesd 8b68dbb4…`.
- Notes: live guest networking was verified in the no-gvproxy configuration; the self-built rootfs netns plumbing blocker from the earlier comparison (crun/paring, M0) still stands, so `policy allow` against a live network engine and port publishing remain unverified. `my-sandbox` untouched; all owned sandboxes and processes cleaned up.


## P-10 release train

- API v0.0.5 — create-time env field.
- SDK v0.0.6 — `CreateRequest.Env`.
- Runtime v0.0.8 — env in runtime config + P-15/P-16.
- Daemon v0.0.9 — env validation, no SQLite persistence.
- CLI v0.0.8 — `create -e/--env`, baked `run -e`, P-12/P-30.
- Released-tag E2E: env visible in exec, exec override wins, stop/start retains env, no env values in SQLite; P-12 RO file and P-15/P-16 rechecked on the released binaries.


## P-17/P-18/P-19 release

- CLI v0.0.9: `--unpublish [HOST:]GUEST`, `host_ip`/`host_port`/`sandbox_port`, `tcp4`/`udp4`, `Published …` / `Unpublish requested …`.
- Live E2E verified explicit and ephemeral publish, JSON/table, bare-guest unpublish.
- P-18 loopback IPv4/IPv6 is released; non-loopback/public bind remains fail-closed pending explicit approval.

## Roadmap to close the remaining findings

Full plan with decisions, acceptance criteria, estimates and risks:
[PLAN.md §14](PLAN.md#14-план-закрытия-оставшихся-parity-расхождений).

Decision gates (must be explicit before code):
- **D1** default network policy: keep deny-all, allow-all parity, or profiles
  (`deny-all` default + `balanced`/`sbx-compat` opt-in — recommended).
- **D2** policy scope: network v1 + filesystem v1, HTTP later.
- **D3** default resources: host-derived sizing with clamp vs fixed.
- **D4** secrets: registry-only vs service broker.
- **D5** agents/kits: pinned images and kit scope.
- **D6** guest Docker Engine: go, parity with sbx; dedicated privileged profile, no host socket.
- **D7** ports: loopback IPv4 vs host-IP/IPv6.
- **D8** cp metadata: sanitize vs partial preservation.
- **D9** command families: local vs cloud/TUI.

Execution order:
1. D1–D3 decisions; M0 rootfs/netns + live gvproxy (policy allow and ports).
2. P-07 resources; P-18 host-IP/IPv6/ports contract.
3. Policy v2 + P-21 rich JSON + P-01/P-02/P-03 profiles/DNS.
4. P-04/P-38 secrets broker and command surface.
5. P-05/P-39 agents, kits, templates and local command families.
6. P-37 cp metadata; P-06 nested Docker; M7 hardening.

M0 exit criterion: `policy allow` reaches a controlled fixture through the live
gvproxy and TCP/UDP publishing works on the self-built rootfs; otherwise M0 stays
blocked and P-06/P-18 live claims are not made.

**M0 live baseline — 2026-10-31:** with `/private/tmp/klorq-rootfs-patched.erofs`
and the released daemon/gvproxy, the guest booted with netns/eth0 and no
`protocol not supported`; default-deny worked, `policy allow
192.168.127.254/32:18200` initially failed because gvproxy evaluated policy after
host NAT, and passed after the runtime v0.0.9 pre-NAT fix; audit records the
guest-visible destination. TCP `18201:8080` and UDP `18202:8082/udp` publishing
worked. Evidence `/private/tmp/ksbx-m0-evidence.8rfGUE` manifest
`ebc3d173e0a0e09e1e5eabcf93bf1052430c9e74067fa17b62b74ca068913b36`.
Clean-room rebuild of the rootfs from the pinned recipe is still open.


## Execution update — profiles (2026-10-31)

CLI v0.0.10 adds opt-in network profiles:
- `deny-all` (default), `balanced` (TCP 80/443/53 + UDP 53), `sbx-compat`
  (all IPv4 TCP/UDP).
- Explicit allow rules merge; explicit deny wins.
- Live: default deny; `sbx-compat` and `balanced` reached `https://example.com`
  with an explicit host DNS upstream; no DNS upstream returns REFUSED.
- Evidence `/private/tmp/ksbx-profile-evidence.txG25P`, manifest
  `bde3c04da05a01c6abd138311a6e07aab8938948b9b3ccb3ad0822cb9b44fff9`.
- Limits: network only; filesystem/HTTP policy, domain-aware DNS and default
  allow-all parity remain open.

## Execution update — M0 and P-07 (2026-10-31)

- **D1** adopted as profiles: `deny-all` remains default; `balanced`/`sbx-compat`
  are opt-in. Default was not weakened.
- **D2** adopted: network + filesystem policy v1; HTTP later.
- **D3** adopted and implemented as daemon v0.0.10.
- **M0 live gap closed** for policy allow and TCP/UDP publishing on the self-built
  rootfs; the runtime v0.0.9 patch evaluates policy before host NAT.
- **P-07 closed** in daemon v0.0.10.
- Remaining: clean-room rootfs build, D1 profile commands, P-01/P-02 actual
  profile/DNS implementation, P-18 live VM validation/release and non-loopback
  host-IP approval, P-37–P-39.


## Execution update — D1 global profiles and metadata (2026-10-31)

- API v0.0.6: `policy_profile` on create/sandbox; `GetPolicyProfile`/`SetPolicyProfile`.
- Core v0.0.6: `Meta.PolicyProfile`.
- SDK v0.0.7: profile field + policy methods.
- Daemon v0.0.11: settings table, global default, profile-to-rules resolution, metadata persistence.
- CLI v0.0.11: `policy init`, `policy profile [ls]`, profile in `ls`/`get`.
- Released-tag E2E: global `allow-all` applies two rules; sandbox JSON shows `policy_profile: allow-all`; `get` prints it.
- Evidence `/private/tmp/ksbx-rel-prof-evidence.kNIFET` (manifest `2b87512a3e3f4d7e88585c790328e6696dbd73c7cefa99e69661e9187ac95cf8`).
- Limits: network-only profiles; filesystem/HTTP policy, domain-aware DNS, and full `policy allow network` syntax remain open.


## Execution update — kimi agent (2026-11-01)

- Embedded agent registry merged (CLI PR #10): available/preview/unsupported.
- `kimi` is the first non-shell agent; the historical CLI v0.0.12 reference was `ghcr.io/rheic/sandbox-kimi:0.43.0`.
- CLI v0.0.12 released.
- Historical released-tag E2E: `ksbx run -d kimi` pulled the former image path, metadata `agent=kimi`, `image=ghcr.io/rheic/sandbox-kimi:0.43.0`; `exec kimi --version` → `kimi, version 0.43`. As of 2026-11-03 the former path returns `not found`; the image digest is available at `ghcr.io/quoiner/sandbox-kimi:0.43.0`. CLI PR #35 migrates the pinned reference; a released CLI update remains required.
- Evidence `/private/tmp/ksbx-kimi-release-evidence.H2FXas`, manifest `6900715dd3e8b08cb147cc2980c2ee4541547945322dde7dd1705b26f955fbe1`.
- Remaining: codex/gemini/opencode preview, all other agents, kits/templates, auth via secrets broker.


## D7 release (2026-11-01)

- API v0.0.7, core v0.0.7, gateway v0.0.5, runtime v0.0.10, SDK v0.0.8, daemon v0.0.13, CLI v0.0.14.
- Loopback `HOST_IP`, `tcp/tcp4/tcp6/udp/udp4/udp6`, bracketed IPv6, ephemeral per IP.
- Released-tag live E2E: `127.0.0.1:18090:8080/tcp4` + `[::1]:18091:8080/tcp6` both served the guest response; cleanup verified.
- Evidence `/private/tmp/ksbx-d7-release-evidence.ZlRSUr`, manifest `a82e2a4b73ac88d7ff1836e9bfa418612af8585447e0bb3ff5e3f18e45368e19`.


## P-05 agent follow-up — 2026-11-06

The local CLI feature branch `feature/P-05-agent-availability` now makes all eleven Docker `sbx v0.50.1` built-in agent names launchable from digest-pinned multi-platform images and exposes `rsbx agents list`. All remain `preview`; this means launch configuration exists, not that provider login, VM startup, agent execution, or parity passed. Host-proxy API-key routes now cover Anthropic/OpenAI, Google, GitHub Copilot, Cursor, Factory Droid, and the configured OpenCode/Docker Agent provider set. OAuth and account-login gaps remain for Claude subscription, Cursor/Droid, Devin, Google account/Vertex, and Kiro.

A table-driven CLI contract test now fixes the configured default argv and Docker-style `--` behavior for all eleven built-ins. The test validates Rheic's configured matrix; it does not establish that each command exactly matches the pinned Docker binary. Owned macOS arm64 VM probes launched the pinned Docker shell built-in and Gemini CLI image; the shell fixture printed `P05_SHELL_AGENT_OK`, Gemini printed version `0.65.0` with a synthetic invalid key override, both exited 0, and cleanup through `--rm` left `rsbx ls` empty. No provider endpoint, credential, or account was accessed. Remaining acceptance: per-agent live auth/prompt/stop-start-cleanup on an owned VM, exact same-version Docker argv and guest-state comparison, image license/NOTICE/SBOM review, and independent security review. Local implementation and validation evidence is in `PLAN.md` and `docs/REVERSE-ENGINEERING.md`; no full agent parity is claimed.


**P-05 live agent slice — 2026-11-06:** CLI → daemon → isolated containerd → macOS arm64 VM boot passed with pinned Docker shell and Gemini images. The shell fixture returned `P05_SHELL_AGENT_OK`; Gemini CLI `--version` returned `0.65.0` with a synthetic invalid key override and no provider call. Both exited 0 and `rsbx ls` returned `[]` after `--rm`. The first try exposed a containerd short-name bug (`docker/sandbox-templates` resolved to host `docker`); all built-in image refs now specify `docker.io/docker`. All eleven built-ins remain `preview` until per-agent auth/prompt/lifecycle/cleanup, licensing/SBOM, exact `sbx v0.50.1` comparison and independent security review pass. Evidence is recorded in `PLAN.md`.

**P-05 same-version CLI surface check — 2026-11-06:** Installed Docker binary identifies as `sbx v0.50.1` (SHA-256 in `PLAN.md`). `sbx run --help` lists the same eleven built-in agent names as Rheic `rsbx agents list`; Rheic marks all as preview and this does not show agent runtime parity. Rheic `run --help` now explains its implemented local reuse, prompts, `--new`, detach, workspace and agent-argument behavior, and states cloud/remote kits are unsupported. The Docker help also describes cloud and kit forms that Rheic does not provide. Rheic PR #42 includes this help update at commit `9573452`, with all CI checks green. This was a no-sandbox command-surface probe; live Docker probing is unavailable on this host because `sbx` reports that it is not signed in, and the Rheic daemon is not running. No login was attempted and no existing sandbox was modified.
