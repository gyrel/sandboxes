# Security review package — 2026-11-07

Пакет для независимого security review и M7 gates. Не является самостоятельным
ревью: автор кода — реализация, review должен провести независимый аудитор.

## 1. Security-значимые изменения (все merged в `main`, CI green)

### 1.1 VM/channel identity для credential broker (daemon)
- PR: rheic/sandboxes-daemon#51 (`feature/P-04-channel-peer-identity`).
- Модель: host-side binding per-sandbox↔unix-socket в private 0700 run dir +
  same-owner peer check (SO_PEERCRED на Linux, LOCAL_PEERCRED на macOS) перед
  тем, как HTTP-сервер увидит соединение; чужой UID → соединение закрывается,
  счётчик `Manager.RejectedPeerConnections`. Windows: named pipes со своей ACL.
- Guest-supplied token остаётся defense-in-depth, не anchor идентичности.
- Тесты: reject foreign owner / accept same owner / accept unverifiable /
  accept-error propagation. `go test -race`, strict lint, cross-build ок.
- Ограничение: same-UID hostile host process не блокируется (host = trusted).
  Live VM cross-sandbox validation не выполнялась.

### 1.2 MCP local stdio (API v0.0.18 / SDK v0.0.18, daemon #49, CLI #50)
- Fail-closed stdio manager; tool calls только через trusted host approval;
  approval context ограничен metadata; CLI не показывает значения аргументов;
  approval-terminal проверяется до резолва host-команды.

### 1.3 MCP remote streamable transport (API v0.0.20 / SDK v0.0.20, daemon #52, CLI #52)
- Fail-closed policy: HTTPS only, exact allowlisted host (no wildcards), no IP
  literal, userinfo, query/fragment or non-default port; <=16 headers; an empty
  allowlist disables the transport.
- Daemon merge `aae378f` disables proxy environment, requires TLS>=1.2, bounds
  timeouts, disables standalone SSE and caps events at 5 MiB. Each fresh dial
  resolves the hostname, rejects the complete answer set if any address is
  non-public, then connects only to a checked IP while retaining the URL
  hostname for TLS verification. Exact host policy is configured in protected
  daemon settings as `mcp_remote_allowed_hosts` and exposed by
  `rsbx settings set mcp.remote.allowedHosts`; empty configuration denies.
