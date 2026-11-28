# Gyrel: единый план продукта

> **Бренд: 2026-11-25 выполнен переименование Rheic → Gyrel** (github.com/gyrel/*, события `gyrel.*`, env `GYREL_STATE_DIR`, маркеры `.gyrel-token`, kit apiVersion `gyrel.dev/v1alpha1`; полная карта — docs/RENAME-MAP.md). Исторические записи ниже (артефакты/теги/хеши/scratch-пути `/tmp/rheic-*`, релизы alpha-2026-11-25, старые имена бинарей в evidence-строках) намеренно сохраняют прежнее написание: это неизменяемые свидетельства, а не живые контракты. Живые команды/имена в пользовательских разделах и на сайте обновляются синхронно с gyrel-тегами.

Консолидация 2026-11-22. Этот документ заменяет прежний append-only `PLAN.md` (разделы 1–23 с датированными execution-записями) и разрозненные заметки в `docs/` (EXECUTION-PLAN, HANDOFF, PARITY, PARITY-BATCH, REVIEW, SECURITY-REVIEW, LOCAL-VERIFICATION, P-37, SBX-BEHAVIOR-COMPARISON, DISTRIBUTION, REPRODUCIBLE-BUILDS). Полные тексты прежних записей сохраняются в git-истории план-репозитория; здесь — актуальное состояние, один roadmap, реестр решений, примеры реализации и указатели evidence.

Разделение документов:

- [AGENTS.md](AGENTS.md) — обязательные правила проекта (ветки, гейты, security, evidence).
- [docs/REVERSE-ENGINEERING.md](docs/REVERSE-ENGINEERING.md) — единственный консолидированный RE-документ (наблюдения `sbx`, статические следы, runtime-пробы).
- `docs/ADR-0001…0008` — архитектурные решения (статусы внутри файлов).
- [docs/AGENTIC-WORKFLOW.md](docs/AGENTIC-WORKFLOW.md) — рабочий протокол coding-агентов.
- `docs/site/` — публичная документация продукта (mkdocs, en/ru).
- Этот файл — план, статусы, backlog, решения владельца, примеры реализации, evidence-указатели.

Язык документа — русский (внутренний плановый документ). Публичные материалы GitHub — только английский, без AI-атрибуции (AGENTS §3).

## 1. Цель и scope

**Директива владельца 2026-11-21:** Rheic достигает ПОЛНОГО функционального клона локальной поверхности Docker `sbx v0.50.1` (macOS arm64). Это отменяет сужение scope от 2026-11-13 («клон изоляционной модели, не CLI/продукта») в части командной поверхности и продуктовых возможностей локального контура: kits/templates/skills/MCP/агенты/env/TUI/SSH/nested Docker Engine снова являются целевыми требованиями с acceptance по roadmap ниже.

Неизменны при любой смене scope:

- канонический интерфейс — `rsbx` (Rheic SandBoxes); `sbx` не занимаем, только opt-in compatibility alias при пустом `command -v sbx` и явном согласии (AGENTS §2.2);
- host Docker socket не монтируется никогда; TSI не production default;
- fail-closed: каждый сетевой/секретный путь либо enforced, либо явно `unsupported`; permissive fallback запрещён;
- cloud (`--cloud`, `move`, `ttl`, `volume`, tenant/billing) отложен решениями владельца 2026-11-12/15 — P2-deferred, не блокирует локальный клон;
- расхождение с подтверждённым поведением `sbx`, вызванное обязательным security-инвариантом, фиксируется как release blocker (§6) до явного решения владельца; молча менять инвариант запрещено (AGENTS §7).

**Baseline identity.** `/opt/homebrew/bin/sbx`, `sbx version` → `v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`, SHA-256 бинарника `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`, macOS arm64. Перед каждым новым сравнительным сценарием подтверждать версию/ОС/архитектуру. Более свежая публичная документация Docker (0.53/0.54) не pinned к 0.50.1: новые возможности (например `df`) не являются требованиями клона без version-matched подтверждения; отсутствие `df` в 0.50.1 зафиксировано probe 2026-11-12.

**Alpha-правило.** До `1.0.0` legacy-контракты Rheic (CLI/API/config/storage) можно менять или удалять, когда это упрощает безопасную реализацию; сохранённые пользовательские данные не терять молча — миграции явные, только вперёд, с backup. Поведение `sbx` — обязательный baseline; alpha-статус не является причиной расходиться с ним.

**Статусы требований.** Каждое требование имеет ID (L/C/GOV/AUD/API/AG/KIT/X, исторические P-xx/D-xx) и три статуса: `research` (documented/observed/unknown/documented-defect), `implementation` (absent/partial/implemented), `validation` (not-run/pass/fail/blocked). Утверждение без evidence = `unknown`/`planned`, не parity. `verified-parity` — не статус строки, а результат общего version-matched fixture на `sbx` и Rheic на одной платформе с positive/negative controls и сохранённым evidence (identity, method, limits, SHA-256). Отсутствие runner/credentials = `blocked`, не `pass`.

## 2. Текущее состояние (code-truth 2026-11-22)

### 2.1 Опубликованные теги

| Модуль | Тег | Содержание последнего релизного поезда |
|---|---|---|
| `sandboxes-api` | `v0.0.35` | контракты 0.0.29–0.0.35: Operation.progress, account username, NetworkRule HTTP L7, CheckPolicy url/method, TemplateService Save/Load/Remove/List/Inspect/Export |
| `sandboxes-core` | `v0.0.14` | `sandbox.NetworkRule.Methods/Path/Query` |
| `sandboxes-go-sdk` | `v0.0.32` | Progress/Username/WatchResilient, HTTP-конвертеры, контракт-гейты (client-side отказ при старом daemon API), Templates service + Export |
| `sandboxes-runtime` | `v0.0.49` | P0.1 redaction ctr-ошибок (+Windows-сепаратор фикс), pullTracker/StreamRunner, Rule HTTP-поля, template capture-index/diff/import-export, RemoveImage/ExportImage, публичный seam `TemplateBackend`, ImageDigest при load |
| `sandboxes-gateway` | `v0.0.21` | HTTP L7 matcher (`policy/http.go`: methods/ANY, segment-aware path glob, query name+glob, deny-wins, request-head bounds, unevaluable ⇒ no match) |
| `sandboxes-guest` | `v0.0.8` | skills delivery (macOS snapshot + Linux/KVM fd-pin), restart recovery |
| `sandboxes-daemon` | `v0.0.80` | transient create progress в Watch, account identity + login autostart/logout stop, naming rules sbx, skills default no-op, HTTP L7 daemon-контур, TemplateService (schema v6, pre-migration backup), Export handler |
| `sandboxes-cli` | `v0.0.68` | binary `rsbx`: layer progress UI поверх WatchResilient, `prepareSkillsOption`, account-строки, name precheck, display-cells width, HTTP-флаги policy, template save/load/rm/export |
| `slogx` | `v0.1.0` | structured debug-логирование |

Release train 2026-11-22 (две сессии): каждый тег — обязательный CI зелёный на точном SHA → squash merge → тег с кончика `main`. Evidence-логи: `/tmp/rheic-p1-train-20261122/` (per-модульные `summary.txt`, гейты go1.27.4 darwin/arm64: gofmt/vet/golangci-lint 0/`go test -race -count=1`/govulncheck; кэш-раны не использовались). GitHub Release опубликованы: daemon v0.0.78/v0.0.79/v0.0.80, cli v0.0.66/v0.0.68. Теги v0.0.75/v0.0.76 (daemon) и v0.0.67 (cli) остались без GitHub Release — см. процессные правила §4.4.

**P1.5 live-цепочка (session close 2026-11-22/23):** поверх таблицы — runtime `v0.0.50` (#74 capture vfs-excludes) → `v0.0.51` (#75 path-charset x/0) → `v0.0.52` (#76 multi-platform index, merged `178a2a7`, tag pushed); daemon `v0.0.81` (#161 skills no-op + runtime .50; release 22 assets) → `v0.0.82` (#162 runtime .51; release, локально установлен) → bump `v0.0.83` (#163 runtime .52; merged `e769d9a`, тег локально создан, push ждёт восстановления классификатора). CLI `fix/P114-template-help` merged `a6dcb21` (help-тексты; тег не поднят — поедет с следующим CLI-релизом). Live подтверждено: P18 `run -d shell` default-skills — успех; P0.1 redaction в живой pull-ошибке (`<host-path>/containerd.sock`); capture/index template save проходят. Остаток: установка daemon v0.0.83 → финальный roundtrip (см. §5.7 resume).

### 2.2 Что подтверждено живыми сравнениями

Волны парити 2026-11-16/17/18/19 (live-сравнения с pinned `sbx v0.50.1` на macOS ARM64, owned уникально именованные sandbox-ы, cleanup проверен):

- CLI-поверхность/help Cobra-layout/алиасы/коды возврата/ошибки `error: …` + `try:`;
- JSON-схемы `ls/rm/stop/prune/secret/policy/settings/diagnose`; эталонная таблица `ls` и default-правила `policy ls`; single-line `version`;
- login/logout тексты и device handoff; daemon `start/stop/restart/log-level/status` с identity-proven stop;
- default allow-all для новых sandbox; lifecycle harness (create/workspace/exit 17/env/workdir/127/cp -L/stop/auto-start/cleanup) — 0 расхождений на релизной паре v0.0.59/v0.0.64;
- Codex OAuth broker live positive control; readonly shared skills (macOS snapshot + Linux/KVM fd-pin) с restart recovery;
- clone parity layout/remote/refspec/токен; recursive read-only; ports/cp/exec подмножества;
- deploy-progress UI: live-захвачены create/reuse/stopped→start/non-TTY контракты (2026-11-21/22); интерактивный attach — unit-covered.

Это НЕ полный parity: открытые поверхности — в roadmap §5 и ledger §7.

### 2.3 Что НЕ проверено (честные limits)

- Живой послойный pull-progress в VM и TUI-events consumption — нужна пересборка alpha-bundle из релизных тегов + стабильная сеть docker.io (в прошлой сессии деградировала до reset).
- Live L7 enforcement-матрица (ADR-0001 фазы 2–5: plaintext proxy core, TLS termination+CA, guest wiring, hardening) — транспорт и контрольная плоскость релизованы, enforcement не заявлен; gvproxy-датепейн должен реально потреблять HTTP-условия (оценка на gateway request-head) — проверить явно.
- Live template roundtrip (save → `run --pull never` → маркер/whiteout/nested, tar export grep workspace=0) — код релизован, acceptance не прогнан.
- Native Linux host/rootless и bare-metal qualification: Lima nested-KVM ≠ native; unit/integration матрица кандидатов на native linux/arm64 (Lima `rheic-p1-20261121`, Ubuntu 24.04.5 ARM64) зелёная, но guest-VM прогоны через неё невозможны (nested-KVM на Apple Silicon недоступна). P0.6 открыт.
- Фактические login/logout живьём не проверялись (разрушают реальную сессию пользователя — запрещено правилами проб); проверены autostart/stop/spy-события на fake-супервизоре и live-smoke деградации.
- Независимый внешний security review не проводился (обязательность отменена решением владельца 2026-11-16). Зелёный CI/merge не является независимым review.
- Help/документация/code inspection ≠ runtime parity. Все прежние live-evidence сохраняют свои зафиксированные limits (macOS-hosted nested-KVM ≠ native Linux; state-only ≠ VM; synthetic ≠ real provider).

### 2.4 История именований (справка)

Исходные имена — `klorq`/`RHEIC` и binary `ksbx`. 2026-11-02 — переименование org в `QUOINER`, binary в `qsbx`, lowercase namespace `github.com/quoiner/*` (old published tags остались с RHEIC-путями → tag-ordering deadlock). 2026-11-03 — возврат к **Rheic/`rsbx`** (`github.com/rheic/*`), теги того дня опубликованы под rheic; заявленные compatibility-чтения старых config/keychain идентификаторов оказались docs-only и удалены 2026-11-17 (Go-миграции не существует). 2026-11-15 — публичный сайт «Sandboxes by Rheic». 2026-11-18 — logger-модуль назван владельцем `slogx` (адаптация MIT-архива `rheic/quarshell`). Промежуточное финальное состояние (2026-11-18): org `rheic`, binary `rsbx`, namespace `github.com/rheic/*`; QUOINER/qsbx полностью отменены. **2026-11-26, после волн переименования W1–W6 (§5.4-1a): финальное состояние — org `gyrel`, binary `rsbx`, namespace `github.com/gyrel/*`.** Все девять модулей public, Apache-2.0, branch rulesets (PR required, status check `go`, no force-push/deletion; admin bypass в режиме `pull_request` — status checks обязательны и для админа). Исторические evidence-пути сохраняют старые написания (`klorq-`/`ksbx-`/`quoiner-`) — это не текущие контракты.

## 3. Архитектура

```text
rsbx CLI/TUI (hand-rolled Runner/flag parser + tcell/v3; dashboard — отдельный client-view)
  │ local gRPC over Unix socket / named pipe (0600, peer UID; RPC недоступен guest)
  ▼
rheicd (daemon, composition root)
  ├─ SQLite store + migrations (forward-only, backup) + operation journal
  ├─ reconciler (desired vs observed, generation/fencing, идемпотентные шаги)
  ├─ runtime adapter (containerd Go client → nerdbox/libkrun microVM)
  ├─ network supervisor (per-sandbox gvproxy, policy compile/reload ACK, DNS, ports)
  ├─ credential broker (OS keychain, OAuth, registry auth, injection)
  ├─ MCP gateway (remote HTTPS / host stdio, vault headers, approval provider)
  ├─ templates/kits/env resolver (OCI, capture/diff, kits v2/v3)
  └─ audit/telemetry (JSONL, redaction, slogx)
       │ vsock/TTRPC или guest RPC
       ▼
guest init/agent (Go, Linux)
  ├─ agent bootstrap и supervised processes
  ├─ exec/PTY/files service
  ├─ skills delivery (fd-pin / snapshot)
  └─ explicit workspace shares
```

Host trust boundary: VM, host gateway/proxy, keychain, MCP stdio, lifecycle hooks. Guest root недоверенный (без `CAP_SYS_ADMIN` в default-профиле). Все network paths проходят через host-controlled datapath; каждый путь (TCP/UDP/DNS/HTTP/HTTPS/IPv6/QUIC) либо enforced, либо явно unsupported.

Изоляционные требования (обязательный фундамент клона, former §3 «пробелы»):

1. **Per-sandbox VM boundary:** отдельный guest kernel на sandbox; guest не inspect/control host/другие sandbox processes, devices, memory, runtime sockets. CLI success или VM boot сами по себе недостаточны.
2. **Workspace boundary:** mountless/read-only/writable explicit workspaces; undeclared host paths, symlinks, hardlinks, traversal, race substitutions не расширяют guest access. Writable shares осознанно exponируют содержимое.
3. **Host integration boundary:** host Docker socket отсутствует; любой host process/MCP stdio/hook/SSH agent/clipboard/credential channel — out of scope/unsupported либо отдельно scoped, approved, bounded, revocable, с positive/negative controls.
4. **Network boundary:** каждый egress path enforced host-controlled gateway или fail closed; direct-IP, rebinding, redirects, DoH/DoT, unsupported-path controls.
5. **Credential boundary:** raw credentials только host vault/broker; approved injection paths, hostname binding, scope, revocation, broker loss/restart, cross-sandbox denial; секреты не попадают в guest env/argv/metadata/logs/snapshots/evidence.
6. **Cross-sandbox isolation:** нет process/filesystem/credential/network/gateway/audit-state leakage между двумя owned VM; positive authorized sharing + negative unauthorized access.
7. **Lifecycle/fault safety:** create/start/stop/restart/remove, daemon/gateway/shim/guest kill, interrupted cleanup, host restart, storage exhaustion сохраняют ownership, безопасно восстанавливаются, удаляют только task-owned resources.
8. **Platform qualification/release evidence:** каждая заявленная host/runtime combination квалифицируется отдельно; version-matched сценарии, fault matrix, SBOM/provenance, upgrade/rollback.

### 3.1 Network enforcement: текущая модель (SNI/DNS, итог P-02/P-03)

Реализовано и выпущено (gvproxy egress patch v2+, runtime v0.0.14–.16 и далее по pinned patch chain):

- TCP flows авторизуются по ClientHello SNI, привязанному к DNS-resolved allowed address; decision/audit/tracking используют **guest-visible pre-NAT address** (v0.0.15 исправил M0-регрессию post-NAT `127.0.0.1`); deny precedence; bounded ClientHello read; malformed ClientHello → `tls-hello-invalid` fail-closed.
- Policy DNS A/AAAA только через configured upstream (без host-resolver fallback); truncated UDP retry по TCP к тому же upstream, re-truncation/question mismatch fail closed; bindings expire по min TTL CNAME-chain (≤16 hops, deny-checked); TTL=0 не создаёт grant; новый answer заменяет адреса и отзывает affected flows; stale lookup не перезаписывает newer; DNS unlisted → REFUSED.
- Audit: стабильные reasons + rule IDs (`flow-allowed`, `denied-by-rule`, `tls-name-denied`), без SNI/payload; bounded queue 256/file 16 MiB (2026-11-16).
- Явно unsupported/fail-closed: ECH, domain-only UDP, intersecting domain-deny + direct-IP-allow, non-TLS на domain-only rules, IP literals внутри domain rules (отвергаются CLI/daemon с v0.0.16 — раньше был silent dead-rule security bug); DoT/QUIC блокируются flow deny, не protocol detection; guest IPv4-only default (IPv6/QUIC behind opt-in capabilities).
- `policy check network` — симуляция сохранённых правил через daemon CheckPolicy RPC (bare host→443, tcp/udp, URL host/port-only), **не решение работающего gateway**; CIDR-only allow-all профиль отклоняет domain checks.
- NAT re-authorization: startup-fixed NAT table мог наследовать host-loopback translations под later broad allow — исправлено per-revision re-authorization (runtime v0.0.37); live deny/revocation control не верифицирован.

Открыто: HTTP L7 enforcement live-матрица (P1.2a, ADR-0001 фазы 2–5); DNSSEC; полная rebinding/bypass матрица сверх sampled 23 шагов; DoH блокируется flow-deny (UDP/443), не детекцией протокола — detection открыт; ECH отклоняется, но **live negative control не проводился**; gateway-backed live decision check; HTTPS decryption/trust design — отдельное решение владельца, не принято; side-by-side sbx runtime comparison не выполнялся. Никогда не заявлялось как sbx parity.

## 4. Модули, зависимости и release-процесс

### 4.1 Модули (один модуль = один отдельный git-репозиторий)

| Репозиторий | Ответственность | Зависит от |
|---|---|---|
| `github.com/gyrel/sandboxes-api` | protobuf (`proto/local/v1`, `proto/guest/v1`), OpenAPI cloud, generated Go, version/capability, typed errors. Только контракт. | protobuf/runtime |
| `github.com/gyrel/sandboxes-go-sdk` | официальный Go SDK: generated raw + curated layer, retries, idempotency, wait/watch, stream reconnect (WatchResilient), pagination, typed errors; fake client для тестов — требование AGENTS, сейчас закрыто test-internal fake gRPC servers (публичный fake отсутствует) | api |
| `github.com/gyrel/sandboxes-core` | домен: lifecycle, state machine, operation journal ports, workspace rules, policy model, порты. Без SQLite/containerd/HTTP/os/exec | api |
| `github.com/gyrel/sandboxes-runtime` | containerd/nerdbox VM lifecycle, workspace mounts, OCI images, pull/pullTracker, templates capture/diff/import/export, kits. Реализует порты core | api, core |
| `github.com/gyrel/sandboxes-gateway` | policy enforcement (L4 + HTTP L7 matcher), DNS, TCP/UDP, audit, revoke; отдельный процесс; per-sandbox gvproxy manager | api, core |
| `github.com/gyrel/sandboxes-daemon` | composition root: локальный gRPC, SQLite/migrations, journal, reconciler, супервизор, credential broker, MCP, templates store, org policy sync | api, core, runtime, gateway |
| `github.com/gyrel/sandboxes-cli` | binary `rsbx`: CLI + TUI (tcell/v3), completion, JSON/YAML, diagnostics. Только через Go SDK | go-sdk |
| `github.com/gyrel/sandboxes-guest` | guest-side helper: `link-skills` (read-only skills store), guest Info; init/exec/PTY/files обеспечиваются runtime/guest assets (целевая ответственность — guest init/agent) | api (guest subset) |
| `github.com/gyrel/slogx` | structured logging helper | — |

Правила зависимостей (AGENTS §2): `cli/tui → go-sdk → api`; `daemon → api/core/runtime/gateway`; `api` не зависит от core/daemon/runtime; `guest` не зависит от host keychain/cloud; циклы запрещены; доменные модули не импортируют `internal` друг друга. В продукте нет `replace`; зависимости только на tagged versions, `@latest` запрещён в воспроизводимой сборке.

SDK family (AGENTS §2.1): SDK — отдельный продукт, не тонкая обёртка. Публичные типы не светят protobuf; `Raw()` escape hatch для необёрнутых RPC. SDK не принимает policy/security решений, не ходит в SQLite/containerd/keychain. Local и cloud — разные контуры. Именование: `sandboxes-go-sdk`, `sandboxes-cloud-ts-sdk`, `sandboxes-python-sdk`; общий `sandboxes-sdk` без языка запрещён. Новый официальный SDK — только при реальном потребителе, стабильном spec, conformance suite, CI, docs, release-процессе; при втором SDK обязателен `sandboxes-conformance` с общими fixtures.

Будущие модули по явному trigger: `sandboxes-cloud-ts-sdk` (web UI/editor integrations), `sandboxes-cloud` (отдельный control plane), `sandboxes-governance` (org policy/audit SaaS), `sandboxes-credentials` (broker стал отдельным процессом), `sandboxes-mcp` (gateway стал отдельным сервисом), `sandboxes-store` (второй потребитель SQLite), `sandboxes-testkit` (fixtures нужны 3+ репозиториям).

### 4.2 Локальная разработка

Checkout-ы модулей — `modules/<repo>` (каждый — отдельный git-репозиторий со своим remote), `modules/go.work` связывает их для разработки; каталог исключён через `.git/info/exclude` и не коммитится. CI собирает по тегам без workspace-подмен (`GOWORK=off`, без `replace`). Кросс-модульная проверка кандидатных стеков — через временный go.work в отдельном каталоге (прецедент `/tmp/rheic-p11-ws`), продуктовые манифесты без replace/@latest.

**Важно (AGENTS §7, подтверждено инцидентом P1.2a):** рабочие checkout-ы модулей могут стоять на старых release-ветках. Перед реализацией и сверкой статусов использовать `origin/main` и published tags, не локальные ветки (`git -C modules/<repo> show origin/main:<path>`).

### 4.3 Release train

Порядок: **api tag → sdk bump → core/runtime/gateway tags → daemon bump → cli bump** (guest где требуется). Каждый шаг: отдельный PR, полностью зелёный обязательный CI на точном SHA, squash merge, тег с кончика `main`. Breaking change публичного API после 1.0.0 = major tag + migration note + contract test; до 1.0.0 — alpha-правило, но зависимые модули обновляются, generated protobuf/OpenAPI коммитится с source hash/version.

### 4.4 Процессные правила (выстраданы инцидентами 2026-11-22)

1. **CHANGELOG до тега.** `release.yml` требует точный заголовок `## vX.Y.Z` в release notes; секция обязана существовать ДО тега. Теги без GitHub Release (daemon v0.0.75/v0.0.76, cli v0.0.67) — не переставлять.
2. **Теги неприкосновенны.** GH013: тег нельзя переставить; любой сбой релиза исправляется forward-only новым тегом (прецеденты: api v0.0.34 → v0.0.35, cli v0.0.67 → v0.0.68).
3. **Финайзеры:** `set -euo pipefail` + явная проверка `state==MERGED` перед тегированием. Инцидент cli v0.0.67: финайзер без `set -e` смержил не всё и тег ушёл на старый main.
4. **Каждая commit-команда содержит явный `cd`.** Инцидент api v0.0.34: squash-merge донёс только version.go, proto/gen потерялись из-за смены cwd между параллельными вызовами. После `gh pr create` проверять `git show <tag>:file | grep символ` перед finisher.
5. **GitHub-глитч:** check-run `Dependencies` залипает `in_progress` при conclusion `success` — лечится полным `gh run rerun <id>` (job-level rerun не помог). Наблюдающие гейты не ослаблять.
6. **CI авторитетен для static analysis.** Локальные ложные срабатывания gosec (G703, go1.27.3 против CI 1.27.4) не «чинить» кодом.
7. **Не ослаблять security-контракт ради зелёного теста.** Инцидент cli Windows CI: первый вариант фикса ослаблял fail-closed проверку прав settings на Windows (контракт PR #37) — отменён; вместо него тест явно проверяет отказ чтения.
8. **Cached test run не считается свежим runtime evidence** (AGENTS §4): сохранять raw output, selected-test count, artifact hashes.

### 4.5 Дистрибуция и trust chain (решение 2026-11-08, принято)

**Без Apple Developer Program / Developer ID / notarization / .pkg/.dmg с Apple ticket** — осознанное решение, а не незакрытый гейт; notarization out of scope by decision, не release blocker.

Trust chain: `SHA256SUMS` per GitHub Release + SLSA build provenance & SBOM-attestation (`gh attestation verify`) + Go module sum/SBOM для библиотек + reproducible build from tagged commit в GitHub Actions + ad-hoc macOS codesign (Go auto для darwin/arm64; installer `codesign --force --sign -`).

Каналы установки:

1. **Canonical `scripts/install.sh`**: download asset → verify SHA256SUMS → `gh attestation verify` (если gh есть) → ad-hoc sign → remove `com.apple.quarantine` → atomic install в `~/.local/bin`. Install отказывает asset без SHA256SUMS; `RSBX_NO_VERIFY=1` — только offline-testing с явным локальным `--file`.
2. **Source build** — единственный путь для hypervisor-entitlement компонентов (nerdbox shim собирается локально `scripts/build-nerdbox-shim.sh`).
3. **Manual download+verify** затем `xattr -dr com.apple.quarantine`; запуск через Finder **не поддерживается**.
4. **Homebrew tap** — пока не публикуется (future channel, обязан сохранить checksum/provenance).

Последствия для пользователя: Terminal launch работает без Gatekeeper dialogs; browser/curl-downloaded binary через Finder блокируется Gatekeeper — **известное ограничение, не баг**; corporate notarized-publisher/EDR policies unsupported; no .pkg/.dmg/auto-update/MDM; ad-hoc sign не идентифицирует publisher (verify через checksum+provenance, не `codesign -dv`).

Security: никогда не рекомендовать quarantine removal для произвольных файлов — только после SHA256SUMS + `gh attestation verify` конкретного релиза; ad-hoc+provenance ≠ независимый security review.

Revisit triggers ($99/yr Apple): packaged .pkg/.dmg или GUI app; auto-update; MDM/enterprise/EDR requirement; заметный Gatekeeper-blocked non-Terminal share; partner «verifiable publisher» requirement.

Verification recipe:

```sh
gh release download vX.Y.Z --repo rheic/sandboxes-cli --pattern SHA256SUMS
shasum -a 256 -c SHA256SUMS --ignore-missing
gh attestation verify rsbx-darwin-arm64 --repo rheic/sandboxes-cli
```

## 5. Roadmap: полный клон локальной поверхности sbx

Статусы срезов обновлены по code-truth `origin/main`/тегов на 2026-11-22. Цепочка модулей для изменений: api → sdk → daemon → runtime/gateway → cli (guest где требуется). «help» = read-only help-baseline 2026-11-21 (121 capture, `/private/tmp/rheic-plan-review-20261121/`, `SHA256SUMS` `83dd6c25459ea6092d8f3dcfe42ac0e02e622ddc650e8f3b96d0e65a2d642645`); «live» = прежние живые прогоны с limits; «unknown» = нет evidence.

### 5.1 P0 — security/fail-closed и блокирующие расхождения (до любого parity-релиза)

| Срез | Статус 2026-11-22 | Содержание и acceptance |
|---|---|---|
| **P0.1 Redaction ошибок ctr-pull** | **released** (runtime v0.0.42, #66; Windows-сепаратор фикс `e70dac1`) | `ctr.run()` больше не возвращает абсолютные host-пути/argv/полный лог: команда литералом `ctr`, host-руты → `<host-path>` с basename, лог — хвост 3 строки/320 рун; `redactedError` сохраняет `errors.Is/As`; сырой output — вызывающему для daemon-логов. Acceptance выполнен: canary negative/positive, live fail-path (`TestLivePullErrorRedaction`), кросс-ОС тест. Daemon-цепочка потребления — через release train |
| **P0.2 L21 deploy-progress** | **released** (cli v0.0.65) + live create/reuse/stopped-start/non-TTY захвачены | Merge `feature/L21-run-deploy-progress`; интерактивный attach-path остаётся unit-covered — live PTY attach/reuse индикатора дозахватить. Acceptance: same-input PTY diff create/reuse/attach/fail, non-TTY zero bytes, cursor restore на всех exit-путях, `--no-progress`/`-D` |
| **P0.3 Codex guest-auth hardening** | open | Live positive control есть; транспорт (WebSocket vs HTTP fallback) в живом VM не классифицирован; revocation long-lived stream проверена только synthetic; helper требует `chmod +x` после download; DNS upstream должен быть явным в install-пути. Acceptance: transport-classified live control, revocation live probe, packaged helper discovery без ручного chmod, повторный lifecycle harness |
| **P0.4 Same-UID ownership boundary** | **open, нужно решение владельца** | Pathname-based containerd cleanup уязвим к same-UID подмене; descriptor-relative защита внедрена кандидатами, но final-unlink interval и ancestor substitution не закрыты. Требуется решение о границе доверия + trusted-root FD retrofit (creation/load/recovery/cleanup под удержанными root-дескрипторами) либо отдельная service identity. До решения не заявлять TOCTOU closure |
| **P0.5 Artifact trust и native bundle** | open | Runtime manifest не подписан; digest enforcement opt-in (`--artifact-digests`/`--allow-unmanaged-runtime`); native assets v0.0.36 не пересобраны под runtime v0.0.49; patched containerd (no-xdev cleanup) не потребляется daemon по умолчанию. Acceptance: byte-identical rebuild bundles, authenticated offline verification до запуска без unverified fallback, tamper/wrong-signer/rollback negative controls, daemon pairing live |
| **P0.6 Platform/fault qualification** | open (начало: native linux/arm64 unit/integration матрица кандидатов в Lima) | Native Linux host/rootless, Darwin cleanup при abrupt failures, полный fault matrix (daemon/gateway/shim/guest kill, disk full, stale sockets, interrupted migration, concurrent create/stop/rm, power-loss) на поставляемых assets. Специфические открытые дефекты: **runtime durable crash-safe journal + stale-socket/PID ownership-safe recovery** (daemon crash-safe create merged #111; runtime create предшествует persisted operation — abrupt loss между ними не восстановлен автоматически; не удалять unowned файлы); **abrupt-shim SIGKILL EROFS `/dev/loop0` mount leak** (Linux, containerd drops records but leaves mount; targeted cleanup succeeds, нужен runtime/containerd fix + regression); **real foreign-UID end-to-end connection test** (peer-cred listener fixed daemon v0.0.68, нужен privileged multi-user harness); libkrun deferred-proxy reaper per-ID teardown removal unverified. Nested-KVM evidence не переносится на native. Выделенный runner |

### 5.2 P1 — функциональный парити (порядок внутри — по зависимостям)

| Срез | Статус 2026-11-22 | Осталось / acceptance |
|---|---|---|
| **P1.1 Operations/events + pull progress** | **released**: api v0.0.30 (Progress advisory), sdk v0.0.28 (WatchResilient), runtime v0.0.42 (pullTracker/StreamRunner), daemon v0.0.75 (transient snapshot в Watch `type:"operation"`), cli v0.0.65 (Watch-фолловер `… 5/7 layers`) | Осознанный отход от «полный async-create»: Create остаётся блокирующим RPC, прогресс через существующий Watch (владелец может отклонить). Live послойный вывод в VM pending (пересборка bundle + рабочий pull); TUI-events consumption pending. Acceptance: послойный PTY diff на одинаковом image, обрыв/resume fault-injection |
| **P1.2a HTTP L7 wiring** | **released транспорт+контрольная плоскость**: core v0.0.14, api v0.0.31/32, runtime v0.0.43, sdk v0.0.29/30 (контракт-гейты), daemon v0.0.76 (канонизация gateway-грамматикой, fail-closed небезопасных условий, content-derived ID, CheckPolicy url/method), cli v0.0.66 (`--method/--path/--query`) | Live L7 allow/deny матрица pending — ADR-0001 фазы 2–5 (plaintext proxy core, TLS termination+CA, guest wiring, hardening); проверить, что gvproxy-датепейн реально потребляет HTTP-условия (оценка на gateway request-head). Acceptance: одинаковые policy fixtures JSON-diff + positive control на каждый deny + fail-closed unsupported combos |
| **P1.2b Approvals/profiles** | open | `policy approval ls/inspect/respond` с host-consent, governance profiles/`--profile` (RPC уже есть, CLI-обвязка), kit/template-строки `policy ls`, `--include-inactive`, global filesystem rules, org filesystem/MCP/secret rules. Acceptance: host-consent flow с bounded env/cwd, одинаковые fixtures |
| **P1.3 MCP полный контур** | open (add/ls/call/rm + vault headers released; production fail-closed) | Production OS-backed approval provider (wiring `SetMCPApprovalProvider` отсутствует), `load/unload/inspect/auth status|rm`, `--static-mcp`, OAuth discovery/DCR, registry/manifest/DHI URL, identity display (безопасный контракт), per-sandbox gateway с tools/list_changed. **Approval-scope disclosure contract (обязателен до включения provider):** trusted provider получает action/server, normalized HTTPS destination, header names, static-vs-vault classification и vault reference IDs — никогда значения headers; тот же scope revalidate непосредственно перед network access; registration approval без header names/classes и per-call approval без destination/header scope — не включать production provider. Acceptance: synthetic stdio/HTTPS серверы, fake OAuth/DCR, live load/unload probe, SSRF/rebind/cross-sandbox negative controls |
| **P1.4 Secrets/account UX** | **account-половина released** (api v0.0.30 username, daemon v0.0.75 identity из global-scoped Docker Hub записи + login autostart/logout stop, cli v0.0.65 `Account: signed in as <user>`) | `secret set-custom` (placeholder/header/host/env, vault-only; legacy static headers не возвращать), `--refresh` policy parity, keychain chunking релизно (>4096 байт записи; chunked records `rheic-keychain-chunks-v1:` уже в oauthsession). **Secret `--command` sources:** trusted `HostCommandApprovalProvider` внедрён (daemon v0.0.70, exact command/service/scope/sandbox binding, fail-closed без provider, `NoVerify` не обходит) — для использования нужны OS-backed provider + CLI consent surface. **Broker request-level audit** (request ID, host, method, нормализованный path без query, decision, rule ID) + per-service method/path/query scopes — открыты (отдельно от policy L7 P1.2a). Acceptance: same-input CLI сравнение с synthetic credentials, canary-сканы, refresh/revoke fault matrix |
| **P1.5 Templates save/load/rm/export** | **released + LIVE-ACCEPTED 2026-11-24** (roundtrip v11 на daemon v0.0.91; дефектная цепочка v1–v11 #1–#13 закрыта: runtime v0.0.50–.60, daemon v0.0.81–.91). ADR-0008 ACCEPTED 2026-11-21; runtime v0.0.46–49 (capture-index/diff/import-export, RemoveImage/ExportImage, TemplateBackend seam, ImageDigest), api v0.0.33–35 (TemplateService + Export), sdk v0.0.31/32, daemon v0.0.79/80 (schema v6 templates, save с сохранением состояния sandbox, load с digest, rm absolute reference-guard), cli v0.0.68 (команды + confirmation flow) | Акцептант v11 (log sha `f07d0ec6e9779184c63a911465f49784b4d9653898e92007373a222a2e130996`, export sha `ea0c4c8713f8483029e2ecc517f0a7d2b4125b794e5c80302ce75abdf34cc0e2`, `/tmp/rheic-p15-v11/`): save 17 слоёв 658.1 MiB → boot `--image` без pull 1.5s → маркер/nested в госте, `whiteout=applied`, workspace-token в export=0, `/var/lib/docker` — opaque-маркер без контента, warning о guest-resident secrets, cleanup подтверждён (`rsbx ls` и templates пусты). Slice 3 spec — рабочие анкера `/tmp/rheic-p1-train-20261122/p15-anchors.md`. Модель: единый guest/disk-side diff-capture с OCI-конформным выводом (whiteouts/opaque/base-blob-reuse), двойная OCI+docker-save раскладка, `docker.io/library/` нормализация, FLAVOR-наследование; squash запрещён; CRIU вне scope |
| **P1.6 Kits полный lifecycle** | open (v2 subset apply + v3 offline inspect released; `kit validate --offline` synthetic parity 11-05) | Сначала `validate` daemon-backed, `pack` (ZIP), positional refs dir/ZIP/git/OCI, mixins/workloads/sets, `--kit-arg(s)/--kit-args-file`, `--mount` host-mount@1, capabilities, persistent volumes, source allowlist; затем `pull/push/sign/verify/provenance/add/builder` (OCI — controlled registry, signatures — sigstore fake/keyless fixtures). Acceptance: по команде одинаковые fixtures с sbx, positive/negative signature controls, builder на owned VM |
| **P1.7 Env полный контур** | open (plan/create/run/exec/rm subset released, PR #49) | `--force` apply-plan, host lifecycle/credential commands с approval, environment MCP, stale-plan reconciliation, `--skip-host-commands`, `--kit-arg(s)`, `--prune-bindings`, kits/cloud поля схемы. Acceptance: одинаковые sbxenv.yaml fixtures, approval positive/negative, stale-state fault tests, fuzz парсера |
| **P1.8 Skills parity** | **default-режим released** (daemon v0.0.75 no-op для skill-less агентов, cli v0.0.65 `prepareSkillsOption`: явный флаг > `skills.defaultMode` > catalog readonly; битый settings = fail closed) | Git `add/update`, macOS live-edit vs snapshot (решение), readwrite — только после безопасного дизайна (§6), внешние symlink auto-follow (требует `--allow-link`). Acceptance: synthetic local git fixtures, same-input import/add/update matrix, store-lock/race tests, guest delivery live macOS+Linux/KVM |
| **P1.9 Agents до available + models** | open (11 built-ins заведены digest-pinned preview; codex/shell live; kimi/dsh — расширения Rheic) | Per-agent auth/launch/args/update probes для claude/copilot/cursor/devin/docker-agent/droid/gemini/kiro/opencode; guest OAuth-адаптер Claude (guest-initiated login relay через host broker); `kit.shortcuts.<agent>`; models catalog (local/hosted/custom); GPU — отдельный platform gate (P2). Acceptance: по агенту pinned image + synthetic credential + owned-VM task probe + одинаковый prompt с sbx где возможно |
| **P1.10 Nested Docker Engine** | open (`--docker` experimental, evidence утерян) | Квалифицированный профиль на текущих assets: `docker run/build/compose` + egress live, multi-layer (nerdbox `gptLayerThreshold=128` patch), ext4 `/var/lib/docker` volume quota, restart, label `com.docker.sandboxes.start-docker=true` auto-detect. Acceptance: owned VM matrix + gateway audit positive/negative + host socket absence negative + пересобранные assets. Без этого L11 не закрывается |
| **P1.11 Clone depth** | open (layout/remote/refspec/токен/self-healing/restart recovery released и live-сверены) | Отдельный ext4-диск для клона как у sbx, watchdog восстановления forward без start, worktree/dirty/untracked parity probes; writable extras — только через явное решение (§6). Acceptance: одинаковые git fixtures, volume quota/cleanup, fault-injection gateway loss |
| **P1.12 TUI/dashboard parity** | open (read-only dashboard + actions released, tcell/v3) | Create-flow landing как у sbx, network panel, events/logs/stats команды/панели (после live P1.1), interactive/a11y/cross-terminal matrix. Acceptance: PTY-сравнение сценариев (signed-out/signed-in, список/детали/create-flow), resize/restore macOS/Linux/Windows, non-TTY fallback |
| **P1.13 SSH/editor integrations** | absent; **требует явного согласия владельца** | `setup ssh`/`remove`, `<name>.sbx` ProxyCommand через daemon socket, host key management, desktop profiles codex.sbx/claude.sbx, editor connections (VS Code/Cursor/Claude Desktop/ChatGPT/Orca/T3). Отдельный security-контур (локальный socket boundary, без guest sshd requirement); synthetic config fixtures; connect positive/negative controls |
| **P1.14 Мелкие CLI/UX расхождения** | **часть released**: name-validation sbx (daemon v0.0.75 `6e5f8ad` + cli precheck `08caf74`; underscore→`-` маппинг помечен как за пределами observed evidence), display-cells width (`f287d0e`, W/F=2 ячейки) | Открыты: `reset --preserve-secrets` (деструктив — отдельный design-проход с daemon-API: полный sbx-reset purge = image cache/registries/policies/SSH/state dirs + sign-out), local detach-gesture (`Ctrl-\`) и terminal-title escapes (статические следы `]0;` найдены, точный шаблон не верифицирован), `diagnose --upload` (privacy-решение владельца), формат ID `sb_…` vs UUID (owner decision), документирование Rheic-расширений в публичных docs (local `attach`, `--policy-profile`, `mcp call`, `agents ls`, `policy org/check filesystem`, 5 settings-ключей, `--limit/--grace/--shell`) |

### 5.3 P2 — отложено/расширения (не блокирует локальный клон)

- Cloud-контур C01–C12 + cloud SDK (отдельный budgeted test tenant); `move/ttl/volume` явно unsupported в локальной сборке.
- Windows WHP runtime (отложен владельцем; код+unit допустимы, protected QEMU pipe/process owner scaffold существует).
- GPU/USB/display/clipboard/audio/remote-control (L22) — отдельный security-дизайн каждой host-интеграции; browser launch для OAuth реализован.
- SaaS governance/multi-tenancy/SIEM/Cedar; registry mirror/models depth (`llmman`-эквивалент).
- Brew tap и packaging polish; kit OCI ecosystem expansion после P1.6.

### 5.4 Точка возобновления (пауза 2026-11-25, вечер)

Выполнено сегодня и в main (теги): api без изменений .38 · **core v0.0.15** (ids) · **slogx v0.2.0→v0.2.2** (events/redact/rotate/conditional reason/kit enum) · **runtime v0.0.65→v0.0.68** (alpha-верификатор/архиватор, gvproxy audit fail-closed+schema v2, op-id labels+journal schema2, linux launcher+systemd шаблоны) · **daemon v0.0.99** (correlation+journal events) · **cli v0.0.75** (`diagnose --bundle` refuse-to-produce + `--verify`) · site #26 merged (bilingual alpha-testing + alpha-bug.yml). Открытые PR в CI на момент паузы: **daemon #181** (service contours: kit/approvals/secrets/templates; полный race у архитектора зелёный), **#183** (lifecycle canaries); после их слияния — тег **daemon v0.0.100**. Незакоммиченные правки статуса в рабочей tree (PATHS.md/PLAN.md evidence-level уточнения) — закоммитить при возобновлении.

Остаток (порядок):
1. Долить #181/#183 (очередь Actions стоит с ~06:19Z — внешний инцидент, не красные CI) → daemon v0.0.100; **сделано после записи: #184 rotation merged, gateway R2a → PR rheic/sandboxes-gateway#32 (correlation в provisioning, поля сверены с патчем), R3 TUI-срезы в работе (DeepSeek/opencode)**.
1a. **GYREL RENAME ЗАВЕРШЁН 2026-11-26 (все волны W1–W6):** теги `gyrel/slogx v0.3.0`, `sandboxes-core v0.1.0`, `sandboxes-api v0.0.39`, `sandboxes-guest v0.0.9`, `sandboxes-gateway v0.1.0`, `sandboxes-go-sdk v0.0.36`, `sandboxes-runtime v0.1.0`, `sandboxes-daemon v0.0.102` (v0.0.100/.101 промежуточные; #185 rename, #186 R4), `sandboxes-cli v0.0.77` (.76 rename + #152 legacy apiVersion shim). Waiver-мержи #181/#183 исполнены по локальным гейтам (владелец разрешил; комментарии в PR; диспатчер позже восстановился и #185/#186 прошли CI штатно). Kit: gyrel.dev/v1alpha1 + legacy-read с warning; vault-source dual-read; metadata/headers/routes/env переименованы с legacy-fallback; on-disk keychain/config имена оставлены (миграция — отдельный срез). Site: PR gyrel/sandboxes#27 (rebrand+версии). Отчёт исполнителей N1a–N6/R4 в /tmp/rheic-obs-evidence-20261125/.
2. ✅ **r5 ПУБЛИЧЕН 2026-11-26:** релиз `alpha-2026-11-26` в gyrel/sandboxes, ассет `gyrel-sandboxes-alpha-darwin-arm64-r5final.tar.gz` sha256 `8eadd02298d84c00d90893abdd991cf011aed720c65e03ea1abf726fbb412b93` + `shasum -c`-совместимый сайдкар. Состав: rsbx v0.0.79 (cli#154 tail-path-scrub закрыл high_entropy false positive на путях; contract-path hashing теперь и в tail), sandboxesd v0.0.103, gvproxy `00b888e7…` из финального патча с host-alias фиксом (runtime v0.1.2, runtime#96). LIVE на релизных бинарях, чистый state: bootstrap+managed verify; tamper ctr → отказ; run/exec; egress allow с ответом у гостя и ACCEPT на хосте (фикс подтверждён живьём); audit `gyrel.egress.decision` c op/req штампом; deny-by-rule enforced; diagnose --bundle rc=0; planted PEM → rc=1, архива нет, в stderr только rule ids; --verify rc=0. (Замечено: харнес маскирует planted sk-строки в *** — sk-формат покрыт юнит-тестами и прямым прогодом redact.Scan.) Стены сняты, cleanup проверен (свои ресурсы). Site #31 смержен+задеплоен: quickstart/requirements/cli на r5final, Rheic-имён в live-страницах 0, mirror синхронизирован. Живые гэпы открыты: guest DNS REFUSED (S2.7b), sink-full live-подтверждение — Linux-срез.
   - r5 preflight 2026-11-26: macOS ARM64 launcher стартует с отдельным state и сокетом, daemon v0.0.102 сообщает API 0.0.38, inventory пуст. `diagnose --bundle` отказал на двух `high_entropy` совпадениях в первой строке startup log (offset 156/206), архив не создан. Исправить источник совпадений с сохранением canary-контроля, повторить на публикуемой сборке. Candidate 2 SHA-256 `1b295fd9ac555dd660daaef7dcb1b5e10027ddc1a62282a9eed59421551aaa89`. CI CLI v0.0.77 / daemon v0.0.102 зелёный, release workflows 45734466381 / 45737769823 остановились на извлечении отсутствующих секций CHANGELOG.
   - Follow-up S1.10: текстовый slog объединял имена полей и хеши в токены высокой энтропии. Daemon [PR #187](https://github.com/gyrel/sandboxes-daemon/pull/187) пишет JSON. В отдельном managed state с локально собранным daemon архив прошёл verify (10 файлов, 6411 байт, 0 нарушений); synthetic bearer в daemon.log вызвал отказ и выходной архив отсутствовал. CLI [PR #153](https://github.com/gyrel/sandboxes-cli/pull/153) и daemon #187 добавляют секции release notes для следующих тегов. Это проверка кандидата, до публикации требуется повтор на релизных бинарниках.
3. ✅ **S1.8 adoption-срез закрыт по факту 2026-11-26 (аудит main):** daemon #184/#187 дали rotate-сток (`internal/obslog`, лимиты `log.max_size_mib/max_files/total_cap_mib`, `ObsLogDropped`), CLI-каталог несёт `daemon.log.*` (Restart: true); audit-канал gvproxy уже пишет с per-record `file.Sync()` (патч v2, строки 4684/4782/4821 патча) — семантика SyncDurable covered; gateway — библиотека без собственного стока (логи через daemon). Остаток: live sink-full подтверждение — в M2/Linux-срезе (уже записан).
4. **S1.7 remainder:** полоса brokered-services закрыта срезом F2 (daemon `fix/S17-header-strip`: маркер `X-Gyrel-Secret-Proxy` вынесен в request-context — на wire не попадает; `dropGuestCredentialHeaders` теперь вырезает весь `x-gyrel-*`/`x-rheic-*` неймспейс; wire-canary тесты; гейты зелёные, evidence `/tmp/rheic-tail-evidence-20261126/EXECUTOR-REPORT-F2.md`) — PR в очереди на создание (инфра-сбой классификатора 2026-11-26 вечер); gvproxy-полоса strip — сериално с #91-эволюцией, остаётся; guest/op propagation — design-срез фактического shim↔vsock transport (Z1b-репорт: в sandboxes-guest wire-протокола нет; решение = контракт на runtime/shim стороне, отдельный ADR-mini).
5. **M2 Linux live (S2.1→S2.12):** sbx v0.50.1 linux baseline probe (deb sha `2ebbb351…`) в Lima `rheic-p1-20261121` (owned; cleanup-протокол), **входящие материалы 2026-11-26:** на daemon открыты три старых PR из смены 11-13/14 — disposition 2026-11-27 (просмотрены diff-vs-main): **#92** (windows cross-lint + close thread handles on snapshot errors, 2 коммита) — leak-часть НЕ закрыта в main иначе, пережитьз на актуальный windows-код отдельным слайсом в S3.x/M4; **#93** (containerd private service namespace, 11 коммитов, base для #94) — ключевая ценность закрыта launcher self-bootstrap (r4/r5); идею держать открытой до S2.2 keeper-среза; **#94** (daemon socket generations + stable alias + path-ownership fail-closed, mergeable) — Proper-решение проблемы, которую LAUNCH-C закрыл временно на лаунчере: переслайс на gyrel-терминах → S2.4. Все три остаются открытыми как материалы; слепое закрытие не выполнять, затем native-adjacent acceptance нашего linux-launcher (не-live-verified статус в README-ALPHA закрыть прогоном), peercred/AF_UNIX budget/egress deny-all в guest-VM; rootless остаётся unsupported (вопрос 3).
6. **M3 Windows:** всё заблокировано стендом (вопрос 1) — S3.1 design-probe без стенда выполним (IMAGE-PIPELINE уже в PATHS).
7. **S1.11/S1.12 хвосты:** TUI op_id-фильтр/reason-колонка/hotkey d — в main (#150); остаток S1.11 — гонка `m.err` (stream goroutine vs draw) закрыта срезом F1 (cli `feature/S111-racefix`: setError/errorText + concurrent-draw регресс + idempotency-таблица; полная race--suite 1633 pass, ветка запушена, PR в очереди на создание — infra-сбой классификатора 2026-11-26 вечер). ✅ GitHub labels созданы 2026-11-26: `needs-bundle`, `platform:macos/linux/windows` (gyrel/sandboxes; alpha-bug-шаблон на needs-bundle ссылался раньше вникуда). Остаток: dry-run «новый тестер» (S1.12).
8. **S0.2/S0.3/S0.4 закрытие:** ✅ S0.2 РЕШЕНО архитектором 2026-11-27: PlatformCapability enum в protobuf НЕ вводится — obs-метаданные легли без контрактных изменений, capabilities — свойство развёртывания (enforced/unsupported/unverified), а не RPC-поверхность; единственный потребитель сегодня — локальный diagnose/TUI, читающий события; enum появится только с реальным потребителем (cloud control plane) через отдельный additive-контракт. Остаток: evidence harness acceptance-прогон на трёх ОС (S0.3 сейчас partial; Linux-часть получает покрытие INT/VERIFY-срезами в Lima), инвентарь стендов.
9. Старый P1-хвост (не горит, но в ledger): OS approval provider (вопрос 6), MCP DCR/list_changed, L7 фазы 2+ (только с ADR), detach-keys PTY, requires_restart UX, P1.13 SSH (согласие).
10. Публикации: релиз-поезд r5 бандла после live-гейтов (2), новый GitHub release + site-синх версий (CLI v0.0.76?/daemon v0.0.100 в таблицах).

Исполнители: **codex квота исчерпана 2026-11-25; маршрутизация теперь: DeepSeek (deepseek-v4-pro — strong [S], deepseek-v4.1-flash — mechanical [Q]) headless-сессиями с пред-решёнными брифами (pattern Y1f-A3), fallback qwen3.8-flash**; схема git-операций — только архитектор (scheme-3). Работа ведётся в /tmp-кладах: obsd-run(A)/obsd-run(B)/linux-ws/gwpatch-ws/slogx-ws/slogx-rot-ws/core-ws/obscli-ws/opid-ws; evidence: /tmp/rheic-obs-evidence-20261125/ (wave1-manifest.sha256 + репорты).

**✅ r6 ПУБЛИЧЕН 2026-11-27 (00:3x local, 2026-11-26 UTC):** релиз `alpha-2026-11-26-r6` в gyrel/sandboxes, ассет `gyrel-sandboxes-alpha-darwin-arm64-r6.tar.gz` sha256 `c31f98b225cd2329d01d5512debbee4b9630889e76e1803f1bfccc0e488e8954` (digest релиза == локальный билд) + shasum-совместимый сайдкар. Сборка: deepseek-flash по брифу (EXECUTOR-REPORT-R6.md, детерминизм двойного архива; замеченный исполнителем факт: README-ALPHA в r5final нёс устаревшие строки v0.0.74/v0.0.98/v0.0.102 — r4-остаток, исправлено в r6; база r5final `8eadd022…` верна, пере-архив после README-фикса — финал `c31f98b2…`). **LIVE на r6-бинарях, чистый state:** bootstrap+managed verify (JSON startup-логи); run/exec roundtrip; egress allow → гость получил 301, audit `gyrel.egress.decision` schema v2 с op_id/req_id и `reason=flow-allowed`; deny-правило → `000 rc=7`, audit `denied-by-rule` с rule-id; tamper 1 байта gvproxy → отказ «SHA-256 mismatch … refusing to launch»; diagnose --bundle создал архив, planted-PEM в daemon.log → отказ rc=1, архива нет, в выводе только rule-id. Грязь-урок: env `GYREL_STATE_DIR` у CLI не переопределяет сокет-резолв — sandbox ушёл дефолтному демонy; все клиентские прогоны требуют явного `--socket` (кандидат docs/UX-строки; сам CLI-флаг работает). Cleanup: свои ресурсы удалены (sandbox rm → ls пуст, демоны/контейнерд съезженные, tamper-дерево и state снесены, манифест `tail-manifest.sha256` в evidence, daemon.log сохранён как r6-live-daemon.log). Site-sync r6 закрыт: docs-sync PR gyrel/sandboxes#33 (6 файлов, +14/−14 симметрично EN/RU) смержен, задеплоен, live-подтверждён (quickstart EN несёт darwin-arm64-r6.tar.gz+.sha256; RU requirements — версии). Архитекторское решение по flagged-вопросу исполнителя: заголовок «local API contract» = **0.0.38** (не модульный тег 0.0.39) — constant api сам документирует: «advances only when that contract changes; module tags independent cadence»; прежние 0.0.39 в доках были tag/version путаницей. Size-рассогласование в отчётах снято: финальный r6-архив 117,443,508 B (локально == релиз), 117,443,541 относился к пре-README-фикс сборке. Зеркало docs/site — коммит план-репо. Исполнитель не пишет отчётный файл (своё operating rule) — резюме в EXECUTOR-REPORT-SITESYNC-R6.md записано архитектором со ссылкой на происхождение. **Релиз-поезд r6 (2026-11-26 вечер, решение владельца «доведи до релиза через дипсик»):** #155/#188 смержены зелёным CI → bump-PR cli#156/daemon#189 (CHANGELOG v0.0.80/v0.0.104 + version-константы) смержены → теги **cli v0.0.80** (`3b4a634`) и **daemon v0.0.104** (`ee865b9`), релизы модулей опубликованы воркфлоу. Logo-PR gyrel/sandboxes#32 смержен+задеплоен (EN/RU live: black-sun ×3, mark-favicon ×1, shark 0; README-свап и удаление shark png добавлены архитектором тем же branch ba7aba7; шрифт-правила из бренд-инструкции НЕ применены — меняли бы Anthropic-типографику). Зеркало docs/site обновлено (коммит plan-репо). Сборка r6-бандла (binary-swap rsbx v0.0.80 + sandboxesd v0.0.104 + proxy-helper, детерминированный архив, verify) — исполняет deepseek-flash по брифу `/tmp/rheic-brief-r6.md` sha `eb31c74d…`, лог `/tmp/rheic-bundle-ds-r6.log`; база r5final sha `8eadd022…` проверена до старта. Публикация `gh release` — только после live-гейтов архитектора на r6-бинарях (bootstrap/verify, tamper-отказ, run/exec, egress allow/deny+audit, diagnose controls) по стандарту r5; имя релиза — follow convention (target: `alpha-2026-11-26-r6`, assets + shasum-совместимый сайдкар).

**Смена 2026-11-27 (защита verbs + comparison refresh + docs register; инженер qwen3.8-max headless `[qwen 0.28.4, init.model=qwen3.8-max]`):** принят дизайн `/tmp/rheic-gyrel-20261127/qwen-design-out.md` (458 строк, sha в манифесте смены; 45 guard'ов = 27 [S] + 18 [Q], пакеты B0–B5, классы доказательств E1–E4, словарь статусов comparison: parity/partial/differs/gap/unverified — правило «затипанный код без контроля = unverified, не parity»). Диспетч: V1 codex (X-1 OwnershipClassifier+X-2 реестр machine codes, daemon feature/B0-foundation — старт с anchor-audit, реальное положение дел важнее допущений дизайна), V2 flash (X-3 redaction-harness с self-detection NEG-контролем, daemon feature/B0-redaction), PROBE v4-pro (surface-матрица sbx v0.50.1 vs rsbx v0.0.81 по 8 verbs + prune/ports grammar + exit-code таблица — данные для D2), DOCS-STYLE flash (регистровый проход 8 страниц EN/RU по контракту `/tmp/rheic-gyrel-20261127/style-contract.md`, факты/статусы/число не трогаем),comparison-страница и security/agents — только после PROBE+D2. **Новые владельческие точки решения (не молча): A3** — cp host-source allow-root (по умолчанию поддерево CWD; ломает скрипты, тащившие файлы откуда угодно — sbx так умеет, наш invariant 1/6 требует или явного доверия, или скоупнутого approval-UX); **PT-1 (=старый V-2)** — non-loopback bind: оставить полный запрет vs settings-CIDR-allowlist с audit-записью. Владелец решил 2026-11-27: A3 = warning-режим (без отказа), PT-1 = settings-CIDR allowlist (§8.1) — соответствующие срезы (CP-warning, PT-allowlist) встают в очередь B4/B5 после B0. **V1 (codex) привез:** machinecode-реестр + wire Reasons (15 кодов) + refusal-wiring 8 verbs + тесты; X-1 честно ЗАБЛОКИРОВАН исполнителем: в схеме sandbox-строк нет per-row ownership (ни uid, ни install-id, ни canonical fs-path) — фикстура не может выразить foreign-row. Архитекторское решение: миграция v8 (owner_uid+install_id, backfill текущим инсталлом в той же транзакции, forward-only, copied-DB = fail-closed NOT_OWNED) → dispatched V1b (codex, тот же clone feature/B0-foundation). Полная race-пересъёмка архитектора на V1-дереве: 22 пакета ok, 0 fail (песочные 27 environmental-фейлов подтверждены средой codex-sandbox: bind/peercred//dev/fd). V2 (flash, X-3 redaction harness) идёт отдельным daemon-клон feature/B0-redaction. **V1b привез v8 (owner_uid+install_id, backfill в транзакции миграции, copied-DB=FOREIGN fail-closed) + классификатор + гейты Get/List(hidden-count заголовок)/Stop/Delete/UpdatePorts/reconcile (defer journal-sweep — консервативно, отмечено в follow-up); архитектор переснял: полный race 23/23 ok, govulncheck чистый → daemon PR #190 открыт.** V3 (prune-контракт B1: PR-1..PR-8 + SR-1/SR-2 на CLI, stub-SDK фикстуры) стартовал параллельно — слияние #190 не блокирует (клиентские PREFLIGHT-коды локальны, daemon-отказы потребляются как текст/статус). D3 дизайн-контракт (R-1..R-25, evidence-grade таблица, [control:ID] ссылки, RU parity frontmatter+CI) принят как основной поверх моего черновика; отдельный пакет docs-lint (X-4 ledger-lint + R-16/R-23 CI-гейты) — очередь после comparison-rewrite. Брифы: v1/v1b/v2/v3/comparison + style-contract в /tmp/rheic-gyrel-20261127/.


**Смена 2026-11-28-B (доводка сайта: runtime-sync + opencode nav + brand-prose; архитектор + 1×deepseek-flash):** sweep остальных публичных страниц по шум-паттерну comparison выявил два реальных дефекта: (1) `runtime.md` (EN+RU) учил скачивать `rheic-runtime-v0.0.36-*.tar.gz` с per-asset SHA — двойство мертво: бренд до rebrand и модель standalone-релизов (v0.1.2/v0.1.4 не имеют GitHub-release-тарболов, только теги; страница отстала при mirror-restore 2026-11-26); противоречие с quickstart/requirements/cli (r8). (2) `opencode.md` — осиротевшая страница (91 строка, zero inbound links, ни в nav/header/footer). Владелец подтвердил подходы: полный re-sync runtime на r8-модель; opencode в nav Reference (обе локали). Исправления: EN runtime.md переписан архитектором по ground-truth релиза (bundle `gyrel-sandboxes-alpha-darwin-arm64-r8.tar.gz`, outer sha256 `e66b4d5fc1dab8e3bb193800a3c013057f789c454f321c55b36d528b23df8644`, runtime v0.1.2, launcher-verifies-per-artifact формулировка как в quickstart) — факты не отдавались исполнителю; RU-зеркало (механический перевод с byte-identical sh-блоком, shape [1,2,2]/(5,2)) — flash RT-RU, бриф sha в /tmp/rheic-finish-20261128/brief-rt-ru.md, гейты green, независимо переснято архитектором (dev.sh rc=0 в клоне); executor честно зафиксил формулировку G5 в брифе (3 файла в diff — pre-positioned EN+nav, write-set чистый). Nav: OpenCode добавлен в Reference EN+RU симметрично (R-19 не срабатывает: H1 не содержит "reference"). Brand-sweep: "Rheic" как бренд-существительное в prose исправлен на Gyrel в limits.md (2×EN, 2×RU) и opencode.md (EN+RU); НЕ троганы: API-группа `rheic.dev/v1alpha1` (deprecated-контракт, kits.md), on-disk пути `~/.config/rheic`, `RHEIC_AGENTS_FILE` (миграция — отдельный срез, решение 2026-11-26). Ветка `docs/site-finish-pass`; публикация ИСПОЛНЕНА: site-sync PR gyrel/sandboxes#40 смержен (main `dd9f0275`; перед мержем все 7 blob'ов remote-ветки сверены sha256 с план-репо — identical), CI build=pass, Pages completed success; live-проверка: `/runtime/` несёт r8-модель (digest `e66b4d5f…`, shasum/tar-блок, ноль `rheic-runtime/v0.0.3x/v0.0.41`), RU `/ru/limits/` — Gyrel-бренд, `/opencode/` виден в sidebar nav Reference (EN), lowercase `rheic` остался только в on-disk путях (намеренно). Инфра-замечание смены: классификатор снова блокировал gh-push/PR-создание серией таймаутов; владелец сам создал PR через `!`+`--web` (легитимный путь при этом сбое). Evidence: /tmp/rheic-finish-20261128/ (бриф RT-RU, EXECUTOR-REPORT-RT-RU, логи dev.sh×3).

**Смена 2026-11-28 (rework публичной comparison-страницы; архитектор + 2×deepseek-flash):** опубликованная `/comparison/` читалась как внутренний QA-журнал (сырые `/tmp/rheic-*` пути, `[control:]`-разметка, колонки Slug/Closed by, трекерные диапазоны CR-/EX-/CP-/LS-/SR-/PR-/PT-/X-, B0/B1). Пересобрана по спеке `/tmp/rheic-compare-20261128/spec-comparison-rework.md` (sha `3783644c…`): pin-таблица Scope; словарь из 5 статусов (токены parity/partial/differs/gap/unverified сохранены, ни одна строка не повышена — статус-аудит 20/20); Command surface 4×20 без трекерных колонок; выделенная таблица «Controls still required» (классы контролей названы словами); «Intentional differences» (policy approval, help layout, --cloud, mcp header); «Recorded controls» 9×2 + Pending-принцип; RU — зеркало той же формы ([1,2,2,2,2,2,2,3,3] / [(8,2),(6,2),(21,4),(20,2),(5,3),(10,2)], zero fences, EN/RU shape через R-21..R-24). Факты/дайджесты/версии/коды выхода перенесены byte-for-byte из предыдущей ревизии; ledger и controls/README не тронуты. **CMP-A (flash)** — бриф sha `88f2e643…`, gates: dev.sh rc=0, forbidden-grep 0, shapes OK, 20 status-pair без расхождений; архитектор переснял независимо — зелёно. **CMP-B (flash)** — бриф sha `e73c724f…`, added docs-lint **R-25**: private capture paths и внутренние executor-отчёты banned со страниц по raw-скану (inline code не освобождает) + self-test trap. Дефект, найденный исполнителем и подтверждённый dispatch-столом: литеральный `/tmp/` задевал 16 легитимных guest-примеров (cli/quickstart/user-cases/workspaces EN+RU); разрешён архитектором v1.1: паттерн сужен до `/tmp/rheic-` (namespace внутренних записей), `EXECUTOR-REPORT` без изменений. Интеграционный гейт план-репо: `docs-lint self-test: 17 cases passed`, `docs-lint: OK (22 pages, 44 controls, 0 references)`, strict bilingual build rc=0 (лог `/tmp/rheic-compare-20261128/logs/devsh-integration.log`). Ветка `docs/comparison-rework`; публикация ИСПОЛНЕНА: site-sync PR gyrel/sandboxes#39 смержен в main (`f3fe4403`), Pages-деплой completed success, live-проверка `/comparison/` — все шум-маркеры (/tmp, EXECUTOR-REPORT, [control:, Slug, Closed by, CR-1, B0, P1.5) отсутствуют, callout рендерится. Инфра: permission-классификатор снова периодически недоступен (тот же класс сбоя, что 11-26) — CMP-A запущен архитектором напрямую (`opencode run --auto -m deepseek/deepseek-flash`, без --standalone), CMP-B штатно через dispatch-стол; обе сессии завершились rc=0 с полным прогоном гейтов, подвеса не наблюдались (отметить: --standalone остаётся штатным маршрутом для параллельных сессий). Evidence-каталог смены: `/tmp/rheic-compare-20261128/` (spec/briefs/reports/logs/backups старых страниц).

**ЗАВЕРШЕНИЕ СМЕНЫ 2026-11-27 (вечер):** цепочка зелёных CI-мержей — daemon #190 (ownership v8 + machinecode-реестр) → tag **v0.0.105**; cli #158 prune + #159 bump → tag **v0.0.82**; runtime #97 launcher pre-verify + socket provenance → tag **v0.1.3**. VERIFY-C проведён архитектором на реальных r6-бинарях: A bootstrap, B reuse с неизменным containerd-PID, **C dual-SIGKILL recovery — дефект INT устранён**, синтетический suite 6/6 с настоящими AF_UNIX bind'ами. Docs: site #34 корпоративный регистр (8 страниц EN/RU, строго словоформат: версии/дайджесты/asset-имена идентичны до/после, banned-слов 0) и #35 comparison по PROBE+D2 (ни одна строка не названа parity; только partial/differs/gap/unverified) — смержены; зеркало docs/site коммитом 540683b7. V2 redaction-harness → daemon #192 (go test ok, self-detection NEG контроль) в CI под watcher'ом. Инцидент инфраструктуры: общий opencode serve-демон подвесил четыре queued-сессии (0% CPU, ноль на диске);clients убиты, лансы перезапущены с `--standalone` (приватный сервер; сам сервис не трогать — на нём интерактивные TUI пользователя) — штатный маршрут параллельных исполнителей отныне только standalone. PROBE-отчёт/логи и V4(labels-цепочка)/V5(docs-lint) брифы: /tmp/rheic-gyrel-20261127/. r7 собирается (rsbx v0.0.82 + sandboxesd v0.0.105 + патченный лаунчер v0.1.3, бриф /tmp/rheic-brief-r7.md); публикация после live-гейтов архитектора. Очередь: V4, V5, B2–B5 (ports-lease, CP-warning по A3, PT-allowlist по PT-1), M2 Linux real-bundle.

**Смена 2026-11-26 (вечер), хвосты post-r5, исполнители deepseek/deepseek-flash (opencode auth штатный):** F1 cli TUI-race (branch `feature/S111-racefix` @ `2e15343`, запушена; PR pending) и F2 daemon header-strip (branch `fix/S17-header-strip`, коммит локально, push pending) — оба ревьюены архитектором построчно, таргетные race-гейты пересняты архитектором (cli `internal/command` ok; daemon `internal/secretproxy` ok 5.5s). Брифы: `/tmp/rheic-cli-brief-f1.md` sha `602d0170…`, `/tmp/rheic-daemon-brief-f2.md` sha `45a89afa…`; логи: `/tmp/rheic-cli-ds-f1.log` sha `75d9e82e…`, `/tmp/rheic-daemon-ds-f2.log` sha `911edf6d…`; репорты: `/tmp/rheic-tail-evidence-20261126/EXECUTOR-REPORT-F{1,2}.md` (sha `738d82f0…`/`f57ad1dd…`). Инфра-сбой: permission-classификатор сессии (qwen3.8-flash) периодически недоступен — git push/gh PR/logo-subagent на момент записи блокированы, очередь возобновления: push F2 → PR F1+F2 → CI → merge → тег-поезд; не считать slices merged до фактических PR/CI. ✅ GitHub labels созданы. **Брендинг (владельческое поручение 2026-11-26):** пакет `gyrel-black-sun-integration.zip` (~/Downloads) распакован/проверен в `/tmp/gyrel-logo-20261126/` (SVG — чистый вектор, без скриптов; `gyrel-black-sun.svg` sha `9e9b50c8…`, `gyrel-mark.svg` sha `30538632…`); интеграция на сайт gyrel/sandboxes — только swap логотипа/favicon, тема (Anthropic-style)/палитра/навигация не меняются; исполняет docs-sync-сабагент по брифу `/tmp/rheic-logo-brief.md` sha `c1cb10de…` (запуск pending — тот же класс блокировки); после PR — зеркалить в docs/site план-репо.

### 5.4-old Точка возобновления (2026-11-22) — закрыта/перенесена выше

1. Дождаться GitHub Release cli v0.0.68 (release.yml после тега).
2. ✅ **LIVE-акцептанс P1.5 выполнен 2026-11-24** (roundtrip v11, daemon v0.0.91; строка среза §5.2).
3. **Live L7-матрица P1.2a** (ADR-0001 фазы 2–5; пока транспорт и контрольная плоскость релизованы, enforcement-матрица не заявлена).
4. **P1.4 секрет-хвосты:** `secret set-custom` (api+daemon+cli; vault-only значения, legacy static headers не возвращать), `--refresh` policy parity, keychain chunking release.
5. **P1.8 skills git add/update** (synthetic git fixtures).
6. **P1.2b approvals/profiles**, kit/template строки в `policy ls`, global filesystem rules.
7. **P1.6 kits** pack/positional refs/mixins/kit-args/`--mount` (OCI/signatures — отдельный подэтап).
8. **P1.11 clone** ext4-disk depth + watchdog forward-recovery.
9. **P1.12 TUI events** (после live P1.1).
10. **P1.13 SSH** — требует явного согласия владельца (security-контур не начинался).
11. **P1.14 хвосты:** detach-gesture, terminal-title шаблон, `reset --preserve-secrets`, `diagnose --upload`, формат ID.
12. Параллельно: P0.4 ownership-boundary решение владельца; P0.5 native bundle rebuild + signed digest enforcement default; P0.6 platform/fault matrix с выделенным runner; P0.3 Codex transport/revocation live; P1.9 per-agent probes по одному агенту на срез.


**ПАУЗА 2026-11-27 (по указанию владельца; возобновление отсюда):**
- **daemon#192 (redaction-harness X-3) смержена** зелёным CI после 4 итераций Windows-флага (e762ae5→ad1e0b2→4ccd9e5→4a374f5; корень — 8.3 short path `RUNNER~1`, `~` не входил в token-класс; фикс-архитектора + фикстуры, регрессия запинена в обоих spelled variant'ах). Тега для test-only среза не резали (общий bump-поезд).
- **r7 НЕ опубликован.** Артефакт готов и верифицирован: `/tmp/gyrel-bundle-r7/gyrel-sandboxes-alpha-darwin-arm64-r7.tar.gz` sha256 `396905c8b3098dc37a106d5ceffbe8531ed0b5b307feac464133e044e3401113` (dual-build identical; rsbx v0.0.82 + sandboxesd v0.0.105 + launcher v0.1.3 с pre-verify; gvproxy/asset'ы byte-identical r6). Пройденные live-гейты: bootstrap+managed_verify, **tamper rc=1 ДО boot с нулём сайд-эффектов**, diagnose --bundle rc=0, prune dry-run корректен.
- **Живой тест-стенд оставлен намеренно** (дорогой pull): state `/tmp/rheic-r7-state`, daemon r7 (socket `sandboxesd.sock`, containerd pid в `containerd.pid`), sandbox `gyrel-r7-live-4d8c` в creating (containerd-root ~421MB, Docker Hub троттлинг ~30КБ/с). Возобновление: дождаться running → exec/cp/rm-регрессия классификатора → stop → prune --filter status=stopped (live-контракт) → cleanup → `gh release create alpha-2026-11-26-r7` (notes по образцу r6 + changelog-секции cli/daemon уже на месте) → site версия-синхронизация r7 → тег-хвост daemon (v0.0.106 bump за #192 по желанию).
- Очередь после r7: V4 labels-цепочка (бриф готов), V5 docs-lint (бриф готов), B2–B5 (ports-lease, CP-warning по A3, PT-allowlist по PT-1), M2 Linux real-bundle в Lima.
- Все исполнители-артефакты в /tmp/rheic-tail-evidence-20261126/ и /tmp/rheic-gyrel-20261127/ (манифесты sha на месте).

**Labels-цепочка V4 (2026-11-27 вечер):** api #40 смержена → tag **v0.0.40** (labels на Sandbox=24/CreateRequest=19, buf-ген drift-free). core #18 смержена → tag **v0.1.1** (Labels+ValidateLabels+strict codec; архитектор откатил лишний api-require: core намеренно stdlib-only). daemon **PR #193** (V4c): схема v9 labels TEXT в той же backup-дисциплине, LABEL_INVALID в реестре, preflight до любых мутаций, corruption→UNKNOWN_STATE перед ownership; полный race у архитектора **24/23 пакета ok, 0 fail** (29 codex-sandbox фейлов — окружение); hugeParam 256→264 с инлайн-обоснованием. cli **PR #160** (PT-4): parsePortSpecStrict сохранил accept/reject матрицу (:80 уже отвергался empty-host правилом — compat не сломан; SPEC_INVALID префикс; 36 subtests). Важно-прецедент: **beam-free соврала про тесты** («TestPortSpec pass» = `[no tests to run]`); PT4b первая попытка зависла в сети (убита), PT4b2 (flash) дописал тесты по анти-инфляционным инструкциям — free-моделям теперь всегда нужен verbatim-PASS требование. SDK **V4d** (labels passthrough + извлечение ErrorInfo MachineCode) в работе; далее V4e (cli --label флаг + prune label-фильтр golden) после sdk-тега. J-1 (осиротевший create-journal блокирует same-name retry) — подтверждён дважды в r7 live-прогоне, доказательства в evidence (orphan-journal-J1*.json), срез в очереди B-faults.

**Цепочка labels закрыта кроме последнего звена (2026-11-27, вечер II):** sdk#41 смержена → tag **v0.0.37** (labels passthrough + ErrorInfo→Error.MachineCode с registry-гейтом); daemon#194 → **v0.0.106**; cli#161 → **v0.0.83**; watcher-аномалия daemon#194 (Format status IN_PROGRESS при job success 75 мин) — GitHub status-sync glitch, не код. **V4e в полёте** (flash, feature/V4e-label-cli): `run/create --label k=v` (повторяемый, docker-style, local shape-guard до RPC, полная грамматика остаётся daemon-side), prune `--filter label=` становится живым (golden-обновка), labels только в machine-output (таблица не раскрывает), sdk-bump v0.0.37. PR с verbatim-PASS тестами; merge по green CI; следующий bundle-r8 включит v0.0.83/.106/… после V4e. Готовые очереди: V5 docs-lint уже в main сайта; J-1 (orphan create-journal) и B2–B5 срезы записаны; PT-1 CIDR-allowlist и CP-warning — следующие security-срезы после V4e.

**Цепочка labels ПОЛНОСТЬЮ закрыта (2026-11-27, вечер III):** V4e смержена в cli #162 (14/14 SUCCESS, полный suite архитектора 7/7, verbatim-PASS 27 строк в отчёте): `run/create --label KEY=VALUE` (повторяемый, last-wins, клиентский shape-guard, daemon остаётся авторитетом грамматики), `prune --filter label=` живой, labels только в machine-output. Итог цепи: **api v0.0.40 → core v0.1.1 → daemon v0.0.106 → sdk v0.0.37 → cli v0.0.83**, финальный bump cli#163 (v0.0.84) в CI с тегом после merge. Замечание процесса: V4e-исполнитель нарушил установку no-git-writes (сам закоммитил и открыл PR) — результат провалидирован архитектором полностью (содержимое коммита, тело PR без атрибуции, тесты), инцидент учтён: следующие брифы получат явный запрет push/PR отдельным пунктом. Исполнительские worktree снесены (все ветки в main); артефакты r7 и evidence сохранены.

**J-1/CPW/PT-1 старт + процесс-инцидент (2026-11-28):** J-1 initial dispatch (codex, daemon clone) ВЕРНУЛСЯ с нарушением архитектуры: `replace github.com/gyrel/sandboxes-runtime => ./third_party/...` + вендоринг снапшота рантайма целиком — прямо против AGENTS §2 (no replace, 1 модуль=1 репо). Архитектор отклонил: дерево откачено (go.mod/service.go checkout, third_party/ и тест-файл удалены), истинный разбор показал writer живёт в runtime `internal/journal/writer.go` (writeInitial os.Link EEXIST, Complete unlink только на успехе; backend.go каждый error-return после NewWithOpID без retire — орфан подтверждён структурно; ContainerID gyrel- префикс намеренный branding, не баг — пункт из брифа снят). Пере-диспатч: **J1r на runtime** (codex, fix/J1r-journal-reclaim): Writer.Abort() с samestat+token верификацией (идемпотентен, not-owner отказ), EEXIST-reclaim в writeInitial (строго: same id + non-terminal phase + older started_at, один retry, иначе fail-closed как сейчас), откат-вызовы Abort() во всех error-ветках backend. Follow-up после тега runtime: daemon-wiring (bump runtime-тега). **CPW** (flash, cli, feature/CP-warning) идёт: host→guest дисклейзер по basename (без абсолютных путей), host_source_basename в machine-output, daemon-side cp audit = отдельный контрактный срез (записать). **PT-1** бриф готов (/tmp/rheic-gyrel-20261127/brief-pt1.md, evidence-dir /tmp/rheic-tail-evidence-20261128): settings network.publish.allowedCIDRs (netip.Prefix strict), wildcard-запрос 0.0.0.0 навсегда forbidden даже при allow 0.0.0.0/0 (асимметрия запинена тестом), grant→gyrel.port.publish-granted. Старт после J1r. Правило процесса усилено: в каждый бриф явный пункт «NO go.mod changes, NO vendoring, NO replace».

**B-очередь вечером (2026-11-28):** PT-1 daemon **#196 смержена** (моё финальное security-прочтение перед merge: unmap→unspecified-check до allowlist, loopback short-circuit, fail-closed compile; watcher отдельно отметил нетесивную NTFS-матрицу) → bump **#197 → tag v0.0.108**. J-1 закрыт поездом runtime **#98→v0.1.4** + daemon **#195→v0.0.107**. Slogx **#6→v0.3.1** (PortPublishGranted/Refused, OutcomeDenied переиспользован); daemon-переключение с raw LogAttrs на конструкторы — follow-up при следующем bump-окне go.mod. CPW cli **#164**: первый CI красил Windows Test → вскрыл ДРЕВНИЙ бап направления cp (`C:\…` резолвился как SANDBOX:PATH из-за IndexByte(':')); фикс-архитектора (drive-letter классификатор + табличные тесты, включая трейдоф `a:/x`, легален т.к. имена ≥2 символов) закоммичен в ветку (5da4649), watcher переснимает. Три подряд зависания opencode --standalone (CPW 1×, CPW-FIX 1×, PT4b 1×) — сеть/DeepSeek API штормят; лечение: убой висяков по 0%-CPU + ретрай, маленькие точечные фиксы архитектор доделывает сам. После зелёной #164: cli bump v0.0.85 → **r8** (rsbx .85 + sandboxesd .108 + runtime-ассеты без изменений + launcher v0.1.3) → live-гейты → публикация → site sync.

**CPW закрыта (2026-11-28, вечер):** cli#164 смержена после 4 итераций (bf12b2f→5da4649→4ac11d2→a87afc8): финальная форма — продукт-гейт `hostSourceCopySupported` (build-tag пары у стабов), отказ до открытия exec-сессии, disclosure-нота первой; fail-closed-порядок стал test-pinned invariant на обеих OS-семьях (Windows Test зелёный на NTFS, Lint чист после helper-рефакторинга). Bump cli#165 → v0.0.85 в CI. Продуктовая запись в ledger: `rsbx cp` host→guest на Windows unsupported до safe-open — текст отказа типированный, без путей. После зелёного bump: тег v0.0.85 → старт r8 (rsbx .85 + sandboxesd .108 + launcher .1.3) → live-гейты включая J-1-сценарий (same-name retry после failed create) → публикация → site-sync r8.

**r8 опубликован (2026-11-28):** release `alpha-2026-11-28-r8`, ассет `gyrel-sandboxes-alpha-darwin-arm64-r8.tar.gz` sha256 `e66b4d5fc1dab8e3bb193800a3c013057f789c454f321c55b36d528b23df8644` (дайджест релиза == локальная dual-build), сайдкар. Состав: rsbx v0.0.85 + sandboxesd v0.0.108 + helper v0.0.108 + лаунчер r7 (byte-identical, sha 7e38baa3… — tamper-before-boot уже доказан VERIFY-C на тех же байтах), runtime/build byte-identical r7 (gvproxy 00b888e7…). **LIVE-батарея архитектора на r6-подобном стеке, чистый state:** bootstrap+pre-verify+managed_verify ok (containerd pid записан); create с `--label team=platform --label env=test` → sb_…, labels видны в ls --format json и ОТСУТСТВУЮТ в таблице (0 hit); exec ok; cp host→guest → нота по basename, 0 утечек абсолютного пути, контент дошёл в гостя; PT-1 non-loopback bind без ключа → отказ rc=2, ноль сайд-эффектов (нет leftover-песочницы); stop→`prune --force --filter label=team=platform` → `sb_…|removed`, summary pruned=1, инвентарь пуст — **labels-цепочка api→core→daemon→sdk→cli работает сквозняком живьём**; diagnose --bundle rc=0; journal чист после полного цикла. **НАЙДЕНО (не блокer r8, в очередь):** `parsePortHostIP` (cli ports.go:155) хардкодит loopback «host IP must be loopback» — из CLI non-loopback publish недостижим, т.е. операторский PT-1 allowlist работает только через прямой gRPC/SDK, не через `rsbx run --publish`; это было до r8 (PT-1 — daemon-половина). Follow-up срез: выровнять CLI-парсер (разрешить non-loopback-синтаксис, решение оставляет daemon-allowlist) + E1-контрол. Site-sync r8 запущен (бриф включает новые факты: labels, CLI-loopback-limitation, cp disclosure/Windows-unsupported).

**PT4c (2026-11-28):** live-батарея r8 вскрыла end-to-end разрыв — CLI `normalizePortHostIP` хардкодил loopback и не пропускал конкретные non-loopback IP к daemon-allowlist (операторское решение PT-1 было достижимо только через прямой gRPC). Флэш-срез выровнял парсер (пропускает валидный конкретный адрес, оставляет запрещёнными wildcard 0.0.0.0/:: и мусор; family-check и PT-4 грамматика целы; BIND_FORBIDDEN демона рендерится через MachineCode-путь). Архитектор переснял: полный race 7 пакетов ok, lint 0, windows build ok; verbatim-PASS 28 строк. **cli#166** открыта, CI под watcher'ом. После зелёного: merge → bump v0.0.86 → r8 остаётся текущим релизом (содержит PT-1 daemon-половину; CLI-достижимость доедет в r9-поезде вместе с v0.0.86). Site-sync r8 в процессе (PR ещё не поднят).

**r8 замкнут, остаток добивается (2026-11-28):** site-sync #38 смержена+задеплоена (живой сайт отдаёт alpha-2026-11-28-r8 / v0.0.85 / v0.0.108, зеркало `bbbda749`); bump cli#167 → tag **v0.0.86** (PT-4c достижимость non-loopback через CLI — доедет в r9). Разведка остатка: порты резолвятся живым bind-пробом (`probeHostPort`), не lease-таблицей — PT-3/SR-4 из дизайна по факту закрыты этой архитектурой (решение в коде), отдельный lease-срез не требуется. **SWX** (flash, feature/SWX-slogx-constructors, в работе): bump slogx v0.3.0→v0.3.1 direct, замена raw `slog.LogAttrs` в port_events на конструкторы PortPublishGranted/Refused с сохранением op_id/req_id корелляции (аудит other emitters обязательным пунктом брифа), добавление refusal-события. По зелёному: review → merge → daemon bump v0.0.109 → **r9** (cli v0.0.86 + daemon .109) → live-гейты → публикация → site-sync. M2 Linux real-bundle остаётся крупным architect-срезом вне flash-очереди.

**r9 опубликован и сайт синхронизирован (2026-11-28/29):**
- **Релиз:** опубликован `alpha-2026-11-28-r9` на GitHub Releases (`gyrel/sandboxes`). Ассет `gyrel-sandboxes-alpha-darwin-arm64-r9.tar.gz` (sha256 `17486f04035eb431733786b73e84e48fca48db06cd7799244cd5bacc68465510`), сайдкар `.sha256`. Состав бандла: CLI `rsbx` v0.0.86 (PT-4c non-loopback IP forwarding к daemon-allowlist), daemon `sandboxesd` v0.0.109 (slogx typed port event constructors), helper v0.0.109, launcher `gyreld-launch.sh`, закреплённый runtime v0.1.2.
- **Site-sync r9:** PR **#41** в `gyrel/sandboxes` (`chore/site-sync-r9`) проверен (docs-lint 17 cases OK, 22 EN pages, 44 controls, strict mkdocs bilingual build), смержен в `main` (commit `fc95648`), GitHub Pages задеплоен успешно (`Publish documentation` run 46198878378 success).
- **Defensive Security Slices (Go-модули):**
  - Gateway PR **#35** смержен: `policy/dns.go` (`IsPublicAddress`, `ValidateDNSAnswers` с отсечением приватных и зарезервированных диапазонов) + детерминированный движок приоритета политик (`policy/engine.go`).
  - Daemon PR **#201** смержен: `internal/workspacefs` (descriptor-relative boundary на базе `*os.Root` с обнаружением циклических и out-of-bounds symlink) + `internal/obslog` `RedactingHandler` (маскирование Bearer токенов, ключей авторизации и секретов в логах).
  - Daemon PR **#202** смержен: фиксация роутабельного публичного IP в фикстуре `registry_policy_port_test.go` для совместимости с DNS-валидацией gateway.
  - CLI `origin/main` получил PR **#168** (tag `v0.0.87`): канонический бинарник переименован в `bourn`, алиас `rsbx` сохранён для совместимости.
- **Очистка репозитория от мусора:**
  - Удалены 18 125 случайно закоммиченных файлов `.venv` из индекса git корневого репозитория; локальный каталог `.venv` в корне удалён (в `docs/site/.venv` сохранена чистая venv для mkdocs).
  - Удалены распакованный бинарный каталог `gyrel-sandboxes-alpha-darwin-arm64/`, пустые временные каталоги `state/`, `ws/`.
  - Удалены устаревшие worktree в `.worktrees/` и `modules/.worktrees/`, выполнена очистка `git worktree prune`.
  - Добавлен корневой `.gitignore` (`.venv/`, `gyrel-*/`, `state/`, `ws/`, `.gemini/`, `.idea/`, `.vscode/`, `*.tar.gz`).
  - Все Go-модули (`modules/*`) актуализированы до `origin/main`, 100% unit- и race-тестов проходят (зелёные).
### 5.5 Исполнение P1.5 live-цепочки — 2026-11-22/23

Первый полный live-прогон `template save` на owned-VM (`rheic-tpl-live-f3a9`, shell agent, workspace `/tmp/rheic-tpl-ws-f3a9`, daemon v0.0.80→v0.0.81) вскрыл два дефекта, которых не видел fake-runtime suite — ровно класс багов, ради которого живые прогоны и требуются:

1. **Capture walk виртуальных ФС** (runtime #74 → v0.0.50): GNU tar падал с exit 2 на нечитаемых proc-узлах (guest root без CAP_SYS_ADMIN) и раздувал архив через `/run/bundles` (EROFS-слои видны из merged root). Фикс: excludes `proc/sys/dev/run/bundles` в argv и подавление whiteout/additions под этими префиксами в `ocilayer.Diff` + bounded stderr tail. Evidence: stderr 10885 строк `/tmp/rheic-p15-live-20261122/failing-capture-stderr.txt` (SHA-256 `78fcc5d0…`).
2. **Charset-баг грамматики путей** (runtime #75 → v0.0.51): `entryPathCharset` проверял `ContainsAny(p, "\\x00")` — набор литер backslash/`x`/`0`, — и отвергал любую реальную гостевуюpath'у с `x`/`0` (`etc/alternatives/babeljs-external-helpers`). Unit-фикстуры из коротких путей это не ловили.
3. **P18 skills no-op не был в релизе**: ветка `0221598` не попала в main (запись поезда v0.0.75 расходилась с кодом); воспроизведено live (`run shell` → conflict), смержено через daemon #161 → daemon v0.0.81 (runtime v0.0.50). **Live-подтверждение фикса выполнено:** `rsbx run -d shell` без `--skills=off` на daemon v0.0.81 — успех (`sb_4d4021b9…`, удалён).
4. **CLI template-help врал** («save/load/rm are not implemented» при работающем v0.0.68 dispatch) — текстовый фикс: CLI PR **#137** merged (ветка `fix/P114-template-help`; исполнение делегировано opencode по указанию владельца, reviewed line-by-line, гейры пересняты: build/vet/fmt/`-race`/strict-lint 0; в публичных материалах атрибуция отсутствует по AGENTS §3).
5. **Base — multi-platform OCI index** (runtime #76 → v0.0.52): roundtrip на daemon v0.0.82 дошёл до `read base image` и упал на `index with 4 manifests` — registry-образы (shell template `docker/sandbox-templates@b178ca62…`) это OCI-index с per-arch + attestation children; резолвер принимал только single-child index. Фикс: выбор child по `cfg.Platform` (грамматика `ctr --platform`), пропуск attestation, fail closed при 0/>1 совпадений + юнит-таблица на живую форму 4-child index.
6. **Base-слои сжаты** (runtime #77 → v0.0.53, merged `abaff59`, tag pushed): roundtrip на daemon v0.0.83 прошёл index/capture/base-manifest и упал на `resolve base listing: layer sha256:00dbf115…: archive/tar: invalid tar header` — content store хранит registry-блобы в `tar+gzip`, листер читал их как raw tar. Фикс: снафф magic (gzip stdlib/zstd klauspost v1.20.2 plain-passthrough), media-type как перекрёстная проверка, mismatch fail closed; первый прямой тест-контур на `StreamBaseListing` (был zero-coverage). Daemon bump-ветка `chore/P15-runtime-v0.0.53-bump` запушена (build+service-tests зелёные, CHANGELOG v0.0.84); далее PR → CI → merge → tag `v0.0.84` → release → установка → финальный roundtrip v4 (save→export grep workspace=0→whiteout/opaque→boot без pull→guest-state→cleanup).
7. Побочно подтверждено живьём: P0.1 redaction в pull-ошибке (`<host-path>/containerd.sock` в выводе boot-ошибки), EnsureImage-семантика (pull только при absent local; после удачного import template boot пойдёт без pull — проверить на финальном прогоне).
8. Релизы цепочки: runtime `v0.0.50/.51/.52/.53/.54` (main `6d4ebdd`), daemon `v0.0.81/.82/.83/.84/.85` (v0.0.85 работает локально, runtime v0.0.54). Roundtrip v5 на daemon v0.0.85: capture/decompress/index/dedup в live проходят, save упал на `build template layer: unsafe path: bad hardlink target on "usr/bin/perl5.40.1"` — седьмой live-дефект: GNU tar пишет hardlink-таргет с `./`-префиксом, registry-базы — чистые относительные имена; мисматч делал неизменные hardlink'и «изменёнными», ре-эмиссия падала на clean-валидации. Фикс: runtime **#79** → `v0.0.55` (`normalizeLinkTarget` на capture/base/stream + `includeHardlinkTargets` — слой самодостаточен, dangling/virtual/opaque-таргеты fail closed; тесты ./-normalized meta, target-drag inclusion, три отказа, accept/reject-таблица; гейты: full race rc=0, lint 0, vuln clean, `/tmp/rheic-p15h-runtime-race.log`). Далее daemon bump → `v0.0.86` (merged `40c3341`, tag pushed).
8b. **Root-маркер архива** (roundtrip v6 на daemon v0.0.86, 2026-11-23): `plan references 1 entries absent from capture (first: [])` — GNU tar `-C / .` пишет участник `./`; индекс сводил его к пустому пути и записывал как запись, которую стрим слоя намеренно не эмитит. Фикс: skip root marker в `metaFromHeader` + полный plan→stream тест. Runtime PR **#80** → `v0.0.56` (merged `5ac466f`, tag pushed); daemon bump → **#167 → `v0.0.87`** (merged `e4174e0`, go.mod v0.0.56, tag pushed, release в работе) → установка бинаря → roundtrip v7 = финальный акцептант P1.5. Девять дефектов подряд вскрыты исключительно live-путём (fixtures писали имена без `./`, синтетические пулы без ссылок/аттестаций/gzip-слоёв) — coverage-by-fixture не заменяет owned-VM acceptance; правило подтверждено empirically.
7. Хвост к сверке с baseline (unknown, не дефект): `template rm` на несуществовавшем имени даёт success («Removal also accepts images imported out of band» — намеренная семантика daemon); живой sbx-ответ на rm absent-имени не захвачен — добавить в следующую probe-серию.

Цепочка закрытия: runtime #74 → `v0.0.50`, #75 → `v0.0.51`, #76 → `v0.0.52` (merged `178a2a7`, tag pushed); daemon #161 → `v0.0.81` (release 22 assets), bump #162 → `v0.0.82` (release, локально работает), bump **#163 → `v0.0.83`** (merged `e769d9a`; tag локально создан, push ждёт восстановления классификатора) → установка бинаря → финальный прогон roundtrip (probe create default-skills → save → export grep workspace=0 → whiteout/opaque в diff-слое → boot `${REF}` без pull → маркер/nested/whiteout в госте → cleanup). Probe-ресурсы прошлого прогона удалены trap'ом; `rsbx ls` пуст.

Релизы сессии: runtime `v0.0.50` (`dbced05`), `v0.0.51` (`c1b42f8`), `v0.0.52` (`178a2a7`), `v0.0.53` (`abaff59`), `v0.0.54` (`6d4ebdd`), `v0.0.55` (`1eb4f4c`), `v0.0.56` (`5ac466f`); daemon `v0.0.81`–`v0.0.87` (v0.0.87 локально, runtime .56); CLI `fix/P114` merged `a6dcb21` (v0.0.69 не тегирован). Все merge — после полностью зелёного обязательного CI на точном SHA; tag creation через admin bypass как в прежних поездах.

10. **Import без platform/snapshotter** (roundtrip v7 на daemon v0.0.87): capture→index→manifest→listing→plan→stream прошли, save упал на `ctr images import … unable to initialize unpacker: no unpack platforms defined` — managed containerd.toml регистрирует erofs без default unpack platforms; pull передаёт флаги, import нет. Фикс: runtime **#81** → `v0.0.57` (import зеркалит pull-флаги, константы, redaction не тронут; argv-тест). Режим командной работы (решение владельца 2026-11-23): архитектор = эта сессия (ревью/гейты/release train/live), исполнители в изолированных worktree: **codex CLI** упёрся в usage-limit аккаунта (до 2026-11-24 14:52) — импорт взят архитектором; **opencode** закрыл P1.8 `skills add/update` (`feature/P18-skills-git`, 1423 строк: synthetic-git suites, URL-гейт https/file с userinfo/query refusal, provenance registry, symlink fail-closed, local-edit protection; независимые гейты пересняты: race rc=0, lint 0, vuln clean; CLI PR откроется при окне классификатора; в PR-body записаны limitations: partial-commit multi-skill add, ssh/credential-helpers refusal, префикс `skills import:`). Брифы/логи: `/tmp/rheic-brief-*.md`, `/tmp/rheic-delegate-*.log`; worktree-и `/tmp/rheic-wt-codex-import`, `/tmp/rheic-wt-opencode-skills`.

Далее: merge/tag `v0.0.57` → daemon bump → `v0.0.88` → установка → roundtrip v8 = финальный акцептант P1.5.

11. **diff_ids из дескрипторов** (roundtrip v8 на daemon v0.0.88, runtime v0.0.57): import наконец прошёл в unpacker и был отвергнут containerd: `wrong diff id calculated on extraction` — `AssembleWithConfig` пересобирал `rootfs.diff_ids` из дескрипторов слоёв (= digest сжатых blob'ов для registry-слоёв), тогда как OCI-контракт требует digest'ы распакованного содержимого из base-config. Фикс: runtime `fix/P15-base-diffids-from-config` (helper `templateConfigDoc`: base-config diff_ids сохраняются, count-mismatch fail closed, diff-layer digest дописывается; фикстура ctr теперь несёт registry-shaped diff id — раньше uncompressed-fixture маскировала класс бага; гейты: race rc=0, lint 0, vuln clean). PR #82/CI/merge/tag `v0.0.58` → daemon bump `v0.0.89` → roundtrip v9. Одиннадцатый дефект, найденный строго live-путём.
12. Командный режим (владельческое решение 2026-11-23): архитектор = эта сессия (ревью/гейты/release/live); **codex CLI** — usage-limit до 2026-11-24 14:52 (импорт-фикс взят архитектором как 3-строчный); **opencode** deliver: P1.8 `skills add/update` (CLI PR **#138**: 3 commits, ~1423 строк, synthetic-git fixtures, URL-гейт https/file+userinfo/query/ext refusal, provenance registry, symlink fail-closed, local-edit protection; CI CLEAN после фикstuра-version bump `internal/version` 0.0.68→0.0.69 — guard-тест репозитория ловит рассинхрон changelog↔version; merge в очереди при окне классификатора). Ограничения записаны в PR: partial-commit multi-skill add, ssh/private-repo refusal, префикс `skills import:` в shared-ошибках.

13. **P1.5 FINAL LIVE ACCEPTANCE — PASSED 2026-11-24 (roundtrip v11).** Цепочка #10→#13 домержана живьём: #12 — capture GNU-tar с unanchored `--exclude=proc|sys|dev` вырезал вложенные `usr/include/.../sys` и т.п., плюс base-файлы под `/run` (свежий tmpfs) → whiteout-каталоги с whiteouts внутри → erofs differ `Could not format the device [Error 20] Not a directory` (evidence `/tmp/rheic-p15-v9-20261124/analyze/difflayer.bin` 6.2 MiB, blob `81a656d4…`; guest-проба подтвердила семантику tar; фикс runtime **#83** → `v0.0.59`: anchored `./proc|./sys|./dev|./run` + fold ancestors + `provides`-gate в CLI не входил; там же otel v1.47.0 для GO-2026-6974); #13 — OCI-импорт containerd игнорирует docker RepoTags, имя генерировалось `import-<date>` → `archive did not provide …:v1` (фикс runtime **#84** → `v0.0.60`: `org.opencontainers.image.ref.name` в index + `--base-name`, last-colon split). Релизы: runtime `v0.0.59/.60`, daemon `v0.0.90/.91` (установлен, checksum OK), roundtrip v11 все проверки зелёные (§5.2). Побочно: asset путаница `rheic-server` (self-hosted control plane) vs `sandboxesd` (local daemon) — ставить всегда `sandboxesd-*`.
14. **Командная работа, смена 2026-11-24 (opencode, квоты: deepseek API-key мёртв, haiku по одному сеансу; codex limit до 14:52 11-24; консультации — qwen4-max read-only по решению владельца).** Срезы: P1.2b-half CLI **#139** merged (`policy ls --include-inactive`/STATUS, fail-closed `policy profile ls` — backend не отдаёт governance-профили); kits P1.6-1 CLI **#140** merged (`kit validate/pack`, ZIP-грамматика, мои кросс-ОС фиксы Windows-тестов + `archiveEntryName` покрытие на всех платформах); kit-args CLI **#141** merged (env-инъекция, билд-гейты; ужесточил `v3NeedsBuilder` — добавил `provides`); API-контракт **#36** → `v0.0.36` (ApprovalService List/Inspect/Respond с disclosure-границами, fail-closed FAILED_PRECONDITION без OS-провайдера, SetCustom vault-only; owner decision — полный placeholder только в write-ответе, маскированный в inventories); SDK **#37** → `v0.0.33` (optional-capability обвязка, `ErrApprovalProviderUnavailable`, тесты на gRPC-фикстурах — публичного fake-клиента в SDK нет, паттерн репо сохранён). Daemon-срез закрыт: `SecretService.SetCustom` (value только в keychain, SQLite — metadata+маска, schema v7 одной транзакцией с тестом mid-failure, host-грамматика LDH/IP/wildcard, `{rand}` плейсхолдеры crypto/rand, https-only подстановка с 502 fail-closed, single-pass Replacer, дроп guest Authorization/X-Api-Key до подстановки, canary-сканы responses/SQLite+WAL/slog) — PR **#172** merged → daemon `v0.0.92` (тег). Gaps записаны в PR: end-to-end подстановка живёт только на brokered-route (ждёт P1.2a TLS-фазы), approval-поток reference/command — до ApprovalService daemon-среза, guest env только create-time (sbx-расхождение — кандидат в §6), Go string-копии значений не обнуляются. Квоты: haiku месячный лимит opencode-go исчерпан на env-сессии (коммитов не было — срез не потерян критично), решение владельца 2026-11-24: исполнители на free-моделях плана (beam-free), гейты/ревью без изменений; env перезапущен `/tmp/rheic-delegate-opencode-p17b.log`. CLI `v0.0.70` (`d3b5e19`) и `v0.0.71` (`2ffb4fb`, set-custom+approval verbs + env UX) выпущены. **Free-модель требует усиленного ревью: env-срез пришёл без тестов и с мутацией Docker-sbx каталогов — исправлено мной до merge (#143); #144 — CI-фиксы goconst/версии.** **P1.4 LIVE-ПРОБА 2026-11-24 (cli v0.0.71 + daemon v0.0.92, api 0.0.36, лог sha `4ef70973111d1b8e2fba36bbb91a005b92b7a2a218852cc31da2b0087584bada`, `/tmp/rheic-p14-live-probe.log`):** `set-custom --host --env --value` — placeholder эхом (`rheic-…`), service из первого host, `secret ls` — строка `custom … ************0Txp`; **канари-значение отсутствует в daemon.log, sandboxes.db и WAL (grep=0)**; `--ref` — честный fail-closed «require trusted host approval, which is not available»; `policy approval ls` — «unknown service ApprovalService» (RPC не зарегистрирован до approval-среза; кандидат на дружелюбный текст); `secret rm --force` — удалено, ls чист. Daemon ApprovalService merged: PR **#173** → daemon `v0.0.93` (pending-only List, fail-closed respond-матрица, typed provider seam, bounded retention; free-модельный код переписан архитектором начисто + тест-сьиты дописаны — процесс-заметка в PR body). Live-прогон approval-потока на daemon v0.0.93 ВЫПОЛНЕН 2026-11-24 (лог sha `0bb0eb339e1567d1…`, `/tmp/rheic-approval-live.log`): challenge через `secret set-custom --ref`, `policy approval ls/inspect` показывают disclosure-поля, `respond --option approve-and-remember` → «trusted approval provider is unavailable» rc=1 (fail-closed), `respond --option deny` → успех, ls пуст, `op://` в daemon.log/SQLite = 0. Далее merged: CLI **#145** (P1.12-1 TUI events/logs — алиас-слой переписан архитектором, race-фикс lastEventRevision, nolint-шапка удалена) → CLI `v0.0.72` (тег `600f198`); api **#37** kit-policy контракт `0.0.37` (CheckKit fail-closed reason-enum, GetKitPolicyConfig, managed-sticky комментарий) → тег `c9e2f81`; SDK-обвязка merged: sdk PR **#38** → `v0.0.34` (canonical naming KitSource*/KitReason*/KitPolicyConfig; gate-0.0.37). CLI `v0.0.71`/`v0.0.72` релизы готовы (10 assets). Kit-policy цепочка закрыта полностью: daemon PR **#174** → `v0.0.94` (settings-ключи kit.*, fail-closed reason-матрица; архитекторские фиксы: managed-консистентность, пустой ref, мёртвый код; тесты дописаны), CLI PR **#146** → **#147** → `v0.0.73` (`kit validate` online; мои тесты allowed/denied/daemon-error/offline-no-connect). **Live-верификация 2026-11-24 (daemon v0.0.94 + rsbx main-build):** deny `settings set kit.allowLocalKits=false` → «local kits are disabled by policy» + hint + rc=1; restore+restart → «policy: daemon-checked» rc=0; offline не трогает клиент. UX-дыра: `rsbx settings set` не показывает requires_restart для kit-ключей (кандидат settings-среза). В работе: **codex** (первый backend-срез после снятия лимита, решение владельца): runtime crash-safe journal + ownership-safe stale socket/PID (brief `/tmp/rheic-brief-codex-journal.md`, worktree `/tmp/rheic-wt-codex-journal`, `--sandbox workspace-write` + сеть; первая попытка без сети честно встала на аудите). Результат codex-сессии: большая journal-задача НЕ реализована (аудит: `runtime.Network` без ownership-токена/recovery, `Recover` entry-point отсутствует — design-задача архитектора перед implementation-брифом), но привезена реальная находка: **сетевой leak в create** (startCreateNetwork до валидации proxy/skills) → runtime PR **#85** merged → `v0.0.61` (регресс-тест `network.started==0`); daemon bump **#175** → `v0.0.95` установлен live. CLI-release `v0.0.73` (`40b45c1`, kit validate online). **MCP chain (P1.3) contracts closed:** api **#38** → `v0.0.38` (load/unload/inspect/auth status+rm/start-auth challenge, MCPServerDetail safe-identity, register+OAuth поля; `--local`/`--skip-ssrf-check` отложены с security-обоснованием — кандидаты в §6), sdk **#39** → `v0.0.35` (`MCPServerManagement`, каноничные имена). **ADR-0009 ПРИНЯТ владельцем** (полный контур: journal + bundle-маркеры + Network ownership tokens + Recover; GC-толерантность через fault-тесты) → big-bang попытка не дошла (2 частичные сессии), разбит на шаги: **steps 1-2 merged** PR **#86** → runtime `v0.0.62` (parser+writer от codex; `RecoverDir` переписан архитектором на os.Root после слома Windows-гейта unix-вариантом; Windows fix fsync-каталога — в том же PR); **step 3 merged** PR **#87** (`9757485`): create-транзакция в журнале, architect-фикс container-leak при post-Run journal failure, closed-guard, lifecycle-тесты. **Step 4 merged** PR **#88** → runtime **`v0.0.63`**: optional `NetworkAttester` (StartOwned + tri-state AttachmentState absent/owned/foreign; ErrOwnershipUnsupported), create-интеграция токена, `Backend.Recover` reconciles network+container (owned→stop/delete, foreign/unsupported→LEAVE+finding), lifecycle-тесты; редизайн архитектора после двух design-ошибок черновика (bool Owned смешал gone/foreign; Attach без ports). **Step 5 merged** PR **#176** → daemon **`v0.0.96`**: gateway-адаптер = `NetworkAttester` (token-bound starts; absent/owned/foreign без догаданий после restart), `Service.RecoverRuntimeJournal` + вызов на startup до RPC-листенера (findings→info, systemic→error без bracketing startup), socket/proxy-пути уже соответствовали ADR (lstat+uid+live-listener — аудит). Мост-алиас `ctr.JournalFinding/JournalRecoverer` — runtime PR **#89** → `v0.0.64`. **ADR-0009: все 5 шагов в main** (runtime `v0.0.62/.63/.64`, daemon `v0.0.96`). **MCP daemon-implementation merged**: PR **#177** → daemon **`v0.0.97`** (Load/Unload/Inspect/AuthStatus/AuthRm/StartAuth + register OAuth fields; структурная гарантия: unapproved stdio-сервер отсутствует в реестре → load/call недостижимы; честно отложены: list_changed notification seam, OAuth discovery/DCR/browser (StartMCPAuth=FAILED_PRECONDITION), AS-metadata consumer, ToolsCount/sync-tracking). В работе: нет активных исполнительских сеансов. **MCP CLI merged**: PR **#148** → CLI **`v0.0.74`** (load/unload/inspect/auth + add OAuth-флаги; тесты дописаны архитектором — сессия пришла без них). **StateDir-хвост закрыт**: daemon PR **#178** → `v0.0.98` (journal recovery корень = --state; recovery-warning больше не воспроизводится). **MCP LIVE-ПРОБА 2026-11-24 (cli v0.0.74 + daemon v0.0.98; лог sha `05e7a19c7d2f5a04115ae9552cb066b8e2d98d7a2f931997fcaac7d9d384e936`, `/tmp/rheic-mcp-live.log`):** negative-paths честные (not-found до регистрации; auth rm без данных → сообщение rc=0; non-TTY approve → fail-closed); allowlist `mcp.remote.allowedHosts` (comma-exact-DNS, restart required) работает; `mcp add --url` после consent → challenge `de01f84d…` виден в `policy approval ls` с корректным disclosure (`mcp.rheic-canary.test:443/mcp`, без заголовков); APPROVE → fail-closed «trusted approval provider unavailable» (OS-провайдер = P1.3 production, релиз-блокер список §6-8); DENY → success, регистрация отсутствует; cleanup подтверждён (ls пуст, песочница удалена, точечный rm рабочего каталога). Локально: rsbx `v0.0.74`, sandboxesd `v0.0.98`. Очередь: MCP OS-backed approval provider (P1.3 production seam), P1.11 live clone-проба sbx + watchdog, P1.14 detach-keys live-PTY, P1.2a фазы 2+, settings requires_restart UX (список-ключей уже честно пишет «restart required» — проверить kit.*), list_changed notification seam, OAuth discovery/DCR (StartMCPAuth).

