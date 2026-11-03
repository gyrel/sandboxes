# Единый план исполнения: доделать клон Docker Sandboxes

Дата обновления: **2026-11-03** (полный рескан репозиториев, тегов, PR и кода).
Baseline: Docker `sbx v0.50.1` (`ddb0268d…`), macOS 27 ARM64. Продукт — Lickren,
canonical CLI — **`lsbx`**, организация `lickren`, Go namespace `github.com/lickren/*`.

Документ остаётся единым заданием для агента-исполнителя и заменяет прежние
`PARITY-REMAINING-PLAN.md` и `D6-GPT-MULTILAYER-FIX.md`; выполненные этапы повторно
не реализовывать. При расхождении со старыми снапшотами статусов в `PLAN.md`
(§2, §5, §16, шапка) приоритет у проверенных released-фактов и этого плана.
Источники фактов: `PARITY.md`, `docs/REVERSE-ENGINEERING.md`,
`docs/PARITY-BATCH-2026-11-01.md`, `docs/SECURITY-REVIEW-2026-11-01.md`,
`docs/HANDOFF-2026-11-02.md`, `docs/ADR-0001-http-policy-proxy.md`,
`docs/ADR-0002-vsock-proxy-channel.md`.

## 1. Цель и критерий завершения

Цель — совместимое пользовательское поведение local, cloud и governance Docker
Sandboxes без копирования проприетарного кода и брендинга. Недостаточно добавить
команды или help: нужны одинаковые результаты, defaults, ошибки, состояния,
жизненный цикл и security-гарантии на общей fixture с `sbx`.

Продукт считается полным клоном только когда:

1. Все строки P-01…P-39 и ID L/C/GOV/AUD/CLD/API/AG/KIT/X имеют
   `implementation=implemented` и `validation=pass`, либо явно одобренное
   владельцем исключение с security-обоснованием.
2. Local command matrix и сценарии из RE §3–11 проходят side-by-side на macOS;
   Linux и Windows имеют собственные platform evidence.
3. Cloud/governance проверены в отдельном выделенном tenant; local evidence их
   не заменяет.
4. Нет permissive fallback, скрытого `unsupported` в успешном результате или
   секретов в SQLite/log/argv/snapshot/evidence.
5. Пройдены M7: воспроизводимые и подписанные релизы, SBOM/NOTICE, upgrade/
   rollback, полный fault matrix и независимый security review.

Kimi и DeepSeek Harness (`dsh`) — расширения Lickren сверх sbx. Они не заменяют
11 обязательных встроенных агентов baseline: claude, codex, copilot, cursor,
devin, docker-agent, droid, gemini, kiro, opencode, shell.

## 2. Проверенное состояние на 2026-11-03

Всё ниже проверено напрямую (теги, `go.mod` на тегах, слитые PR, код CLI/daemon),
не по устаревшим заметкам.

Инфраструктура и релизы:

- Организация `lickren`, все 8 репозиториев public, namespace
  `github.com/lickren/*` в module paths (проверено на тегах). CLI binary `lsbx`.
