# Единый план исполнения: полный функциональный клон Docker Sandboxes

Дата: 2026-11-01. Baseline: Docker `sbx v0.50.1` (`ddb0268d…`), macOS 27 ARM64.
Команда Klorq — `qsbx`. Документ заменяет прежние `PARITY-REMAINING-PLAN.md` и
`D6-GPT-MULTILAYER-FIX.md`; выполненные в них этапы повторно не реализовывать.

Это задание для агента-исполнителя, а не заявление о готовности. Источники фактов:
`PARITY.md`, `docs/REVERSE-ENGINEERING.md`, `docs/PARITY-BATCH-2026-11-01.md`,
`docs/SECURITY-REVIEW-2026-11-01.md`. При расхождении с более старыми разделами
`PLAN.md` приоритет у свежих released-фактов и этого плана.

## 1. Цель и критерий завершения

Цель — совместимое пользовательское поведение local, cloud и governance Docker
Sandboxes без копирования проприетарного кода и брендинга. Недостаточно добавить
команды или help: нужны одинаковые результаты, defaults, ошибки, состояния,
жизненный цикл и security-гарантии на общей fixture с `sbx`.

Продукт считается полным клоном только когда:

1. Все строки P-01…P-39 имеют `implementation=implemented` и `validation=pass`,
   либо явно одобренное владельцем исключение с security-обоснованием.
2. Local command matrix и сценарии из RE §3–11 проходят side-by-side на macOS;
   Linux и Windows имеют собственные platform evidence.
3. Cloud/governance проверены в отдельном выделенном tenant; local evidence их
   не заменяет.
4. Нет permissive fallback, скрытого `unsupported` в успешном результате или
   секретов в SQLite/log/argv/snapshot/evidence.
5. Пройдены M7: воспроизводимые и подписанные релизы, SBOM/NOTICE, upgrade/
   rollback, полный fault matrix и независимый security review.

Kimi и DeepSeek Harness (`dsh`) — расширения Klorq сверх sbx. Они не заменяют
11 обязательных встроенных агентов baseline.

## 2. Что уже сделано — не дублировать

Released baseline последнего batch: API v0.0.9, core v0.0.8, gateway v0.0.6,
runtime v0.0.13, SDK v0.0.10, daemon v0.0.23, CLI v0.0.30.

- Lifecycle, exec/PTY basics, cp, workspaces и RO-файл, run reuse, env persistence.
- Loopback TCP/UDP ports, IPv4/IPv6 host-side schema, publish/unpublish.
- Host-derived resources, nested Docker Engine с ext4/overlayfs, без host socket.
- Профили network policy, global/sandbox domain rules, DNS-bound egress, rich
  policy output, workspace `--deny-write`, settings.
- Host-keychain service/registry secrets, import/list/rm и exec-time
  `${secret:service}`. Это не завершённый proxy broker.
- `kimi`/`codex` available; остальные официальные agent images — preview;
  `dsh` UI на loopback; local kits и host-side git seed.
- `attach`, `settings`, `kit`, `daemon status`, `template ls/inspect`, `reset`.
- Nerdbox threshold patch 8→128: 9/13/19 слоёв прошли. Для 27+ слоёв решения
  нет: raw virtio letters исчерпываются; GPT path всё ещё не исправлен.
- Unit/race/vet/lint/govulncheck, SBOM и внутренний review выполнены. Внутренний
  review не является независимым security sign-off.

## 3. Обязательный протокол исполнителя

Для каждого этапа выполнять один вертикальный slice, не весь документ сразу.

1. Прочитать `AGENTS.md`, этот план и релевантный RE-раздел; проверить
   `git status` во всех затрагиваемых модулях. Не переключать ветку с чужими
   незакоммиченными изменениями; использовать отдельный worktree.
2. Записать ID задачи `P-xx/Dx/Mx`, owner-модули, security contract и failing
   reproduction. Если baseline неизвестен — сначала research, не угадывать.
3. Изменения контракта делать в порядке API → core/gateway/runtime → SDK →
   daemon → CLI. Не добавлять `replace`, `@latest`, циклы зависимостей.
4. Сначала focused test, затем реализацию; deny-test обязан иметь positive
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

