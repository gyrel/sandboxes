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
- Политика fail closed: https-only, exact allowlist host (без wildcards), без
  IP-literal, userinfo, query/fragment, нестандартного порта; заголовки только
  не-секретные (Authorization/Proxy-Authorization отклоняются на daemon, SDK и
  CLI); <=16 заголовков; пустой allowlist отключает transport.
- Merged daemon #52 disables proxy environment, requires TLS>=1.2, bounds
  timeouts, disables standalone SSE and caps events at 5 MiB. It does **not**
  pin DNS answers. Follow-up daemon #52 commit `c8d36f1` now resolves each fresh
  dial, rejects the complete answer set if any address is non-public, and dials
  a checked IP while retaining the URL hostname for TLS verification. Focused
  live TLS and mixed public/private DNS denial tests plus the full daemon race,
  vet, strict lint, vulnerability, tidy and Windows build gates passed locally;
  CI is pending, so this follow-up is not yet merged/release evidence.
- Тесты: таблица отказов, approval+revocation, живой TLS streamable session.
- Открыто: secret/OAuth headers требуют host-vault wiring. Registration RPC и
  MCP registry state не должны получать или сохранять значения секретов.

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
   в guest-контуре — synthetic fixtures only.
2. Per-dial DNS pinning в MCP remote transport: implementation готов в daemon
   PR #52 (`c8d36f1`), но остаётся открытым до зелёного CI и merge.
3. Secret/OAuth MCP headers через host vault.
4. Adversarial run-dir races (gateway), symlink-swap в parent dirs.
5. Flaky тест `TestCommandSourceHidesProviderErrorsUnlessRequested`
   (servicesecrets, ubuntu): root cause — `Wait` racing reads from
   `StdoutPipe`/`StderrPipe`. Daemon PR #53 commit `746536c` заменяет readers
   bounded synchronized writers and repeats both cases 20 times. Full local
   daemon race/vet/strict-lint/vulnerability/Windows compile checks pass; CI is
   pending, поэтому finding остаётся открытым до CI. macOS Go 1.27.3 race run
   with `-count=500` (10,000 paired error checks) passes; raw log
   `/tmp/rheic-secret-source-flake-500-20261107.log`, SHA-256
   `5d04223d8165c259049e210cd3861c532f6834fbffa3336f666eb5dc14e1e065`.
6. L7/IPv6/QUIC/DoH egress enforcement — отсутствует.
7. M7 gates: macOS+Linux suite, SBOM/NOTICE (частично в CI), signatures/
   provenance, upgrade/rollback, clean-room rebuild — не закрыты.
8. Независимый security review данного пакета внешним аудитором.

## 4. Evidence pointers

- CI runs: merged changes have green `main` runs. Follow-up daemon PR #52 CI
  run [42357223709](https://github.com/rheic/sandboxes-daemon/actions/runs/42357223709)
  has a Windows Test failure from resolver cleanup; that cleanup is addressed
  in PR #53. PR #53's current run is still pending. Do not treat either follow-
  up as merged until all required jobs are green.
- Локальные прогоны: macOS arm64, Go 1.27.3, `GOWORK=off go test -race -count=1
  ./...`, strict golangci-lint 0 issues для затронутых пакетов.

## 5. Readiness / evidence gaps (2026-11-07)

- Пакет подготовлен для независимого reviewer, но не является отчётом аудита.
  Внешний reviewer пока не изучал код и evidence; этот gate остаётся открытым.
- Owned Debian ARM64 UTM VM был запущен и не предоставил guest agent или IP;
  `utmctl attach` сообщает, что attach не реализован. VM остановлена после
  проверки. Installer, registry операции и cross-VM тесты не запускались;
  owned-VM acceptance остаётся blocked.
- Остаток M7: полные macOS и Linux suites на intended release commits,
  подписанные artifacts и проверяемое provenance, upgrade/rollback реальных
  бинарников с сохранением состояния, clean-room reproducible rebuild. PR CI
  SBOM jobs не закрывают signatures/provenance и clean-room gates.
- DNS pin и flaky-test fixes остаются unmerged до зелёного CI daemon PR #52/#53.
  Перед передачей auditor добавить итоговые commit IDs и ссылки на CI runs.