15. **sbx read-only probe 2026-11-24 (v0.50.1, binary SHA-256 `a1e506d1b1f2e17b…`, лог `/tmp/rheic-sbx-clone-probe.log`):**
    - P1.14 хвост закрыт фактами: `run --detach-keys` — docker-style override (`ctrl-\`, `ctrl-x,ctrl-d`), дефолт **Ctrl-\**, «leaves the session running»; cloud-only в help помечен — локальное поведение требует live-PTY сверки перед фиксом.
    - P1.6 defaults (для daemon kit-policy engine, живой baseline той же версии): `kit.allowedSources=["docker.io/"]` (JSON-массив префиксов), `kit.allowLocalKits=true`, `kit.requireSignature=false`, `kit.ignoreTransparencyLog=false`, `kit.allowExtractedAgents=true`.
    - P1.9 хвост: существует ключ `kit.shortcuts.<agent>` (claude/claude-bedrock/claude-vertex/codex/copilot/…), значение — registry/oci:///git-ссылка.
    - `run --clone` = «private in-container clone of the host Git repository», no-op при re-attach; отдельного settings-ключа для clone-диска нет — ext4-диск это runtime-механика (RE Helpers/mkfs.ext4). Живой clone-проб (uniquely-named sandbox + synthetic repo + cleanup) — следующий шаг перед P1.11-брифом.
    - `sandbox.disk.dockerVolume=10g` — ориентир для P1.10 quota-парити.
16. **РАБОЧАЯ АЛЬФА 2026-11-25: alpha bundle собран и проверен с чистого bootstrap.** Архив `/tmp/rheic-alpha-build/rheic-sandboxes-alpha-darwin-arm64-r4.tar.gz` sha256 `cfb7ed54e23df8e53342cbf667a1995f1df7e5530c58b3795a0335deb1ccd3c8` (112M; verify-alpha-package: 32 файла/0 symlinks; детерминированный create-alpha-archive; предшественники r1–r3 сменялись по мере закрытия bootstrap-гэпов). Состав: rsbx 0.0.74, sandboxesd 0.0.98, proxy-helper, runtime bundle v0.0.36 (containerd 2.4.2 patched/shim/gvproxy/libkrun+fw/kernel 6.12.109/rootfs — inventory bundle.json), build/{manifest.yaml,patches,digests.yaml}, launcher `bin/rheicd-launch.sh`. Fresh-state E2E зелёный: self-bootstrap containerd (генерация containerd.toml uid/gid/erofs + старт/ожидание сокета) → managed digest verification → **tamper-отказ живьём** (`run rc=1`, «SHA-256 mismatch … refusing to launch an unverified artifact») → run(-d)/exec(workspace same-path)/stop/auto-start/ports/rm/пустой ls. Закрытые bootstrap-гэпы: ручной containerd больше не предусловие; `mkfs.ext4` prerequisite (Homebrew keg-only e2fsprogs — launcher находит, иначе install-hint rc=1); `LIBKRUN_PATH` asset search по патчу (PATH не участвует). README-ALPHA: честный список ограничений (P0.3/P0.4/P0.6 открыты, L7 фазы pending, OS approval provider pending, native Linux/Windows unqualified, templates от старых рантаймов re-save). **Публикация:** GitHub release **`alpha-2026-11-25`** в `rheic/sandboxes` (archive+sha256 приложены, target — main после site PR **#25**: https://github.com/rheic/sandboxes/releases/tag/alpha-2026-11-25). Сайт синхронизирован PR **#25** (bundle quickstart EN/RU, двуязычные user-cases, полный набор страниц, честные provenance-формулировки без SLSA/notarization-притязаний). План доводки native Windows/Linux + observability заказан Qwen-консультантом (реальный маршрут: прямой `compatible-mode/v1/chat/completions` с `model=qwen4-max-preview` — эндпоинт `--model qwen4-max-preview` через headless CLI не принимал (`unrecognized_model`, ответы шли fallback-моделью, что задокументировано); консультация read-only по выжимке кода/PLAN, thinking-budget 32k, запуск 2026-11-25 02:5x), далее исполнение codex (O1 daemon events / O2 rsbx diagnose / L1 linux bundle — worktree-брифы `/tmp/rheic-obs[dl]*-brief.md`).
17. **User-cases verify на опубликованных релизных бинарниках 2026-11-25** (rsbx v0.0.74 + sandboxesd v0.0.98 из релиза `alpha-2026-11-25`, лог `/tmp/rheic-alpha-usercases-verify.log` sha256 `f363724b017a2bb6ac81cba94137db0293210353350a5b1aa596100d645f2e3e`): run --detach / exec(workspace same-path) / cp roundtrip обе стороны / ports / stop→auto-start при exec / rm / пустой ls — зелёные; canary-скан (`grep -c` значения секрета по daemon.log + SQLite/WAL) = 0 утечек. Попутно: интерактивный stdin-путь `secret set-custom` в автоматическом пробгоне требует TTY (heredoc-форма честно отказывает rc=2) — не дефект, совпадает с documented prompt-поведением; `--value`-путь уже покрыт живой пробой (запись 14).
18. **Доводка-волна 1 (obs primitives + linux packaging) выполнена codex 2026-11-25 03:1x–03:5x.** Консультация Qwen 4 Max Preview принята как §5.7 (plan sha `a3532d19…`). Исполнено и смержено: **slogx v0.2.0** (events 33 конструктора + redact 13 правил + BundleGuard; review-фиксы: no-panic membership, lint prealloc/naming; PR #1 CI green, fuzz `FuzzCanonicalEventName`/`FuzzScan` green fresh), **sandboxes-core v0.0.15** (ids: ULID monotonic/rollback-safe, fuzz 30.9M execs, bench 82–105 ns/op; review-фикс: entropy-failure fallback без panic), **sandboxes-runtime v0.0.65** (scripts/alpha verifier+check-mode+deterministic archiver с published top-dir, platform matrix linux/arm64+fail-closed unsupported; 9 negative controls; пометка «linux packaging not live-verified» честная). Логи исполнителей/гейтов: `/tmp/rheic-{slogx,slogx-codex-x1b,core,linux,linux-codex-l1b}*.log` (sha в evidence-каталоге `/tmp/rheic-obs-evidence-20261125/`), executor-отчёты там же (вне репо). Схема-2: codex-sandbox не коммитит в linked-worktree → коммитит архитектор после построчного ревью (зафиксировано в §5.7). Волна-2 (2026-11-25 04:0x–05:5x): codex Y1/Y1b daemon → частичный срез (interceptors+journal events) закоммичен архитектором, **daemon#179 merged → v0.0.99**; codex Y2/Y2b/Y2c затем **qwen3.8-flash Y2d** (fallback по решению владельца, механика с пред-решёнными decision-блоками) cli diagnose → **cli#149 merged → v0.0.75** (builder+guard refuse-to-produce; Windows-fail найден и задокументирован позицией 5a; review-фиксы архитектора: canonical ids op, tool-PATH home-normalization, platform-gated assert вместо отмены fail-closed позиции); gvproxy Y3 (ошибочный таргет)→Y3b/Y3c codex (recon+anchors)→**Y3d flash в работе** (патч `gvproxy-egress-policy-v2.patch`, решение P0: контракт audit best-effort→fail-closed сменён по вопросу 11); daemon Y1d (остальные contours) — следующая flash-очередь. Схема подтверждена: codex спотыкается на больших builder-срезах (сожжённые discovery-туры), flash доводит механику; оба не коммитят, архитектор ревьюит построчно и коммитит сам.

Волна-3 (06:00–): codex Y3b/Y3c (recon/anchors) + flash Y3d → **gvproxy audit fail-closed + schema v2** — merged **runtime#91 → v0.0.66** (контракт-смена вопроса 11 реализована; live deny-all/sink-full проба — обязательный гейт перед следующим бандлом; static-verify архитектора: git-apply идентичность дерева + sha патча 2c4bb9e2 + contract-тесты; build/test внешнего дерева — только в sandbox исполнителей, прямая пере-сборка требует явного named-consent и задекларирована как outstanding). codex Z2+Z2b → **slogx rotate merged (#3)**; architect catalog-fix **reason-optional merged (#2) → slogx v0.2.1** (разблокировал Y1e/Y1f); codex Z1 → **runtime op-id label/journal-schema2 merged (#92) → v0.0.67** (честный blocker: shim-env канал отсутствует — guest-видимость в Z1b); codex Y1e MCP events → **daemon#180 merged** (hashserver id, canary tests; tidy-amend после CI-отказа). Site: **rheic/sandboxes#26 merged** (bilingual alpha-testing + ISSUE_TEMPLATE/alpha-bug.yml). Схема-3 (финальная): codex-sandbox read-only для любого .git (linked worktree и full clone одинаково) → git-шаги (fetch/reset/apply-patch) выполняет архитектор ДО запуска, брифы не содержат git-операций кроме status/diff/log. Очередь: Y1f-A2 kit-complete+slogx v0.2.2 (PR slogx#4 merged) → Y1f-A3 flash (approvals/secrets/templates, 19 canary-тестов; previously-silent fail-closed пути InsecureScheme/VaultLocked/RefMissing теперь события; ambiguous-bindings честно без enum) в #181; Y1f-B lifecycle+reconcile+peercred **merged daemon#182**; Y1f-B2 canaries #183; Z1b guest handshake op_id: **блок подтверждён исполнителем** — в sandboxes-guest нет host–guest wire-протокола (executable только version/link-skills; guest.Info не wire), transport-сторона = nerdbox shim/vsock (внешний pin) → S1.7 guest propagation переоформлен в отдельный design-срез (report: /tmp/rheic-obs-evidence-20261125/guest-z1b-executor-report.md), кода не написано — верно, а не hack. Замечено: sandbox-only /dev/fd/3 docker-volume тест зелёный у архитектора; tidy-артефакты sandbox GOMODCACHE чинятся amend (CI Module Tidy ловит). Windows/Linux live-стенды — вопрос владельцу 1/2 открыт; Lima `rheic-p1-20261121` доступна для ARM64-проб.

19. **gvproxy-audit LIVE-акцептанс 2026-11-25 (r5-dev бандл sha `df5f9e82c1016d0825e0f17277c9b028fb71d4ddbf267df8f64bcf1bc8a91acb`, 31 файл/0 symlink, verify+archive инструменты репо):** managed-старт с новым gvproxy (`cf02d92e…`, собрал/прогнал архитектор после явного согласия владельца; unit-пакеты types/dns/forwarder/quic/cmd зелёные на применённом из чистого pin дереве), own-sandbox `rheic-audit-live-7f3e`: TCP allow записан **до** flow- tracking (`reason=flow-allowed`, rule id, revision, schema_version=2, sandbox_id stamp), positive→negative контроль на одном назначении (`:8001` allow → `policy deny 192.168.127.254` → `:8002` `denied-by-rule`, connection blocked), DNS-строки не коалессятся правильно (allow), cleanup проверен (ls пуст, процессы сняты, state удалён). Samples: `/tmp/rheic-obs-evidence-20261125/gvproxy-audit-live-sample.jsonl`, run-log рядом. **Outstanding после пробы:** (a) sink-full/ENOSPC flip — unit-подтверждён, live требует Linux-механики → в S2-срезе; (b) **гостевой DNS не резолвит (REFUSED) и в старом рантайме это не регресс патча (REFUSED-строк в старом патче столько же) — отдельный альфа-гэп egress/DNS, записать в release notes и завести срез S2.7b**; (c) GitHub Actions: очередь раннеров стоит с ~06:19Z (зависшие #181/#183/#184 не мержатся — не наша поломка, ждать восстановления, не обходить).

### 5.6 Открытые технические хвосты вне срезов P0/P1

Из схлопнутых EXECUTION-PLAN/SECURITY-REVIEW/REVIEW-заметок; не входят явно в срезы выше, но должны быть закрыты или явно приняты до полного клона:

1. **27+ OCI layers:** `gptLayerThreshold=128` — проверенный workaround, не решение; raw virtio letters исчерпываются (126-layer порог превысил a..z byte allocator → invalid `/dev/vd{` paths; experimental base-26 suffix fix `a..z`, `aa..`). Нужен GPT VMDK layout/libkrun fix либо deterministic EROFS merge/flatten; воспроизвести 27/128/129 + whiteouts/opaque/hardlinks/xattrs. Не поднимать threshold как «решение». (Частично покрыто P1.10.)
2. **Runtime durable crash-safe journal + stale-socket/PID ownership-safe recovery** — шаги ADR-0009 merged (runtime #86–89, daemon #176; подробности §5.7); полнота fault acceptance и platform-specific recovery остаются открыты, см. P0.6.
3. **Abrupt-shim SIGKILL EROFS `/dev/loop0` mount leak** (Linux) — см. P0.6; evidence `/private/tmp/rheic-linux-runtime-shimkill-fault-20261110.log` (`aeed9276…`).
4. **libkrun deferred-proxy reaper:** per-ID teardown removal unverified; TTRPC redundant-close patch `ea93e95` на `feature/linux-shim-build` вне release graph, live smoke pending. Runtime gate держать открытым.
5. **Loader hardening inclusion:** candidate `1578940` (`nerdbox-runtime-asset-search.patch`: non-empty `LIBKRUN_PATH` authoritative, empty/relative filtered, fixed system dirs only, **PATH никогда не используется**) committed, poisoned-PATH live control passed (`RHEIC_LOADER_PATH_OK`). Локальный alpha r4 (sha256 `cfb7ed54e23df8e53342cbf667a1995f1df7e5530c58b3795a0335deb1ccd3c8`) содержит shim sha256 `14aaa44dbc4fc81a4e21dd34b2702d998aa0b0097f05b49116c33f5eb3094204`, совпадающий с его `bundle.json`; диагностическая строка патча присутствует в `strings`. Это статический признак, не подтверждение семантики или опубликованного asset v0.0.36; проверить при P0.5 rebuild.
6. **Live host-services NAT control:** exact-host allow → broad allow → deny + existing-flow revocation для runtime v0.0.37 fix не верифицирован (patched gvproxy SHA-256 `a3c2562052f576348a2916c61503fa5f3fd3c4d78cfe0c3806c8ca7a86759713`).
7. **Real foreign-UID end-to-end test** peer-cred listener (daemon v0.0.68 fix) — нужен privileged multi-user harness.
8. **OS-backed approval provider + CLI consent surface для secret `--command`** — см. P1.4; stock daemon reject'ит command sources fail-closed.
9. **Broker request-level audit + per-service method/path/query scopes** — см. P1.4.
10. **DoH protocol detection** (vs flow-deny) и **ECH live negative control** — см. §3.1.
11. **Linux-workspace parity live-прогоны** (runtime #55 тесты merged `94d327e`, gated `linux && rheic_linux_workspace`) — ACL/xattr/ownership/user isolation.
12. **Windows WHP authenticated packet channel:** QEMU `-netdev socket` — unauthenticated TCP (bearer защищает только services API); `tls-creds` в текущем argv не является evidenced fix; нужен authenticated design + positive/negative controls до Windows networking (P2 resume).
13. **REVIEW-2026-11-15 backlog:** S3–S6 supply-chain детали, R3–R6, daemon B7–B9 multi-tenant/registry, docs-косметика + **a11y F10/F11** (nested `<main>`, low-contrast focus ring, muted text) в docs/site. Top-риски A1/CLI-01/B6/R2/G2/CLONE-01/docs-F1 — закрыты (daemon #104/#105, P0.1, runtime v0.0.37, clone token); B2 закрыт daemon v0.0.70.
14. **MCP approval-scope disclosure contract** — design requirement P1.3 (сохранён в строке среза).
15. **SQLite secure-erase accepted limits** — storage boundary принят владельцем 2026-11-09 (§8.1): миграция удаляет активные SQLite/WAL/managed-backup копии до RPC, повтор после прерывания; **не стирает прежние APFS snapshots/SSD remanence; guarantee после успешного startup, не через filesystem snapshots; не заявлять secure erase; не удалять пользовательские snapshots**.

Подтверждено закрытым (не переоткрывать): P-04 IPv6 special-range + D6 volume link validation (daemon #32 `0ddda97`/#33 `b720146`, CI 41582688622/41584299810); workspace UID ownership macOS (runtime #54 `bd58fe2` + daemon #121, released daemon v0.0.58); source-verifier bypasses (runtime PR #20 `b7e2c7c`); MCP legacy static-header миграция; M7 external-review gate machinery; deny-all default; notarization.

### 5.7 План доводки: native Linux/Windows + observability (принят 2026-11-25)

Происхождение: консультация **Qwen 4 Max Preview** (режим только чтение, без файлового доступа — работа по архитекторской выжимке). Маршрут: прямой `compatible-mode/v1/chat/completions`, `model=qwen4-max-preview` (в ответе `qwen4.0-max-preview`), один полный вывод 43 481 символ; headless-роут `claude -p --model qwen4-max-preview|qwen3.8-max` эндпоинт отвергал (`unrecognized_model` c тихим fallback-ответом — не использован, чтобы атрибуция была честной). Evidence (sha256): план `/tmp/rheic-qwen-plan-out.md` `a3532d19bca325dfb2de104dc0d01e8fe4bcbee03524c5fce5ce9a6763014bf0`; промпт-выжимка `/tmp/rheic-qwen-consult-2.md` `0c33b77c32c07c9894a72214ec9aceab1c1919f09b79a12533cbd597f7939057`. Волна-1 артефакты: `/tmp/rheic-obs-evidence-20261125/wave1-manifest.sha256` (коды исполнения codex-логов, executor-отчёты, PR-bodies; sha256 каждого файла внутри). Ограничение консультации: пути пакетов — гипотезы; принятие плана и поправки — решение архитектора.

DoD рабочей альфы (condensed): (1) macOS ARM64 регресс зелёный + obs-инварианты; (2) P0.4 native Linux host (Ubuntu 24.04 ARM64, x86_64 — при наличии стенда) lifecycle/templates/egress/journal/fault; (3) P0.3 Windows 11 x64 WHP E2E с явными unsupported-позами; (4) P0.6 fault matrix отдельно на каждой ОС (power-loss = unverified без стенда); (5) observability minimum: сквозные op/req IDs, каталог событий, ротация, `rsbx diagnose` v1 fail-closed redaction, EN tester-flow; (6) опубликованная матрица enforced/unsupported/unverified, подтверждённая тестами-позиционерами; (7) rootless — по решению владельца (консервативный default: unsupported+fail-closed после sbx-сверки S2.1); (8) security-инварианты поимённо + canary=0 на трёх ОС; (9) release train с тегами. Стоп-условия: canary-hit, permissive fallback, перенос выводов между ОС, security-контракт без решения — не мержим.

Вехи (полная нарезка ~60 срезов S0.1–S7.5 — в `/tmp/rheic-qwen-plan-out.md` §(b); статусы ниже). Метки: [S] сильная модель (security/платформенная семантика), [Q] дешёвая (механика с машинно-проверяемым acceptance).

| Веха | Содержание | Статус |
|---|---|---|
| M0 | S0.1 inventory probe→PATHS.md/IMAGE-PIPELINE.md; S0.2 api obs-контракт; S0.3 evidence harness; S0.4 стенды | частично: карта в `docs/PATHS.md`, harness-скрипты существуют; их полнота и acceptance на трёх ОС не подтверждены, стенды остаются открыты |
| M1 obs | S1.1 events catalog, S1.2 ids, S1.3 daemon propagation, S1.4–S1.5 emissions, S1.6 gateway audit-ids, S1.7 runtime/guest propagation+strip, S1.8 rotation, S1.9 redact.Scan, S1.10 diagnose v1, S1.11 TUI, S1.12 tester flow | частично: события и redaction, IDs, daemon emissions, diagnose и gateway patch см. записи волн выше; guest propagation требует исследования фактического transport, gateway live deny-all/sink-full остаётся обязательным |
| M2 Linux | S2.1 sbx Linux baseline probe; S2.2 keeper port; S2.3 peercred **валидация/расширение** (listener уже merged — поправка архитектора); S2.4 socket/path layout; S2.5 loop-free image path; S2.6 Secret Service vault; S2.7 Linux egress; S2.8 launcher/systemd; S2.9 rootless positioning; S2.10 kernel prefix port; S2.11 distro matrix; S2.12 full live acceptance | packaging-инструментарий L1b merged→**runtime v0.0.65**; live-часть (S2.1+) не начата |
| M3 Windows | S3.1 pipeline design (host не монтирует; guest-side mkfs); S3.2 whpx runner E2E; S3.3 kernel config для QEMU direct boot; S3.4 guestbuild; S3.5 named-pipe control (SDDL/peer-SID/PID-reuse guard); S3.6 reparse/junction/ADS/8.3 containment; S3.7 CredMan vault с явным same-user boundary; S3.8 workspace safe-profile-only; S3.9 gvproxy transport + запрет slirp-fallback; S3.10 launcher.ps1; S3.11 bundle assets; S3.12 CI gates (PR без стенда, nightly self-hosted); S3.13 live acceptance; S3.14 positioning doc | не начато; блокеры — стенд (вопрос владельцу 1) |
| M4 faults | S4.1 core/faulttest таблица; S4.2–S4.4 матрица darwin/linux/windows раздельно; S4.5 concurrency stress; S4.6 rollup FAULT-MATRIX.md | не начато, после M2/M3 core |
| M5 owner-gated | S5.1 macOS approval provider; S5.2 unsupported positioning DENY-only; S5.3 MCP DCR/list_changed; S5.4 L7 phase 2 (только с ADR); S5.5 detach-keys/requires_restart UX | follow-up по умолчанию, если владелец не решит иначе |
| M6 tester kit | S6.1 diagnose completeness (platform/versions/journal/faults, ≤8 MiB); S6.2 rotation UX; S6.3 alpha-testing EN docs | после S1.10 |
| M7 release | S7.1 bump chain slogx→api→core→guest→runtime→gateway→daemon→sdk→cli; S7.2 qualification runs по ОС; S7.3 positioning matrix publish; S7.4 release assets; S7.5 announcement+triage labels | последовательно, один исполнитель |

Аудит S2.8 2026-11-25: synthetic `scripts/alpha/test-linux-launcher.sh` проходит, но не запускает rootful containerd или VM. В шаблоне `/tmp/rheic-linux-ws` launcher запускает containerd до проверки daemon `--artifact-digests` и принимает существующий socket по признаку `-S` без подтверждения происхождения. Synthetic control с подменными `id`, `mkfs.ext4`, containerd и daemon подтвердил запуск containerd при заведомо несовпадающем digest: marker containerd создан до запуска daemon, launcher завершился rc=1 на ожидании socket. Реальные процессы и ресурсы не использованы, временные файлы очищены. Принятие чужого socket следует из чтения кода, live control не выполнен: `socket.bind` в sandbox вернул EPERM. Это review blocker до определения и проверки безопасного порядка запуска и ownership; native Linux acceptance не выполнен. Проверка Lima из текущего sandbox не позволяет достоверно установить состояние VM из-за запрета `sysctl`.

S1.11, локальный срез 2026-11-25: в CLI worktree `/private/tmp/rheic-obs-s111`, ветка `feature/S111-observability-tui`, база `8be6eb8c846d43d4e73e83e13670fc888e59236f`, незакоммиченное исправление гонки dashboard error между Watch и UI; добавлен concurrent draw regression test. Go 1.27.4 darwin/arm64: `GOWORK=off go test -race -count=1 ./internal/command` прошёл вне sandbox после отказа сетевых bind внутри него; `go vet ./internal/command` и `git diff --check` прошли. Полные release gates, CI и S1.11 целиком не завершены. **Поправка 2026-11-26:** гонка не доехала в main (#150 rewrote tui_events.go); исправление перенесено на актуальную базу срезом F1 (ветка `feature/S111-racefix`, коммит `2e15343`, запушена; PR в очереди); `/private/tmp/rheic-obs-s111` — устаревший reference, не источник.

Правила параллельности (adopted): Lane A Linux / Lane B Windows / Lane C obs+CLI — непересекающиеся каталоги; платформенный код только новыми `_linux.go/_windows.go` файлами; `api` — единая контрактная полоса (одновременных изменений нет); общие файлы — одна полоса за раз; PR→CI→построчное ревью→squash merge→tag. Исполнение: codex (основной), при исчерпании квоты — qwen3.8-flash на [Q]-срезах (решение владельца 2026-11-25). **Поправка схемы (2026-11-25):** codex-sandbox workspace-write не может писать git-метаданные linked-worktree → исполнитель оставляет кодовый срез uncommitted + EXECUTOR-REPORT; коммит и push делает архитектор после построчного ревью (review-фиксы архитектора фиксируются в PR body; отчёт исполнителя — evidence вне репо). Это сохранение сути схемы (executor≠reviewer), не ослабление гейт.

Вопросы владельцу (пока работают conservative defaults): **РЕШЕНО ВЛАДЕЛЬЦЕМ 2026-11-25 (~15:00 +04):** Q11 аудит fail-closed — **ратифицировано**, с рамкой «главное чтобы как у sbx»: sbx не раскрывает audit-механику (unknown), значит parity применяется к пользовательскому поведению (deny-all реально блокирует, ошибки честные), а fail-closed-запись = явное Rheic-решение, НЕ заявляется как sbx-parity; зафиксировать в docs/site/security + RE. Q1 Windows стенд — **стенда нет, платформа передаётся живому тестеру**: релизная альфа публикует Windows как **unverified/unsupported для runtime** (CLI/SDK кросс-сборки и unit-гейты остаются), P0.3 снят с DoD этой итерации и переоткрывается по фидбеку; S3-срезы в плане помечены deferred-needs-stand. Q2 x86_64 native, Q3 rootless, Q4 direct-workspace, Q5 CredMan, Q5a Windows-settings-stance, Q6 provider, Q7 L7/DCR, Q9 distro, Q10 upload — ответов не поступило ⇒ **консервативные defaults остаются в силе** (rootless/workspace-direct/DCR/L7/upload = unsupported/follow-up; Q5a остаётся fail-closed как есть). Остальное: 1) Windows 11 x64 стенд с WHP (self-hosted runner) — без него P0.3 остаётся unverified; 2) native Linux x86_64 стенд; 3) rootless = unsupported+fail-closed в альфе (default: да, после S2.1); 4) Windows direct workspace = unsupported (default: да); 5) CredMan same-user boundary (default: да с EN-доком); **5a) settings.Load Windows: текущая позиция — отвергать все файлы до ACL-валидации (зафиксировано тестом; делает Windows CLI фактически нерабочим с настройками; diagnose честно ретранслирует как limits; internal/agent/custom.go уже использует иной precedent «skip bits check on Windows») — решение: ACL-срез vs same-user trust; default остаётся fail-closed**; 6) macOS approval provider в альфу? (default: follow-up, DENY fail-closed); 7) L7 phase 2 / MCP DCR (default: follow-up); 8) gvproxy Windows TCP-loopback mitigations vs unverified (открыт); 9) Fedora/Arch unverified (default: да); 10) diagnose --upload (default: вне альфы); **11) смена gvproxy-audit инварианта best-effort→fail-closed на decision-sites (writer error ⇒ deny + reason=audit_write_failed; coalescing только deny) принята архитектором по §5.7 S1.6 — ратификация владельца; live deny-all проба обязательна до релиза бандла с этим патчем**.

Волна-1 выполнена codex (2026-11-25 03:1x–03:4x, логи `/tmp/rheic-{slogx,core,linux}-codex*.log`, брифы sha256 `28e1ffbd…`/`924269f3…`/`b733dd57…`/`df19e867…`(O1 отложен)/`11b6a068…`(O2 отложен)/`0281f657…`/`9dafcb50…`, events-spec `a7f16067…`): X1+X1b slogx redact+events (33 конструктора, 13 правил сканера, fuzz 248k+; gates green), X2 core ids (ULID monotonic+rollback-safe, fuzz 30.9M execs, bench 82–105 ns/op), L1+L1b runtime alpha-packaging (verifier+check-mode, deterministic archiver с top-dir как опубликованный r4, platform matrix, linux/arm64 fail-closed packaging без live-заявок). Review-фиксы архитектора: panic-из-библиотеки заменён test-enforced membership (slogx), SYMLINKS-покрытие SHA256SUMS + check-mode controls (runtime), entropy-fail-closed вместо panic (core). Очередь волны-2 после тегирования: S1.3 daemon interceptors (core ids), S1.4/S1.5 daemon emissions (slogx events), S1.10 diagnose (slogx redact + runtime-теги) — брифы O1/O2 пересобраны под эту очередь (sha выше).

## 6. Release blockers: подтверждённые расхождения с sbx (security-инварианты)

Список по AGENTS §7: расхождение с подтверждённым поведением `sbx`, вызванное обязательным security-инвариантом, фиксируется здесь до явного решения владельца; молча менять инвариант запрещено. Статусы на 2026-11-22:

| # | Расхождение | Статус / что нужно |
|---|---|---|
| 1 | **Skills import: внешние top-level symlink.** sbx следует автоматически (synthetic probe 2026-11-13); Rheic требует явный `--allow-link NAME=ABSOLUTE_TARGET` (решение владельца 2026-11-19) | Открыто. Для полного клона — scoped approval UX, эквивалентный по эффекту, либо явное принятие расхождения как release-ограничения |
| 2 | **Skills readwrite.** sbx монтирует store поверх каталога агента с общей записью; Rheic fail closed (guest root `CapEff=00000000a80425fb` без `CAP_SYS_ADMIN`, mount denied) | Открыто. Нужен безопасный дизайн (privileged profile не выбран как небезопасный) или явное принятие ограничения |
| 3 | **Skills macOS live-edit.** sbx: изменения существующих skill видны сразу; Rheic macOS: creation-time snapshot (live-edit подтверждён только Linux/KVM fd-pin); restart recovery реализован | Открыто, решение о snapshot-расхождении |
| 4 | **Clone extras.** sbx монтирует дополнительные workspace напрямую, потенциально writable; Rheic в clone-режиме только `:ro` по host path (защита от symlink в образе на reserved clone path) | Осознанно уже; для парити нужен безопасный writable-дизайн |
| 5 | **exec --privileged.** sbx local exec поддерживает; Rheic отвергает 125 (нет per-exec privilege контракта) | Открыто. Аддитивный API/runtime контракт с ограниченными привилегиями либо явное принятие расхождения |
| 6 | **MCP static custom headers.** sbx допускает литеральные не-секретные значения; Rheic vault-only: legacy static headers удалены alpha-миграцией (owner approved 2026-11-09), `--header` — только vault-reference alias (2026-11-10) | Контракт принят владельцем; **parity-расхождение** (литеральные значения unsupported) остаётся открытым до явного принятия ограничения или безопасного дизайна |
| 7 | **MCP identity display.** sbx `mcp ls` показывает signed-in identity; Rheic inventory её не отдаёт (2026-11-07) | Открыто, нужен безопасный display-контракт |
| 8 | **MCP host stdio execution.** sbx регистрирует и запускает host stdio с полными правами пользователя; Rheic fail closed без production OS-backed approval provider (wiring отсутствует) | Открыто. Для парити нужен доверенный consent-механизм, не RPC-boolean (P1.3) |
| 9 | **Same-UID mount/path cleanup race.** Containerd `Bundle.Delete`/orphan-work cleanup: descriptor-relative защита внедрена кандидатами, final-unlink interval и ancestor substitution не закрыты. Storage boundary (SQLite/WAL/backup scrubbing) принят владельцем 2026-11-09 как ограничение; same-UID host races ужесточены 2026-11-13 («require explicit containment evidence»), 2026-11-14 — final name-to-unlink race локально не чинится | Открыто, ownership-boundary решение (P0.4): separate service identity (Linux subuid userns / distinct launchd identity) либо явное доверие same-UID writers. Не заявлять closure |
| 10 | **Runtime artifact trust.** Manifest не подписан, digest enforcement opt-in, native assets не пересобраны под текущий runtime tag, patched containerd не потребляется по умолчанию | Открыто до P0.5 |
| 11 | **Codex transport/revocation live.** WebSocket vs HTTP fallback не классифицирован в живом VM; revocation upgraded stream только synthetic | Открыто до P0.3; не заявлять полный Codex parity |
| 12 | **Nested Docker Engine.** Не квалифицирован на текущих релизах (evidence утерян); `--docker` experimental | Открыто до P1.10 acceptance; host Docker socket запрещён безусловно |
| 13 | **Native Linux/rootless и Windows.** Native Linux host/rootless не квалифицированы (rootless fail-closed подтверждён как unsupported); Windows WHP отложен владельцем | Открыто, отдельное решение по Windows для полного клона по платформам |
| 14 | **ctr-pull error redaction.** Нарушение AGENTS §5 было подтверждено в коде и live | **Закрыто** P0.1 (runtime v0.0.42): typed/redacted ошибка, детали только в daemon.log |
| 15 | **Default network policy.** Исторический deny-all default выровнен с sbx allow-all | **Принятое решение** владельца 2026-11-16 (daemon #128) с сохранением deny-wins/org deny/fail-closed; в активные blockers не входит |
| 16 | **Косметические/UX расхождения** (не security, но входят в полный клон): ID `sb_…` vs UUID, `rsbx`-расширения без sbx-аналога, login/logout daemon lifecycle, username display, `--skills` default off vs readonly, `diagnose --upload`, `reset --preserve-secrets`, detach-keys/terminal escapes attach-path | Частично закрыто поездом 2026-11-22 (username, login lifecycle, skills default, name-validation); остальное — P1.14: закрыть или явно документировать как расширение/ограничение |

Прочие открытые технические хвосты (не самостоятельные release-blockers, но входят в P0.6/качество):

- **Host IPC isolation:** owned-VM probe 2026-11-16 (daemon #114) прошёл только для read-only virtiofs профиля на macOS ARM64 (guest видел FIFO без данных, socket connect refused); writable mounts, другие backend'ы, race/symlink cases, host-/tmp exposure по профилям — не тестировались.
- **Audit bounds residual:** total sandbox-file count глобально не ограничен; live exact-host → broad-allow → deny + existing-flow revocation для NAT re-authorization fix (runtime v0.0.37) не верифицирован.
- **gitleaks workspace scan 2026-11-14:** 127 untriaged `generic-api-key` hits (преимущественно synthetic test/patch файлы, включая `gvproxy-egress-policy-v2.patch` на main baseline) — гигиена, нужен безопасный owner triage.
- **Skills residuals:** advisory inter-process lock (старые Go-клиенты не участвуют); `--allow-link` approval — не атомарный snapshot мутирующего дерева; nested bind mounts/crash recovery не доказаны; Windows skills mutation fail-closed by design.
- **Rootless Linux design:** normal-user daemon vs root-owned containerd snapshots/FIFOs не разрешены; root daemon ломает user DBus vault; least-privilege runtime/vault broker дизайн открыт (P0.6).
- **Upstream gvproxy PR #765** (containers/gvisor-tap-vsock) открыт — внешний, maintainer review pending.
- **Локальная гигиена:** stale shared GOMODCACHE bytes для unpublished кандидатов (использовать isolated GOMODCACHE); инцидент corrupted local api go.mod (восстановлен из origin/main, не коммитился).

## 7. Requirement ledger

Внутренняя сравнительная инвентаризация полного продукта Docker. Для цели полного клона (§1) L-строки локального `sbx` — активный parity-бэклог с приоритетами P0/P1/P2 (§5); C-строки (cloud) и SaaS-governance отложены (P2-deferred). Строка не становится parity без одинакового version-matched fixture с positive/negative controls. Статусы актуализированы по code-truth `origin/main`/тегов на 2026-11-22. Детали RE-наблюдений — [docs/REVERSE-ENGINEERING.md](docs/REVERSE-ENGINEERING.md).

### 7.1 Local L01–L23

| ID | Требование | Статус |
|---|---|---|
| L01 | install/version/login/logout/account/image auth | partial: version single-line+commit, login/logout device OAuth + PAT stdin с эталонными текстами, install.sh (SHA256+provenance+ad-hoc codesign), registry image auth через host broker incl. custom ports/IP literals; **username в account status + login авто-старт daemon + logout остановка своего daemon — released** (api v0.0.30/daemon v0.0.75/cli v0.0.65); открыто: brew tap, install/upgrade parity (P0.5) |
| L02 | run/create/attach/reuse/detach/`--rm`/confirm | partial: run/create AGENT PATH..., `--name` reuse/re-attach, `--detach`, `--rm`, `-e/--env-file`, `--cpus/--memory`, extra/RO workspaces incl. single-file RO, recursive RO, `--clone`, `--docker`, `--skills`, local `--kit` (v2 subset), derived name `<agent>-<workdir>`, confirm-гейты live-tested; **deploy-progress + послойный pull UI — released** (cli v0.0.65/66, live create/reuse/stopped-start/non-TTY; attach unit-covered); открыто: kit-ссылка positional (dir/ZIP/git/OCI), repeatable `--kit` mixins, `--kit-arg(s)/--kit-args-file`, `--mount`, `--pull`, `--static-mcp`, `--profile`, cloud reuse-prompt/`--new`; `--policy-profile` — документированное расширение Rheic |
| L03 | ls/inspect/start/stop/rm/prune/reset/filters/force | partial: эталонная таблица ls, json/yaml-схемы sbx для ls/rm/stop/prune, алиасы list/remove/delete, `-q`, multi stop/rm, prune `--dry-run/-f/--filter until`, reset реализован; изобретённые start/get/wait удалены (у sbx v0.50.1 их нет); **name-validation sbx (≥2 симв., старт буква/цифра, letters/digits/`-`/`.`, reserved `default`) — released** (daemon v0.0.75/cli v0.0.65); открыто: `reset --preserve-secrets`; TTL/volume/move — cloud (отложены); `ls --limit`/`stop --grace` — расширения Rheic |
| L04 | exec env/env-file/workdir/user/streams/PTY/signals/125/127 | partial: env/env-file, numeric+guest-resolved user/group, workdir, streams, interactive PTY/resize, 125/126/127 и signal exits live-сверены (lifecycle harness 0 расхождений); `exec -d/--detach` отвергается 125 с эталонным сообщением; открыто: `--privileged` (blocker §6 п.5), local detach-gesture `Ctrl-\`, host→guest interactive signal forwarding, `--detach-keys` семантика |
| L05 | mountless WORKDIR/direct/RO/extra/persistence/cache/hardlink safety | partial: multiple RW/RO workspaces, mountless/direct, recursive read-only `rbind:ro:rro` (live nested-submount тест), stop/start persistence, ownership mapping для agent UID на macOS live-tested; cache modes и quota absent; hardlink-alias в direct RW — общее подтверждённое ограничение с sbx (RE §6), safe profile — `--clone`; Linux ACL/xattr/ownership/user-isolation тесты добавлены (runtime #55 `94d327e`), gated live-прогоны (`linux && rheic_linux_workspace`) открыты |
| L06 | clone, RO source, in-VM clone, git-daemon, remote/refs | partial (released, live-сверен 2026-11-15): `--clone` с private guest clone по тому же абсолютному host-пути (sbx-layout), RO source с rro, upload-pack-only git daemon через authenticated loopback forward (per-sandbox токен), remote `sandbox-<name>` с двумя refspec и предупреждением при rm, очистка remote при prune/reset, self-healing forward и restart recovery; расхождения: клон на ФС гостя вместо отдельного ext4-диска sbx (P1.11), extras в clone-режиме только `:ro` (blocker §6 п.4), worktree `.git`-файл отклоняется, dirty/untracked не сверены |
| L07 | cp absolute/traversal/symlink/hardlink/UID/quota | partial: files/dir trees, existing destination dirs, nested `-L/--follow-link` с workspace-escape boundary, guest-to-host fix и trailing `-L` parsing live-tested; strict host extraction (os.Root), traversal/link rejection, 4 GiB/100k bounds; sanitize metadata contract (P-37: mode minus setuid/setgid; ownership/xattrs/times/sparse/links/specials dropped; **USTAR намеренно** — BusyBox tar misreads GNU atime/ctime as path prefixes; extraction `os.Root`, reject absolute/`..`/links/specials incl. FIFO, permission/size/inode-change = hard failure, no permissive fallback); UID ownership preservation/quota/xattrs/sparse absent (sbx cp сохраняет host UID — расхождение RE §6, D8: partial allowlist только после cross-platform fixture matrix + security review) |
| L08 | ports TCP/UDP v4/v6 loopback/public/random/dynamic/conflict/restart | partial→близко к sbx local: TCP/UDP explicit/ephemeral, `[[HOST_IP:]HOST_PORT:]GUEST[/PROTO]` с tcp/udp/tcp4/udp4/tcp6/udp6, loopback v4/v6 bind, dynamic publish/unpublish, list table/json/yaml, persistence/restart, occupied-port rejection live-tested; public bind запрещён (sbx его не обещает); guest IPv6 listener datapath не заявлен; guest UDP `0.0.0.0` bind ограничение задокументировано (BusyBox `nc -u` latch); host `[::1]` udp6 доставляет в guest IPv4 |
| L09 | 11 agents + shell, image/auth/args/update | partial: все 11 built-in агентов sbx (claude/codex/copilot/cursor/devin/docker-agent/droid/gemini/kiro/opencode/shell) в embedded registry с digest-pinned multi-platform Docker template images, статус preview; codex — live positive control через host OAuth broker (`chatgpt.com/backend-api/codex/`, prompt `RHEIC_CODEX_PARITY_OK` exit 0), shell — live; kimi (available, `ghcr.io/rheic/sandbox-kimi:0.43.0`) и dsh (preview) — расширения Rheic, cline unsupported; `agents ls` — расширение; открыто: per-agent probes для остальных 9 (P1.9), guest OAuth-адаптеры, `kit.shortcuts` |
| L10 | autonomy/permissions/settings/diagnose/integrations | partial: settings ls/get/set/unset — все 49 ключей sbx + 5 документированных расширений (`defaults.cpus`, `defaults.memory_mib`, `dns.upstream`, `mcp.remote.allowedHosts`, `policy.profile`); diagnose table/json/yaml/github-issue (14 checks, exit-контракт sbx), `--upload` отсутствует (privacy-решение); setup — read-only host report, `setup ssh` unsupported (P1.13); autonomy/permissions/approval UX и editor/desktop integrations absent |
| L11 | private Docker load/pull/run/build/compose/store | partial/blocked: registry broker — live private pull/push (Docker Hub + controlled registry, второй realm/redirects, custom ports/IP literals, scoped grants); nested Docker Engine профиль (`--docker`, ext4 `/var/lib/docker` volume, overlayfs, auto-start по label) исторически реализован и live-проверен на flattened образах, но **не квалифицирован на текущих релизах: live `docker run`+egress evidence утерян** (P1.10); multi-layer GPT path исправлен патчем `gptLayerThreshold=128`; host Docker socket запрещён |
| L12 | presets/domain/wildcard/CIDR/port/deny/approval/profiles/check/log | partial: domain/wildcard/glob/character-class/CIDR/IPv6 правила, global+sandbox scope, stable content-derived rule IDs, deny-wins, конфликты одного scope, live reload/revoke, `policy ls` с эталонными default-правилами и фильтрами, `check network`, `log`, `refresh`, `reset`, `init`, `profile`, `org` visibility; default новых sandbox — allow-all как у sbx (решение 2026-11-16); **HTTP `--method/--path/--query` wired через api/core/runtime/sdk/daemon/cli — released** (P1.2a); открыто: live enforcement-матрица (ADR-0001 фазы 2–5), `policy approval` fail closed (P1.2b), governance profiles/`--profile` CLI/`--include-inactive`, kit/template-строки `policy ls`, global filesystem rules; `policy check filesystem` и `policy org` — расширения Rheic |
| L13 | HTTP L7/CONNECT/TLS/DNS/TTL/rebind/UDP/QUIC/DoH/IPv6/proxy | partial: SNI-bound domain TCP, DNS A/AAAA только через configured upstream, TTL/CNAME/rebind матрица live-passed; IPv6 ULA/RA/AAAA/SNI и QUIC Initial classification live-validated behind opt-in capabilities (default off); gateway HTTP matcher + daemon/cli wiring released, **но enforcement-матрица не заявлена**; HTTP L7/CONNECT interception, DoH/DoT/ECH, global/routed IPv6, literal UDP/443 не заявлены; sbx `policy check network` — host/port-only, HTTP path enforcement у sbx runtime не подтверждён |
| L14 | keychain/service/custom/registry/import/ref/command/revoke/OAuth/bindings | partial: service secrets (13 сервисов sbx) в OS keychain global/sandbox scopes, `secret import` из env, dynamic `--ref` (op://, AWS ARN)/`--command` с trusted exact-scope host approval и fail-closed без провайдера, registry host-only/all-sandboxes/sandbox scopes + `--registry-auth-endpoint` + custom ports/IP literals, OpenAI host OAuth + Codex broker live, `secret rm` алиасы/selector/`--all`/`--force`; **username в account status — released**; открыто: `secret set-custom` (P1.4), `--refresh` policy parity, guest OAuth-адаптеры агентов, OAuth passthrough, keychain chunking >4096 байт релизно |
| L15 | MCP remote/stdio/OCI/static/dynamic/OAuth/headers/policy/revoke/meta | partial: `mcp add/ls/call/rm` (`call` — расширение Rheic, у sbx нет), remote streamable-HTTPS с host-vault `--header`/`--secret-header` (только `${placeholder}`), stdio с process-group/Job-Object cleanup и bounded frames; production OS-backed approval provider не подключён (`SetMCPApprovalProvider` есть, wiring отсутствует) — регистрация/вызовы fail closed; открыто: `auth/inspect/load/unload`, `--static-mcp`, OAuth discovery/DCR, registry/manifest/DHI URL и `--local`, `--skip-ssrf-check`/`--disable-http2`, identity display, per-sandbox gateway с tools/list_changed (P1.3) |
| L16 | templates save/ls/rm/export/load/cache/mirror/exclusions | **partial→implemented (код), validation pending:** `template ls/inspect` + **save/load/rm/export — released** (runtime v0.0.46–49 TemplateBackend, api v0.0.33–35 TemplateService, daemon v0.0.79/80 schema v6, cli v0.0.68); ADR-0008 ACCEPTED: единый guest/disk-side diff-capture, OCI-конформный вывод, двойная OCI+docker-save раскладка, base-blob-reuse, squash запрещён; probe 2026-11-21 на owned sandbox подтвердил модель baseline (whiteouts/opaque, workspace не попадает в tar, `--pull never` boot за секунды); открыто: LIVE-акцептанс roundtrip на текущих релизах, exclusions mounts/`/var/lib/docker`, guest-resident secrets warning, cache pull policy |
| L17 | kits v1/v2/v3/sets/capabilities/signatures/provenance/volumes | partial: local Rheic kits + Docker Kits v2 `kind: sandbox` subset применяются через `--kit` (image/env/ports/profile/credentials subset, fail-closed OAuth declarations), v3 descriptors — offline inspect (`kit inspect/ls`), `kit validate --offline` synthetic parity 11-05; открыто: `validate` daemon-backed, `pack`, `pull/push`, `sign/verify/provenance`, `add`, `builder`, positional refs, mixins/workloads/sets/capabilities, `--kit-arg(s)`, host-mount@1 (`--mount`), persistent volumes, source allowlist (P1.6) |
| L18 | sbxenv schema/plan/apply/update/exec/rm/approval/stale/cleanup | partial: `env plan/create/run/exec/rm` с args declarations/interpolation (`env.args/projectDir/fileDir`), ports merge, precedence, bounded parsing, reuse без re-provisioning, confirm/force для rm live-tested; открыто: `--force` apply-plan, `--skip-host-commands`, `--kit-arg(s)/--kit-args-file`, `--prune-bindings`, host lifecycle/credential commands с approval, environment MCP, stale-plan reconciliation, kits/MCP/cloud поля схемы (P1.7); `env update` у sbx v0.50.1 нет |
| L19 | skills off/readonly/readwrite/import/list/rm/update | partial: import/list/rm и readonly delivery released и validated macOS+Linux/KVM; **default `--skills` resolution — released** (явный флаг > `skills.defaultMode` > catalog readonly; daemon no-op для skill-less агентов; pairing CLI≥daemon companion); readwrite intentionally unsupported (blocker §6 п.2); git `skills add/update` отсутствуют (P1.8); внешние top-level symlink требуют `--allow-link` (blocker §6 п.1); macOS snapshot вместо live-edit (blocker §6 п.3) |
| L20 | models/providers/GPU/upstream proxy/registry mirror | absent: models/providers catalog (local/hosted/custom endpoints для claude/codex/opencode), GPU (NVIDIA VFIO Linux x86_64 experimental у sbx), upstream proxy/registry mirror settings; частично покрыто secret broker и Codex base-URL override (L14); `llmman`-эквивалент не проектировался (P2) |
| L21 | TUI/dashboard/setup/diagnose/events/logs/stats | partial: dashboard (read-only + actions, tcell v3, брендовый рендеринг); **deploy-progress + послойный `… 5/7 layers` — released** (live create/reuse/stopped-start/detach/fail-path; интерактивный attach unit-covered); events/logs/stats — absent (после live P1.1); setup — read-only report; открыто: create-flow landing, network panel, interactive/a11y/cross-terminal parity (P1.12) |
| L22 | clipboard/browser/display/USB/audio/remote-control | absent/blocked: clipboard.imagePaste, browser.enabled, display/USB/audio passthrough, claude.remoteControl; browser launch для OAuth (macOS osascript, HTTPS-guard) реализован как часть L14; требуют отдельного security-дизайна host-интеграций (P2) |
| L23 | macOS/Linux/Windows packaging/signing/upgrade/recovery | partial macOS/Linux: install.sh (SHA256 + SLSA provenance + ad-hoc codesign + quarantine removal), релизные артефакты с checksums/attestations, native runtime bundles v0.0.36 (Linux/Darwin ARM64, bundle.json), daemon schema upgrade/rollback с backup; открыто: пересборка native assets под runtime v0.0.49, signed manifest/digest enforcement default, helper `chmod +x`/discovery UX, bundle upgrade/recovery, brew tap (P0.5); Windows WHP отложен владельцем; notarization вне scope (решение 2026-11-08, подписи Developer ID не планируются) |

### 7.2 Cloud C01–C12 (P2-deferred)

| ID | Требование | Статус |
|---|---|---|
| C01 | login/token exchange/control vs endpoint bearer/refresh | absent |
| C02 | create/list/filter/inspect/attach/start/stop/delete/async/pagination/idempotency | absent |
| C03 | cloud sizes/platform/images/registry auth | absent |
| C04 | exec/stdin/stdout/stderr/events/reconnect/process discovery | absent |
| C05 | file upload/download/clone/snapshot/fork/move | absent |
| C06 | ports/SSH cert/upstream proxy | absent |
| C07 | TTL/onTimeout/autoResume/idle/always-on | absent |
| C08 | persistent volumes/attach/detach/snapshots/hibernation | absent |
| C09 | cloud secrets/OAuth/registry/MCP | absent |
| C10 | cloud network policy/approval/revoke | absent |
| C11 | quotas/limits/project/account/usage/billing/retention/diagnostics | absent |
| C12 | cloud sbxenv/templates/agents/volumes/MCP | absent |

### 7.3 Governance/audit, API, agents, kits, cross-cutting

| Группа | IDs | Статус |
|---|---|---|
| Governance | GOV-01–GOV-09 | partial: org bundle sync (Ed25519, strictly-newer) + deny-wins evaluator + `policy org` visibility released; domain rules released; approvals, governance profiles/presets, org filesystem/MCP/secret rules, sign-in enforcement, Cedar — absent; multi-tenancy/SaaS — P2-deferred |
| Audit | AUD-01–AUD-06 | partial: per-sandbox gateway JSONL audit с rule IDs/reasons, bounded queue 256/file 16 MiB + incomplete-markers, `policy log` CLI с failure-visibility; search/export/audit API/SIEM — absent |
| Cloud CLI | CLD-01–CLD-06 | absent (cloud отложен; `move/ttl/volume` явно unsupported в локальной сборке) |
| API | API-01–API-20 | partial: local gRPC contract 0.0.35 (lifecycle/exec sessions/policy/ports/secrets/account/MCP/org/skills/clone/templates), typed errors, pagination, OperationService Get/Wait + Watch (sandbox/operation events, revision, **advisory Progress**); HTTP L7 поля NetworkRule + CheckPolicy url/method; TemplateService Save/Load/Remove/List/Inspect/Export; async create отсутствует (осознанный отход P1.1); snapshots capability runtime surfacing/TTL/volumes/cloud API — absent; SDK curated layer + WatchResilient released (v0.0.32); публичный fake client отсутствует (test-internal fakes) |
| Agents | AG01–AG11 | partial: все 11 имён с digest-pinned Docker templates (preview); codex/shell live-подтверждены; остальные 9 без owned-VM launch/auth acceptance (P1.9); kimi/dsh — расширения Rheic |
| Kits | KIT01–KIT09 | partial: v2 sandbox subset apply через `--kit`, v3 offline inspect; full lifecycle/OCI/signatures/provenance/mixins/sets/workloads/volumes/capabilities/builder — absent (P1.6) |
| Cross-cutting | X01–X10 | partial: CLI/help/JSON/exit parity волны 2026-11-16/17/18 закрыты, supply chain (SBOM/provenance/attestations/reproducible builds), slogx v0.1.0, daemon lifecycle/stop identity, host-derived resources; TTY detach-keys/terminal escapes attach-path, events/logs/stats, install upgrade/bundle recovery — open; независимый review не проводился |

Исторические P-xx (P-01…P-39) и D-xx решения — реестр §8; детали наблюдений — RE-документ.

## 8. Реестр решений владельца

### 8.1 Принятые решения (хронология)

| Дата | Решение |
|---|---|
| 2026-10-31 | **D1=C:** network profiles `deny-all` (default тогда) / `balanced` / `sbx-compat` opt-in; per-create `--policy-profile` + global `policy init`; профиль в metadata. **D2:** network+filesystem v1, HTTP отдельной фазой. **D3:** host-derived resources (CPU = logical host count 1..64, memory = 50% host clamp 512 MiB..32 GiB, explicit overrides win, source в ответе) |
| 2026-11-01 | **D6=go:** nested guest dockerd как у sbx, dedicated profile, host socket запрещён; ext4 `/var/lib/docker` volume (default 10 GiB, `DOCKER_SANDBOXES_DOCKER_SIZE` override, min 512 MiB, never resized), overlayfs, label auto-detect. **D7:** loopback host-IP + IPv6 порты реализованы; public bind запрещён без approval. **D8:** cp sanitize contract (mode minus setuid/setgid; ownership/xattrs/times/sparse/links/specials dropped) |
| 2026-11-03 | **Windows:** реализовать Windows host/runtime path сейчас; WHP acceptance-тесты отложить до физического Windows-железа владельца (локальные Windows-VM на Apple Silicon не заменяют); IPC/security-контракты валидируются на hosted Windows CI + локальных macOS-гейтах; fail-closed IPC/fs/network/lifecycle сохранён; выбран QEMU WHPX path |
| 2026-11-08 | **Подпись разработчика не планируется:** без Apple Developer Program/Developer ID/notarization; локально собранные unsigned-артефакты допустимы для alpha при честной фиксации отсутствия provenance; локальная ad-hoc/self-signed подпись — local-only trust, не provenance. **gvproxy — обязательный runtime-компонент полного local bundle** |
| 2026-11-09 | **MCP legacy static headers:** владелец явно разрешил alpha breaking-change удаление legacy persisted static header values (schema v2→v3 миграция с secure_delete/VACUUM/WAL checkpoint/backup scrubbing, fail-closed до listen, идемпотентный retry). **Vault-only контракт:** static `headers` deprecated, литеральные значения отвергаются. **Storage boundary принят:** миграция удаляет активные SQLite/WAL/managed-backup копии до RPC и повторяется после прерывания; SQLite не стирает прежние APFS snapshots/остаточную память накопителя — принятое ограничение, не заявлять secure erase. Same-UID часть ужесточена 2026-11-13/14 (см. P0.4) |
| 2026-11-10 | **MCP `--header` синтаксис:** Docker-style `mcp add --header` принимается только как vault-reference alias в `secret_headers`; литеральные значения и cross-flag дубликаты отвергаются. Литеральное поведение sbx осознанно unsupported (расхождение §6 п.6 остаётся до принятия ограничения) |
| 2026-11-12/15 | Cloud (`--cloud`, `move`, `ttl`, `volume`, tenant/billing) отложен; Windows WHP отложен (код+unit допустимы) |
| 2026-11-13 | Scope сужен до isolation-модели (не CLI/продукт Docker); legacy `rheic/` MVP удалён из продуктовой ветки. **Superseded 2026-11-21** в части командной поверхности; изоляционные требования остались фундаментом |
| 2026-11-14 | **Containerd cleanup направление:** по директиве владельца match Docker Sandboxes behavior — убрать Linux `UnmountRecursive(rootfs)` из bundle deletion; non-mutating `openat2(RESOLVE_NO_XDEV)` preflights; reject unknown/mounted paths. Final name-to-unlink race локально не чинится → ownership-boundary решение (P0.4) |
| 2026-11-15 | **Merge/tag rules:** admin bypass добавлен в main rulesets всех репозиториев в режиме `pull_request` (status checks обязательны и для админа); tag creation bypass — 2026-11-16 (update/deletion защита не тронута). «Мы админ» — осознанное понижение M7-гейта зафиксировано явно, не молча. Известный gap: GitHub Actions token не может создавать `v*` теги (HTTP 422) — автоматизация тегов требует scoped GitHub App или owner-created tag (решение владельца pending) |
| 2026-11-16 | **Default network policy новых sandbox = allow-all** как у sbx (daemon #128) с сохранением deny-wins, org deny precedence, fail-closed; deny-all/balanced/sbx-compat opt-in. **Внешнее ревью и отдельный approval не требуются для merge/релиза** после полностью зелёного обязательного CI; security-инварианты и честная фиксация непроверенных рисков сохраняются; зелёный CI не представляется как независимый review |
| 2026-11-18 | **Codex OAuth broker security-контракт одобрен владельцем:** OAuth-токены пересылаются только на `chatgpt.com/backend-api/codex/`, fail-closed проверка домена и каждого resolved IP; path denial до credential resolution; HTTP 101 upgrades только на `openai-oauth` route. **slogx payload-контракт:** HTTP bodies и gRPC values никогда не логируются; только `body_bytes/body_sha256/body_truncated` и `<kind>_type/_bytes/_sha256`; URL без userinfo/query/fragment; принятые остаточные риски — unsalted digest позволяет угадывать low-entropy content, path segments могут быть secret-like. **exec --privileged:** парсится и явно отвергается 125, не игнорируется молча; реальная поддержка — отдельный аддитивный security-контракт |
| 2026-11-19 | **Skills внешние symlink:** Rheic требует явный `--allow-link NAME=ABSOLUTE_TARGET` вместо авто-follow sbx — безопасная совместимость; расхождение зафиксировано как release blocker (§6 п.1) |
| 2026-11-21 | **Полный функциональный клон локальной поверхности sbx v0.50.1** (§1); **ADR-0008 ACCEPTED** (templates: единый guest/disk-side diff-capture, OCI-конформный вывод, двойная раскладка, squash запрещён, CRIU вне scope); P1.1 осознанный отход: блокирующий Create + прогресс через Watch (владелец может отклонить); **L21 progress UI:** привести к виду sbx (16-ANSI grammar), брендовый truecolor остаётся только в `rsbx tui` |
| 2026-11-27 | **A3 cp host-source (владелец): ПРЕДУПРЕЖДЕНИЕ, не отказ** — cp с хоста остаётся свободным (parity sbx), но host→guest путь обязан выдать явную строку раскрытия host-пути + audit-запись (direction + destination-relative + allow-label, без абсолютных путей в audit — X-3). CP-3 пере-скоуплен в warning-режим. **PT-1/V-2 bind (владелец): settings-CIDR allowlist принят** — default loopback-only без изменений; non-loopback разрешён только явным ключом настройки (CIDR/интерфейс; X-5 grant-семантика: отсутствие/невалидность = BIND_FORBIDDEN exit 2); каждое разрешение публикуется с audit-записью решения. Оба — аддитивные контракты, не ослабление инвариантов |

### 8.2 Открытые решения (блокируют конкретные срезы)

| Вопрос | Что блокирует | Варианты |
|---|---|---|
| Same-UID ownership boundary containerd cleanup (P0.4) | TOCTOU closure, release | trusted-root FD retrofit vs отдельная service identity |
| Skills readwrite безопасный дизайн (§6 п.2) | P1.8 readwrite parity | безопасный target-directory дизайн vs принятие ограничения |
| Skills macOS live-edit vs snapshot (§6 п.3) | P1.8 macOS parity | snapshot-расхождение принять vs live-edit дизайн |
| Clone extras writable (§6 п.4) | P1.11 parity | безопасный writable-дизайн vs принять `:ro` |
| exec --privileged контракт (§6 п.5) | L04 parity | аддитивный ограниченный privilege-контракт vs принять отказ 125 |
| MCP static headers семантика (§6 п.6) | P1.3 legacy-миграция | vault-only оставить vs безопасные литеральные не-секретные значения |
| MCP identity display (§6 п.7) | P1.3 | безопасный display-контракт |
| Формат ID `sb_…` vs UUID (P1.14) | CLI parity | sbx-формат vs текущий UUID |
| `diagnose --upload` privacy (P1.14) | L10 | privacy-дизайн vs unsupported |
| SSH/editor host-интеграции (P1.13) | весь срез | явное согласие + security-контур |
| `reset --preserve-secrets` дизайн (P1.14) | L03 | деструктивный purge — отдельный design-проход с daemon-API |
| Windows WHP судьба (§6 п.13) | platform parity | отдельное решение для полного клона по платформам; acceptance только на физическом Windows-железе (решение 2026-11-03) |
| Автоматизация тегов (GitHub Actions token не создаёт `v*`, HTTP 422) | release automation | scoped GitHub App vs owner-created tag (pending с 2026-11-18) |
| **V-2: public/non-loopback port bindings** | L08/D7b | оставить запрет (сейчас fail-closed) vs explicit allowlist; sbx public bind не обещает |
| **V-7: agent-image licensing** | P1.9 available-gate | права/лицензии/NOTICE/SBOM на digest-pinned `docker/sandbox-templates:*` и third-party (kimi/dsh); отсутствие декларированной лицензии — release/legal risk, не присваивать чужую лицензию |
| **V-10: kimi/dsh/cline extension status** | публичные docs | зафиксировать статус как Rheic extensions сверх baseline (kimi available, dsh preview, cline unsupported) |
| Docker logout ordering (provider-first `removed=true` с error при retained state) | L01 мелочь | bool/failure ordering решение |
| Docker sign-in для live-проб, Linux runner, budgeted cloud tenant | live acceptance P1.1/P1.2a/P1.5, P0.6, P2 | доступы владельца (§10) |

### 8.3 Исторические D-решения (справка, финальное состояние)

D1 (network profiles) — эволюционировал: default allow-all решением 2026-11-16; D2 (policy scope) — network+filesystem v1 реализованы, HTTP L7 транспорт released, enforcement pending; D2b (settings) — 49 ключей sbx + 5 расширений реализованы; D4 (secrets) — service+registry одним контуром scopes/approval реализованы, set-custom/OAuth-адаптеры открыты; **D4b** — `${secret:service}` guest-env expansion отозван 2026-11-05, host-only secret boundary (CLI/daemon reject whole/embedded refs, fail-closed, указывают на host-proxy routes); D5 (agents) — pinned images + kits, все 11 заведены preview; D6 (guest Docker) — go, dedicated profile, не квалифицирован на текущих релизах; D7 (ports) — loopback v4/v6 реализован live; D8 (cp metadata) — sanitize contract; D9 (commands) — local first, cloud/TUI отдельно (TUI реализован read-only+actions); **P-22 (JSON)** — keep additive superset: core sbx fields совпадают по имени, Rheic-only fields сохраняются.

## 9. Security-инварианты

**Threat model (из security-review package 2026-11-07):** Guest root недоверен — ничего из guest (headers, argv, env, sandbox name, token) не является полномочием; идентичность = host-side channel binding. Host processes same-UID — trusted (с оговоркой P0.4 про containment evidence); чужой UID на channel — отклоняется. Host keychain/vault — единственное хранилище секретов; SQLite/state без секретов; sentinel не полномочие. Network paths fail closed. MCP host execution — только с trusted approval provider; RPC/CLI не могут заявить consent сами.

**MCP remote transport policy (контракт):** HTTPS only, exact allowlisted host (без wildcards/IP literal/userinfo/query/fragment/non-default port), ≤16 headers, empty allowlist disables remote registration; proxy env disabled, TLS≥1.2, bounded timeouts, no standalone SSE, events capped 5 MiB; per-dial DNS resolve отвергает весь answer set если любой address non-public, connect только к checked IP, URL hostname сохраняется для TLS verification; setting `mcp.remote.allowedHosts`. Typed secret headers: `secret_headers` отдельно от deprecated static `headers`; `${placeholder}` references only, non-recursive expansion, CRLF/NUL reject, `clear(secret)` после использования; duplicate names across maps rejected; credential-looking names через `--header` отвергаются.

Актуальная редакция инвариантов (с учётом принятых решений владельца):

1. **Default новых sandbox — allow-all** (parity sbx, решение 2026-11-16) при сохранении: deny-wins, org deny приоритетен и не ослабляется локально, отсутствие policy/gateway запрещает старт, audit failure не отключает enforcement. Профили deny-all/balanced — opt-in.
2. Все outbound paths (TCP/UDP/DNS/HTTP/HTTPS/QUIC/DoH/IPv6) проходят контролируемую границу; unsupported путь явно отключён, не «не тестировали».
3. Positive control для каждого запрета; deny без него inconclusive.
4. Host Docker socket не монтируется; guest root не получает host keychain/credentials.
5. Credential injection только host broker; sentinel не является полномочием; redirect/DNS rebind/TLS hostname проверяются.
6. Workspace direct — явное доверие host inode/hardlink; safe profile — private copy/clone.
7. Host hooks/MCP stdio — явные approvals (доверенный consent-механизм, не RPC-boolean), ограниченный env/cwd, process-group cleanup; guest policy их не ограничивает.
8. `stop/rm` удаляют только owned resources; partial failure не сообщает успех.
9. Secrets не попадают в logs/SQLite/snapshots/archives/evidence; redaction tests; ошибки RPC не содержат абсолютных host-путей/argv (P0.1 контракт).
10. Независимый adversarial review до production security claims — обязательность внешнего review отменена решением 2026-11-16, но зелёный CI/merge не является review; непроверенные риски фиксируются честно.
11. Любая security-функция при ошибке запрещает доступ (fail closed), не откатывается в permissive.
12. Подпись Developer ID/notarization не требуются; локальная ad-hoc/self-signed — local-only trust, не provenance; отсутствие provenance фиксируется честно.

## 10. Что требуется от владельца

Секреты и пароли не присылать в чат: только имена переменных окружения/хранилища и scoped test-аккаунты.

- **Доступы для live acceptance:** Docker sign-in (для version-matched проб с sbx), стабильная сеть docker.io или controlled registry mirror, пересборка alpha-bundle из релизных тегов; owned уникально именованные sandbox-ы, synthetic credentials, проверяемый cleanup; чужой `my-sandbox` и пользовательские ресурсы не затрагивать.
- **Linux runner/VM:** native Linux ARM64/AMD64 host для P0.6 (Lima nested-KVM не заменяет bare-metal); разрешение на реальные VM.
- **Решения §8.2** — по одному на срез, до начала соответствующих работ.
- **GitHub:** подтверждение merge/tag/release в `rheic/*`; branch protection; доступ к Actions.
- **Docker Hub:** scoped pull token или подтверждение rate-limit политики (токен через env).
- **Agent/service test accounts:** synthetic GitHub/OpenAI/etc. с лимитом; какие сервисы входят в пилот P1.9.
- **Private registry:** controlled test registry + synthetic credentials для kits OCI (P1.6).
- **Cloud (P2):** тестовый tenant и budget, когда cloud будет возобновлён.
- **SBOM/license tooling:** формат (SPDX/CycloneDX), лицензионные исключения.
- **Upgrade/rollback:** тестовая среда и критерии отката для P0.5.

## 11. Тесты, evidence и качество

### 11.1 Обязательные гейты (AGENTS §4, локально и в CI)

```sh
gofmt -l .                     # пустой
go vet ./...
golangci-lint config verify
golangci-lint run ./...        # strict v2 baseline
govulncheck ./...
go test -race ./...
go test -run=^$ -fuzz=Fuzz -fuzztime=30s ./...   # fuzz-targets
```

Дополнительно: `go mod tidy` + diff `go.mod/go.sum`; `go list -m all` + SBOM/license check; generated code check (`buf generate` без drift); contract tests (fake DNS/HTTP/TLS/OAuth/MCP/registry) с positive control для каждого deny. `golangci-lint` baseline: strict v2 (complexity gocyclo/cyclop=15, gocognit=20, funlen=100/50, nestif=4; bug/security govet/staticcheck/errcheck/errorlint/gosec/nilnil/nilerr/ineffassign; style/performance/practice linters; `issues.max-same-issues=0`; `//nolint` точечно с причиной). Cached test run не считается свежим runtime evidence.

### 11.2 Правила evidence

- Raw evidence — в артефактах/CI/`/tmp`-каталогах, не в корне репозитория; в плане — identity, method, limits, SHA-256.
- Сравнение с sbx — по одинаковым сценариям и входным данным; нормализовать только random IDs/ports/time.
- Разделять evidence: документация / публичный исходный код / статические следы бинарника / живой runtime probe; явно указывать непроверенные сценарии.
- Не заявлять parity, пока ключевые positive и negative controls не подтверждены на одной платформе.
- При обновлении версии/платформы пересматривать зависимые выводы; не переносить результаты на другую ОС/cloud.
- Секреты и персональные данные не попадают даже в raw evidence.
- RE-выводы отделять от проектных решений Rheic; не копировать проприетарный код/брендинг.
- Probe-дисциплина: только собственные уникально именованные sandbox-ресурсы и synthetic credentials на controlled endpoints; перед probe проверить отсутствие конфликтов, после — cleanup; чужие/неопознанные ресурсы не удалять.

### 11.3 Evidence-указатели ключевых валидаций

(Identity/method/limits; полные логи — по путям, исторические записи — в git-истории.)

| Валидация | Identity / метод | Limits | Anchor |
|---|---|---|---|
| sbx help-baseline 2026-11-21 | 121 capture + version.txt, read-only, каждый capture проверен по `Usage:` | surface evidence, не runtime | `/private/tmp/rheic-plan-review-20261121/`, SHA256SUMS `83dd6c25459ea6092d8f3dcfe42ac0e02e622ddc650e8f3b96d0e65a2d642645` |
| Lifecycle harness 0 расхождений | релизная пара v0.0.59/v0.0.64 vs sbx, macOS ARM64, owned sandbox | create/workspace/exit/env/workdir/cp/stop/auto-start subset | волны 2026-11-16/17/18/19 |
| Two-VM isolation matrix 2026-11-08 | sandbox A allow udp/IPv6, B без правил; reverse control; отдельные gateway inode/gvproxy | macOS-hosted nested-KVM; registry cross-VM не перезапускался | `/private/tmp/rheic-two-vm-20261108-evidence` (70 файлов), SHA256SUMS `6f08582e25df7cf475a3775ca4eb1eed63aa1e5a235512033b26daeacb704b32` |
| Codex OAuth broker live | positive control `RHEIC_CODEX_PARITY_OK` exit 0, CLI v0.0.59+/daemon v0.0.64+ | транспорт не классифицирован, revocation synthetic (P0.3) | записи L09/L14 |
| Skills readonly delivery | macOS snapshot + Linux/KVM fd-pin, restart recovery | readwrite unsupported; macOS live-edit расходится | API v0.0.29/runtime v0.0.41/guest v0.0.8 волна |
| Clone parity 2026-11-15 | layout/remote/refspec/токен, self-healing forward | клон на ФС гостя, не ext4-диск; extras :ro | записи L06 |
| Ports D7 live E2E 2026-11-01 | owned `d7ports750bb965`, tcp4/tcp6/udp4/udp6, ephemeral, stop/start, rm | guest IPv6 listener не заявлен; UDP 0.0.0.0 latch | `/tmp/klorq-d7-live-result.json` SHA-256 `8e770548e07dbe39ea85b0219c57c246d0b582eb6ec297a6b572b6f8ec6643f6` |
| Nested Docker historical 2026-11-01 | flattened codex image, ext4 volume, overlayfs, hello-world PASS | **evidence утерян, не квалифицирован на текущих релизах** (P1.10) | `/private/tmp/ksbx-d6-final-evidence.tmza9H` manifest `fa1b7085ec5891116bb5ab57be748231aa0be2a201f8ca0a2d9d66dc8a1d6255` |
| GPT multi-layer fix 2026-11-01 | nerdbox `gptLayerThreshold=128` patch, 9/19-layer boot PASS | patched shim delivery — P0.5 | `/private/tmp/ksbx-gpt-evidence.rD9H9G` manifest `1e2fd83951c793bc037d62b63321669b44726995d955a549dde36d0a216573b7` |
| Template probe ADR-0008 2026-11-21 | owned `rheic-tpl-probe-9a41*`/`rheic-tpl-check-7c2e`: OCI-diff whiteout/opaque, workspace grep=0, двойная раскладка, base-reuse 16/17, tar 683 MiB/diff 31 MiB, `--pull never` boot, load ~2s | sbx baseline probe; наш live roundtrip pending | записи P1.5/ADR-0008 |
| P0.1 redaction live 2026-11-21 | `TestLivePullErrorRedaction` против собственного containerd: `<host-path>/containerd.sock`, нет home/socket/binary-путей | env-gated; daemon-цепочка через train | runtime feature/P01 commit `3c73170` |
| Native linux/arm64 qualification 2026-11-21 | Lima `rheic-p1-20261121` Ubuntu 24.04.5 ARM64, `go test -count=1` sdk/cli/daemon кандидатов зелёные (flake окно 3s→15s cli `a303e46`) | unit/integration, не guest-VM и не bare-metal; nested-KVM недоступна | P0.6 открыт |
| Release train 2026-11-22 | свежие гейты кандидатов go1.27.4 darwin/arm64 + job-логи CI на точных SHA | кэш-раны не использовались | `/tmp/rheic-p1-train-20261122/` |
| Managed containerd detach/reattach + child-crash 2026-11-13 | owned Ubuntu 24.04 ARM64 QEMU/Lima nested-KVM: service detach/reattach, SIGKILL child containerd, guest continuity | Linux-only test setup; daemon-only SIGKILL/foreign-mount cleanup/artifact trust открыты | `/private/tmp/rheic-daemon-managed-containerd-validation-20261113/` логи SHA-256 `15859e71…`, `c9aa2222…` |
| SNI/DNS live matrices | owned-VM: default deny, wrong-SNI, TTL expiry, rebind, reload revocation, CNAME chain, gateway kill→stopped; 23-step rebinding/TTL matrix | macOS-hosted nested-KVM; не side-by-side sbx; prototype-логи отдельно | `/private/tmp/klorq-sni-live` (+`SHA256SUMS.live`), `/private/tmp/ksbx-egress-v3-evidence.b6c74987` |
| P-04 secrets acceptance 2026-11-02 | vsock series, service/CLI/SIGKILL/runtime-stack-loss, keychain roundtrip, security negative controls, OAuth fuzz | synthetic credentials; host OS/power crash cleanup открыт | `/private/tmp/ksbx-P04-evidence-20261102-0146/` |
| Parity matrices/captures 2026-11-15/17/18 | 262-line PARITY-MATRIX + raw; 56 help files; 263 CLI probes (116 sbx-only flags, 51 sbx-only paths) | surface/CLI evidence, не runtime parity | `/private/tmp/rheic-sbx-matrix-20261115/`, `/private/tmp/rheic-sbx-parity-20261117/` (HELP-SHA256SUMS `63199098…`), `/private/tmp/rheic-codex-live-20261118/evidence/cli-surface/REPORT.md` |
| Clone live 2026-11-14 | layout/remote/refspec, token-auth rework | macOS nested-KVM; ext4-диск sbx не воспроизведён | `/private/tmp/rheic-clone-acceptance-20261114/evidence/clone-live-pass-20261114.log` `facb53ce…` |
| Codex live 2026-11-18 + lifecycle harness | broker live PASS; lifecycle-compare 11 checks 0 failures (candidate и released пары) | транспорт не классифицирован (P0.3) | `/private/tmp/rheic-codex-live-20261118/evidence/` manifest `907bd275…`; `lifecycle-compare-20261118.json` `6086d837…` |
| L19 skills e2e 2026-11-19 | macOS snapshot + Linux/KVM fd-pin; final CLI race 1282 pass | readwrite unsupported; macOS live-edit расходится | `/private/tmp/rheic-l19-e2e/evidence-final.log` `7ce82dbd…`; `/private/tmp/rheic-l19-kvm-evidence.log` `29ad2dae…` |
| Native bundles v0.0.36 (2026-11-17) | reproducible rootfs + patched kernel; Linux/Darwin ARM64 archives | **все runtime-теги вплоть до v0.0.41 переиспользуют v0.0.36 assets; под v0.0.49 не пересобраны (P0.5)** | `/private/tmp/rheic-native-bundle-evidence-20261117/`, `/private/tmp/rheic-rootfs-evidence-20261117/`; rootfs `d08f59e209e83436cf3e9e32aad6bc68bf815e99c86882e55cedd7336f416b35` |
| Recovered lost docker evidence 2026-11-16 | prior docker-run+egress прогон на daemon 0.0.52 с local rootfs variant | **не current-release evidence** (P1.10 остаётся открытым) | `/private/tmp/rq-test-ARTIFACT-build-verify-20261116-evidence` (REPORT `08f1d6c7…`, manifest `49421790…`) |
| Alpha bundle 2026-11-19 | rsbx .62 + sandboxesd .70 + gvproxy runtime .37 | unsigned, без kernel/rootfs payload | `/private/tmp/rheic-alpha-20261119-darwin-arm64.tar.gz` `62d5cf9e…` |

Хеши с `…` — записанные префиксы; полные значения в git-истории прежнего PLAN.md и RE-документе.

### 11.4 Pinned upstream sources и baseline-артефакты

| Компонент | Версия | Identity |
|---|---|---|
| nerdbox shim | v0.2.5 | commit `28c86e8e16c62a08079531ebe99e24a7bdad3d62` (+ patch `gptLayerThreshold=128`) |
| libkrun | 1.19.6 | `227b2de6ed323fe180e02f871c5f325a90c13cc2` |
| libkrunfw | 5.6.2 | `f14ac64ca8a04c6c9d76cac1c61ee050809c88c9` |
| guest kernel | 6.12.109 | archive `5484e552a334…`; patched Image `8a1b87b1b754…` |
| gvproxy | pinned | `0b0819c174331f5b86d96db3ab7aad7dd126078e` (+ egress policy patch chain; upstream PR #765 open) |
| containerd | v2.4.2 | `b7a25261e029d68978bbf290df0a62fc819b3c51` (+ no-xdev cleanup patch, не потребляется по умолчанию — P0.5) |
| crun | 1.30.1 | signed, verified |
| Go toolchain | 1.27.4 | 1.27.3 содержит GO-2026-6859 (net/http) — не использовать |
| sbx macOS arm64 | v0.50.1 | SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e` |
| sbx Linux ARM64 | v0.50.1 | deb `2ebbb351dd90b590e32356c10c48af0cf67a3507738f91234f4c84805e324cc6`; binary `d3e01d90b60cbceb5ca5624ff2e8d37d10708769a0f534517950b264aa07edcc`; tarball `2bccab5812d5728e96ff860389ff4ed150c0a81dc7d188d8b95136c6de8b64bd` |

Guest rootfs из sbx deb (`115bdd6ffa959942219a084aab63414611ad07d83683085b86ab1c3459242c87`) — proprietary, использовался только внутри изолированной VM, не коммитится.

### 11.5 Build / live-VM / verification recipes

**Reproducible builds:** `scripts/repro-check.sh` — две сборки с `GOWORK=off`, `-trimpath`, `-buildvcs=false`, `-ldflags=-buildid=`, `CGO_ENABLED=0`, сравнение SHA-256; module-tag based, без `replace`/`@latest`. Build-image digest pinning — открыт (P0.5).

**gvproxy build:** pinned commit `0b0819c1` + `build/patches/gvproxy-egress-policy-v2.patch`, `scripts/build-gvproxy.sh`, verify sha256 из `build/manifest.yaml`.

**Shim build:** nerdbox v0.2.5 (`28c86e8`), `scripts/build-nerdbox-shim.sh`, patches `nerdbox-gpt-threshold.patch` + `nerdbox-proxy-channel.patch`, libkrun 1.19.6 (`/opt/homebrew/opt/libkrun`), codesign entitlements. Linux shim build требует собственного verified reproducible dependency recipe (nerdbox Docker recipe строит libkrun 1.19.0 — mismatch; проект построил same-guest byte-identical libkrun/libkrunfw/kernel с path-remap fix к `/usr/src`).

**Live VM env:** patched shim named `containerd-shim-nerdbox-v1` first in PATH + `/opt/homebrew/opt/e2fsprogs/sbin` (mkfs.ext4); daemon flags `-state/-socket/-containerd/-gvproxy/-run-dir/-fifo-dir/-dns-upstream/-image`; **vsock host CID 2, guest CID 3; ports 1025/1026 заняты nerdbox (helper port 1027); `/dev/vsock` misc dynamic minor**; fixtures `*.example.test` + documentation IPs; cleanup только own `rheic-*`, verify `sbx ls -q` оставляет только чужой `my-sandbox`. Linux AF_UNIX: private per-user `/tmp/.rsbx-<uid>` + stable state-hash endpoint `h-<16 hex>.sock` (path-length fix 2026-11-13); collision с foreign socket/path fail-closed.

**Alpha bundle verification:** `scripts/verify-alpha-package.py` ожидает **13 regular files, 0 symlinks**; managed runtime — `--artifact-digests` + per-artifact `--runtime-artifact name=abs-path`, host-provided — явный opt-in `--allow-unmanaged-runtime`; command secret sources fail closed (нет OS-backed provider) — использовать `--oauth`/`--token`/stdin/`--ref`, не `--command`. Custom registry `~/.config/rheic/agents.yaml` (mode 600): host-owned, cannot override built-in name, `available` обязан pin `@sha256:`, `preview` допускает mutable local tag. Skills store `~/.config/rheic/skills`; `--skills=readwrite` обязан error; macOS = private snapshot (host edits invisible until recreate), Linux/KVM = live; daemon-restart recovery: CLI auto-`Start` для `unknown`, runtime rebinds snapshot если dir+identity match, fail closed если state dir/snapshot lost.

**Negative controls alpha-проверки:** deny-all egress non-zero; `--deny-write` RO workspace write fails; `--debug` log grep `sk-|OPENAI_API_KEY|api_key|Authorization` = no matches; expected debug events `command.start/run.prepare/client.connect/run.sandbox/run.attach/command.finish` без args/paths/names/secrets.

**Lifecycle comparison harness:** `scripts/compare-sbx-lifecycle.py --candidate /path/rsbx --candidate-socket …` (unique names, synthetic files, exit-code+roundtrip checks, removes only successfully-created sandboxes; failed create может оставить partial sandbox, названный в отчёте). Limits: different images/profiles — limited lifecycle comparison, не full behavioral/security parity; changing host permissions is not a fix.

**Release-cycle recipe:** branch → PR → green CI → squash → tag → `gh release` (English) → bump `internal/version/version.go` → tagged deps `GOWORK=off go mod tidy` → update PLAN/ADR. CHANGELOG `## vX.Y.Z` до тега (§4.4).

## 12. Примеры реализации на Go

Сниппеты verbatim с `origin/main` модулей на 2026-11-22 (refs: api `b41c547`, cli `88988e5`, core `74ac0eb`, daemon `81498c5`, gateway `23f1c08`, sdk `46c5b83`, guest `b13d463`, runtime `c6db205`). Пути module-relative под `modules/<repo>/`. Это текущая реализация, не целевой дизайн; расхождения с целевым scope — в roadmap §5.

**Поправки к прежним иллюстративным примерам:** CLI **не использует cobra** — hand-rolled `Runner` с custom flag parser; у `rsbx run` **нет флага `--pull`** (sbx parity gap, P1.14/P1.6); у SDK **нет экспортированного fake client** — тесты используют in-package fake gRPC servers; guest-модуль содержит `link-skills` helper, не init (init/exec/PTY обеспечиваются runtime/guest assets, fd-pin delivery — в runtime `ctr/skills.go`).

### 12.1 CLI entrypoint и run-flow (`sandboxes-cli`)

`cmd/rsbx/main.go`:

```go
package main

import (
	"os"

	"github.com/gyrel/sandboxes-cli/internal/command"
)

func main() {
	ctx, stop := signalContext()
	code := command.Run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
```

`internal/command/root.go` — инъекция зависимостей, никаких глобалов; `Run(ctx, args, stdout, stderr) int` диспатчит verbs:

```go
// NewRunner creates a CLI runner.
func NewRunner(out, errOut io.Writer) *Runner {
	return &Runner{
		Out:       out,
		Err:       errOut,
		In:        os.Stdin,
		Socket:    defaultSocket(),
		NewClient: func(address string) (sdk.Client, error) { return sdk.New(sdk.Config{Address: address}) },
```

`internal/command/run.go` — create+start+attach; блокирующий Create + best-effort Watch-фолловер для послойного прогресса (P1.1):

```go
	// The create RPC blocks through image pull; a best-effort Watch follower
	// decorates the spinner with layer counts when the daemon reports them.
	stopWatch := startCreateProgressWatch(ctx, client, name, progress)
	defer stopWatch()
	op, err := client.Sandboxes().Create(ctx, sdk.CreateRequest{
		Name:             name,
		Image:            opts.image,
		Workspace:        workspace,
		Workspaces:       workspaces,
		Ports:            resources.ports,
		Allow:            resources.allow,
		Deny:             resources.deny,
		Agent:            agent,
		Detached:         opts.detach,
		CPUs:             resources.cpus,
		MemoryMiB:        resources.memory,
		PolicyProfile:    resources.profile,
		Privileged:       opts.privileged,
		Env:              envMap(resources.env),
		OAuthCredentials: opts.oauthCredentials,
		Clone:            cloneOptions,
		Skills:           opts.skillsOptions,
	})
```

Флаги run (константы + `parseRunArgs`/`parseRunFlag`): `--name`, `--new`, `--replace`, `--clone`, `-d/--detach`, `--image`, `-t/--template` (alias `--image`), `--kit`, `--deny-write`, `-p/--publish`, `--allow-network`, `--deny-network`, `--policy-profile`, `--docker`, `--cpus`, `-m/--memory`, `-e/--env`, `--env-file`, `--no-progress`, `--rm`, `--skills`. `runAttached` → `ensureSandboxRunning` → detached exec (`sdk.ExecService(client).Exec`) с печатью ID либо attach через `execSessionMode`; `--rm` удаляет sandbox после сессии.

`internal/command/create_progress_watch.go` — идиоматичный `WatchResilient`:

```go
func startCreateProgressWatch(ctx context.Context, client sdk.Client, name string, progress *deployProgress) (stop func()) {
	watchCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		stream, err := sdk.WatchResilient(watchCtx, client, sdk.WatchOptions{})
		if err != nil {
			return
		}
		defer func() { _ = stream.Close() }()
		followCreateProgress(stream, name, progress.setDetail)
	}()
```

Корреляция name→ID; `event.Operation.Progress` при `Phase == "pulling"` рендерится как `"%d/%d layers"`; никогда не попадает в committed-строки; деградация на старых daemon'ах молча.

### 12.2 SDK curated layer (`sandboxes-go-sdk`)

`client.go` — root client и сервисы; optional services (MCP/Account/Secrets/Templates) через capability-provider интерфейсы (`sdk.MCP(c)`, `sdk.AccountStatus(c)`); local contour без token auth — endpoint access control и есть граница:

```go
// Config controls the local daemon connection.
type Config struct {
	// Address identifies the local daemon endpoint. Unix-like hosts use a Unix
	// domain socket path; Windows uses the corresponding access-controlled pipe.
	Address string
	// Dialer overrides the default Unix socket dialer.
	Dialer func(ctx context.Context, address string) (net.Conn, error)
	// CallTimeout bounds unary calls. Zero uses the context deadline.
	CallTimeout time.Duration
}

// Client is the root SDK client.
type Client interface {
	Sandboxes() SandboxService
	Operations() OperationService
	RegistryCredentials() RegistryCredentialService
	Close() error
}

// SandboxService manages sandbox lifecycle.
type SandboxService interface {
	Create(ctx context.Context, req CreateRequest) (*Operation, error)
	Get(ctx context.Context, id string) (*Sandbox, error)
	List(ctx context.Context, opts ListOptions) (*Page[Sandbox], error)
	Start(ctx context.Context, id string) (*Operation, error)
	Stop(ctx context.Context, id string, opts StopOptions) (*Operation, error)
	Delete(ctx context.Context, id string, opts DeleteOptions) (*Operation, error)
	Watch(ctx context.Context, opts WatchOptions) (EventStream, error)
}
```

`Operation`/`Progress` — advisory display, никогда не lifecycle/authorization сигнал:

```go
// Operation is the public operation representation.
type Operation struct {
	ID         string
	SandboxID  string
	Kind       string
	State      string
	Generation int64
	Error      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	// Progress is advisory display data for in-flight operations (contract
	// 0.0.29+). It is nil for terminal operations and older daemons; it is
	// never an authorization or lifecycle signal.
	Progress *Progress
}

// Progress describes the current phase of a long-running operation for
// human-facing rendering (for example image pull layer counts). Lifecycle
// decisions must use Operation.State.
type Progress struct {
	Phase     string
	Completed int64
	Total     int64
}
```

`watch_resume.go` — reconnect с exponential backoff (100ms→2s cap) и resume по last observed revision:

```go
func WatchResilient(ctx context.Context, c Client, opts WatchOptions) (EventStream, error) {
	inner, err := c.Sandboxes().Watch(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &resumableStream{
		ctx: ctx, client: c, sandboxID: opts.SandboxID,
		after: opts.AfterRevision, inner: inner,
		backoff: watchResumeInitialBackoff, sleep: sleepContext(ctx),
	}, nil
}
```

`errors.go` — typed errors со стабильными machine codes:

```go
type Error struct {
	Code      string
	Message   string
	Retryable bool
	Operation string
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }
```

`mapError`: `not_found`, `already_exists`, `conflict`, `invalid_argument`, `permission_denied`, `unavailable`/`deadline_exceeded`/`resource_exhausted` (`Retryable: true`). Контракт-гейты: условные мутации/create и URL-check отклоняются client-side при daemon API < 0.0.31/0.0.32 (иначе unknown proto fields тихо деградировали бы в domain-allow).

### 12.3 API contract (`sandboxes-api`, `proto/sandboxes/local/v1/sandbox.proto`)

```proto
message NetworkRule {
  string protocol = 1;
  string cidr = 2;
  uint32 port = 3;
  string domain = 4;
  string rule_id = 5;
  string origin = 6;
  repeated string methods = 7;   // canonical upper-case; "ANY" = HTTP-conditioned
  string path = 8;               // segment-aware glob; "**" spans segments
  repeated HTTPQueryCondition query = 9;
}

message HTTPQueryCondition {
  string name = 1;
  string value = 2;
}

message Progress {
  string phase = 1;
  int64 completed = 2;
  int64 total = 3;
}

message Operation {
  string id = 1;
  string sandbox_id = 2;
  OperationKind kind = 3;
  OperationState state = 4;
  int64 generation = 5;
  string error = 6;
  int64 created_at_unix = 7;
  int64 updated_at_unix = 8;
  // Transient progress for in-flight operations. Absent for daemons predating
  // contract 0.0.26 and for terminal operations.
  Progress progress = 9;
}

service TemplateService {
  rpc Save(TemplateServiceSaveRequest) returns (TemplateServiceSaveResponse);
  rpc Load(TemplateServiceLoadRequest) returns (TemplateServiceLoadResponse);
  rpc Remove(TemplateServiceRemoveRequest) returns (TemplateServiceRemoveResponse);
  rpc List(TemplateServiceListRequest) returns (TemplateServiceListResponse);
  rpc Inspect(TemplateServiceInspectRequest) returns (TemplateServiceInspectResponse);
  rpc Export(TemplateServiceExportRequest) returns (TemplateServiceExportResponse);
}

message AccountServiceStatusResponse {
  string provider = 1;
  bool credential_present = 2;
  bool refresh_present = 3;
  bool refresh_coordinated = 4;
  // username is the signed-in account label when the daemon stored one at
  // login (device OAuth or Docker Hub PAT). It is a display identity, not a
  // secret; token material and expiry remain unexposed. Empty for daemons
  // predating contract 0.0.30 and providers without a stored label.
  string username = 5;
}
```

MCP RPCs (`MCPRegisterServer`, `MCPApproveRegistration`, `MCPCall`, `MCPApproveCall`, …) и policy RPCs (`UpdatePolicy`, `MutatePolicy`, `GetOrgPolicy`, …) — на том же SandboxService. Daemons < 0.0.31 отвергают HTTP-conditioned rules fail-closed. Contract version — `version/version.go` (`0.0.35`), независимый счётчик от module tag; `SourceSHA256` fingerprint коммитится с generated.

### 12.4 Daemon create flow и Watch (`sandboxes-daemon`)

`internal/service/service.go` — **persist intent before any host resource** (crash-safe create):

```go
	// Persist the create intent before allocating any host resource. The row is
	// the durable handle Reconcile uses to find and remove a runtime left behind
	// by an interrupted create; without it a crash between runtime and database
	// writes would leave an untracked VM.
	sb := newSandboxRecord(sbID, name, sandbox.Creating, image, workspace, workspaces, ports, allow, deny, req.Agent, req.Detached, profile, cpus, memoryMiB, now)
	if cloneOptions != nil {
		sb.Meta.Clone = &sandbox.CloneState{Options: *cloneOptions}
	}
	if err := s.store.Create(ctx, sb); err != nil {
		return operation.Operation{}, err
	}
	// Transient pull progress exists only while this call blocks; the row is
	// already durable so Watch callers can correlate it by id.
	s.setCreateProgress(sbID, CreateProgressSnapshot{Phase: "preparing"})
	defer s.clearCreateProgress(sbID)
```

Sequence: validate name/workspaces/clone → `acquireCreateGates` (idempotency) → `requireOrgPolicy` → resolve resources → `normalizeCreatePolicy` → `createIntent` → idempotent replay → persist → `runtime.Config{OnProgress: …}` → `createRuntimeSandbox` → skills/clone bootstrap; каждый failure через `abortCreate`.

`internal/server/server.go` — Watch operation-event (200ms state-diff poller):

```go
	// While a create blocks, layer progress travels as an operation event so
	// consumers keep lifecycle on the sandbox record and display on the
	// advisory Operation.progress field (contract 0.0.29).
	if hasProgress && sb.State == sandbox.Creating {
		return stream.Send(&localv1.WatchResponse{
			Type:      "operation",
			Operation: createProgressOperation(sb.ID, snapshot),
			Revision:  sb.Generation,
		})
	}
```

`internal/service/templates.go` — TemplateSave восстанавливает состояние sandbox вокруг capture (stopped→start→capture→deferred stop; running — in-place):

```go
	handle := s.backend.Handle(sb.Name)
	info, err := tb.SaveTemplate(ctx, handle, runtime.TemplateSaveSpec{
		Tag:        tag,
		BaseImage:  sb.Image,
		Excludes:   templateExcludesFor(sb),
		OutputPath: outputPath,
	})
	if err != nil {
		return runtime.TemplateInfo{}, err
	}
	if err := s.store.PutTemplate(ctx, storeTemplate(info, sb)); err != nil {
		return runtime.TemplateInfo{}, fmt.Errorf("%w: record template: %w", core.ErrConflict, err)
	}
	return info, nil
```

`internal/service/service.go` — `normalizeRules` (cap 64, protocol default tcp, domain XOR CIDR, dedupe, content-derived RuleID) + HTTP-канонизация **той же грамматикой, что gateway matcher**:

```go
// normalizeHTTPConditions canonicalizes the HTTP L7 selector of a rule using
// the same grammar the gateway matcher evaluates: methods are upper-cased,
// sorted and de-duplicated (ANY collapses the list to its sentinel), the path
// glob is validated and an HTTP-conditioned rule without an explicit path
// takes the all-paths marker. Rules without any HTTP input stay unconditioned
// so plain L4 traffic keeps matching as before. Validation errors surface as
// conflicts; a rule that cannot be evaluated is refused at mutation time
// rather than stored and silently ignored (fail closed).
func normalizeHTTPConditions(rule *sandbox.NetworkRule) error {
	if len(rule.Methods) == 0 && rule.Path == "" && len(rule.Query) == 0 {
		return nil
	}
	methods, err := gatewaypolicy.ParseMethods(strings.Join(rule.Methods, ","))
```

### 12.5 Runtime backend и progress (`sandboxes-runtime`)

`runtime.go`:

```go
// Backend is implemented by the containerd/nerdbox adapter.
type Backend interface {
	Capabilities(ctx context.Context) (Capabilities, error)
	Create(ctx context.Context, cfg Config) (Handle, error)
	Start(ctx context.Context, h Handle) error
	Stop(ctx context.Context, h Handle, grace time.Duration) error
	Delete(ctx context.Context, h Handle) error
	Handle(name string) Handle
}
```

Optional capability interfaces там же: `Executor`, `NativeExecutor`, `PolicyUpdater`, `PortUpdater`, `ImageInspector`, `GitDaemonForwarder`. `Config.OnProgress` — синхронный non-blocking callback из Create goroutine; nil disables.

`ctr/client.go` — streaming capability (опциональна, старые fakes/путь не тронуты):

```go
// StreamRunner is an optional Runner capability: execute ctr and hand every
// output chunk (stdout and stderr merged into the callback) to onChunk while
// the process runs. Implementations must serialize onChunk calls.
type StreamRunner interface {
	Stream(ctx context.Context, name string, args []string, onChunk func(chunk []byte)) error
}
```

`ctr/pull_progress.go` — `pullTracker` сводит redraw-дерево ctr к счётчикам уникальных слоёв (dedupe, split-frame-стойкость, 16 KiB bounded frame buffer). `ctr/redact.go` — P0.1 контракт:

```go
// redactedError carries an API-safe message while keeping the underlying
// execution error available for errors.Is/errors.As classification: exit
// status inspection (exec.go) must not depend on message text.
type redactedError struct {
	message string
	cause   error
}

func (e *redactedError) Error() string { return e.message }
func (e *redactedError) Unwrap() error { return e.cause }
```

`templates.go` — публичный seam ADR-0008 (daemon не трогает internals):

```go
// TemplateBackend is implemented by runtimes that can capture, import,
// remove and inspect template images (ADR-0008). Save requires a running
// task handle owned by the caller; the daemon guarantees sandbox state
// restoration around the call.
type TemplateBackend interface {
	SaveTemplate(ctx context.Context, h Handle, spec TemplateSaveSpec) (TemplateInfo, error)
	LoadTemplate(ctx context.Context, spec TemplateLoadSpec) (TemplateInfo, error)
	RemoveTemplate(ctx context.Context, name string) error
	ExportTemplate(ctx context.Context, name, tarPath string) error
	TemplateBootDocument(ctx context.Context, name string) (TemplateBootDocument, error)
}
```

### 12.6 Gateway policy engine (`sandboxes-gateway`)

`policy/policy.go` — deny-wins + fail-closed на невычислимых комбинациях:

```go
type Rule struct {
	ID       string
	Action   Action
	Protocol string
	Domain   string
	CIDR     string
	Port     uint16
	Methods  []string
	Path     string
	Query    []QueryParam
}

func Check(allow, deny []Rule, req Request) Decision {
	if err := ValidateEnforcement(allow, deny); err != nil {
		return Decision{Allow: false, Reason: err.Error()}
	}
	protocol := strings.ToLower(strings.TrimSpace(req.Protocol))
	if protocol == "" {
		protocol = protocolTCP
	}
	for i := range deny {
		if ruleMatches(deny[i], protocol, req) {
			return Decision{Allow: false, RuleID: deny[i].ID, Reason: "deny rule " + target(deny[i])}
		}
	}
	for i := range allow {
		if ruleMatches(allow[i], protocol, req) {
			return Decision{Allow: true, RuleID: allow[i].ID, Reason: "allow rule " + target(allow[i])}
		}
	}
	return Decision{Allow: false, Reason: "default deny"}
}
```

`policy/http.go` — L7 matcher (unevaluable ⇒ no match, не unconditional):

```go
func httpRequestMatches(rule Rule, protocol string, req Request) bool {
	if !rule.HasHTTPConditions() {
		return true
	}
	// HTTP conditions can only be evaluated from an HTTP request. A UDP or
	// otherwise non-HTTP flow must not fall through to an unconditional match.
	if protocol != protocolTCP {
		return false
	}
	if req.Method == "" && req.Path == "" && req.RawQuery == "" && len(req.Query) == 0 {
		return false
	}
	return methodMatches(rule.Methods, req.Method) &&
		pathMatches(rule.Path, req.Path) &&
		queryMatches(rule.Query, req)
}
```

Экспортируемая грамматика для daemon: `ParseMethods`, `ParsePath`, `ParseQueryList`, `CanonicalMethods`, `CanonicalQuery`, `ParseHTTPRequestHead` (bounded `MaxHTTPRequestHeadBytes = 16 << 10`, body никогда не читается), `FindConflict`/`CheckConflict` (same-selector opposite-action мутации отвергаются `ErrRuleConflict`).

### 12.7 Core domain (`sandboxes-core`)

`sandbox/types.go`:

```go
type NetworkRule struct {
	Protocol string
	CIDR     string
	Port     uint16
	Domain   string
	RuleID   string
	// Methods holds canonical upper-case HTTP methods ("GET", "ANY", ...).
	Methods []string
	// Path is a segment-aware glob over the decoded request path; "**" spans
	// segments, "*" does not.
	Path string
	// Query lists parameter conditions; all must match (exact name, glob
	// value).
	Query []QueryCondition
}
```

`sandbox/state.go` — lifecycle state machine с явной таблицей переходов:

```go
// ValidateTransition checks a lifecycle transition.
func ValidateTransition(from, to State) error {
	allowed := map[State]map[State]bool{
		Pending:  {Creating: true, Failed: true},
		Creating: {Running: true, Failed: true},
		Running:  {Stopping: true, Failed: true},
		Stopping: {Stopped: true, Failed: true},
		Stopped:  {Creating: true, Deleting: true, Failed: true},
		Failed:   {Creating: true, Deleting: true},
		Deleting: {Deleted: true, Failed: true},
		Unknown:  {Creating: true, Running: true, Stopping: true, Deleted: true, Failed: true},
	}
```

`operation/operation.go` + `operation/journal.go`: durable `Operation{ID, SandboxID, Kind, State, Generation, IdempotencyKey, Error, CreatedAt, UpdatedAt}`, kinds create/start/stop/delete, states pending/running/done/failed; `Journal.Begin/MarkRunning/Complete/Fail` валидируются `ValidateTransition`, illegal moves → `core.ErrConflict`.

### 12.8 Credential broker (daemon, host-vault-only)

Три хранилища, все без plaintext fallback:

- `internal/servicesecrets/store.go` — service secrets:

```go
// Vault stores and retrieves opaque secret values.
type Vault interface {
	Set(ctx context.Context, service, account, secret string) error
	Get(ctx context.Context, service, account string) (string, error)
	Delete(ctx context.Context, service, account string) error
}

// NativeVault uses the OS credential vault and never falls back to plaintext.
type NativeVault struct{ Backend Backend }
```

`Summary` — только non-secret metadata; SQLite `service_secret_index` хранит metadata, никогда значения.

- `internal/oauthsession/vault.go` — OAuth tokens: host credential store без file fallback; `VaultSink` привязан к trusted host-selected provider; chunked keychain records (`rheic-keychain-chunks-v1:` manifest).
- `internal/registrycredentials/` — registry broker (`broker.go`, `keyring.go`, `pull_proxy.go`, `forward_proxy.go`): pulls аутентифицируются host-side через proxy; credentials никогда не попадают в guest.

Guest access path: `internal/secretproxy/proxy.go` (peer-cred-checked unix-socket proxy) + `internal/service/secret_proxy.go`; runtime wires через `Config.ProxyPort/ProxySocket/ProxyHelperPath` (vsock channel, ADR-0002). `${name}` references резолвятся из vault per request, значения не персистятся.

### 12.9 MCP approval seam (daemon)

`internal/mcpmanager/manager.go`:

```go
// ApprovalProvider obtains consent through a daemon-trusted host UI or OS
// authorization service. An RPC field, challenge ID, CLI prompt, or caller
// identity alone must never implement this interface.
type ApprovalProvider interface {
	Approve(context.Context, ApprovalRequest) error
}
```

`ApprovalRequest` — value-free metadata; `ApprovalHeader{Name, ValueClass, References}` — только vault placeholder identifiers. `internal/service/mcp.go`:

```go
// SetMCPApprovalProvider installs a trusted host-side consent mechanism.
// Production must configure an OS-backed provider before enabling host MCP
// execution; there is deliberately no RPC/CLI boolean fallback.
func (s *Service) SetMCPApprovalProvider(provider mcpmanager.ApprovalProvider) {
```

`SetMCPRemoteAllowlist(hosts []string)` — empty list keeps remote registration disabled. `internal/mcpmanager/remote.go`: static headers rejected (`"static MCP headers are disabled; use secret_headers with host-vault ${placeholder} references"`); каждый secret header template обязан содержать ≥1 valid `${placeholder}`; at request time `headerTransport.applyHeader` резолвит placeholder через `t.resolve(ctx, t.server, name)`, отвергает CRLF/NUL, `clear(secret)` после использования.

### 12.10 SQLite store и migrations (daemon `internal/store/store.go`)

`schemaVersion = 6` в `PRAGMA user_version`, forward-only; newer DB refused (`ErrSchemaNewer`); backup перед каждым upgrade:

```go
// prepareSchema refuses newer databases and backs up older ones before any
// migration runs, so a failed or rolled-back upgrade can restore state.
func (s *Store) prepareSchema(ctx context.Context, path string) error {
	var current int
	if err := s.db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&current); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if err := schemaVersionCompatibilityError(current, schemaVersion); err != nil {
		return err
	}
	if current == schemaVersion {
		return nil
	}
	if err := backupDatabase(ctx, s.db, path, current); err != nil {
		return fmt.Errorf("backup database before migration: %w", err)
	}
	return nil
}
```

`backupDatabase`: `PRAGMA wal_checkpoint(TRUNCATE)` → `VACUUM INTO '<path>.pre-v<N>-<timestamp>.bak'`, chmod 0600. `Open`: `busy_timeout(5000)`, `journal_mode(WAL)`, `foreign_keys(1)`, `secure_delete(1)`, `SetMaxOpenConns(1)`. Operation journal:

```sql
CREATE TABLE IF NOT EXISTS operations (
	id TEXT PRIMARY KEY,
	sandbox_id TEXT NOT NULL,
	kind TEXT NOT NULL,
	state TEXT NOT NULL,
	generation INTEGER NOT NULL,
	idempotency_key TEXT NOT NULL DEFAULT '',
	error TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
)
```

+ partial unique index on `idempotency_key`, `(sandbox_id, created_at)` index; `ListUnfinished` для reconcile. SQL transaction не удерживается во время VM boot/network IO.

### 12.11 Guest helper (`sandboxes-guest`)

Маленький модуль: `cmd/sandboxes-guest/main.go` — single-verb helper `link-skills -agent -home -store`; `internal/skilllink/link.go` — read-only shared skills store для агента: `Target(agent)` маппит агентов на skill dirs (`claude → .claude/skills`, `codex/devin/kimi/dsh → .agents/skills`, `opencode → .config/opencode/skills`, …), `Link(ctx, agent, home, store)` создаёт links на direct store directories, никогда не перезаписывает/не удаляет существующие файлы, bounded 10000 entries, работает от guest agent user против trusted host-mounted read-only store; `guest/guest.go` — `Info{OS, Arch, Hostname}`. Init/exec/PTY/files обеспечиваются runtime/guest assets; host-side skills delivery — runtime `ctr/skills.go` / daemon `internal/service/skills.go`.

### 12.12 Тесты и static analysis

Обязательные гейты — §11.1. Пример deny-wins table test (идиома gateway):

```go
func TestPolicyDenyPrecedence(t *testing.T) {
	allow := []Rule{{ID: "a", Action: Allow, Protocol: "tcp", CIDR: "10.0.0.0/8", Port: 443}}
	deny := []Rule{{ID: "d", Action: Deny, Protocol: "tcp", CIDR: "10.1.0.0/16", Port: 443}}
	got := Check(allow, deny, Request{Protocol: "tcp", Address: "10.1.2.3", Port: 443})
	if got.Allow {
		t.Fatal("deny must win")
	}
}
```

Contract tests: fake DNS/HTTP/TLS/OAuth/MCP/registry; positive control для каждого deny. Fuzz: config/kit/tar/API framing/policy parsers с regression seeds. Static analysis не заменяет runtime positive controls; cached run не считается свежим evidence.

## 13. Definition of Done

### 13.1 Для PR (AGENTS §9)

- [ ] Код собирается; `gofmt/vet/staticcheck/golangci-lint/gosec/govulncheck` зелёные.
- [ ] Unit/contract/fuzz/race tests добавлены и проходят; selected-test count > 0.
- [ ] Обновлены PLAN/RE/ledger/API docs, если изменён контракт.
- [ ] Нет секретов/бинарников/чужих данных; cleanup проверен.
- [ ] Security invariants не ослаблены; negative test имеет positive control.
- [ ] Обязательный CI прошёл; PR содержит риски и evidence. Независимое security review фиксируется отдельно, если выполнено.
- [ ] PR body: requirement IDs, что изменено, evidence/recipe, риски, cleanup, обратная совместимость, static analysis results. Английский, без AI-атрибуции.
- [ ] Release notes: секция `## vX.Y.Z` существует до тега; pairing-требования CLI↔daemon повторены в release note.

### 13.2 Для закрытия parity-пункта

- Решение владельца/ADR записано, если меняется security/resource contract.
- Contract PR (api) + implementation PRs по release train + tests.
- Live fixture на owned resource с одинаковыми входными данными для sbx и Rheic; cleanup проверен; raw evidence + SHA-256.
- Positive и negative controls на одной платформе; unsupported пути явно fail-closed.
- Статусы research/implementation/validation обновлены в ledger §7; limits зафиксированы.
- Security invariant не ослаблен; расхождение с sbx из-за инварианта — в §6 с решением владельца.

### 13.3 Для релиза

- Обязательный CI зелёный на точном SHA; тег с кончика main; forward-only исправления.
- SBOM/license/NOTICE/provenance; checksums/attestations; upgrade/rollback с backup.
- Честная фиксация: отсутствие Developer ID signing, непроверенные live-сценарии, limits платформ.
- Никакого `verified-parity` без version-matched fixture и evidence.

## 14. Карта документации

| Документ | Назначение |
|---|---|
| [AGENTS.md](AGENTS.md) | обязательные правила (границы репозитория, Go 1.27, ветки/PR, гейты, код/архитектура, тесты, evidence, security, DoD, протокол агента) |
| [docs/REVERSE-ENGINEERING.md](docs/REVERSE-ENGINEERING.md) | единственный консолидированный RE-документ: наблюдения sbx, статические следы, runtime-пробы, версии/хеши |
| `docs/ADR-0001-http-policy-proxy.md` | HTTP policy proxy (MITM) — **design approved, implementation gated**; live design gate для P1.2a enforcement-фаз; MITM default-off; domains с HTTP rules без MITM = fail-closed `unsupported`; CA key никогда в guest/snapshot/SQLite/log/argv |
| `docs/ADR-0002-vsock-proxy-channel.md` | vsock proxy channel — **accepted (transport)**, shim channel выпущен, broker released (status-текст местами отстаёт); host CID 2/guest CID 3, port 1027 helper |
| `docs/ADR-0003-self-hosted-governance.md` | self-hosted governance — **accepted, preview expanded** (`rheic-server` single-node: TLS-only SQLite, Ed25519 bundles, RBAC, bounded audit export, optional OIDC); org network deny теперь применяется (daemon #84/#85) — ADR-текст «stores but does not apply» отстаёт; открыты multi-tenancy/offline last-known-good/SIEM |
| `docs/ADR-0004-ipv6-datapath.md` | IPv6 datapath — **accepted, phase 1–3 candidate, phase 4 partially validated**; capability default OFF; live owned-VM matrix passed; default NAT66/global IPv6 egress не реализованы |
| `docs/ADR-0005-quic-classification.md` | QUIC classification — **accepted, validated behind capability gate**; QUIC v1/v2 Initial+SNI, Retry/0-RTT/ECH reject; default OFF + port-level deny; literal UDP/443/live ECH не заявлены |
| `docs/ADR-0006-configurable-registries.md` | configurable registries — **proposed** (design gate; Docker Hub only wired); live private pull/push acceptance записан 2026-11-07 — статус-строка отстаёт, сверить при следующем изменении |
| `docs/ADR-0007-rust-components.md` | Rust components evaluation — **proposed**; рекомендация: не извлекать ни один компонент сейчас (Go fast-path QUIC optimization ~3.7µs); phased path только при провале SLO + полных гейтах; libkrun уже Rust — не переписывать shim |
| `docs/ADR-0008-template-snapshots.md` | template snapshots — **ACCEPTED 2026-11-21**; guest/disk-side diff-capture, OCI-конформный вывод, двойная раскладка, squash запрещён, exclusions mounts/`/var/lib/docker`, guest-secrets warning; acceptance — контрактный тест по probe-fixture на macOS и Linux/KVM |
| [docs/AGENTIC-WORKFLOW.md](docs/AGENTIC-WORKFLOW.md) | рабочий протокол и передача контекста coding-агентов |
| [docs/PATHS.md](docs/PATHS.md) | живая карта компонентов: где исполняется/привилегии/платформенные заметки (S0.1) |
| `scripts/evidence/collect.sh`, `collect.ps1` | evidence harness: identity/method/limits + canary-гейт + SHA256SUMS (S0.3) |
| `docs/site/` | публичная документация продукта: MkDocs Material, bilingual (en default + ru, 16 страниц × 2 локали), `site_name: Sandboxes by Rheic`, `dev.sh [serve|check]` (strict build обеих локалей + verify pages); a11y backlog F10/F11 (§5.6) |

Схлопнутые заметки (полные тексты — в git-истории до коммита консолидации): `docs/EXECUTION-PLAN.md`, `docs/HANDOFF-2026-11-02.md`, `docs/PARITY.md`, `docs/PARITY-BATCH-2026-11-01.md`, `docs/REVIEW-2026-11-15.md`, `docs/SECURITY-REVIEW-2026-11-01.md`, `docs/SECURITY-REVIEW-2026-11-07.md`, `docs/SECURITY-REVIEW-2026-11-18.md`, `docs/LOCAL-VERIFICATION-CODEX-HERMES.md`, `docs/P-37-CP-METADATA.md`, `docs/SBX-BEHAVIOR-COMPARISON-2026-11-16.md`, `docs/DISTRIBUTION.md`, `docs/REPRODUCIBLE-BUILDS.md`. Их актуальное содержание перенесено в §5–§11 этого плана; исторические execution-записи прежнего PLAN.md (разделы 13, 17–22, датированные append-блоки) сжаты до реестров решений (§8), evidence-указателей (§11.3) и процессных правил (§4.4).

## 15. История релизов (компактный timeline)

Полные per-release записи — в git-истории прежнего PLAN.md. Текущие теги — §2.1.

| Дата | Теги | Событие |
|---|---|---|
| 2026-10-31 | api .3 → release train 2 (все 8 модулей) | Первый релизный поезд; M0/M1/M2 vertical slices; D1=C profiles, D3 host-derived resources, D7 ports, D6 nested Docker experimental |
| 2026-11-01 | api .9/.11, core .8, gateway .6/.8/.9, runtime .12–.16, sdk .10/.11, daemon .19–.26, cli .19–.32 | Parity batch D2/D2b/D4-storage/D5/P-37; SNI patch v2; security fix: bare-IP `policy deny` создавал dead domain rule; GPT multi-layer fix |
| 2026-11-02 | gateway .10, runtime .17–.19, daemon .27/.29 | Gateway-loss → sandbox stopped; create-failure cleanup; proxy channel phases 1–3; QUOINER/qsbx rename (отменён 11-03) |
| 2026-11-03 | api .14, core .11, gateway .13, runtime .22, sdk .14, cli .34, daemon .32 | Rheic/rsbx brand restored; Windows M7 blockers documented |
| 2026-11-05 | api .15, sdk .15 | OAuth kit metadata; atomic SecretService.Create; P-04 merge train; CDN unbound-request/proxy CIDR-bypass/secret-gate races fixed |
| 2026-11-09/10 | api .24, sdk .22, daemon .50, cli .43 (кандидаты) | MCP vault-only миграция; installer hardening; Linux Lima qualification |
| 2026-11-11 | cli .44, daemon .51, runtime .30 | Owner admin merge; первые релизы через temporary exact-SHA M7 waiver; byte-for-byte reproduction verified |
| 2026-11-15 | api .25/.26, core .12, runtime .31–.33, gateway .19, sdk .23/.24, daemon .52–.57, cli .45–.50 | Clone train; recursive RO; org-policy visibility; review waves закрыли 2+1/3 blockers, 11/32 majors; «мы админ» M7 downgrade; **инциденты artifact-less тегов** (empty changelog) |
| 2026-11-16 | api .27/.28, core .13, gateway .20/.21, guest .6, sdk .25/.26, runtime .34, daemon .58–.61, cli .51–.53 | **allow-all default (#128)**; review-not-required decision; M7 gates removed; daemon-stop identity fix; HTTP conditions в gateway |
| 2026-11-17 | runtime .35/.36 (native bundles), cli .54–.58, daemon .62/.63 | Reproducible rootfs; login/logout parity; removal invented start/get/wait; help Cobra-format; **tag incident cli .56**; HTTP-conditions code-truth correction (gateway-only) |
| 2026-11-18 | daemon .64–.67, cli .59–.61, slogx v0.1.0 | Codex chatgpt.com OAuth broker live PASS; helper discovery/stream revocation; slogx создан+интегрирован; tag-automation 422 gap |
| 2026-11-19 | daemon .68–.74, runtime .37–.41, guest .7/.8, api .29, sdk .27, cli .63/.64 | Security-review remediation (peer-cred listener, NAT re-authorization, secret-source approval, artifact gating); readonly shared skills; clone `:ro`; KVM fd-pin; restart pin recovery; unknown-state auto-start |
| 2026-11-21/22 | api .30–.35, core .14, runtime .42–.49, sdk .28–.32, daemon .75–.80, cli .65–.68 | P0.1 redaction; P1.1 progress; P1.2a HTTP L7; P1.4 account; P1.5 templates; P1.8 skills default; P1.14 naming/display-cells; **инциденты api .34/cli .67** → forward-only .35/.68 (§4.4) |

Сквозные инциденты (правила извлечены в §4.4): повторные empty-changelog tag failures (gateway .18, daemon .52–.55/.59/.69, cli .45–.48/.56); AppleDouble `._*` tar members и absolute-path SHA256SUMS в alpha-архивах (исправлено deterministic builder); stale shared GOMODCACHE; corrupted local api go.mod (Cyrillic `сщву…`, восстановлен, не коммитился); потерянный agent-reported JSON work на clean tree (11-16, переделан как cli #99); утерянный docker-run+egress evidence (восстановлен только prior-run).
