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
- Pinned dial: без proxy env, TLS>=1.12, bounded timeouts, нет standalone SSE,
  5 MiB event cap. Политика перепроверяется на каждый use (revocation
  немедленная). Загруженные из state remote-записи валидируются.
- Тесты: таблица отказов, approval+revocation, живой TLS streamable session.
- Открыто: secret/OAuth headers требуют host-vault wiring; per-dial IP pinning
  против DNS rebinding не реализован (allowlist host частично компенсирует).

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
2. Per-dial DNS pinning в MCP remote transport.
3. Secret/OAuth MCP headers через host vault.
4. Adversarial run-dir races (gateway), symlink-swap в parent dirs.
5. Flaky тест `TestCommandSourceHidesProviderErrorsUnlessRequested`
   (servicesecrets, ubuntu) — race в stderr capture, требует разбора.
6. L7/IPv6/QUIC/DoH egress enforcement — отсутствует.
7. M7 gates: macOS+Linux suite, SBOM/NOTICE (частично в CI), signatures/
   provenance, upgrade/rollback, clean-room rebuild — не закрыты.
8. Независимый security review данного пакета внешним аудитором.

## 4. Evidence pointers

- CI runs: rheic org, каждый PR выше с зелёным CI (11-12 jobs incl. Windows,
  lint strict v2, vuln, SBOM, fuzz smoke).
- Локальные прогоны: macOS arm64, Go 1.27.3, `GOWORK=off go test -race -count=1
  ./...`, strict golangci-lint 0 issues для затронутых пакетов.