| Этап | Содержание | Закрывает | Блокер |
|---|---|---|---|
| 1 | Network policy и bypass matrix | P-02/P-03/P-21 | security design |
| 2 | Service/registry proxy, OAuth, agent auth | P-04/P-38 | host identity + transport |
| 3 | Registry pull/push в guest | P-04/P-06 | этапы 1–2 |
| 4 | Агенты, models, skills, SSH/integrations | P-05/P-39 | этап 2 |
| 5 | Kits/templates/env/volumes/clone | P-13/P-39 | signatures/security |
| 6 | MCP | P-39 | этапы 1–2 |
| 7 | Полный local CLI, TUI, diagnostics | P-14/P-22/P-39 | API предыдущих этапов |
| 8 | Runtime depth, 27+ layers, faults | P-06/M7 | новый GPT/merge design |
| 9 | Cloud SDK/control plane | P-39/M8 | tenant/budget |
| 10 | Governance/audit | M9 | org policy contract |
| 11 | Platforms, installer, M7 | release | independent review |

После каждого этапа повторять side-by-side smoke и не переходить к cosmetic UX,
пока предыдущий security-зависимый путь не закрыт.

---

## Этап 1. Network policy: полный enforcement

Статус 2026-11-02: SNI/DNS/TTL/rebind/DoT/QUIC и audit rule IDs выпущены и
проверены live; CNAME-цепочка и malformed-ClientHello — live. HTTP
method/path/Host требуют MITM-прокси: решение владельца — проектировать
отдельно (ADR-0001), в текущем релизе fail-closed/unsupported. IPv6 в guest
отсутствует, отклоняется на уровне схемы. «Закрытие» этапа = реализация
фаз ADR-0001; без неё parity-пункт P-03/P-21 остаётся частичным.

### 1.1 Пробелы

Сейчас domain allow разрешает возвращённый IP, но direct-IP соединение с другим
TLS SNI/HTTP Host не привязано к имени. Нет HTTP method/path/query, IPv6 CIDR,
полной DNS TTL/CNAME/rebinding матрицы, DoH/DoT/QUIC решения и global filesystem
rules. Gateway check и CLI simulation не должны расходиться.

### 1.2 Модель и функции

Расширить существующий additive API, не создавать параллельную Policy v3 без
миграции. Пример целевого доменного типа:

```go
type HTTPMatch struct {
    Host         string   // exact/wildcard по существующей грамматике
    Methods      []string // пусто = любой, нормализовать upper-case
    PathPrefixes []string
    Query        map[string][]string
}

type Decision struct {
    Allowed bool
    RuleID  string
    Reason  string // stable machine code, без URL query/secrets
}

type Enforcer interface {
    CheckConnect(ctx context.Context, flow Flow) (Decision, error)
    CheckHTTP(ctx context.Context, req HTTPRequest) (Decision, error)
    Reload(ctx context.Context, revision uint64, rules []Rule) error
}
```

Реализовать отдельные чистые функции `CompileRules`, `MatchDNS`, `MatchFlow`,
`MatchHTTP`; единый compiled snapshot используют gateway и gateway-backed
`policy check`. Все A/AAAA, CNAME chain и TTL учитываются; кеш bounded. Deny wins
across scopes, org deny сильнее local allow. На ошибке resolver/compiler —
deny, не direct fallback.

Для TLS применять явно выбранную архитектуру: SNI-aware CONNECT/TLS proxy с
проверкой hostname либо fail-closed unsupported. Нельзя утверждать Host policy
на основе одного IP. HTTP path/query требует контролируемого HTTP proxy; HTTPS
расшифровка — отдельный security approval и trust design.

Filesystem: вынести mount-plan compiler в core:

```go
func CompileMounts(workspace string, rules []FSRule) ([]Mount, error)
// deny-write => RO submount; deny-read требует реального guest enforcement,
// а не только результата CLI check. Parent/symlink traversal fail-closed.
```

### 1.3 Тесты и acceptance

- Unit/table: precedence, wildcard boundaries, CNAME, TTL=0, IPv4/IPv6, port
  ranges, path normalization, encoded query, duplicate/conflicting rules.
