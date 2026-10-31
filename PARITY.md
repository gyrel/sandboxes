# ksbx v0.0.6 vs Docker sbx v0.50.1 — parity audit (2026-10-31)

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

- [ ] **P-01 default network policy**: sbx allow-all network+filesystem vs ksbx deny-all network-only. **Requires explicit security decision** before changing; current deny-all is intentional fail-closed.
- [ ] **P-02 default egress/DNS**: make DNS/egress behavior explicit; depends on P-01.
- [ ] **P-03 policy model**: decide scope: network-only subset or full policy model (filesystem/HTTP/domains/rule IDs). Requires ADR/API work.
- [ ] **P-04 service secrets/broker**: not implemented; requires host broker design and approval.
- [ ] **P-05 agent images**: requires pinned agent images/auth contracts; cannot be closed by CLI alone.
- [ ] **P-06 guest Docker Engine**: requires nested-Docker/security design; blocked.
- [ ] **P-07 default resources**: decide whether to mirror host-derived defaults (14 CPU/18 GiB here) or keep fixed 2/1024 MiB; sizing is also a capacity policy decision.

## P1 — behavioral fixes suitable for the next local release

- [x] **P-10 `run -e` persistence**: released in API v0.0.5, SDK v0.0.6, runtime v0.0.8, daemon v0.0.9, CLI v0.0.8. Env is baked into the container spec (not SQLite), inherited by exec, survives stop/start; exec overrides win. Evidence `/private/tmp/ksbx-release-env-evidence.8KTKls` manifest `e65c1b90b0a280e1b476c87a2588a5a6d4405021991934dccee1ad3f27d8157f`.
- [x] **P-11 run reuse/prompt + non-TTY behavior**: implemented on branch `feature/parity-batch-2` (CLI). Auto-named runs derive `<agent>-<workspace-basename>`; an existing derived sandbox is reused (prompt on a terminal, deterministic reuse without one); `--new` always creates fresh. A non-terminal stdin such as `/dev/null` keeps the session attached instead of exiting on immediate EOF; pipes and redirected files still close on EOF. Live VM verified; evidence `/tmp/klorq-review/evidence` (`SHA256SUMS`, `2445ade1…`).
- [x] **P-12 single-file RO workspaces**: implemented in [CLI PR #4](https://github.com/KLORQ/sandboxes-cli/pull/4) (merged); `FILE:ro` accepted, `FILE`/`:rw` rejected; live VM verified read + `Read-only file system` write failure. Evidence `/private/tmp/ksbx-rofile-evidence.iKfiF2` manifest `cd4732de9e0c554daeb093a57573e1a1fd8ef206f4fdd4543360a76c6bbc76b0`.
- [~] **P-13 missing flags**: `-p/--publish` and `-t/--template` (alias for `--image`) implemented on `feature/parity-batch-2` for `create` and `run`; `--new` shipped with P-11. Remaining: `-v/--volume` and `--clone` (Docker sbx marks `-v` cloud-only; `--clone` needs git-clone runtime support) — documented local-subset gap.
- [~] **P-14 names/IDs**: auto-names now derive `<agent>-<workspace-basename>` on `feature/parity-batch-2` (live verified: `shell-ws-b2`). IDs remain `sb_<hex>` — decision recorded: keep the stable Klorq ID contract; sbx-compatible UUIDs remain open.
- [x] **P-15/P-16 exec exit/stream**: implemented in [runtime PR #7](https://github.com/KLORQ/sandboxes-runtime/pull/7) (merged); non-executable now 127 and start error goes to stdout. Live released VM recheck: `/etc/passwd` returned 127 and the OCI message was on stdout; evidence `/private/tmp/ksbx-release-env-evidence.8KTKls`.
- [x] **P-17/P-19 ports**: released in CLI v0.0.9: guest-only unpublish with ambiguity checks, sbx table/JSON fields and `tcp4`/`udp4`, publish/unpublish messages. P-18 is partial: schema/protocol aligned, but host-IP/tcp6/udp6 publishing remains unsupported. Evidence `/private/tmp/ksbx-ports-evidence.D28gQ5` manifest `ae33617d2fbd2702f381212d193b0f16dfc15aab2153ef0ba0a70b969ba7dfd7`.
- [~] **P-20/P-21 policy CLI/output**: `policy allow|deny|rm|check network [--sandbox NAME] …` grammar implemented on `feature/parity-batch-2`; `check network` accepts IPv4/IPv6[:PORT] and http(s) URLs, portless checks evaluate any-port with deny-wins. Global rules and domain/wildcard targets fail with explicit "not implemented by the local runtime" errors (depends on P-03); `policy ls` table prints a NETWORK section. Rich rule JSON (`policy_id`, `scope`, `resource_type`) still requires the P-03 API model.
- [~] **P-22 ls JSON**: decision recorded on `feature/parity-batch-2`: keep the additive superset — every Docker sbx core field (`name`, `id`, `agent`, `status`, `last_used_at`, `workspaces`, `created_at`, `detached`) matches by name; Klorq-only fields (`image`, `ports`, `allow`, `deny`, `cpus`, `memory_mib`, `generation`, `updated_at`) stay for tooling.
- [x] **P-23 lifecycle UX**: `create` prints the sbx-style SANDBOX block plus `Created sandbox X`; `stop`/`rm` print `Stopped sandbox X` / `Removed sandbox X` per target in table format; `--format json|yaml` keeps machine operation records. Live VM verified.

## P2 — UX/contract polish

- [x] **P-30 help**: root/subcommand usage implemented in [CLI PR #5](https://github.com/KLORQ/sandboxes-cli/pull/5) (merged); verified with unit tests and built binary.
- [x] **P-31 version**: `version [--format text|json|yaml] [--json]` on `feature/parity-batch-2` with client `{version, revision}` and server `{state, version, api_version}` (new `GetVersion` RPC across api/sdk/daemon/cli; daemon reports `v0.0.9`, api `0.0.5`). Makefile injects the commit via ldflags. Live verified.
- [x] **P-32 diagnose**: sectioned report (INSTALLATION / CONNECTION / SANDBOXES / POLICY) with `--format json|yaml`, daemon version and API contract version. Live verified.
- [x] **P-33 completion**: generated per-command scripts for bash/zsh/fish/powershell (45-line bash script with subcommand and flag completion) replace the 5-line static list.
- [x] **P-34 errors/exit codes**: unknown flags exit 1 with `error: unknown flag: --x` + `  try: ksbx <cmd> --help` across all commands (including the hand-rolled `run` parser); other parse failures stay exit 2. Live verified.
- [x] **P-35 cp error text**: raw `path escapes from parent` refusals are wrapped with the sandbox workspace list and an explanation. Unit-tested.
- [x] **P-36 prune output**: `--dry-run` renders `Would remove N stopped sandboxes:` with a SANDBOX/AGENT/STOPPED/WORKSPACE table; the confirmed prune renders `Removed N stopped sandboxes:` with the same table. Live verified.
- [ ] **P-37 cp metadata**: test/preserve ownership/xattrs/sparse or document explicit limits.
- [ ] **P-38 secret surface**: service secrets/import/ref/command are out of current subset.
- [ ] **P-39 missing command families**: attach/move/ttl/daemon/mcp/reset/settings/template/tui/volume/env/kit/setup/skills.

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

P-10 is released; next candidates are P-13 missing flags, P-17/P-18/P-19 ports, and P-14 names/IDs. P-01/P-02 default network policy remains blocked on an explicit security decision because it reverses the fail-closed default.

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
- Remaining P-18 gap: custom host IP and tcp6/udp6 publishing (daemon/gateway model work).
