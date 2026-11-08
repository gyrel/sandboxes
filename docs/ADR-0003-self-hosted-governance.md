# ADR-0003: self-hosted control plane and governance

Статус: **accepted, preview expanded** (2026-11-08). `rheic-server` реализует single-node preview: TLS-only, SQLite, Ed25519 canonical bundles, NDJSON audit ingest, role-scoped RBAC (`admin`/`reader`), bounded audit export и опциональный OIDC (RS256/EdDSA, JWKS, org/role claims). Daemon содержит fail-closed policy sync client, который проверяет бандл локально и хранит его в schema v2, но не применяет к sandbox. Открыты: multi-tenancy, применение org policy в runtime, offline last-known-good, SIEM export, interactive OIDC login/revocation.
Дата: 2026-11-07. Владелец: governance/cloud. Связано: этапы 9–10, P-30/P-33.

## Контекст

План блокировал cloud и governance на «выделенном budgeted tenant» и
org-контракте. Это делает невозможным локальную проверку и противоречит
требованию продукта работать без внешней SaaS-зависимости. При этом
Docker Sandboxes documents a cloud control plane; Rheic должен уметь тот же
пользовательский сценарий, но в self-hosted развёртывании.

Решение: cloud/governance реализуются как **self-hosted Rheic control
plane** (`rheic-server`), который оператор запускает у себя. Публичный
SaaS — опциональный хостинг того же сервера, а не отдельный контур.

## Решение

1. **Один серверный бинарь** `rheic-server`:
   - HTTPS API (OpenAPI — source of truth), OIDC-provider конфигурируется
     оператором (Keycloak, Dex, Entra, Google, собственный);
   - хранилище: SQLite для single-node, PostgreSQL для HA (миграции только
     вперёд, backup перед миграцией);
   - артефакты: sandbox registry, audit sink (JSONL + SIEM export),
     policy bundles, quotas.
2. **Org contract как подписанный bundle**, а не SaaS-подписка:
   `rheic-policy.json` + подпись (cosign/Sigstore или ключ оператора),
   содержит org allow/deny, approvals, sign-in enforcement, audit export.
   Daemon периодически синхронизирует bundle; org deny приоритетен и не
   ослабляется локально; отсутствие/просрочка подписи → fail closed.
3. **Local-first**: daemon работает без сервера (local scope); при
   подключении — синхронизирует policy/audit, но не отправляет секреты и
   тела запросов. Offline-режим сохраняет последнюю подписанную политику
   до истечения срока; после — fail closed для org-функций.
4. **Self-hosted HTTPS**: оператор предоставляет TLS-сертификат; публичный
   CA не обязателен, но клиент проверяет hostname и цепочку по
   настроенному trust store. Никакого `--insecure`.
5. **Никакой SaaS-зависимости по умолчанию**: телеметрия/обновления — opt-in,
   без отправки идентификаторов sandbox/пользователя.

## Модель угроз

- Компрометация сервера не должна раскрывать секреты: сервер хранит только
  policy/audit metadata, секреты остаются в host keychain daemon.
- Подмена policy bundle → fail closed; подпись проверяется до применения.
- Org deny нельзя обойти локальным allow; конфликт → deny + audit.
- Audit нельзя незаметно выключить локально при активном org bundle.
- Multi-tenant изоляция: если оператор включает несколько org, каждый
  bundle/audit/quota изолирован; cross-org чтение запрещено.

## Поэтапная реализация

1. **ADR + API contract**: OpenAPI для policy bundle, audit ingest,
   sandbox registry, quota; conformance fixtures.
2. **`rheic-server` MVP**: OIDC login, signed policy bundle, audit ingest
   JSONL, SQLite, TLS, Docker/compose deployment, health/metrics.
3. **Daemon sync**: bundle fetch/verify/apply, offline last-known-good,
   audit shipping с retry/backpressure, fail-closed при просрочке.
4. **Governance**: approvals с expiry, sign-in enforcement, org deny,
   audit search/export, quotas.
5. **Cloud sandbox lifecycle** (self-hosted runner): create/start/stop/
   resume/TTL, registry/volumes, public ports — на том же сервере.
6. **Validation**: single-node + HA, two orgs, offline/expired bundle,
   tampered signature, audit loss, quota exhaustion, upgrade/rollback.

## Критерии приёмки

- Оператор поднимает сервер без внешнего SaaS и подключает daemon по HTTPS.
- Подписанный bundle применяется; tampered/expired → fail closed.
- Org deny перекрывает локальный allow; audit фиксирует решение и rule ID.
- Offline: last-known-good до expiry, затем org-функции fail closed.
- Секреты/тела не покидают daemon; в audit только metadata.
- Upgrade/rollback сервера и daemon с backup и восстановлением.

## Что это меняет в плане

«Blocked on tenant/budget» заменяется на «self-hosted MVP отсутствует»;
реализация возможна локально на Mac (single-node SQLite + OIDC fixture)
без внешней инфраструктуры. Публичный SaaS остаётся опциональным и не
блокирует parity.