- Fuzz: DNS names, HTTP target/path/query, filesystem mount plans.
- Controlled live: allow/deny HTTP methods и paths; direct allowed IP + wrong
  SNI/Host denied; DNS rebinding denied; DoH/DoT/UDP443 либо enforced, либо
  явно blocked/unsupported; global FS rules реально действуют в guest.
- Positive control для каждого deny; gateway restart/reload revision ACK;
  audit содержит decision/rule ID, но не query/tokens.
- `policy ls/check` side-by-side JSON fixture совпадает по sbx-полям.

## Этап 2. Секреты, OAuth и authenticated proxy

Статус 2026-11-02: транспорт per-VM vsock выбран (ADR-0002); shim channel
выпущен в runtime v0.0.18 и обновлён до v0.0.19. На feature branches
реализованы broker, guest helper, daemon Create/Start lifecycle и CLI env
contract; PR runtime #20, daemon #29 и CLI #34 имеют зелёный CI и SBOM
artifacts. Эти ветки ещё не прошли обязательный review, live owned-VM
acceptance и independent security review, поэтому released daemon v0.0.29
по-прежнему fail-closed и P-04 остаётся `implementation=partial`,
`validation=blocked`.

### 2.1 Пробелы

Прямой `${secret:service}` по контракту передаёт credential guest process;
proxy mode отделяет credential от guest. В feature implementation остаются
один service на sandbox, shell-dependent helper (`/bin/sh`), отсутствие
method/path/query scopes и отдельного request audit. В локальном daemon добавлен
предел ответа proxy 64 MiB: известный превышающий `Content-Length` отклоняется
до передачи заголовков, потоковый ответ с неизвестной длиной обрывается при
превышении. Изменение пока не имеет свежего тестового evidence.
Provider OAuth refresh, approval-based `--ref`/`--command` и live revocation/
cross-VM acceptance требуют дальнейшей реализации или проверки.

### 2.2 Transport и broker

Выбрать per-VM authenticated channel (vsock/guest RPC предпочтительно). Обычный
host loopback listener недостаточен: он не доказывает sandbox identity.

```go
type ProxyBroker interface {
    RoundTrip(ctx context.Context, identity SandboxIdentity,
        req *http.Request, service string) (*http.Response, error)
}

type SecretProvider interface {
    Resolve(ctx context.Context, ref SecretRef) (SecretMaterial, error)
    Revoke(ctx context.Context, ref SecretRef) error
}
```

`SandboxIdentity` создаёт daemon при create/start и связывает с channel lifetime;
guest name, source IP, bearer sentinel сами по себе identity не образуют. Broker
разрешает только configured service host/method/scopes, добавляет Authorization
на host, удаляет guest credentials, проверяет TLS/DNS/redirect и применяет network
policy повторно. Ответы streaming с limits/backpressure/deadlines.

Поддержать providers через маленькие adapters; OAuth access/refresh tokens только
в keychain. Refresh single-flight, atomic rotation, restart recovery и logout/
revoke. `--ref` (1Password/AWS) и `--command` запускаются только с approval,
allowlisted env/cwd, timeout, bounded stdout и process-group cleanup.

CLI целевой поверхности:

```sh
qsbx secret set openai --oauth                 # provider flow, не Docker account
qsbx secret set custom --ref 'op://vault/item' # после approval
qsbx secret set custom --command '...'         # значение не попадает в log
qsbx secret refresh openai
qsbx run -d codex -e OPENAI_API_KEY='${proxy:openai}' ...
```

Примеры не разрешают выполнять реальный login: сначала synthetic provider.

### 2.3 Acceptance

Две owned VM: A получает authenticated response, B получает placeholder/deny;
неправильный host/SNI, redirect, cross-scope, revoked token и expired refresh
fail-closed. Значение отсутствует в guest env/rootfs/snapshot/logs/SQLite при
proxy mode. Kill daemon/gateway во время refresh и streaming; restart не дублирует
запрос и не оставляет процессы. Audit по request ID без secret/query/body.

## Этап 3. Registry pull/push внутри guest Docker

Соединить существующие `registryauth` primitives с per-VM proxy. Не монтировать
`~/.docker/config.json`, не передавать PAT/tokens в guest env/argv.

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