- CI run [42358411365](https://github.com/rheic/sandboxes-daemon/actions/runs/42358411365)
  passed all daemon jobs. CLI configuration merged as `132f34c`; CI run
  [42358446200](https://github.com/rheic/sandboxes-cli/actions/runs/42358446200)
  passed all CLI jobs. Focused TLS session, mixed public/private DNS deny,
  allowlist, and revocation tests pass locally.
- Secret values must not enter registration RPC or MCP registry state. The
  generic host-vault header wiring is
  merged in daemon #54 (`f0d1f76`) and SDK #19 (`c961a81`); CLI #54 has green CI
  but remains open until it can consume the required tagged SDK. CI runs:
  daemon `42360107994`, SDK `42360108269`, CLI `42360107757`. Secret keys use
  exact global vault names
  `mcp:<server>:<placeholder>`; registration carries only `${placeholder}`.
  A controlled TLS streamable-MCP test verifies the value reaches the approved
  endpoint, while persisted registry state contains only the reference.
  OAuth provider flows and token refresh remain separate open work.

### 1.4 OAuth refresh metadata (API v0.0.19 / SDK v0.0.19, daemon #50, CLI #51)
- Presence-only `refresh_present`/`refresh_coordinated` в AccountService.Status;
  `VaultSink.HasRefreshToken` декодирует с clear payload; token material не
  покидает метод.

### 1.5 Gateway stale socket recovery (gateway #16)
- Recovery только после двойной проверки: socket в run dir без symlink + dial
  300ms не находит listener. Live/чужие пути fail closed, не трогаются.

## 2. Threat model (актуальные границы)

- Guest root недоверен: ничего из guest (headers, argv, env, sandbox name,
  token) не является полномочием; идентичность = host-side channel binding.
- Host processes same-UID — trusted; чужой UID на channel — отклоняется.
- Host keychain/vault — единственное хранилище секретов; SQLite/state без
  секретов; sentinel не полномочие.
- Network paths fail closed; DNS-rebind/TTL, redirect, TLS hostname —
  контролируются; L7/IPv6/QUIC egress — отдельные открытые gates.
- MCP host execution — только с trusted approval provider; RPC/CLI не могут
  заявить consent сами.

## 3. Open items для reviewer (не закрыто)

1. Live owned-VM acceptance: registry pull/push, cross-VM isolation, MCP remote
   in guest — synthetic fixtures only.
2. Secret/OAuth MCP headers through the host vault: daemon #54 and SDK #19 are
   merged; CLI #54 is green but awaiting SDK tag integration after M7 gates.
3. Adversarial gateway run-dir races and symlink swaps in parent directories.
4. L7/IPv6/QUIC/DoH egress enforcement remains incomplete.
5. M7 release gates: full Linux suite across release commits, SBOM/NOTICE review,
   signed release artifacts and verifiable provenance, binary upgrade/rollback,
   and clean-room rebuild.
6. Independent external security review of this package.

### Resolved during this checkpoint

- Per-dial MCP DNS pinning and production allowlist wiring are merged in daemon
  `aae378f` with green CI run `42358411365`; CLI setting support is merged in
  `132f34c` with green CI run `42358446200`.
- `TestCommandSourceHidesProviderErrorsUnlessRequested` had a race between
  `exec.Cmd.Wait` and `StdoutPipe`/`StderrPipe` readers. Bounded synchronized
  writers and Windows Job Object descendant cleanup are merged in daemon
  `e1e6d2e`; all 12 CI jobs passed in run
  [42357646182](https://github.com/rheic/sandboxes-daemon/actions/runs/42357646182).
  On macOS, `-race -count=500` passed 10,000 paired error checks. Raw log
  `/tmp/rheic-secret-source-flake-500-20261107.log`, SHA-256
  `5d04223d8165c259049e210cd3861c532f6834fbffa3336f666eb5dc14e1e065`.

## 4. Evidence pointers

- Green CI runs: daemon remote MCP `42358411365`, CLI host allowlist `42358446200`,
  daemon resolver race fix `42357646182`, daemon MCP vault #54 `42360107994`,
  SDK MCP vault #19 `42360108269`, CLI MCP vault #54 `42360107757`, and merged
  main runs `42360542852` (daemon) / `42360529972` (SDK).
- macOS/arm64 Go 1.27.3: `GOWORK=off go test -race -count=1 ./...` passed for
  all eight modules (API, core, gateway, runtime, Go SDK, daemon, CLI, guest).
  Raw logs: `/tmp/rheic-m7-macos-<module>-20261107.log`; SHA-256:
  API `670c90141082fd4ff73047c98c6ede3613bce51521e234607d3a18a62d6fcebb`,
  core `ba996744aaf9b21a7c74993b0d224c505ae5ffca8daae28d606a8fbe36969a50`,
  gateway `7134c79412e2e6bc7e8a9aaa2deb3ee51b703806cbe0f54b603675dc83daf763`,
  runtime `5857d8f198ad187108340fa4fa9f61c38fc3ea589c63ef7783ab4f57f1a6d184`,
  SDK `0f3b56a3880382e0bba621ceb14e379f9624f0ab1a1d0372782eeb9105ed7535`,
  daemon `e36fa0bd95627eef4ea7232c051f10f81042e762a3c2e0b5c51486de564b8afa`,
  CLI `d104a09c3a2b1228634dd40c9f7626fd181b477847efa68719fcb7297c641a87`,
  guest `5979d77db5778de5a5b42991f0adf85a21d889aac6d8af9d50d0fa656795c274`.
- Fresh Linux `Test` jobs passed on current source heads for all eight modules:
  API `42348484524`, core `41673177389`, gateway `42350293143`, runtime
  `42244961386`, guest `41700705848`, CLI `42360107757`, SDK `42360529972`,
  daemon `42360542852`. The CLI head is still an open PR because its tagged SDK
  dependency cannot be updated before the M7 release gate. Re-run the complete
  matrix on the actual selected release commits before tagging.
- Daemon main CI run `42360542852` created GitHub/Sigstore provenance for the
  Linux arm64 proxy helper with the daemon SBOM. This does not attest signed
  module release binaries or all supported OS/architecture artifacts.

## 5. Readiness / evidence gaps (2026-11-07)

- Пакет подготовлен для независимого reviewer, но не является отчётом аудита.
  Внешний reviewer пока не изучал код и evidence; этот gate остаётся открытым.
- Owned Debian ARM64 UTM VM был запущен и не предоставил guest agent или IP;
  `utmctl attach` сообщает, что attach не реализован. VM остановлена после
  проверки. Installer, registry операции и cross-VM тесты не запускались;
  owned-VM acceptance остаётся blocked.
- Остаток M7: full fresh Linux suite across every release commit, signed
  release artifacts and verifiable provenance, and binary upgrade/rollback
  with preserved state. macOS clean-room Go builds and deterministic CLI/daemon
  binary comparison passed; manifest `/tmp/rheic-m7-cleanroom-20261107/manifest.txt`
  SHA-256 `ea187fe4a3b55c749b907267aafa575a64c2862040118e54cac256635b979c33`.
  CI SBOM jobs do not establish signatures/provenance or upgrade/rollback.
- DNS pin and flaky-test fixes are merged with the CI evidence above. The package
  is ready for external handoff, not an audit report or a passed review.

### Follow-up probe — 2026-11-07

- Started and stopped only owned Windows ARM64 UTM VM
  `DDA9995F-B755-4C79-9C42-B818B383FB2B`. UTM reported `started`, but IP and
  guest command requests failed because QEMU guest agent is not installed
  (OSStatus `-2700`). This is not Windows WHP evidence. Previous owned Linux
  UTM probes had the same agent limitation; no registry or cross-VM operation
  was run.
- The checked-in CLI `make dev-bundle` explicitly builds a state-only daemon
  unless a containerd socket and runtime artifacts are configured. A successful
  CLI/daemon build therefore does not establish VM boot or guest execution.
- The daemon's legacy-schema migration regression was rerun on macOS/arm64 with
  `GOWORK=off go test -race -count=1 ./internal/store`: pass. Raw output
  `/tmp/rheic-m7-store-upgrade-20261107.log`, SHA-256
  `d7f85877f0516db2bffce2d7ecd765d7521300a08ee9f6c48ce0253dbb5dfec2`.
  This is a storage migration unit test, not binary upgrade/rollback evidence.
- CLI env lifecycle PR #49 is merged at `cc74301b9fc00f3d0de652f2b1195615627df2dc`;
  post-merge CI run `42377058033` passed all 11 jobs. It does not close live
  registry acceptance or M7. CLI MCP vault PR #54 remains open because the
  standalone dependency `sandboxes-go-sdk v0.0.20` predates the merged host-vault
  placeholder support; the required SDK release is gated by M7.
- No independent auditor was engaged or contacted. The reviewer gate remains
  open and requires a third-party review of the current module commit set.

## 6. Candidate security review — 2026-11-08

Reviewed local release candidate diffs against API `v0.0.22`, SDK `v0.0.20`,
CLI `v0.0.41`, and daemon `v0.0.48`. Updated 2026-11-08 after the typed
secret-header contract was added to the candidate branches. This remains an
author self-review, not an independent audit.

### Fixed

- Case-insensitive duplicate remote MCP header names could be stored as
  separate Go map keys and later overwrite each other in nondeterministic map
  iteration order. SDK `cde3d39` now rejects duplicates before RPC; daemon
  `caf9e45` independently rejects them before approval/state storage. Focused
  regression tests and full SDK/daemon `GOWORK=off go test -race ./...` pass.

### Resolved in the current candidates — typed secret headers

- API candidate `v0.0.23` adds `secret_headers` as field 7 on
  `MCPServerConfig`; ordinary `headers` remain a separate static-value map.
  SDK candidate `v0.0.21` exposes `SecretHeaders`, validates references, and
  refuses to send this field to API versions older than `v0.0.21`.
- CLI candidate `v0.0.42` exposes `--secret-header Name:${PLACEHOLDER}` and
  refuses credential-looking header names through `--header`.
- Daemon candidate `v0.0.49` validates both maps, rejects duplicate names
  across them, requires references for common credential headers, persists
  only references in `secret_headers`, and resolves values in the host for
  each outbound request. Placeholder expansion is limited to placeholders in
  the original header input, so placeholder-like text inside a resolved
  secret is not recursively expanded.
- Regression coverage includes common sensitive header names on the static
  path, duplicate names, invalid references, and the non-recursive expansion
  case. Candidate API/SDK/daemon/CLI race tests and strict lint passed on
  macOS/arm64; daemon full race suite was rerun uncached after this change.
- Residual limitation: software cannot reliably infer whether an arbitrary
  custom header value is confidential from its name or contents. Callers must
  put every credential in `SecretHeaders` / `--secret-header`; static header
  values are sent through registration and stored as configuration. This
  boundary is explicit in the SDK and CLI documentation.

### Other scoped checks and limits

- Remote MCP use rechecks the exact host allowlist, uses HTTPS with default
  port only, refuses redirects, pins each fresh DNS result, rejects
  non-public addresses, and retains hostname TLS verification. Vault lookup
  occurs on the daemon for each request; missing/invalid values fail closed.
- CLI candidate changes the release workflow and dependencies; review found
  no additional issue in tag validation, artifact checksums, SBOM/provenance
  subject selection, or refusal to replace mismatching release assets.
- The daemon candidate's Windows-only change propagates `CloseHandle` errors;
  Windows WHP flow remains outside this review scope per owner instruction.
- This review does not close Linux/KVM qualification, runtime parity, live MCP
  acceptance, or the required independent security review.

## 7. Candidate follow-up — MCP approval scope (2026-11-09)

Maintainer review of daemon candidate `881b445` found that the injected trusted
approval provider does not receive enough information to make an informed
decision for remote MCP:

- Registration approval includes the server URL, but not configured header
  names, whether values are static or vault-backed, or vault placeholder IDs.
- Per-call approval omits the destination URL and header scope entirely.
- `ApproveCall` compares the stored server snapshot with the current server,
  including `SecretHeaders`, before approval. A regression test that mutates
  destination/header configuration after challenge creation is still needed.

No production trusted provider is configured, and the no-provider path fails
closed. This is a release blocker before enabling any provider, not a currently
reachable production bypass. A provider must receive action/server, normalized
HTTPS destination, header names, static-vs-vault classification and vault
reference IDs, while never receiving header values. It must revalidate the
same scope immediately before network access.

Separate residual: caller-supplied static custom header values that look like
credentials can evade a name-based heuristic and persist in registry state if
the caller marks them non-secret. The owner has not yet selected whether static
headers remain documented as unsafe, use an explicit safe-name allowlist, or
are rejected in favor of vault-only values. No contract change was made while
that decision is pending. Do not wire/enable a production approval provider
until approval-scope disclosure and the static-header policy are resolved and
independently reviewed.

### Upgrade compatibility blocker

The previously released daemon accepted literal values for custom header names
such as `X-API-Key` in remote MCP registry state. The new candidate rejects
those names during fresh registration, but its `validateStoredRemoteServer`
checks only `SecretHeaders`; existing `Headers` continue through
`headerTransport` as static values. Thus a credential saved before upgrade can
still be transmitted after upgrade if an approved call is ever enabled. The
value remains in registry storage and cannot be safely moved to the host vault
without a deliberate migration. Add a synthetic v0.0.48 registry fixture and
prove the candidate either performs an explicit data-preserving vault
migration or blocks that server with actionable remediation without printing
or deleting the old value. Include legacy placeholder references as a separate
case. This is a release blocker independent of the new-registration check.

Evidence-only reproducer on 2026-11-09: source at daemon `v0.0.48` confirms
the same persisted `Headers` field. A temporary `go test -overlay` against
candidate `6957d87e5863d69e3441bbe501d077ad79973366` loaded a synthetic old
registry entry and captured `headerTransport` applying both a literal
`X-API-Key` canary and a `${vault_key}` legacy placeholder. Values were
synthetic; the test used an in-process RoundTripper and made no network call.
The test is retained outside the repo at
`/private/tmp/rheic-legacy-mcp-repro-20261109/SHA256SUMS`; it confirms the
behavior but is not a committed regression fixture and does not resolve the
owner decision.

The three candidate static-header policies have different limits: keeping
documented static headers preserves interoperability but relies on callers to
classify values correctly; a safe-name allowlist cannot prove values are
non-secret; vault-only is enforceable but changes the contract and requires a
forward migration. The owner decision remains pending.

Linux candidate qualification added 2026-11-09 is recorded in `PLAN.md`; it
covers API/SDK/daemon/CLI Linux ARM64 race/static/vulnerability checks and a
nested KVM synthetic guest boot, not Rheic's Linux product backend or full M7.
The pinned nerdbox v0.2.5 Docker recipe builds libkrun v1.19.0, whereas this
project manifest names libkrun v1.19.6; libkrunfw is not separately pinned in
the project manifest. The Linux shim build therefore needs its own verified,
reproducible dependency recipe before claiming backend support.

## 8. Candidate follow-up — 2026-11-09

This is an update to the maintainer review package, not independent sign-off.
The candidate branches remain local. Current heads are API `b95683b`, SDK
`73f239c`, daemon `c6dc497`, CLI `6514389`, and Linux runtime
`4103080`. The CLI code-validation head is `aef1920`; later CLI commits update
its changelog and release-note workflow only.

### Resolved: CLI parser errors no longer echo header values

A cross-module read-only review found that malformed `--header` and
`--secret-header` values were included verbatim in parse errors. CLI commits
`26553b7` and `614607e` replaced the secret and static header errors with
value-free text; `aef1920` adds parser-level canary cases and a runner-level test
that exercises the actual `mcp add` stderr path for both flags. Parser-level
inputs cover a bare credential canary and CRLF injection; the runner-level
stderr test passes the bare canary through both flags and confirms it is absent
from stderr.

Fresh macOS/arm64 Go 1.27.3 validation passed on branch head `6514389`; the
Go-source diff from tested code head `aef1920` is empty. Commands:
`GOWORK=off make test check lint vuln`, `go build ./...`,
`go mod tidy -diff`, `go mod verify`, and Linux/amd64, macOS/arm64,
Windows/amd64 builds. Strict lint reported zero issues; govulncheck reported no
findings. Raw logs, source
identity, cross-build outputs and per-file hashes:
`/private/tmp/rheic-cli-secret-header-redaction-final-20261109/SHA256SUMS`
(manifest SHA-256
`d08219cc3a59135940672572bcbedc2ac3e6178fd484d367fef8f0e9c5c0809b`).
A read-only SDK/daemon RPC, logging and audit trace found no additional header
value disclosure. This remains an author-side review.

### Release workflow improvements

Daemon `c6dc497` and CLI `6514389` use an executable release-note extractor
that matches the SemVer heading literally, requires exactly one non-empty
section, and supplies that section to `gh release create --notes-file`. Its
synthetic test rejects wildcard-like version mismatches, duplicates, missing
sections, empty sections, and invalid version arguments; temporary fixtures are
removed with an EXIT trap. `actionlint v1.7.12`, shell syntax checks, and both
module-specific synthetic scripts passed. Raw output and source identities:
`/private/tmp/rheic-release-notes-validation-20261109/SHA256SUMS` (manifest SHA-256
`397a754ef1363bb6efe1e0008d6b5fc312d5c1fed2c99ae32c3481e0889b097f`).
Follow-up 2026-11-09: initial fail-closed M7 gates used a reusable boolean and
are superseded by the commit-bound checks documented in the latest section
below. The original local gates were added to CLI/daemon/gateway/guest tag
workflows and three CLI image workflows. CI runner/action pinning and current
candidate heads are recorded in `PLAN.md`. No candidate branch or tag was
pushed and no PR was opened.
Raw workflow/actionlint logs, gate-control results, remote environment checks,
source identity, and bilingual docs build output are checksummed at
`/private/tmp/rheic-m7-release-gates-20261109/SHA256SUMS` (manifest SHA-256
`9679b3597c80f43a640b07b70bed29d3a6071d4b5574025b08044f41856ab370`).

The CLI candidate received a fresh native Linux ARM64 module check in the Lima
Ubuntu guest: race suite (471 passing Test events, zero failures), vet, build,
tidy, module verification, strict lint (zero issues), and govulncheck (no
findings). A static ARM64 candidate binary also ran version/help and
non-interactive MCP header refusal; no synthetic canary appeared. The
approval-terminal guard rejected these MCP operations before header parsing,
so this is not Linux runtime evidence for parser-error redaction. The Linux
guest is macOS-hosted, not a physical Linux runner. Full logs, source/toolchain
identity, module graph, cleanup and binary hash:
`/private/tmp/rheic-cli-linux-vm-smoke-20261109/SHA256SUMS` (manifest SHA-256
`6cd6bb9da5c1b44e543c322f1b197c8aba56f87109b272e6836e2b4ab6ea5f67`).

### Docker MCP header syntax baseline

Read-only same-platform help for pinned `sbx v0.50.1` (binary SHA-256
`a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`)
documents secret placeholder substitution through repeatable `--header`.
Rheic candidates separate static `--header` from vault-backed `--secret-header`.
This is a confirmed help-surface syntax difference, not runtime parity; no
registration or server probe was run. Evidence:
`/private/tmp/rheic-sbx-mcp-baseline-20261109/SHA256SUMS` (manifest SHA-256
`a429e1602b05171e180de3dfe2d54c20a2cb5ffe57e71c1fbdaf4c8ea478e8d0`).
Owner direction on preserving the explicit flag as a security invariant versus
accepting the Docker syntax is still required. The custom static-header
classification limit described above also remains unresolved.

### Linux backend qualification and remaining blockers

The Linux runtime branch adds source pins and a build recipe for libkrun,
libkrunfw and the kernel, plus Linux negative controls. The pinned recipe and
Alpine task passed in a macOS-hosted Lima VM with nested KVM; this is not native
Linux-host, full daemon lifecycle, or Docker parity evidence. Full 84-file
Linux ARM64 evidence manifest:
`/private/tmp/rheic-linux-evidence-20261109/final/SHA256SUMS` (SHA-256
`dae33c0c17cfd23f2d865d13891058647e76f6eb6d5bbe7993489326cd13f954`).
Static review found that pinned nerdbox searches `PATH` before `LIBKRUN_PATH`
and treats empty PATH elements as the current directory. No conflicting-library
negative control was run. The smoke proves only the controlled path selected its
intended library. Owner decision is required before changing this security
contract. Prefix metadata is unsigned/self-generated, the build image/toolchain
is not digest-pinned, and earlier build output hashes differed; independent
provenance and bit-for-bit reproducibility are unproven.

The v0.0.48 → v0.0.49 migration still loads legacy `mcp_stdio_servers_v1`
records without validating old static `Headers`; `headerTransport.RoundTrip`
can send those values after approval. The safe proposal is schema-aware
quarantine of every legacy remote record with non-empty `Headers`, preserving
recoverable data without sending or displaying values, then explicit
re-registration or host-vault migration. This needs owner approval and synthetic
upgrade/fault controls. Approval scope still omits destination/header metadata
needed by a trusted MCP provider; no provider is enabled and the default remains
fail-closed. Independent security review, tagged dependency CI, native Linux
acceptance, complete `sbx` parity, shutdown-warning triage, and M7 remain open.

### Fresh candidate vulnerability scan and teardown warning triage (2026-11-09)

`govulncheck v1.9.0` with Go 1.27.3 analyzed the exact eight local candidate heads
(API `.23`, SDK `.21`, daemon `.49`, CLI `.42`, core, gateway, guest, runtime)
in a temporary Go workspace. All eight returned `No vulnerabilities found`. The
scanner's database timestamp (`2026-11-05T23:49:57Z`) matched the live canonical
Go vulnerability database index during the scan. Per-module output and source
identities are checksummed at
`/private/tmp/rheic-vuln-refresh-20261109/SHA256SUMS` (manifest SHA-256
`3fb888c979c05e73caac08da1a08c96bb9c2b41774970db2aabc867bf9a26a4c`).

The libkrun warning is emitted by the pinned v1.19.6 `ProxyRemoval::Deferred`
path, which queues a proxy for its five-second reaper. The pinned source also
contains the clean VSOCK shutdown release fix. A fresh explicit
`io.containerd.nerdbox.v1` Alpine task printed `RHEIC_SHUTDOWN_GRACE_OK`, exited
0, and `ctr --rm` left task/container listings empty. It reproduced the
deferred proxy-removal warnings and the TTRPC `use of closed network connection`
warning. The seven-second pause began after `ctr run --rm` returned, when the
shim/VM had already shut down; it does not prove the live reaper processed the
queued proxies. Source review suggests the TTRPC warning is a redundant close
because `ttrpc.Client.Close()` closes the connection before the VM manager
closes it again. Proxy cleanup and same-guest reconnect remain unverified. Keep
the runtime gate open. Filtered task/log output:
`/private/tmp/rheic-shutdown-triage-20261109a/evidence/retest.log` (SHA-256
`19eef30d0717897b6b013da04b4b204ffa08ef6448f41d71afe9189223723fa4`). This
source-level review is not an independent security review.

The Linux runtime branch separately fixes the redundant TTRPC close in pinned
nerdbox v0.2.5: `vmInstance.Shutdown` previously called `Client.Close()` and
then directly closed the same `net.Conn`, while vendored `ttrpc.Client.Close()`
already closes it. The hash-pinned patch and close-count tests are committed on
`feature/linux-shim-build` at `ea93e951cc5caadb30bfcf22e5272aa643b58d75`;
race tests passed on macOS/arm64 and Ubuntu 24.04.5 ARM64, and the patched shim
builds for Linux/arm64. No live task smoke with this patched shim was run, so
the warning's runtime disappearance is not claimed. This patch is outside the
daemon `.49` release dependency graph and does not address the separate
libkrun proxy reaper cleanup/reconnect gate. Evidence:
`/private/tmp/rheic-nerdbox-ttrpc-evidence-20261109/SHA256SUMS` (SHA-256
`685551632beba0aad428d79fc99964ced2281cc4a6649d582a90ac29ab39cde2`).

## 9. Fresh release-candidate review update — 2026-11-09

This updates the maintainer handoff only; it is not independent sign-off.
Current local release source heads are API `b7e721e` (`v0.0.23`), SDK
`e9b3324` (`v0.0.21`), daemon `3651acf` (`v0.0.49`), and CLI `4296ab5`
(`v0.0.42`). Daemon `dbbf2cc` added three test regressions for remote/stdio
removal and remote policy revocation during approval; `43a2013` adds a legacy-
header fail-closed regression; the latest commits add the pre-tag approval
workflow and reusable exact-commit CI gate.
The candidates remain local; no candidate PR or tag exists.

### Resolved: secret environment references are rejected

The earlier D4b concern that `${secret:service}` was resolved into guest
process environment is resolved in the selected CLI/daemon candidates. CLI
`.42` rejects such references in `exec -e`, `run -e`, and env files before it
creates an SDK client; daemon `.49` independently rejects them in Create and
Exec before runtime activity. The checks reject embedded as well as whole-value
references, preserve ordinary environment values, and point users to supported
host-proxy routes. Regression tests use synthetic names/values and no real
credentials. Relevant tests include CLI
`TestExecRejectsInvalidEnvAndUserBeforeConnecting`,
`TestRunRejectsExtraWorkspacesAndInvalidFlags`,
`TestEnvironmentCreateRejectsGuestSecretReferencesBeforeConnecting`, daemon
`TestCreateBakesValidatedEnv`, and daemon
`TestResolveSecretEnvRejectsGuestVisibleReferences`. This candidate-level
behavior is fail-closed and does not require a new owner decision.

### Current local and external evidence

- Exact candidate race/static/vulnerability preflight is recorded in
  `PLAN.md`. Daemon `.49` source tree `f02b154422396b11d3d11d0dda5a83cf5b9a989d`
  passed fresh full race suites on Darwin/ARM64 and in Lima Ubuntu 24.04.5
  ARM64; Linux output
  `/private/tmp/rheic-daemon-v049-policy-revoke-20261109/linux-full-race.log`,
  SHA-256 `57307a29c47d87a3cfa73b9c2c2667a958c34d0857906970cc9c1183e9b93fd9`.
  Darwin output SHA-256 `8ae5d466d632b3834de357a20e930541a639e79b8e40083a27fab0697fc7a9ae`.
  The daemon also passes vet, build, strict lint (0 issues), and govulncheck
  (no vulnerabilities) on Darwin; raw logs and hashes are in the same
  `/private/tmp/rheic-daemon-v049-policy-revoke-20261109/` directory.
  New regressions prove server removal or allowlist revocation during trusted
  approval rejects the remote call before any vault secret is resolved. The
  Lima guest is macOS-hosted, not native Linux host acceptance.
- Follow-up daemon test commit `43a2013ee794caed0fb71e3e6ecdcb8367bc45ab`
  tests a synthetic legacy remote registry entry containing a literal
  `Authorization` value. With no trusted approval provider, the call fails
  before the injected network dialer runs, and the stored value is unchanged.
  This is a test-only guard for current fail-closed behavior, not a legacy-data
  migration or approval-provider qualification. Exact tree
  `3ccbbcc2c5b2bc848734f70b07554b513a059d04` passed fresh full race suites on
  macOS/ARM64 and Ubuntu 24.04.5 ARM64; Linux output SHA-256
  `082b2bfe0a9d0f1eb7e82148b57c8745a18f984fe218b9facb4204b5aba27a83`.
- A live-shim VSOCK smoke kept one guest task running across two controlled
  TCP connections. The reaper removed each exact deferred proxy after about
  five seconds, and the second connection succeeded. Evidence:
  `/private/tmp/rheic-vsock-reaper-20261109/vsock-reaper-evidence.tar.gz`,
  SHA-256 `4821943a7176cad335e78aae45e7b02c9b6c7b9dff54bf4258e7a7566277b27d`.
  This was nested Lima Ubuntu ARM64 hosted on macOS, not physical Linux host
  qualification and not daemon `.49`'s released runtime `.29`.
- GitHub API audit shows active default-branch rulesets and active `v*` tag
  creation/integrity rulesets in all four repositories. Tag creation is
  restricted to organization admins, but the creation ruleset grants admins an
  `always` bypass. The integrity ruleset denies tag edits/deletion with no
  bypass. M7 GitHub environments and variables are absent in all four repos;
  daemon/CLI tag workflows fail closed before binary publication, whereas API
  and SDK have no tag-triggered workflow. Raw response archive:
  `/private/tmp/rheic-github-ruleset-detail-audit-20261109.json`, SHA-256
  `d23a59304bf1882b045d2acbc1af5152fa28befef6c5d219e1d6dc16db388bab`.
- All four candidate branches now include a manual pre-tag M7 workflow that
  validates the exact `main` SHA, requested version, absent remote tag and
  changelog, runs the complete reusable CI workflow at that same commit, then
  uses the M7 environment. GitHub's same-repository reusable workflow uses the
  caller's commit and context. The workflows pass `actionlint` v1.7.12 and
  local release-note positive/negative controls. Synthetic pre-tag validation
  additionally proves one valid case and rejects wrong ref/SHA, malformed
  version, unavailable remote, and an existing tag; the same scripts passed in
  all four macOS worktrees and in Ubuntu 24.04.5 ARM64 Lima. Linux output SHA-256
  `8420640828f93b348207f11c946b9585d3f5b97a9d2656e596bbf58578b1ce1b`. They
  have not run on GitHub.
  The current repositories have no protected M7 environments or
  approval variables; the matching `v*` rulesets also lack required-deployment
  rules and permit organization-admin bypass. The workflow preparation alone
  therefore does not enforce a pre-tag review or authorize release.
  Linux follow-up: ShellCheck `0.11.0`, `bash -n`, release-note controls, and
  pre-tag guard positive/negative controls passed for `scripts/*.sh` in all
  four candidate snapshots. Raw output:
  `/private/tmp/rheic-pretag-shellcheck-all-v0.11.0-20261109.log`, SHA-256
  `18182184a0ac33e8bada54712345f796f5446aba532ed2815da6e7b700de82b2`.
  A final source-diff audit then found and removed extra blank EOF lines in
  both guard scripts across the four candidates. Final heads are API
  `e63cc5167adf7085d38ceb5333ddd94a33e41068`, SDK
  `466b2b2e0d17842345b1470430776cb3f7e11e30`, daemon
  `a5d8b7d0e195dabf12d81d700af2f977df6809f9`, and CLI
  `75240d7b9c11aeaa517d8353f00ddb23dc0aa6d2`; diff hygiene, shell syntax,
  release-note checks, candidate guard controls, and ShellCheck passed on these
  exact snapshots. Raw output:
  `/private/tmp/rheic-pretag-final-shellcheck-20261109.log`, SHA-256
  `c02a08205ecd5b41d584a464aa089da8e933ff517200796186a99b7a35df35bc`.
  A further audit found the version regex accepted leading zeroes despite the
  SemVer description. The guard and release-note extractor now reject those
  values, with explicit negative controls; the workflow documents stable
  `major.minor.patch` inputs. Final candidate heads: API `b523c1f48f682e929ac7ba8d16b5fa2d7a2e97b5`,
  SDK `cf4a9b4154832e7a451f13b8c5f0340e0aca3b03`, daemon
  `9612ef9955f318a8191f5823e3eec41baf46a753`, CLI
  `e627c5883751a671a7a9a21007bcd1ed32261450`. ShellCheck `0.11.0`,
  `bash -n`, release-note tests, six negative candidate controls, and actionlint
  `1.7.12` pass. Linux output:
  `/private/tmp/rheic-pretag-strictsemver-linux-20261109.log`, SHA-256
  `9faa96a5e4ce9f4d8d3c42c42a48b695776be35119302a54b145f7fe0fe4152b`.
  CLI `.42` installer review also closed a local verification bypass:
  `RSBX_NO_VERIFY=1` is now accepted only with an explicit local `--file`, and
  other values are rejected. A new shell-contract test covers remote bypass
  rejection, invalid values, and successful explicit offline installation;
  Linux and macOS CI jobs exercise the platform-specific paths; neither has
  run on GitHub yet. A follow-up makes macOS signing, strict signature
  verification, and quarantine removal fail closed, with mocked Darwin
  controls in the same test. Exact CLI head
  `010e0ff81ec636532a860abbd8195a6c396ddc4f` passed macOS 27.0 native tests
  using real ad-hoc signing plus all mocked failures, actionlint `1.7.12`,
  ShellCheck `0.11.0`, syntax, and Linux installer/release controls. Linux log:
  `/private/tmp/rheic-cli-installer-signed-final-linux-20261109.log`, SHA-256
  `12ad4ecb2970abdf5b0b2b772489641707f70a6cc866126e66bc12e6a6cd51df`.
  macOS log `/private/tmp/rheic-cli-installer-macos-review-20261109.log`,
  SHA-256 `6cea244b128493bd00ad5c4339700e51b0abd9b0fd9c6e9e9e133141751589b3`.
  GitHub retired the `macos-14` runner label on 2026-11-02; the new job uses
  supported `macos-15` ([runner documentation](https://github.com/actions/runner-images/blob/main/README.md)).
  CLI changelog commit `28b9da56b9ac069d95417c3efc1d0ef1b01ae6c2` is the exact
  final candidate head; checks were repeated there. Linux log:
  `/private/tmp/rheic-cli-installer-exact-final-linux-20261109.log`, SHA-256
  `87cdfcc4a717fcd5860a86c485fd33203e2539db1088247dbd59d0cdf29adc77`.
  macOS log:
  `/private/tmp/rheic-cli-installer-exact-macos-20261109.log`, SHA-256
  `22aba6f0e19ee1860f1facbe792afbcdc01af9ed62d318333af67a834a76ca84`.
  A final installer-input follow-up validates release tags as stable
  `v?major.minor.patch` before invoking download tools. Path-like, option-like,
  and leading-zero inputs are tested with `gh`/`curl` stubs, asserting no
  downloader call. Exact CLI head
  `6de2f556cb2841257d2cbf4d8df0dff8fcb8187b` passed Linux ShellCheck `0.11.0`,
  Linux and macOS installer/release controls, macOS signing failure controls,
  actionlint `1.7.12`, and diff hygiene. Linux log:
  `/private/tmp/rheic-cli-installer-hermetic-final-linux-20261109.log`, SHA-256
  `0b037c65b94e7ae5099aa863bd309ca414ed70b2dca001b53bc0caaf076d9f9a`.
  macOS log:
  `/private/tmp/rheic-cli-installer-hermetic-macos-20261109.log`, SHA-256
  `c9983b1c09b9fa49a14802e0629605a957b4dad59405a6d86d7ae0e2f38ef2fd`.

### Remaining security/release blockers

- Daemon `.49` loads legacy v0.0.48 remote MCP registry `Headers`. Current
  calls fail closed because no trusted approval provider is configured, as the
  regression above verifies. If a provider is enabled, those headers can still
  be transmitted. The synthetic reproducer is at
  `/private/tmp/rheic-legacy-mcp-repro-20261109/SHA256SUMS`. Quarantine/migration
  policy requires the owner's security-contract decision; preserve old data and
  do not send/display it until explicit migration or re-registration.
- A trusted MCP approval provider would not receive enough destination/header
  scope to make an informed decision. No production provider is configured and
  current behavior fails closed; do not enable one until approval context and
  invalidation are fixed and independently reviewed.
- Latest source spot-check on daemon `.49`: registration validation iterates
  `SecretHeaders` but not legacy `Headers` (`internal/mcp/manager.go`); the
  request transport writes legacy literals through `req.Header.Set` when
  reference enforcement is disabled (`internal/mcp/remote.go`). The service
  initializes with a nil trusted provider (`internal/service/service.go`,
  `internal/service/mcp.go`). `ApprovalRequest` includes a URL field, but
  `ApproveCall` supplies neither destination nor header names/value classes
  (`internal/mcp/manager.go`). This is not an active unauthenticated path while
  the provider stays disabled; enabling it before fixing those boundaries would
  expose legacy values without informed consent. The focused independent agent
  review found no safe code fix without an owner choice among quarantine,
  explicit migration/re-registration, and static-header policy.
- Static custom MCP headers can contain a secret even when the name does not
  look sensitive. The owner policy for static headers versus vault-only
  headers remains pending.
- Independent external review, tag-triggered CI on candidates, protected M7
  environments/reviewers, native Linux host acceptance, full Docker `sbx`
  parity, signed artifact provenance and binary upgrade/rollback remain open.
  No PR, tag, release, or reviewer contact was made for this update.

### Linux VSOCK lifecycle follow-up — 2026-11-09

- Rebuilt the pinned ARM64 libkrun/libkrunfw/kernel/containerd/nerdbox stack in
  isolated Lima Ubuntu 24.04.5 and verified the official Docker v0.50.1 guest
  package/rootfs digests. A synthetic AF_VSOCK probe reached only the host
  loopback test endpoint. The first task was deleted; its port-1027 proxy ID
  `1942715438576174083` emitted `deferring proxy removal`, but no matching
  reaper log appeared after more than 70 seconds. The shim exited about 435 ms
  after the event; a distinct second task booted and reconnected successfully.
  Task/container/snapshot lists were empty after cleanup, and the accepted Unix
  socket with a missing peer inode belonged to the test endpoint process.
- Source trace against pinned nerdbox `28c86e8e…` and libkrun `227b2de…` shows
  that shim shutdown calls `krun_free_ctx` and drops per-VM resources. The
  reaper is a detached per-VM thread with a five-second timeout; no live proxy
  leak was demonstrated after the shim/context exited. Explicit per-ID reaper
  removal during task teardown remains unverified. Separately, while a task
  stays running, controlled evidence shows deferred IDs are removed after
  about five seconds and another VSOCK connection succeeds.
- Evidence archive `/private/tmp/rheic-vsock-taskdelete-final-20261109/evidence.tar.gz`,
  SHA-256 `c7421fb7b392fc4027b7ca7c39346fff0fc5af32ea5c1bec133deabf72ae5e09`;
  internal manifest SHA-256 `552bff1e69aeded40c10e044ed3777583c1d5b8c504851f68fa9e4fc917a4291`.
  This is nested Lima evidence, not native Linux acceptance, and daemon `.49`
  still pins runtime `.29`. No product code or runtime release pin changed.
- Pinned primary sources: [nerdbox libkrun instance](https://github.com/containerd/nerdbox/blob/28c86e8e16c62a08079531ebe99e24a7bdad3d62/internal/vm/libkrun/instance.go),
  [libkrun reaper](https://github.com/libkrun/libkrun/blob/227b2de6ed323fe180e02f871c5f325a90c13cc2/src/devices/src/virtio/vsock/reaper.rs),
  [libkrun proxy update path](https://github.com/libkrun/libkrun/blob/227b2de6ed323fe180e02f871c5f325a90c13cc2/src/devices/src/virtio/vsock/muxer_thread.rs),
  and [libkrun context release](https://github.com/libkrun/libkrun/blob/227b2de6ed323fe180e02f871c5f325a90c13cc2/src/libkrun/src/lib.rs).

### M7 workflow approval identity follow-up — 2026-11-09

- Workflow audit found reusable boolean approval in all module M7 gates. Current
  heads API `7d1302ff59fb4661f89f621d52e9c6cda2df815f`, SDK
  `21487900441506ce022e7656929cdfd03b321623`, daemon
  `836fadd45afbb17e1d7bd67d85d7789329a560aa`, and CLI
  `c97f70f590cbbb43b7f2af36b52eb6b336048c6f` require
  `M7_EXTERNAL_SECURITY_REVIEW_APPROVED_COMMIT` to be a 40-character lowercase
  SHA exactly equal to `GITHUB_SHA`; synthetic controls also require the GitHub
  variable mapping and protected environment declaration. The gateway branch
  `cc859386131cf79f7e5358f38a7fa088b6bc2b57` and guest branch
  `d5854b29009e37e931153a91dd708b378784a9cc` have the same gate checks. Fresh
  release-note and pre-tag controls pass for the four candidates; all six M7
  controls pass in the isolated Lima Ubuntu 24.04 ARM64 guest; actionlint
  v1.7.12 passes. Raw output hashes are recorded in `PLAN.md`.
- This does not create GitHub environment protection. Read-only GitHub API
  inspection found no `m7-external-security-review` environment in the API,
  SDK, daemon, CLI, gateway, or guest repositories; required reviewer protection
  remains a hard release gate. API `.23` and SDK `.21` still have no tag/release
  workflows and rely on the documented manual pre-tag process. The approval
  variable must be updated to the exact reviewed final commit after independent
  review; no approval or publication occurred here.
- Separate local gateway and guest M7 branches also gained the README logo.
  Their updated SHAs are above; they are not part of the four-module release
  candidate test matrix.

### Pinned checkout action provenance label — 2026-11-09

- Independent candidate review found the four primary pre-tag workflows had an
  inaccurate `v4.2.2` comment beside immutable checkout pin
  `11d5960a326750d5838078e36cf38b85af677262`. Upstream ref inspection showed
  that SHA on `actions/checkout`'s `releases/v4` branch; tag `v4.2.2` resolves
  to `11bd71901bbe5b1630ceea73d27597364c9af683`.
- Corrected comments only and kept the immutable pins. All four candidate
  workflows pass actionlint, M7 approval, pre-tag, candidate guard,
  release-note, and diff checks. Evidence is recorded in `PLAN.md`.

### Gateway and guest CI action pins — 2026-11-09

- Supply-chain review found that the gateway and guest CI workflows used
  floating action tags even though their release workflows were pinned. The
  active local gate branches now pin checkout, setup-go, and upload-artifact
  to immutable SHAs and use Ubuntu 24.04 runners. Actionlint, M7 controls,
  floating-tag scan, and diff checks pass. Final branch heads and evidence are
  recorded in `PLAN.md`.
- The fresh Linux guest run covers workflow shell controls on the exact final
  six branch heads. It does not establish native Linux host acceptance or run
  hosted GitHub workflows.

Fresh read-only GitHub recheck on 2026-11-09 confirms all four exact candidate
tags remain absent, all four repositories still have zero open PRs, Actions
environments, and repository variables, and all remote `main` refs match the
candidate bases. The active tag-creation rulesets still grant
`OrganizationAdmin` an `always` bypass; integrity rulesets deny tag updates and
deletions without bypass. No required deployment rule is configured.

### Final release state and Linux gate evidence — 2026-11-09

- Rechecked after the last local commits: zero open PRs, Actions environments,
  or repository variables in all six candidate repositories. Primary version
  tags remain absent. The four primary candidate heads and their current remote
  `main` bases are recorded in `PLAN.md`; all bases still match.
- The four primary release-tag creation rulesets continue to allow
  `OrganizationAdmin` with `always` bypass. Checksummed read-only response
  snapshot: `/private/tmp/rheic-release-remote-recheck-primary-20261109.log`.
- Fresh Lima Ubuntu 24.04 ARM64 shell controls pass on all six final M7 gate
  heads, and pre-tag/release-note/candidate-guard controls pass on the four
  primary candidates. The VM is stopped but retained. This does not replace
  hosted CI, external review, or native Linux host acceptance. Raw Linux test
  evidence is in `PLAN.md`.
- `actionlint v1.7.12` passes every workflow YAML file across the six final
  branches; checksummed output is recorded in `PLAN.md`.
- A scan of all workflow YAML found 179 external `uses:` references and no
  unpinned refs; checksummed output is recorded in `PLAN.md`.
- A dedicated nested Lima VM exposed `/dev/kvm` and returned KVM API version
  12, but its authoritative host metadata is still `darwin/aarch64`. The exact
  daemon `.49` → runtime `.29` Linux live path remains untested; the current
  live harness is Darwin-only and the released runtime source has no Linux
  binary asset bundle. See the KVM probe evidence and limits in `PLAN.md`.

### MCP persisted-header migration resolution — 2026-11-09

The owner explicitly authorized deleting legacy persisted remote MCP static header values under the alpha policy. The daemon `.49` candidate now performs a fail-closed, idempotent schema-v2 migration before listening. It removes legacy `Headers` from the active registry and exact managed pre-upgrade sibling backups, while preserving registrations, vault references, unrelated settings/files, and benign static headers added after migration. Backups are scrubbed in place and not deleted. Approval scope includes normalized destination and deterministic header metadata (names, value class and placeholder identifiers), never values; map alias mutation is covered by clone tests.

The candidate has synthetic HTTP positive controls proving the MCP operation still succeeds while old Authorization/Cookie/custom header canaries never reach the endpoint. Tests also cover backup preservation, retry after scrub failure, symlink rejection, and startup fail-closed behavior. Fresh race tests, vet, strict lint (0 issues), govulncheck (no findings), build, module checks and three OS cross-builds passed. Raw test log: `/private/tmp/rheic-mcp-security-migration-final-20261109/daemon.log`, SHA-256 `1e9df30bb4a9c8390781b729d9abf24622d712e47c69e6292f7147bc4d236d9e`.

This is candidate evidence only: daemon candidate commit `0ac1867850d3814b39e3c90d9eeb2f1236a63db1` is local and has not been pushed, no independent security reviewer has approved it, and hosted tag CI has not run. Therefore the M7 gate remains open and no release is authorized by this evidence. See the resolution checkpoint in `PLAN.md` for the candidate worktree identity and scope.

A fresh Linux guest run on 2026-11-09 replayed daemon candidate `0ac1867850d3814b39e3c90d9eeb2f1236a63db1` with exact local API `.23` candidate sources in a temporary workspace. On Ubuntu 24.04.5 ARM64 / Go 1.27.3 / CGO enabled, all 18 test-bearing packages passed uncached race tests, and vet, build, and module verification passed. Evidence: `/private/tmp/rheic-mcp-security-migration-linux-20261109/daemon-fixed.log`, SHA-256 `aa3e99669073561cbb284cd3890e385701abdc0677c4f0b24273698bd99e7d7f`. This is macOS-hosted Linux guest evidence, not native Linux host/KVM acceptance or hosted CI.

### MCP SQLite residual-byte remediation and final local candidate — 2026-11-09

A separate OpenCode source review found that rewriting the SQLite settings row did not prove forensic removal: the old header could remain in freelist pages or prior WAL frames. Candidate commit `a77807f29aa945ec695056c4181bc25a7eab250e` closes those normal-completion paths. The active store and managed backup connections enable full `secure_delete`; before MCP schema v2 is recorded, the active database is vacuumed once to discard older freepages, then the active WAL is checkpointed and truncated. A current-schema startup also retries the checkpoint before RPC service. Regression tests first prove the synthetic value exists in an active WAL and stale deleted page, then verify the active database, WAL, rollback journal and managed backup contain no old bytes after successful startup. A separate raw backup-file test verifies the legacy value bytes are overwritten, not just absent from the SQL query result.

The SQLite rollback journal remains enabled to preserve atomic backup updates. If the process or host is interrupted mid-transaction, SQLite can recover the previous row and journal on next open; startup re-runs backup sanitization and does not serve RPC until it succeeds. The guarantee is after successful startup, not across filesystem snapshots or storage-device remanence. One-time `VACUUM` needs temporary space approximately proportional to the active DB and fails closed on error.

Fresh checks on the exact candidate: Darwin/ARM64 Go 1.27.3 race suite passed across 17 test-bearing packages, vet, strict lint (0), govulncheck (none), build, tidy and module verification; Linux ARM64 guest race suite passed across 18 test-bearing packages with vet/build/module verification. Evidence hashes and paths are in `PLAN.md`. At the time of this checkpoint, a follow-up source-inspection session had stopped before a final verdict. The later DeepSeek V4 Pro source audit and its scope/limitations are recorded below; neither that audit nor the local regression evidence is independent external M7 approval. Hosted CI and native Linux host acceptance also remain required.

### DeepSeek V4 Pro source audit — 2026-11-09

A read-only OpenCode/DeepSeek V4 Pro review covered the exact local API `.23`, SDK `.21`, daemon `.49` and CLI `.42` candidate heads and their full diffs against `origin/main`. The report found no P0 and no new exploitable regression; it considered the candidates suitable to submit for independent human M7 review. It verified the secret-header path, approval-scope binding, migration/SQLite sanitization, CLI parse-error redaction, installer controls and exact-SHA gate logic.

The report's release-blocking P1 is the external GitHub configuration: the required M7 environment/variable and reviewer protections are absent, while tag creation permits OrganizationAdmin bypass. Additional P2 items are the owner-authorized alpha deletion of all pre-upgrade static remote headers (including benign headers) and the documented caller responsibility to place credentials under arbitrary custom header names in `secret_headers`; static `headers` are treated as public configuration. P3 limits are SQLite's inability to erase APFS snapshots/device remanence, a same-UID Lstat/open race within the trusted daemon state directory, and the difference between API module tag `v0.0.23` and the correctly checked API contract version `0.0.21`.

This is an AI-assisted source review, not the independent human sign-off, hosted candidate CI, runtime validation, or Docker parity evidence required to close M7. Windows runtime remains outside the requested scope. M7 and release remain open; no GitHub configuration, remote Git state, tags, or releases were changed.

### M7 hardening and finding disposition — 2026-11-09

The follow-up candidates close the custom-header classification finding. API `.24` marks legacy static `headers` deprecated; SDK `.22` rejects them before RPC; CLI `.43` refuses `--header`; daemon `.50` rejects static values in registration and has no static-header transport path. Daemon schema v3 migrates schema v1 and v2 active registries, strips legacy remote headers and scrubs managed backups before RPC. This intentionally requires all remote header values, including benign values, to be stored in the host vault. The exact local commits and evidence hashes are listed in `PLAN.md`.

GitHub-side release gate configuration is now present across all four repositories: the `m7-external-security-review` environment requires collaborator `zloymelnik`, prevents self-review, and each `release-tag-creation-v1` ruleset has zero bypass actors. The exact SHA approval variable remains unset until the reviewer approves the final commit. This closes the configuration defect from the prior audit; the independent human review and hosted workflow run are still pending.

P3 disposition: SQLite erasure cannot remove bytes already captured in APFS snapshots or storage remanence. The app cannot safely enumerate/delete unknown user snapshots, so this remains an explicit storage-level limitation. The backup `Lstat`/SQLite-open race requires a process running as the same trusted host user; it does not cross the documented user/daemon trust boundary. API contract version `0.0.22` and Go module tag `v0.0.24` intentionally use separate counters, now stated on the API `Version` constant. No tags/releases or remote Git refs were created by this follow-up.

### Final DeepSeek follow-up — 2026-11-09

The final local candidate heads and evidence are recorded in PLAN.md. The follow-up closed the P2 origin-port binding and startup URL validation items, the P3 header control-byte mismatch and SDK test-name mismatch, and hardened the Unix state directory to 0700 before SQLite opens. Exact source-derived module ZIP hashes were regenerated through golang.org/x/mod/zip.CreateFromDir v0.42.0 and independently accepted by go mod download and go mod verify.

GitHub M7 settings are confirmed from live API responses for all four repositories: required reviewer zloymelnik, self-review disabled, can_admins_bypass=false, active tag-creation rulesets with zero bypass actors, and no exact-SHA approval variable. This closes the configurable admin-bypass defect. The exact candidates have not received an independent human review or hosted CI; no release tags exist.

Residual limits: SQLite cannot erase data already captured by APFS snapshots or storage remanence. Same-UID path races remain inside the trusted host-user boundary. If migration is interrupted, the legacy active database/backup remains private under the enforced 0700 state directory; startup retries sanitization before RPC. Do not remove user snapshots. Native Linux-host runtime acceptance and full sbx parity remain open; Windows was excluded.

### M7 tag-flow follow-up — 2026-11-09

DeepSeek V4 Pro reviewed the tag workflow changes. The candidates now bind the release version to the newest changelog heading; tag creation is a job downstream of validation, reusable CI, and protected exact-SHA human approval; the write token is only in the inline API step, which does not checkout or execute repository scripts. The candidate tag object/ref is non-force-created at `GITHUB_SHA`. Daemon/CLI explicitly dispatch their release workflows after tag creation because `GITHUB_TOKEN` events do not start another push-triggered workflow; those workflows recheck the exact-SHA M7 variable. Gate controls now run in normal CI and cover the tag job structure. The review noted that the gate controls remain static workflow-text checks rather than a full workflow-policy parser; actionlint and the controls pass, but hosted behavior remains unverified.

The main release blocker is now precisely identified in live configuration. All four `release-tag-creation-v1` rulesets are active for `refs/tags/v*` with zero bypass actors; their M7 environments require `zloymelnik`, prohibit self-review and administrator bypass, and the exact-SHA variable remains unset. GitHub rejected adding its Actions integration as a bypass actor (HTTP 422: the integration is not installed/eligible for these rulesets). Therefore the tag-creation job is expected to fail against the current ruleset. We did not weaken the ruleset or add an administrator bypass. An eligible narrowly scoped GitHub App must be installed and added to the bypass list before release tags can be created through this automation. Evidence: `/private/tmp/rheic-m7-tagflow-live-state-20261109.log` (SHA-256 `b1c0cead8843df77c1a26d564c37e6b212673993b32ce4ea2437d710a9550a41f6`) and `/private/tmp/rheic-m7-github-actions-bypass-rejection-20261109.log` (SHA-256 `dda4362b3f9a581a1ae3dbfef48c40dffbf23efd32f5eb97ef1c248f561c27d6`). GitHub documents that only actors with bypass permission can create refs covered by `Restrict creations`, and that GitHub Apps are eligible bypass actors: [available rules](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets), [ruleset API](https://docs.github.com/en/rest/repos/rules).

The exact candidate commits are listed in `PLAN.md`; fresh actionlint, shell syntax, and release/M7 controls pass locally. These commits remain unpublished. No independent human M7 approval or hosted CI has occurred; Linux-host acceptance and Docker `sbx` parity remain open, while Windows runtime remains excluded. No tag, release, PR, or reviewer message was created.

The follow-up reduced the remaining workflow findings: create_tag now revalidates strict SemVer; `contents: write` and `actions: write` live in separate jobs; the latter only dispatches daemon/CLI release workflows. The latest positive/negative controls run in normal module CI and verify no checkout or repository scripts execute in the tag-write job. DeepSeek's final permission-split review SHA-256 is `f250360213fa6d32044b59f352eaf375c63471f28fdaa007d8df9f959bd77244`. It identified two low-risk test gaps (dispatch repository/ref binding); both are now asserted by the final controls and pass. It also noted a low-availability case: if release dispatch fails after ref creation, recovery needs a manual release-workflow dispatch because the candidate validator rejects an already existing tag. This does not permit tag replacement or publication without the second exact-SHA release gate.

The live ruleset incompatibility remains: an empty bypass list blocks `v*` creation, and GitHub rejected the built-in Actions integration as an ineligible bypass actor. The current release mechanism needs an eligible installed GitHub App before it is usable. Latest exact candidate heads and final control evidence are recorded at the end of `PLAN.md`.

### Final integration review update — 2026-11-09

This update supersedes earlier candidate SHA and module-archive checksum references in this handoff. Final local heads: API `06a2ed356221fb9f285904ab35104c3e1a247bf0`, SDK `ba15e251e33448131a48a56ede25a2f78c21b8d0`, daemon `6d21f3a25da538565744f700aebf3e482b1fe223`, CLI `f1da820a6deaff75a79c99e1afca7a990ded2d3c`. The API/SDK module proxy archive sums are respectively `h1:LJNPMGWP+/1lnsABz+RzOgaf2R02iSmfxy4pkg6LNf0=` and `h1:0JDbwk+x4uGooUtxaRczTifO5qwO2oSMywwnQSTFF7k=`; dependent `go.sum` files were corrected in their candidate branches. All four exact candidates pass uncached Linux ARM64 `go test -race -count=1 ./...` with Go 1.27.3 and `GOWORK=off`, using a clean module cache. Evidence: `/private/tmp/rheic-linux-final-race-20261109.log`, SHA-256 `29aa71f362f00b377c61f3c78d41ea21f9391896c4550c03253612dfacde8da7`. Final CLI also passes vet, strict lint (0 issues), tidy-diff and module verification: `/private/tmp/rheic-cli-final-static-20261109.log`, SHA-256 `24327d14e7d04d0713c16dd4dac10151b585eff8dbaab8f6c2c07f351ac703c1`.

**Owner attention before publication:** alpha migration removes legacy MCP static headers even when benign; credential callers must use `secret_headers` backed by the host vault. SQLite cannot erase prior APFS snapshots/device remanence, and same-UID path races stay within the trusted host-user boundary. The zero-bypass tag ruleset remains secure but blocks the automated tag writer until an eligible GitHub App is installed and authorized; do not restore admin bypass. Independent external M7 approval and hosted CI remain mandatory. Linux evidence is a macOS-hosted Lima guest; native Linux host/runtime acceptance and full same-version `sbx` parity remain open. Windows runtime is excluded. No release has been published.

All four exact candidates also pass Linux `go mod verify`, `go mod tidy -diff` with no diff, and `go list -m all` using `GOWORK=off` and the final local API/SDK module proxy. Evidence: `/private/tmp/rheic-linux-final-module-graph-20261109.log`, SHA-256 `799a0ce1ab789298c664468f53e349993eaabb55f90279cf813bd1af1cb42454`. This confirms the release dependency graph resolves without workspace replacements.

### SQLite host-storage state and Linux Go build reproducibility — 2026-11-10

Read-only check on the development Mac found FileVault enabled and no APFS snapshots on `/System/Volumes/Data`. The only local snapshots listed belong to macOS updates; none were deleted. Evidence `/private/tmp/rheic-sqlite-storage-state-20261110.log`, SHA-256 `4f50121917a2d68f90f1e2514853f235be0c027015b3f114516b1f9fd84ed900`. Thus there are no current Data-volume snapshots containing the app database on this host. This does not prove absence of external/older backups or erase device-level NAND remanence. The migration removes legacy static header values from the active database, WAL and managed backups before RPC; current credentials remain host-vault-only.

The same-UID path race cannot be closed against a malicious same-UID process by pathname checks: that process shares the daemon's OS identity and can access its private files. Full isolation would require a dedicated daemon identity and a redesigned host-vault broker. This is a product architecture decision, not a safe local patch. An owner choice was requested; until then the same UID remains an explicit trusted boundary.

For build reproducibility, exact Linux ARM64 daemon and CLI candidate sources were independently built twice in the same Go 1.27.3 environment with `GOWORK=off`, `-trimpath`, VCS stamping disabled and build ID cleared. Each binary pair matched byte-for-byte and by SHA-256. Evidence `/private/tmp/rheic-linux-reproducible-go-builds-20261110.log`, SHA-256 `bd3d6652a62fed7ec2abd5f0c374c578a7e30af35dd97dfaf77d588afa5131df`. This is same-environment Go binary evidence only; the native Linux runtime bundle and its provenance remain unverified.

### Pinned Linux runtime reproducibility check — 2026-11-10

The Linux build script previously embedded its randomized source-checkout path in `libkrun.so`, so clean prefixes did not produce identical library hashes. The recipe now remaps the exact temporary checkout to `/usr/src`. Two new clean builds in the same Ubuntu 24.04.5 ARM64 guest produced identical libkrun, libkrunfw, kernel-image and build-info hashes. Exact logs and hashes are recorded in `PLAN.md`; local logs are `/private/tmp/rheic-linux-runtime-native-build-pathfix-e-20261110.log` (SHA-256 `6916302bb0adb7af0156f3e08c076018a88d5c76dd7e6395be3ef0ee8b6436ac`), `...-f-20261110.log` (`fbfd3c0bdbb09be94a7132f721d03ee03bf5da4c7b8639ea0a868d0bbbe602d9`), and `...-compare-20261110.log` (`737e1bb66df95fd622517cc89410c5180125326d864be15e47b9b86926dc3fa9`). This is a bounded same-guest reproducibility control. It does not pin the complete build image/system package set or provide an independent checksum/signature, and it does not close guest/rootfs, daemon integration, loader-shadowing, native Linux host acceptance, parity, or M7.

### Linux runtime module and shim checks — 2026-11-10

The feature-branch runtime source passed Linux ARM64 race tests, vet, build, strict golangci-lint v2.14.0 (0 findings), govulncheck v1.9.0 (no known findings), module integrity/tidy checks, formatting, and the manifest fuzz target. The pinned Linux ARM64 nerdbox shim compiled and `--version` ran. Raw evidence and hashes are in the final 2026-11-10 entries of `PLAN.md`. These checks cover source/package correctness and a shim executable only; they do not establish guest boot, daemon task integration, network isolation, cleanup, or native Linux host security. Existing Linux loader search precedence still allows a writable earlier `PATH` entry to shadow the verified runtime library; keep this as an owner/release attention item and do not distribute the shim as a secure bundle until loader resolution is constrained and tested.

### Proposed Linux native-asset search hardening — owner decision pending

The previously reported PATH-before-LIBKRUN_PATH behavior is addressed in a local, uncommitted patch against pinned nerdbox v0.2.5 on the runtime feature branch. With an explicit non-empty LIBKRUN_PATH, the patch searches only those absolute bundle directories and fails closed when they do not contain the library, kernel, and rootfs. Empty/relative entries are rejected. Without an explicit value, absolute system library directories precede absolute PATH entries. Resolver tests and Linux vet/build plus a hardened shim build passed; evidence, hashes, and the incomplete upstream fixture/KVM suite are in `PLAN.md`. This intentionally changes upstream lookup semantics and requires parity testing plus integration callers that provide the whole bundle. The patch is waiting for the owner decision requested in-session and has not been committed. The daemon `.50` candidate remains on runtime `.29`; no release candidate contains the patch. It also does not eliminate symlink/path races against the trusted same-UID host user.

The proposed resolver test package also cross-compiled for macOS/arm64 and Linux/amd64. Evidence `/private/tmp/rheic-nerdbox-loader-hardening-crossbuild-20261110.log`; this compile-only check does not test runtime loading on those platforms.

### Linux KVM runtime controls and crash cleanup finding — 2026-11-10

A pinned-image Linux/ARM64 KVM task smoke now passes with the patched Linux shim: create/start, guest shell, exec, nonzero exit 7, graceful SIGTERM and `--rm` all behaved as expected. On SIGKILL of the uniquely owned shim, containerd dropped task/container records but failed to clean the read-only EROFS mount; `/dev/loop0` remained mounted beneath that task's state directory. I recorded the source/path, confirmed no unrelated task/container, and manually unmounted only that test-owned path. This leaves an abrupt-shim cleanup gate open and needs a runtime/containerd-level fix plus positive/negative regression before claiming crash cleanup. The evidence uses a macOS-hosted Linux VM and the upstream nerdbox guest rootfs; it is not native-host or product-daemon acceptance. Full hashes and recipes are in `PLAN.md`.