- **Открытых PR нет**: релизный поезд 2026-11-03 слит до конца, включая
  device-login API (API #9), P-04 service proxy (runtime #18–#20, #22; daemon
  #27, #29; CLI #34), security-фиксы IPv6 special ranges (daemon #32) и Docker
  volume link validation (daemon #33), Windows host-слой (gateway #12/#14,
  SDK #9/#11, daemon #31, CLI #37), rename в `lsbx` (CLI #38), WHPX transport
  scaffold (runtime #22).
- Последние теги: API `v0.0.13`, core `v0.0.10`, gateway `v0.0.12`, runtime
  `v0.0.21`, SDK `v0.0.13`, daemon `v0.0.30`, CLI `v0.0.33`, guest `v0.0.4`.
- CI каждого модуля: gofmt/vet/race/strict lint/govulncheck/fuzz/SBOM
  (CycloneDX); branch protection активна.

Что уже работает (released + live-evidence, не дублировать):

- Lifecycle `create/ls/get/start/stop/rm/wait/prune/reset`, `run` (reuse/prompt,
  `--new`, `--detach`, `--rm`, sizing), `attach`, `exec` (env/env-file/user/
  workdir/PTY/resize/signals/125/126/127), `cp` (files/dirs/`-L`, sanitize
  contract), workspaces (RW/RO/RO-файл/mountless, persistence).
- Ports: loopback IPv4/IPv6, tcp/udp и 4/6-варианты, ephemeral, publish/
  unpublish, stop/start persistence. Public bind — fail-closed (ждёт решения).
- Policy v2: global+sandbox, домены/wildcards/globs, IPv4 CIDR/port, deny-wins,
  revision reload, `policy init/profile/check` через gateway-consistent RPC,
  workspace `--deny-write` (RO submounts), rich JSON/YAML, IP-literal → /32.
- Egress enforcement: DNS-bound (строгий upstream, TTL, CNAME-цепочки, rebind),
  SNI-bound TLS authorization, DoT/853 и UDP/443 denied, malformed ClientHello
  fail-closed, audit с rule ID. Guest — IPv4-only; IPv6-правила отклоняются
  схемой; ECH отклоняется (live-теста не было).
- Ресурсы: host-derived defaults (CPU=logical, memory=50%, clamp) + overrides.
- **Guest Docker Engine (D6, opt-in)**: `--docker` privileged profile
  (CAP_SYS_ADMIN/NET_ADMIN/NET_RAW), ext4 `/var/lib/docker` volume (10 GiB
  default, label auto-detect, dockerd restart на start, volume delete), overlayfs;
  historical released-tag E2E: `docker info`, `docker run hello-world`,
  stop/start. Broad rootfs cgroup-patch удалён и не возвращается без ADR.
- **Service secrets broker (P-04)**: per-VM vsock channel (ADR-0002), guest
  helper, host broker с keychain credential, `${secret:service}` env и
  `${proxy:service}` placeholder-режим, scopes (host-only/all-sandboxes/named),
  revoke, restart recovery; macOS live acceptance 2026-11-03 (CLI lifecycle).
  Ограничения: один service на sandbox, helper требует `/bin/sh`, production
  DNS/TLS egress не проверялся (test-only dial override).
- Docker account: `login` (device OAuth + one-time-code handoff + браузер,
  `--username/--password-stdin` PAT), `logout` (revoke + scoped cleanup),
  `login --status`. Registry credentials — отдельная surface.
- TUI: read-only dashboard (tcell v3, брендинг), `template ls/inspect`,
  `kit ls/inspect` + `--kit FILE` (локальные kits, host-side git seeds),
  `daemon status/start/stop/restart/log-level`, `settings ls/get/set/
  unset` (малая матрица ключей), `secret set/ls/rm/import`, `agents`,
  `diagnose` (4 секции), `completion`, `version` (client/server).
- Docs: билингвальный MkDocs `docs/site/` (не в git), повторяемая сборка
  gvproxy/shim (same-host byte-identical), preflight pinned-source verifier.

Явные `unsupported`-заглушки (exit ≠ 0 — это правильно, не парити-заглушки):
`volume`, `env`, `mcp`, `move`, `ttl`, `setup`, `skills`; `template save/load/rm`;
`kit` — только `ls/inspect` локальных FILE-kits. Settings валидирует единицы
ключей против ~40 у sbx; `diagnose` — 4 секции против 17 проверок sbx.

Windows: host-слой слит и fail-closed (named-pipe DACL gRPC, state locking,
gateway Windows host, SDK pipe transport, CLI), WHPX/QEMU process owner +
защищённый virtio-serial pipe — scaffold. **Windows ещё не поддерживается**:
нет production `runtime.Backend`, guest-агента/control channel, workspace
transport, disk/image lifecycle, daemon wiring, аутентификации пакетного канала
QEMU; native Windows CI есть только у gateway; физический host acceptance не
проводился.

Linux: UTM Debian ARM64 VM создана, установка гостя не завершена; KVM-адаптер
и platform evidence отсутствуют.

Локальные незакоммиченные изменения (нужно закрыть в этапе 0): brand-polish во
всех 8 модулях на `chore/lickren-brand` (LICENSE/NOTICE/README/settings); в
план-репозитории — обновления `PLAN.md`/`PARITY.md`/docs, удаление `klorq/`,
новые `docs/site/` и legacy-модуль `lickren/`.

M7 не закрыт: independent security review, подписи/notarization/provenance для
текущих артефактов (workflows готовы, пакеты не перепубликованы), clean-room
kernel/rootfs, installer upgrade/rollback, платформенные suite, финальный
side-by-side parity suite.

## 3. Обязательный протокол исполнителя

Для каждого этапа выполнять один вертикальный slice, не весь документ сразу.

1. Прочитать `AGENTS.md`, этот план и релевантный RE-раздел; проверить
   `git status` во всех затрагиваемых модулях. Не переключать ветку с чужими
   незакоммиченными изменениями; использовать отдельный worktree.
2. Записать ID задачи `P-xx/Dx/Mx`, owner-модули, security contract и failing
   reproduction. Если baseline неизвестен — сначала research, не угадывать.
3. Изменения контракта делать в порядке API → core/gateway/runtime → SDK →
   daemon → CLI. Не добавлять `replace`, `@latest`, циклы зависимостей.
4. Сначала focused test, затем реализацию; deny-тест обязан иметь positive
   control. Parser получает fuzz-target и regression seeds.
5. Live VM только после явного разрешения пользователя. Использовать uniquely
   named owned resources, isolated state/workspace, synthetic credentials;
   `my-sandbox` и чужие процессы/файлы не трогать.
6. Сохранить raw output, selected-test count, версии/SHA-256 бинарей и cleanup
   в отдельном evidence-каталоге. Обновить `PARITY.md` и `PLAN.md` фактическим
   статусом. Не закрывать пункт по unit-тестам, если требуется live.

Общие проверки для каждого изменённого Go-модуля:

```sh
gofmt -l .                       # вывод пуст
GOWORK=off go mod tidy -diff
GOWORK=off go vet ./...
golangci-lint config verify
GOWORK=off golangci-lint run ./...
GOWORK=off govulncheck ./...
GOWORK=off go test -race -count=1 ./...
GOWORK=off go test -run=^$ -fuzz=Fuzz -fuzztime=30s ./... # если есть targets
```

Для API также `buf lint`, `buf generate`, source-hash refresh и generated drift
check. Для релизного E2E использовать только tagged зависимости с `GOWORK=off`.

## 4. Остаток работ и порядок

| Этап | Содержание | Закрывает | Статус | Блокер |
|---|---|---|---|---|
| 0 | Brand-polish, теги, актуализация ledger/документов | процесс | локальные правки не закоммичены | нет |
| 1 | Network policy: MITM HTTP, IPv6, ECH/DoH, global FS rules, policy-команды | P-02/P-03/P-21 | partial | ADR-0001 implementation gate |
| 2 | Секреты/OAuth: провайдер-адаптеры, `--ref/--command`, scopes/audit, fault matrix | P-04/P-38 | broker выпущен; остаток открыт | синтетические аккаунты, review |
| 3 | Registry pull/push в guest через broker | P-04/P-06 | primitives готовы, интеграции нет | этап 2 |
| 4 | Агенты (9 preview→available), models, skills, SSH | P-05/P-39 | 3 available, 9 preview | этап 2 (auth), лицензии |
| 5 | Kits/templates/env/volumes/clone | P-13/P-39 | частично (kit ls, template ls/inspect) | signatures/security |
| 6 | MCP gateway | P-39 | absent | этапы 1–2 |
| 7 | Полный local CLI, TUI, diagnostics | P-14/P-22/P-39 | partial (7 заглушек, малые settings) | API предыдущих этапов |
| 8 | Runtime depth: 27+ слоёв, fault matrix, durable journal | P-06/M7 | threshold=128 workaround | новый GPT/merge design |
| 9 | Cloud control plane + TS SDK | P-39/M8 | absent | tenant/budget |
| 10 | Governance/audit | M9 | absent | org policy contract |
| 11 | Платформы (Linux KVM, Windows WHP), installer, M7 | release | Windows host-слой слит; остальное открыто | independent review, железо |

После каждого этапа повторять side-by-side smoke и не переходить к cosmetic UX,
пока предыдущий security-зависимый путь не закрыт.

## Этап 0. Housekeeping: завершить brand-проход и привести документы к фактам

Оценка: 1–2 дня. Это разблокирует честный подсчёт parity и чистые ветки.

1. Во всех 8 модулях: закоммитить локальный brand-polish (LICENSE/NOTICE/
   README/settings на `chore/lickren-brand`), прогнать `make test check lint
   vuln` + `GOWORK=off go mod tidy -diff`, PR → merge → patch-теги в порядке
   зависимостей (API → core/gateway/runtime/guest → SDK → daemon → CLI).
2. План-репозиторий: закоммитить накопленные обновления `PLAN.md`, `PARITY.md`,
   `docs/*`, удаление `klorq/`; добавить `docs/site/` в git; решить судьбу
   legacy-модуля `lickren/` (удалить только после проверки отсутствия ссылок).
3. Актуализировать `PARITY.md` под факты 2026-11-03: P-04 broker выпущен
   (строки «released daemon remains fail-closed» устарели), rename в `lsbx`,
   обновить статусы P-01…P-39.
4. Исправить устаревшие снапшоты: шапка `PLAN.md` (строки 5–7 — теги `lickren`
   опубликованы, PR слиты), строка «Docker Engine blocked» в §2 (opt-in профиль
   выпущен; broad rootfs patch удалён — это разные вещи), статус ADR-0002
   (transport + broker выпущены; review открыт).

Acceptance: все модули на свежих тегах, рабочие деревья чистые, `PARITY.md`
согласован с released-фактами, `docs/site` в git и `./docs/site/dev.sh check`
проходит.

## Этап 1. Network policy: полный enforcement (P-02/P-03/P-21)

Статус: SNI/DNS/TTL/rebind/DoT/QUIC и audit rule IDs выпущены и проверены live;
`policy check` gateway-consistent. Осталось: HTTP method/path/query/Host, IPv6,
ECH live-control, DoH-детекция, global filesystem rules, policy-подкоманды.

### 1.1 Пробелы

- HTTP Host/method/path/query не enforced: plaintext HTTP на domain-правиле
  отклоняется (`tls-hello-invalid`), HTTPS в туннеле непрозрачен. Требуется MITM
  по ADR-0001 (статус: design approved, implementation gated).
- Guest IPv4-only; IPv6 CIDR-правила отклоняются схемой.
- ECH отклоняется, но live negative control не проводился; DoH блокируется
  flow-deny (UDP/443), а не детекцией протокола.
- Global filesystem rules отсутствуют (есть только per-workspace `--deny-write`);
  `deny-read` не имеет guest enforcement.
- Нет `policy approval/log/refresh/reset/inspect` и фильтров
  `--source/--type/--decision`.

### 1.2 Шаги (по фазам ADR-0001, каждая — отдельный PR + evidence)

1. **Policy model** (additive): `HTTPMatch{Host, Methods, PathPrefixes, Query}`
   в API → core/gateway → SDK → daemon → CLI; единый compiled snapshot для
   enforcement и `policy check`.
2. **Plaintext HTTP proxy**: per-sandbox, loopback-in-guest или vsock (ADR-0002),
   решение по нормализованным host/method/path/query, deny-wins, fail-closed.
3. **TLS termination (MITM)**: per-daemon CA (host keychain/файл 0600,
   owner-check), короткоживущие leaf ≤24h SAN=host, upstream TLS с системным
   trust store и hostname verification, redirect возвращается клиенту как есть,
   guest `Authorization` удаляется для brokered-доменов, hop-by-hop удаляются,
   WebSocket/Upgrade только по явным правилам, HTTP/2 по ALPN, QUIC/UDP-443
   deny при включённом MITM. Trust injection adapters: ca-certificates,
   `SSL_CERT_FILE/_DIR`, `NODE_EXTRA_CA_CERTS`, `REQUESTS_CA_BUNDLE`,
   `CURL_CA_BUNDLE`, `keytool`; образы без канала — `unsupported`. MITM
   по умолчанию **выключен**; домены с HTTP-правилами без MITM —
   fail-closed `unsupported`.
4. **IPv6 datapath**: отдельный ADR (guest IPv6 + правила + матрица
   v4/v6/dual-stack) либо явный capability `IPv6=false` в ответе API.
5. **ECH/DoH**: live negative controls; DoH — детекция или документированный
   flow-deny.
6. **Global FS rules + deny-read guest enforcement**; вынести mount-plan
   compiler в core (`CompileMounts`).
7. **Policy-команды**: `approval/log/refresh/reset/inspect`, фильтры.

### 1.3 Acceptance

- Unit/table: precedence, wildcard boundaries, CNAME, TTL=0, path normalization,
  encoded query, duplicate/conflicting rules; fuzz на DNS-имена/paths/mount plans.
- Controlled live: allow/deny по method/path; direct allowed IP + wrong SNI/Host
  denied; rebinding denied; DoH/DoT/UDP443 enforced либо явно blocked; global FS
  rules реально действуют в guest.
- CA private key не в guest/snapshot/SQLite/log/argv; guest cert-pinning
  получает ошибку, не подмену.
- Positive control для каждого deny; gateway restart/reload revision ACK; audit
  с decision/rule ID, без query/body/tokens.
- `policy ls/check` side-by-side JSON fixture совпадает по полям sbx.

## Этап 2. Секреты, OAuth и authenticated proxy — остаток (P-04/P-38)

Статус: транспорт (ADR-0002), broker, helper, daemon lifecycle и CLI env
контракт **выпущены** (daemon v0.0.30, runtime v0.0.19+, CLI v0.0.33); macOS
live acceptance пройдено; security-фиксы #32/#33 слиты. Остаток:

1. **OAuth service secrets**: `secret set <service> --oauth` для baseline
   сервисов sbx (anthropic, copilot, cursor, devin, droid, github, google,
   groq, mistral, nebius, openai, openrouter, xai): PKCE loopback и/или device
   grant по документации провайдера, refresh/revoke, issuer/endpoint binding.
   Сначала synthetic provider, реальный аккаунт — только выделенный тестовый.
2. **`--ref` (1Password/AWS) и `--command`**: только с явным approval —
   allowlisted env/cwd, timeout, bounded stdout, process-group cleanup, значение
   не попадает в log.
3. **Scopes и audit**: per-service method/path/query scopes (сейчас фиксированный
   upstream host); request-level audit (request ID, host, method,
   нормализованный path без query, decision, rule ID). Response total size cap —
   свежее тестовое evidence (лимит в коде есть, теста нет).
4. **Генеризация**: несколько services на sandbox (сейчас один); helper без
   зависимости от `/bin/sh`.
5. **Fault matrix**: kill daemon/broker/helper во время streaming/refresh;
   OS/power crash cleanup; production DNS/TLS egress (acceptance шёл через
   test-only dial override); cross-VM deny в production-конфигурации.
6. **OAuth account-flow интеграция**: refresh wiring, crash-safe rotation
   (процесс-краш во время ротации refresh-token).
7. **Independent security review** брокера (M7 gate) — после пунктов 1–6.

Acceptance: synthetic provider на каждый адаптер; две owned VM (A —
authenticated response, B — placeholder/deny); секрет отсутствует в guest
env/rootfs/snapshot/log/SQLite; wrong host/SNI/redirect/cross-scope/revoked/
expired fail-closed; restart не дублирует запросы; audit без секретов; review
записан и учтён.

## Этап 3. Registry pull/push внутри guest Docker

Статус: primitives готовы и покрыты тестами (parser Bearer challenge, token
exchange с pinned realm/IP, pull-only handler 32 MiB buffered, push-scope
parser, restricted transport), per-VM broker выпущен; **интеграции нет**.
Не монтировать `~/.docker/config.json`, не передавать PAT/tokens в guest env/argv.

```go
type RegistryProxy struct {
    vault   CredentialResolver
    tokens  TokenExchanger
    policy  Enforcer
    limits  StreamLimits
}
// ServeHTTP принимает только /v2/ API, выводит pull/push scope из validated
// method+URL, игнорирует guest Authorization и использует host-scoped grant.
```

Шаги:

1. `RegistryProxy` на базе per-VM broker/vsock: `/v2/`-only, scope из
   validated method+URL, host-only/all-sandboxes/named grants.
2. Streaming: заменить buffered 32 MiB на bounded streaming с backpressure/
   deadlines/digest integrity, range/resume, concurrency limits; upload sessions
   (OCI Distribution 1.1.1: `Location`, query, потенциально отдельный host);
   каждый redirect и новый host — отдельный policy/auth decision, Authorization
   не пересылать на другой origin.
3. Guest Docker config: направить guest `dockerd` на broker endpoint; Docker
   Hub account grant (PAT из `lsbx login`) для host template/kit pulls.
4. large/chunked/interrupted/concurrent transfers; logout/revoke/restart.

Acceptance: controlled Registry v2 + auth/token fixtures; public/private pull и
push в двух owned VM; cross-VM/wrong realm/service/scope/write-deny; реальные
`docker pull/push/run/build` в guest без секретов в inspect/log; семантика
добавления global grant после create сверена с версионированным sbx baseline.

## Этап 4. Агенты, модели, skills, SSH (P-05/P-39)

Статус: available — shell, kimi (extension), codex; preview — claude, copilot,
devin, docker-agent, droid, gemini, kiro, opencode (+ dsh extension);
unsupported — cline, cursor. Agent auth отсутствует (нужен этап 2). Порядок:
после этапа 2.

### 4.1 Довести обязательных агентов до available

Для каждого — версионированный adapter:

```go
type Adapter interface {
    Image(context.Context) (ImageRef, error) // digest pinned
    StartSpec(context.Context, RunOptions) (StartSpec, error)
    AuthPlan(context.Context) (AuthPlan, error)
    ValidateArgs([]string) error
}
```

1. Registry-метаданные: entrypoint, UID/workdir, required Docker profile,
   proxy/env contract, default policy, supported models, UI port,
   license/NOTICE, image SBOM.
2. Перевод 9 preview→available (claude, copilot, devin, docker-agent, droid,
   gemini, kiro, opencode + cursor): pinned digest, noninteractive prompt
   fixture, auth через этап 2, args после `--`, stop/start, cleanup, E2E на
   owned VM. Cursor — найти официальный image/recipe, не оставлять заглушку.
   Образы `docker/sandbox-templates:*` — проверить лицензии/права
   распространения и pin по digest.
3. `kimi`/`dsh` — поддерживать как Lickren extensions (dsh UI loopback-only);
   absence декларированной лицензии у third-party компонентов — release/legal
   risk, не присваивать чужую лицензию.

### 4.2 Models, skills, SSH

- Models: provider/model config без записи секретов в settings, custom endpoint
  allowlist, local/hosted providers; GPU — явный `unsupported` до Linux NVIDIA
  runner.
- Skills: modes off/readonly/readwrite/import/list/rm/update, project-vs-user
  source, pinned content, approval; host user config не импортировать молча.
- SSH: терминация на daemon (guest sshd не обязателен), host keys, managed
  `ProxyCommand`, forwarding по exact allowlist, cleanup; agent forwarding
  default как у sbx — отдельный security approval; editor integrations только
  через стабильный SDK.

Acceptance: агент становится `available` только после pinned-image E2E (version,
prompt fixture, auth, args, stop/start, cleanup); negative: unknown agent,
unpinned/unsigned image, auth missing; лицензии/NOTICE/SBOM на каждый образ.

## Этап 5. Kits, templates, environments, volumes, clone (P-13/P-39)

Статус: `kit ls/inspect` + `--kit FILE` (локальные kits, host-side git seed —
частично); `template` ls/inspect (save/load/rm — заглушки); `env`/`volume`/
`--clone` — отсутствуют.

### 5.1 Kits и templates

- Kits v1/v2/v3, workload/mixin/set composition, OCI descriptor annotations,
  capabilities/min-version, source allowlist, signature/provenance, persistent
  kit volumes; build/install в guest с declared permissions; host commands —
  только approval; unsigned/unknown source fail-closed по settings.

```go
type KitResolver interface {
    Resolve(ctx context.Context, ref string, policy SourcePolicy) (ResolvedKit, error)
}
func ComposeKit(base ResolvedKit, layers []KitLayer) (CreateSpec, error)
```

- `template save/rm/export/load`: snapshot container FS без mounts и
  `/var/lib/docker`, предупреждение о guest-resident secrets, recreate agent
  config по contract, non-TTY/force semantics — controlled test, не копировать
  hang.

### 5.2 `sbxenv.yaml`, volumes, clone

- `sbxenv.yaml` schemaVersion 1: deterministic plan, merge precedence,
  stale-plan hash, `plan/apply/update/exec/rm`; lifecycle/credential host
  commands — approval и audit; секреты в plan запрещены.
- Volumes: `create/ls/inspect/rm`, persistent kit volumes, ownership/GC,
  attach semantics; не путать ephemeral Docker volume с persistent kit volume.
- `run --clone`: RO source, private guest clone, git daemon,
  `sandbox-<name>` remote, worktree `.git`-file, host config/hooks safety;
  dirty/untracked behavior проверить по baseline.

Acceptance: OCI kit fixture signed/unsigned/tampered; composition и cache;
template exclude matrix; stale env plan denied; volumes survive ожидаемый rm;
clone remote/refs/update и no host hook; fault/cleanup на каждом checkpoint.

## Этап 6. MCP gateway (P-39)

Статус: absent. Remote HTTP, local stdio и OCI, static/dynamic registration,
initialize, tools/resources/prompts list/call, OAuth/DCR/custom headers,
unload. Local stdio работает на host с privileges — только явный approval,
isolated cwd/env, process group, timeout и cleanup.

```go
type Server interface {
    Initialize(ctx context.Context, sandboxID string) (Capabilities, error)
    Call(ctx context.Context, sandboxID string, call ToolCall) (ToolResult, error)
    Close(ctx context.Context) error
}
```

Policy отдельно для registration/server/tool/resource/prompt; секреты через
`mcp:<server>:<placeholder>` broker. Запретить SSRF на private/link-local/
metadata по effective org/local policy; проверять redirect/DNS/IPv6. Guest не
выбирает host command или credential ref.

Acceptance: fake stdio и HTTP servers, positive call + denied tool + positive
control, OAuth refresh, revoke/unload активного вызова, crash cleanup, no token
leak, CLI `mcp` surface и audit.

## Этап 7. Полный local CLI, TUI и diagnostics (P-14/P-22/P-39)

Статус: 7 семейств — явные заглушки (`volume`, `env`, `mcp`, `move`, `ttl`,
`setup`, `skills`); `template save/load/rm` — заглушки; `kit` — только `ls`;
settings — единицы ключей против ~40 у sbx; `diagnose` — 4 секции против 17
проверок; TUI — read-only list/detail (sbx TUI начинается с create-flow);
UUID IDs — решение открыто.

Шаги:

1. Сгенерировать command matrix из `sbx --help` и fixtures; каждая команда —
   implemented/unsupported/researched; успешный exit для заглушки запрещён.
2. Функциональные: `env` (sbxenv), `volume`, `mcp`, `setup`, `skills`,
   `template save/rm/export/load`, доведение `kit` до полной поверхности
   `sbx kit` v0.50.1 (сейчас только локальные FILE-kits), `move`/`ttl` в их
   local/cloud semantics (cloud-команды fail-closed до tenant).
3. Settings: полная матрица (~40 ключей: proxy/no_proxy, kit sources/
   signatures, MCP, SSH, images, logs, diagnostics, model providers, …),
   strict unknown-key, effective values/source, безопасный reload/restart.
4. `policy approval/log/refresh/reset/inspect` + фильтры `--source/--type/
   --decision`; полный `diagnose` (installation/platform/storage/connection/
   policy, 17 checks), events/logs/stats, exit codes и machine formats.
5. TUI: интерактивный parity — create-flow landing как у sbx, attach/actions,
   resize/keys/disconnect-reconnect/backpressure, accessibility,
   macOS/Linux/Windows VT matrix; тонкий view над SDK, без daemon imports.
6. Решение владельца по UUID sandbox IDs vs `sb_<hex>` (P-14) — до заявления
   JSON parity.

Acceptance: command matrix пройдена side-by-side; ни одной заглушки с exit 0;
TUI-тесты на fake SDK; терминал restore при сигнале/ошибке.

## Этап 8. Runtime depth, слои и fault matrix (P-06/M7)

Статус: threshold=128 — проверенный workaround (9/19 слоёв boot); 27+ не
решено (raw virtio letters исчерпываются, GPT path не исправлен); create
cleanup после сбоя есть; durable crash-safe journal и stale-socket
ownership-safe recovery отсутствуют; gateway-loss → sandbox `stopped` с
последующим `start` (осознанный fail-closed; network-restore семантику
задокументировать и протестировать).

Шаги:

1. 27+ слоёв: исправить GPT VMDK layout/libkrun interaction либо
   deterministic EROFS merge/flatten в snapshotter. Воспроизвести 27/128/129,
   minimal GPT fixture, сравнить partition alignment/extent parser nerdbox и
   libkrun. Для merge: whiteouts, opaque dirs, hardlinks, xattrs, digest/
   provenance, cache atomicity. Не поднимать threshold как «решение».
2. Durable crash-safe create/journal на каждом checkpoint (сейчас runtime
   create предшествует persisted operation — abrupt loss между ними не
   восстановлен автоматически).
3. Stale socket/PID: ownership-safe recovery (не удалять unowned файлы).
4. Fault matrix: kill daemon/shim/guest, disk full, power-loss checkpoints,
   concurrent create/stop/rm, interrupted template/migration, resource limits,
   cleanup orphans.

Acceptance: произвольные поддерживаемые OCI images без ручного flatten;
stop/start/rm; fault injection на каждом durable checkpoint; `unknown` только
когда восстановление действительно невозможно; никакого удаления unowned files.

## Этап 9. Cloud control plane и SDK (M8)

Отдельный модуль/репозиторий по ADR, не ветки в local daemon. До tenant/budget
все cloud-команды fail-closed; local fake не закрывает cloud parity.

Реализовать: OpenAPI source of truth, async 202 operations, idempotency/ETag,
pagination/limits, control-vs-sandbox bearer split, TTL/onTimeout/autoResume,
volumes/snapshots/fork/move, public HTTPS ports, SSH certs, files/exec streams
и reconnect. Cloud TypeScript SDK — при реальном потребителе; второй
официальный SDK требует общего conformance suite (`sandboxes-conformance`).

Acceptance в budgeted tenant: auth/RBAC, cross-tenant deny + positive control,
quota/billing limits, lifecycle/faults, streams/files, ports/SSH, snapshot/
fork/move и cleanup. Не воспроизводить documented Docker exec filesystem
defect как feature; добавить canary contract.

## Этап 10. Governance и audit (M9)

Org distribution, sign-in enforcement, Cedar/effective policy, local deny
сужает org allow и никогда не расширяет. Approval flow связывает
user/org/sandbox/rule/action/expiry; local settings не ослабляют managed deny.

Audit versioned JSONL: timestamp, actor, org, sandbox, operation/request ID,
resource/action/rule/decision/result. Без секретов, query/body и чужих имён.
Search/export/SIEM с redaction, retention, backpressure.

Acceptance: org allow + local deny, org deny + local allow, approval expiry,
offline/fail-closed, sign-in required, schema compatibility, tamper/error
handling; независимый policy review.

## Этап 11. Платформы, packaging и M7

1. **Linux KVM**: завершить установку подготовленной UTM Debian ARM64 VM или
   взять Linux runner; runtime-адаптер и capability matrix (libkrun/KVM),
   netns, keychain (Secret Service), paths, process cleanup — platform
   evidence на Linux; не переносить macOS evidence.
2. **Windows WHP**: production `runtime.Backend` на WHPX/QEMU (scaffold слит),
   guest-агент RPC по защищённому virtio-serial pipe, workspace transport,
   disk/image lifecycle, аутентификация пакетного канала QEMU (сейчас
   unauthenticated TCP — bearer защищает только services API), daemon wiring,
   native Windows CI для daemon/SDK/CLI (у gateway есть), физический host
   acceptance (решение владельца: реализация сейчас, тесты позже на железе;
   Apple Silicon VMs не заменяют WHP evidence).
3. **Installer**: bundle раскладывает patched shim раньше stock на PATH
   собственного containerd; не менять существующую установку пользователя;
   upgrade/rollback/migrations с backup и interrupted-upgrade tests.
4. **Clean-room rebuild** kernel/rootfs/shim/gvproxy из pinned recipes: два
   build digest совпадают, build image digest pin (same-host
   byte-reproducibility для gvproxy/shim уже есть).
5. **SBOM/NOTICE** для Go modules и каждого agent image; license/vuln scan;
   неизвестные лицензии разрешать документированно.
6. **Signing/provenance**: signed tags/artifacts, macOS codesign/notarization,
   Windows signing; rebuild+republish текущих GHCR пакетов с attestations
   (workflows готовы, существующие теги не аттестованы).
7. **Финальный side-by-side parity suite** против `sbx v0.50.1` (macOS;
   Linux/Windows отдельно) + evidence manifest.
8. **Independent security review**: этап 2 broker, D6 privileged profile,
   gateway/MITM, MCP, cloud, governance.

Релиз блокируется любым red test, отсутствующим selected-test count, незакрытым
cleanup, секретами в artifacts или непроверенным security deny.

## 5. Открытые решения владельца (блокирующие)

| ID | Вопрос | Что блокирует |
|---|---|---|
| V-1 | UUID sandbox IDs vs стабильный `sb_<hex>` (P-14) | полная JSON/table parity |
| V-2 | Public port bindings: оставить запрет / explicit allowlist (D7b) | host-IP publish |
| V-3 | SSH agent forwarding default как у sbx | SSH в этапе 4 |
| V-4 | MITM HTTP policy: подтвердить default-off + opt-in (ADR-0001) | фаза 2–3 этапа 1 |
| V-5 | Cloud test tenant + budget | этап 9 |
| V-6 | Физический Windows host для WHP acceptance | этап 11 |
| V-7 | Права/лицензии на digest-pinned `docker/sandbox-templates:*` | этап 4 |
| V-8 | Linux runner и (опционально) NVIDIA GPU runner | этапы 11, 4 (models) |
| V-9 | Synthetic тестовые аккаунты провайдеров для OAuth-адаптеров | этап 2 |
| V-10 | Статус kimi/dsh/cline как Lickren extensions сверх baseline | этап 4 |

## 6. Сквозной набор тестов перед заявлением parity

```sh
# В каждом модуле — released tags и независимый CI
GOWORK=off go test -race -count=1 ./...
GOWORK=off go vet ./...
GOWORK=off golangci-lint run ./...
GOWORK=off govulncheck ./...

# Side-by-side: одинаковые owned fixture, нормализация только ID/port/time
lsbx run -d --name parity-<uniq> --policy-profile sbx-compat shell .
lsbx exec parity-<uniq> -- docker info
lsbx exec parity-<uniq> -- docker run --rm hello-world
lsbx ports add parity-<uniq> 127.0.0.1:0:8080/tcp4
lsbx policy ls --json
lsbx stop parity-<uniq>
lsbx rm parity-<uniq>
```

Дополнительно прогнать матрицу: agents/auth, registry private pull/push, proxy
secret non-exposure, network bypass (direct-IP/SNI/DoH/DoT/QUIC/IPv6),
kits/templates/env, MCP/SSH, все CLI help/errors/JSON, daemon/gateway faults,
upgrade/rollback. Каждый сценарий завершается проверкой отсутствия owned
sandbox/process/socket/volume; чужие ресурсы не используются.

## 7. Правила отчётности исполнителя

После одного вертикального slice сообщить: ID, изменённые модули/PR, точное
поведение до/после, команды и selected-test counts, evidence hashes, live или
blocked, cleanup, оставшиеся ограничения. Запрещено писать «parity достигнут»
по help, compile или unit tests. Следующий этап начинать только после обновления
`PARITY.md` и указания фактического released-tag либо unreleased статуса.