Поддержать manifest/blob GET/HEAD, chunked/large streaming, upload sessions,
POST/PUT/PATCH, Location с query и разрешённые object-storage redirects. Каждый
redirect и новый host проходит отдельный policy/auth decision; не пересылать
Authorization на другой origin. Range/resume, digest integrity и cancellation
обязательны.

Acceptance: controlled Registry v2 + auth/token fixtures; public/private pull и
push; Docker Hub account grant; host-only/all-sandboxes/named scopes; cross-VM,
wrong realm/service/scope, write denied; large/chunked/interrupted/concurrent
transfers; logout/revoke и restart; реальные `docker pull/push/run/build` в guest
без секретов в inspect/log. Семантику добавления global grant после create
сверить с версионированным sbx baseline.

## Этап 4. Агенты, модели, SSH и интеграции

### 4.1 Довести 11 агентов из preview до available

Обязательные: claude, codex, copilot, cursor, devin, docker-agent, droid, gemini,
kiro, opencode, shell. Для каждого создать версионированный adapter:

```go
type Adapter interface {
    Image(context.Context) (ImageRef, error) // digest pinned
    StartSpec(context.Context, RunOptions) (StartSpec, error)
    AuthPlan(context.Context) (AuthPlan, error)
    ValidateArgs([]string) error
}
```

Registry содержит entrypoint, работающий UID/workdir, required Docker profile,
proxy/env contract, default policy, supported models, UI port и license/NOTICE.
Не включать `available`, пока не пройден pinned-image E2E: version, noninteractive
prompt fixture, auth через этап 2, args после `--`, stop/start, cleanup. Cursor
требует найти допустимый официальный image/build recipe, а не оставлять заглушку.

`kimi` и `dsh` поддерживать как Klorq extensions; dsh UI остаётся loopback-only.
Third-party компоненты перераздаются под их лицензиями; image SBOM/NOTICE обязателен.
Отсутствие декларированной лицензии — release/legal risk, не повод присвоить MIT/
Apache-2.0 чужому пакету.

### 4.2 Models, skills, SSH

Реализовать provider/model config без записи secrets в settings, custom endpoint
allowlist, local/hosted providers и явный unsupported для GPU до наличия Linux
NVIDIA runner. Skills: modes, project-vs-user source, pinned content, approval.
Host user config не импортировать молча.

SSH завершается на daemon, guest sshd не обязателен. Agent forwarding default
как у sbx требует отдельного security approval; socket path exact allowlist,
никакого произвольного host socket. Добавить managed `ProxyCommand`, host keys,
local-only forwarding, cleanup и editor integrations только через stable SDK.

## Этап 5. Kits, templates, environments, volumes и clone

### 5.1 Kits и templates

Поддержать v1/v2/v3, workload/mixin/set composition, OCI descriptor annotation,
capabilities/min-version, source allowlist, signature/provenance и persistent
volumes. Build/install выполняется в guest с declared permissions; host commands
только approval. Неподписанный/unknown source fail-closed согласно settings.

```go
type KitResolver interface {
    Resolve(ctx context.Context, ref string, policy SourcePolicy) (ResolvedKit, error)
}
func ComposeKit(base ResolvedKit, layers []KitLayer) (CreateSpec, error)
```

Template save/rm/export/load: snapshot container FS без mounts и `/var/lib/docker`;
показать предупреждение о guest-resident secrets; recreate agent config по contract;
non-TTY/force semantics воспроизвести controlled test, не копировать hang.

### 5.2 `sbxenv.yaml`, volumes, clone

Реализовать schemaVersion 1 parser, deterministic plan, merge precedence, stale-
plan hash, plan/apply/update/exec/rm. Lifecycle/credential host commands требуют
approval и audit; секреты в plan не разрешать.

```yaml
schemaVersion: 1
sandbox:
  agent: codex
  workspaces: [.]
  env:
    API_URL: https://api.example.test
  services:
    - name: api
      command: [go, run, ./cmd/api]
```

Volumes: create/ls/inspect/rm, persistent kit volumes, ownership и GC, attach
semantics, grow только если baseline это делает; не путать ephemeral Docker
volume с persistent kit volume. `run --clone`: RO source, private guest clone,
git daemon, `sandbox-<name>` remote; worktree `.git`-file и host hooks по baseline,
безопасные отклонения фиксировать. Dirty/untracked behavior проверить.

Acceptance: OCI kit fixture signed/unsigned/tampered; composition и cache;
template exclude matrix; stale env plan denied; volumes survive ожидаемый rm;
clone remote/ref/update и no host hook; fault/cleanup на каждом checkpoint.

## Этап 6. MCP gateway

Поддержать remote HTTP, local stdio и OCI, static/dynamic registration, initialize,
tools/resources/prompts list/call, OAuth/DCR/custom headers и unload. Local stdio
работает на host с privileges — только явный approval, isolated cwd/env, process
group, timeout и cleanup.

```go
type Server interface {
    Initialize(ctx context.Context, sandboxID string) (Capabilities, error)
    Call(ctx context.Context, sandboxID string, call ToolCall) (ToolResult, error)
    Close(ctx context.Context) error
}
```

Policy отдельно для registration/server/tool/resource/prompt; secrets через
`mcp:<server>:<placeholder>` broker. Запретить SSRF на private/link-local/metadata
по effective org/local policy, проверять redirect/DNS/IPv6. Не давать guest выбирать
host command или credential ref.

Acceptance: fake stdio и HTTP servers, positive call + denied tool + positive
control, OAuth refresh, revoke/unload активного вызова, crash cleanup, no token
leak, CLI `mcp` surface и audit.

## Этап 7. Полный local CLI, TUI и diagnostics

Сначала построить generated command matrix из `sbx --help` и fixtures; каждая
команда имеет implemented/unsupported/researched статус. Успешный exit для
заглушки запрещён.

Обязательные остатки:

- Functional `env`, `template save/rm/export/load`, `volume`, `daemon` lifecycle/
  logs/restart, `mcp`, `setup`, `skills`, `ttl`/`move` в их local/cloud semantics.
- `template` не считать закрытым по `ls/inspect`; `daemon` — по `status`.
- UUID IDs и точные JSON/table contracts: решение «оставить sb_<hex>/superset»
  является открытым parity gap, пока владелец явно не примет исключение.
- Полная settings matrix (~40 ключей), strict unknown-key behavior, effective
  values/source и безопасный reload/restart.
- `policy approval/log/refresh/reset/inspect`, filters `--source/--type/--decision`.
- Полный diagnose checks, events/logs/stats, exit codes и machine formats.

TUI использовать `github.com/gdamore/tcell/v3` стабильного pinned release, тонкий
view над SDK. Пример разбиения:

```go
type DashboardModel struct {
    Sandboxes func(context.Context) ([]sandboxes.Sandbox, error)
    Events    func(context.Context) (sandboxes.Watch[sandboxes.Event], error)
}
func (m *DashboardModel) Refresh(ctx context.Context) error
func (m *DashboardModel) HandleKey(ctx context.Context, key tcell.Key) error
```

Никаких daemon imports в TUI. Tests: fake SDK, resize, keys, disconnect/reconnect,
backpressure, no blocking UI на VM IO; terminal smoke macOS/Linux/Windows.

## Этап 8. Runtime depth, слои и fault matrix

Threshold=128 — проверенный workaround только до practical raw-disk limit. Для
27+ нужен полноценный design: исправить GPT VMDK layout/libkrun interaction либо
делать deterministic EROFS layer merge/flatten в snapshotter. Не повышать число
снова как «решение» без доказанного device limit.

Исследование: воспроизвести 27/128/129 layers, собрать minimal GPT fixture,
сравнить partition alignment/extent parser nerdbox и libkrun 1.19.6. Для merge
проверить whiteouts, opaque dirs, hardlinks, xattrs, digest/provenance и cache
atomicity. Не смешивать это с D6 privileged profile.

Также закрыть durable crash-safe create/journal, stale socket ownership, daemon/
gateway/shim/guest kill, power-loss checkpoints, concurrent create/stop/rm,
disk full, interrupted template/migration, resource limits и cleanup orphans.

Acceptance: произвольные поддерживаемые OCI images без ручного flatten; stop/
start и rm; fault injection на каждом durable checkpoint; state `unknown` только
когда восстановление действительно невозможно; никакого удаления unowned files.

## Этап 9. Cloud control plane и SDK

Это отдельный модуль/репозиторий по ADR, не ветки в local daemon. До tenant/budget
все cloud-команды fail-closed; local fake не закрывает cloud parity.

Реализовать OpenAPI source of truth, async 202 operations, idempotency/ETag,
pagination/limits, control-vs-sandbox bearer split, TTL/onTimeout/autoResume,
volumes/snapshots/fork, move, public HTTPS ports, SSH certs, files/exec streams
и reconnect. Cloud TypeScript SDK появляется при реальном потребителе; второй
официальный SDK требует общего conformance suite.

Acceptance в budgeted tenant: auth/RBAC, cross-tenant deny + positive control,
quota/billing limits, lifecycle/faults, streams/files, ports/SSH, snapshot/fork/
move и cleanup. Не воспроизводить documented Docker exec filesystem defect как
feature; добавить canary contract.

## Этап 10. Governance и audit

Отдельный governance contract: org distribution, sign-in enforcement, Cedar/
effective policy, local deny сужает org allow и никогда его не расширяет. Approval
flow связывает user/org/sandbox/rule/action/expiry; local settings не могут
ослабить managed deny.

Audit versioned JSONL: timestamp, actor, org, sandbox, operation/request ID,
resource/action/rule/decision/result. Не писать secrets, query/body или чужие
имена. Добавить search/export/SIEM с redaction, retention и backpressure.

Acceptance: org allow + local deny, org deny + local allow, approval expiry,
offline/fail-closed behavior, sign-in required, schema compatibility, audit
search/export и tamper/error handling; независимый policy review.

## Этап 11. Platforms, packaging и M7

1. Linux KVM и Windows WHP adapters: отдельные capability matrices; не переносить
   macOS evidence. VM networking, keychain, browser, paths и process cleanup
   проверяются на каждой ОС.
2. Installer/release bundle раскладывает patched shim раньше stock на PATH
   собственного containerd; не менять существующую установку пользователя.
3. Clean-room rebuild kernel/rootfs/shim/gvproxy из pinned recipes; два build
   digest совпадают; build image digest pinned.
4. SBOM/NOTICE для Go modules и каждого agent image; scan licenses/vulns;
   неизвестные лицензии разрешать документированно, не выдумывать лицензию.
5. Signed tags/artifacts, macOS codesign/notarization, Windows signing, update/
   rollback/migrations с backup и interrupted-upgrade tests.
6. Полный side-by-side parity suite против sbx v0.50.1, evidence manifest,
   independent security review D4/D6/gateway/MCP/cloud/governance.

Релиз блокируется любым red test, отсутствующим selected-test count, незакрытым
cleanup, secrets в artifacts или непроверенным security deny.

## 5. Сквозной набор тестов перед заявлением parity

```sh
# В каждом модуле — released tags и независимый CI
GOWORK=off go test -race -count=1 ./...
GOWORK=off go vet ./...
GOWORK=off golangci-lint run ./...
GOWORK=off govulncheck ./...

# Side-by-side: одинаковые owned fixture и normalization только ID/port/time
qsbx run -d --name parity-<uniq> --policy-profile sbx-compat shell .
qsbx exec parity-<uniq> -- docker info
qsbx exec parity-<uniq> -- docker run --rm hello-world
qsbx ports add parity-<uniq> 127.0.0.1:0:8080/tcp4
qsbx policy ls --json
qsbx stop parity-<uniq>
qsbx rm parity-<uniq>
```

Дополнительно прогнать матрицу: agents/auth, registry private pull/push, proxy
secret non-exposure, network bypass, kits/templates/env, MCP/SSH, all CLI help/
errors/JSON, daemon/gateway faults, upgrade/rollback. Каждый сценарий завершается
проверкой отсутствия owned sandbox/process/socket/volume; чужие ресурсы не
используются для cleanup.

## 6. Правила отчётности исполнителя

После одного вертикального slice сообщить: ID, изменённые модули/PR, точное
поведение до/после, команды и selected-test counts, evidence hashes, live или
blocked, cleanup, оставшиеся ограничения. Запрещено писать «parity достигнут»
по help, compile или unit tests. Следующий этап начинать только после обновления
`PARITY.md` и указания фактического released-tag либо unreleased статуса.
