# Klorq: финальный план и Go-реализация

Дата: 2026-10-29. Статус: **единый исполнимый план**, не отчёт о готовности. Объект исследования: Docker Sandboxes `sbx v0.50.1` на macOS 27.0 ARM64. Консолидированные результаты реверс-инжиниринга: [docs/REVERSE-ENGINEERING.md](docs/REVERSE-ENGINEERING.md). Правила проекта и агентов: [AGENTS.md](AGENTS.md).

Разрешение владельца задачи на изучение установленной версии, использование результатов в Klorq и распространение Klorq зафиксировано в этом плане. Ограничения: не извлекать и не публиковать чужие секреты/персональные данные, не копировать проприетарный код или брендинг, использовать synthetic credentials и контролируемые endpoints.

## 1. Что считается готовым

«Полный перенос» — покрытие **всех документированных пользовательских возможностей** Docker Sandboxes в local, cloud и governance scopes, кроме заведомо ошибочного поведения и проприетарных внутренностей. Для каждого требования ведутся три независимых статуса:

- `research`: `documented` | `observed` | `unknown` | `intentional-difference` | `documented-defect`
- `implementation`: `absent` | `partial` | `implemented`
- `validation`: `not-run` | `pass` | `fail` | `blocked`

`verified-parity` — не статус строки, а результат общего fixture на Docker baseline и Klorq на одной платформе с сохранённым evidence. Отсутствие runner/tenant/credentials = `blocked`, не `pass`.

## 2. Текущая правда

| Блок | Состояние | Доказательство |
|---|---|---|
| Klorq CLI + containerd/nerdbox VM | implemented | `klorq/`, historical E2E |
| Mountless/direct workspace + cp | implemented subset | E2E; fresh Docker baseline mountless recheck |
| IPv4 TCP/UDP egress policy, revision, audit, revoke | implemented (PoC gateway) | gateway v2 evidence |
| TCP publish create-time | implemented | manual/E2E |
| Docker Engine в Klorq guest | partial | `docker info` 28.5.2 vfs cgroupfs; nested run/build/compose blocked |
| Docker baseline | observed pass | 29.7.2 overlayfs; pull/run/build/compose; no host socket |
| Secrets/OAuth/MCP/clone/templates/kits/env/agents/TUI | absent | план ниже |
| L7/IPv6/DNS/TLS/QUIC bypass | absent | security gate open |
| Cloud/governance/audit/RBAC | absent/blocked | нет tenant/budget |

Ключевое различие: Docker baseline в cached `docker/sandbox-templates:codex-docker` полностью прошёл `docker info`, `pull`, `run`, `build`, `compose version`; это **не** доказывает, что Klorq guest engine это умеет. В Klorq остаются cgroup/capabilities/unshare и registry path.

## 3. Пробелы, которые план обязан закрыть

1. Klorq nested Docker: capabilities/crun, `unshare`, overlay/iptables/bridge или явный vfs/no-network profile, registry через policy.
2. Durable control plane: daemon, SQLite, operation journal, reconcile, idempotency, crash recovery; текущий JSON+flock этого не даёт.
3. Credentials: keychain, sentinel proxy, TLS/redirect/DNS binding, OAuth/PKCE/refresh/revoke, registry auth; host-only guarantee только для поддерживаемых механизмов.
4. MCP: remote/local stdio/OCI, static/dynamic, OAuth/headers, policy/revoke, host process lifecycle, SSRF.
5. Clone/Git: RO source, private clone, git-daemon, remote/refs, host config/hooks safety.
6. Templates/kits/env: v1/v2/v3, sets, signatures/provenance, persistent volumes, sbxenv plan/approval/stale plan.
7. Network: domain/wildcard/TTL/CNAME/rebinding, HTTP L7, CONNECT/TLS, IPv6, UDP/QUIC/DoH bypass, upstream proxy/PAC/SOCKS, dynamic ports.
8. Agents/UX: 11 adapters, models/GPU, skills, settings, TUI, SSH/editor integrations.
9. Governance/audit: org policy distribution, Cedar/effective policy, approvals, audit search/export/SIEM, sign-in enforcement.
10. Cloud: API/SDK, auth/RBAC, tenant isolation, TTL/autoResume, volumes/snapshots/images, streams/files/ports/SSH, move, quotas/billing/DR.
11. Cross-platform/release: Linux KVM, Windows WHP, packaging/signing, SBOM/license/provenance, independent security review.
12. Evidence: нет полного fault matrix, IPv6 positive control, L7/TLS tests, cross-platform suite, cloud tenant tests.

## 4. Целевая архитектура

```text
CLI/TUI (cobra/bubbletea)
  │ local gRPC over Unix socket / named pipe
  ▼
klorqd (control plane)
  ├─ operation journal + SQLite + reconciler
  ├─ runtime adapter (containerd Go client → nerdbox/libkrun)
  ├─ network supervisor (gateway, policy, DNS, proxy, ports)
  ├─ credential broker (keychain, OAuth, injection)
  ├─ MCP gateway
  ├─ OCI/templates/kits/env resolver
  └─ audit/telemetry
       │ vsock/TTRPC or guest RPC
       ▼
guest init/agent (Go, Linux)
  ├─ private Docker Engine/containerd
  ├─ exec/PTY/files
  └─ workspace mounts
```

Host trust boundary: VM, host gateway/proxy, keychain, MCP stdio, lifecycle hooks. Guest root недоверенный; host Docker socket не монтируется. Все network paths проходят через host-controlled datapath; TSI не используется как production default.

## 5. Модульная структура Go 1.27

Требование: **один модуль = один отдельный git-репозиторий**. В продукте нет `replace`; локальная разработка нескольких репозиториев использует `go.work` в отдельном workspace-каталоге (не в релизном корне), CI собирает по semver-тегам. Каждый модуль имеет `go 1.27` и pinned toolchain; зависимости фиксируются в `go.mod/go.sum`, лицензии — в SBOM.

| Репозиторий/модуль | Ответственность | Зависит от |
|---|---|---|
| `github.com/klorq/klorq-api` | protobuf, generated Go, version/capability, typed errors | только protobuf/runtime |
| `github.com/klorq/klorq-store` | SQLite migrations, transactions, leases, audit spool | api |
| `github.com/klorq/klorq-runtime` | Backend interface, containerd client, nerdbox adapter, VM lifecycle | api |
| `github.com/klorq/klorq-network` | policy compiler, DNS, dialer, HTTP/CONNECT/TLS proxy, ports | api |
| `github.com/klorq/klorq-credentials` | keychain, secret providers, OAuth, injection broker | api, network |
| `github.com/klorq/klorq-mcp` | registry, gateway, transports, policies, revoke | api, credentials, network |
| `github.com/klorq/klorq-oci` | images, templates, kit v1/v2/v3, signatures/provenance | api, runtime |
| `github.com/klorq/klorq-environment` | sbxenv schema, plan/apply, approvals, owned resources | api, store, oci |
| `github.com/klorq/klorq-agent` | 11 agent adapters, launch/config/auth contracts | api, oci |
| `github.com/klorq/klorq-skills` | shared skills store, import/update modes | api |
| `github.com/klorq/klorq-control` | daemon, operations, reconciler, API server | store, runtime, network, credentials, mcp, oci, environment, agent |
| `github.com/klorq/klorq-cli` | CLI/TUI, completion, JSON/YAML, diagnostics | api/control client |
| `github.com/klorq/klorq-guest` | guest init/agent, exec/PTY/files, Docker bootstrap | api (guest subset) |
| `github.com/klorq/klorq-cloud-api` | cloud client/SDK, auth, pagination/idempotency | api |
| `github.com/klorq/klorq-cloud` | cloud control plane, scheduler/worker, tenancy, quota/billing | cloud-api, store |
| `github.com/klorq/klorq-governance` | org/team policy distribution, Cedar/subset, audit query/SIEM | api, network, mcp, store |
| `github.com/klorq/klorq-testkit` | fake DNS/HTTP/TLS/OAuth/MCP/registry, contract runner | api |

Правила зависимостей:

- `api` не зависит от control/runtime/store.
- `control` — единственная точка сборки доменных сервисов; не циклические импорты.
- `cli` не импортирует внутренние пакеты сервисов, только API/SDK.
- `guest` не импортирует host-only keychain/cloud.
- Один модуль не «знает» о другом через `internal`; публичные контракты только в `api` или явно версионированных пакетах.
- Ломающие изменения = major tag; совместимость проверяется generated API и contract tests.

Локальный `go.work` (пример, не коммитить в продукт):

```go
go 1.27

use (
    ../klorq-api
    ../klorq-store
    ../klorq-runtime
    ../klorq-network
    ../klorq-control
    ../klorq-cli
)
```

## 6. Примеры реализации на Go

### 6.1 CLI entrypoint (Cobra)

```go
package main

import (
    "context"
    "os"

    "github.com/klorq/klorq-cli/internal/commands"
)

func main() {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    root := commands.NewRoot()
    if err := root.ExecuteContext(ctx); err != nil {
        os.Exit(commands.ExitCode(err))
    }
}
```

### 6.2 Local API (protobuf/gRPC)

```proto
syntax = "proto3";
package klorq.v1;

service SandboxService {
  rpc Create(CreateRequest) returns (Operation);
  rpc Get(GetRequest) returns (Sandbox);
  rpc List(ListRequest) returns (ListResponse);
  rpc Start(StartRequest) returns (Operation);
  rpc Stop(StopRequest) returns (Operation);
  rpc Delete(DeleteRequest) returns (Operation);
  rpc Exec(stream ExecFrame) returns (stream ExecFrame);
  rpc Copy(stream CopyFrame) returns (stream CopyFrame);
  rpc Watch(WatchRequest) returns (stream Event);
}
```

```go
type Server struct {
    op   *control.Operations
    auth PeerAuthorizer
}

func (s *Server) Create(ctx context.Context, req *pb.CreateRequest) (*pb.Operation, error) {
    if err := s.auth.Check(ctx); err != nil {
        return nil, status.Error(codes.PermissionDenied, err.Error())
    }
    op, err := s.op.Create(ctx, control.CreateSpec{
        IdempotencyKey: req.IdempotencyKey,
        Name:           req.Name,
        Image:          req.Image,
        Workspace:      req.Workspace,
    })
    if err != nil {
        return nil, control.ToStatus(err)
    }
    return control.ToProto(op), nil
}
```

Unix socket: `0600`, peer UID check; named pipe ACL на Windows. RPC недоступен guest. Каждый запрос имеет deadline/cancellation; ошибки — typed code + retryable.

### 6.3 SQLite store and operation journal

```go
package store

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
    db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
    if err != nil {
        return nil, err
    }
    return &Store{db: db}, nil
}

func (s *Store) BeginOperation(ctx context.Context, op Operation) error {
    tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
    if err != nil {
        return err
    }
    defer tx.Rollback()
    if _, err := tx.ExecContext(ctx, `
        INSERT INTO operations(id, sandbox_id, kind, state, generation, idempotency_key, spec_digest)
        VALUES(?,?,?,?,?,?,?)`,
        op.ID, op.SandboxID, op.Kind, op.State, op.Generation, op.IdempotencyKey, op.SpecDigest); err != nil {
        return err
    }
    return tx.Commit()
}
```

Migrations — только вперёд, backup перед upgrade, отказ от downgrade при несовместимой schema. SQL transaction не удерживается во время VM boot/network IO.

### 6.4 Reconciler state machine

```go
type State string

const (
    Pending   State = "pending"
    Creating  State = "creating"
    Running   State = "running"
    Stopping  State = "stopping"
    Stopped   State = "stopped"
    Deleting  State = "deleting"
    Deleted   State = "deleted"
    Failed    State = "failed"
    Unknown   State = "unknown"
)

func (r *Reconciler) Reconcile(ctx context.Context, id string) error {
    sb, err := r.store.Get(ctx, id)
    if err != nil { return err }
    switch sb.Observed {
    case Unknown, Failed:
        return r.recover(ctx, sb)
    case Creating:
        return r.finishCreate(ctx, sb)
    case Deleting:
        return r.finishDelete(ctx, sb)
    }
    return nil
}
```

Правила: desired vs observed; generation/fencing token; идемпотентные шаги; orphan удаляется только при подтверждённом ownership; PID не identity; Unknown при недоступном runtime, не «not found».

### 6.5 Runtime backend

```go
package runtime

type Capabilities struct {
    RWXWorkspace bool
    Network      bool
    Snapshots    bool
    GPU          bool
    IPv6         bool
}

type Backend interface {
    Capabilities(ctx context.Context) (Capabilities, error)
    Create(ctx context.Context, spec VMConfig, stateDir string) (Handle, error)
    Start(ctx context.Context, h Handle) error
    Stop(ctx context.Context, h Handle, grace time.Duration) error
    Delete(ctx context.Context, h Handle) error
}
```

nerdbox adapter использует containerd Go client, отдельный namespace `klorq`, runtime `io.containerd.nerdbox.v1`, EROFS rootfs, virtiofs, vsock TTRPC, policy gateway; не shell-out на `ctr` в production.

### 6.6 Network policy compiler and dialer

```go
type Rule struct {
    Scope    string // org|global|sandbox|kit
    Action   string // allow|deny
    Protocol string // tcp|udp
    Domain   string
    CIDR     *netip.Prefix
    Port     uint16
    Method   string
    Path     string
}

type Decision struct {
    Allow    bool
    RuleID   string
    Revision string
    Reason   string
}

func (e *Engine) Evaluate(ctx context.Context, req Request) Decision {
    // deny precedence; normalize IDNA/case/trailing dot; resolve and check every A/AAAA;
    // reject private/loopback/link-local/metadata unless explicit; account for redirect/SNI.
}
```

Policy update: compile immutable snapshot, verify gateway ACK for revision, close denied active flows, audit decision. Failure to load policy = VM does not start.

### 6.7 Credential broker

```go
type Broker interface {
    Resolve(ctx context.Context, ref string) (Secret, error)
    Inject(ctx context.Context, dst Destination, h http.Header) error
    Revoke(ctx context.Context, id string) error
}

type SecretStore interface {
    Get(ctx context.Context, id string) ([]byte, error)
    Set(ctx context.Context, id string, value []byte) error
    Delete(ctx context.Context, id string) error
}
```

macOS Keychain/Linux Secret Service/Windows Credential Manager; headless — encrypted store с явным master key. Значения не пишутся в SQLite/logs. Sentinel injection только для разрешённого домена/заголовка; redirect/DNS rebind/TLS hostname проверяются. Passthrough — отдельный capability, не host-only guarantee.

### 6.8 MCP gateway

```go
type Gateway interface {
    Register(ctx context.Context, reg Registration) error
    Load(ctx context.Context, sandboxID string, names []string) error
    Unload(ctx context.Context, sandboxID string, names []string) error
    Authorize(ctx context.Context, principal Principal, call Call) (Decision, error)
}
```

Remote HTTP, local stdio, OCI host execution; static/dynamic; OAuth/DCR/custom headers; SSRF checks; server/tool/resource/prompt policy. Local stdio runs on host — документировать как trusted integration, не VM-isolated.

### 6.9 Cloud client

```go
type Client struct {
    http  *http.Client
    base  *url.URL
    token TokenSource
}

func (c *Client) CreateSandbox(ctx context.Context, req CreateRequest) (*Operation, error) {
    // stable idempotency key; 202 + operation poll; ETag/If-Match; bounded retry.
}
```

Management token и sandbox endpoint token — разные audience/scopes. Pagination — opaque cursor; process output — sequence cursor; reconnect не перезапускает команду и не replay stdin.

### 6.10 Tests and static analysis

```go
func TestPolicyDenyPrecedence(t *testing.T) {
    p := mustPolicy(t, `allow: tcp 10.0.0.0/8:443; deny: tcp 10.1.0.0/16:443`)
    if got := p.Evaluate(ctx, Request{Protocol: "tcp", IP: netip.MustParseAddr("10.1.2.3"), Port: 443}); got.Allow {
        t.Fatal("deny must win")
    }
}
```

CI: `gofmt -l`, `go vet`, `staticcheck`, `golangci-lint run`, `gosec`, `govulncheck`, `go test -race`, fuzz targets, contract/fake fixtures. Static analysis не заменяет runtime positive controls.

## 7. Полный функциональный backlog

Ниже — закрытая матрица; каждая строка обязана получить implementation/validation evidence. `status` — текущее состояние Klorq, не Docker.

### 7.1 Local L01–L23

| ID | Требование | Текущий статус |
|---|---|---|
| L01 | install/version/login/logout/account/image auth | partial (version only) |
| L02 | run/create/attach/reuse/detach/`--rm`/confirm | partial |
| L03 | ls/inspect/start/stop/rm/prune/reset/filters/force/TTL ownership | partial |
| L04 | exec env/env-file/workdir/user/streams/PTY/signals/125/127 | partial |
| L05 | mountless WORKDIR/direct/RO/extra/persistence/cache/hardlink safety | partial |
| L06 | clone, RO source, in-VM clone, git-daemon, remote/refs | absent |
| L07 | cp absolute/traversal/symlink/hardlink/UID/quota | partial |
| L08 | ports TCP/UDP v4/v6 loopback/public/random/dynamic/conflict/restart | partial |
| L09 | 11 agents + shell, image/auth/args/update | absent |
| L10 | autonomy/permissions/settings/diagnose/integrations | absent |
| L11 | private Docker load/pull/run/build/compose/store | partial/blocked |
| L12 | presets/domain/wildcard/CIDR/port/deny/approval/profiles/check/log | partial |
| L13 | HTTP L7/CONNECT/TLS/DNS/TTL/rebind/UDP/QUIC/DoH/IPv6/proxy | absent |
| L14 | keychain/service/custom/registry/import/ref/command/revoke/OAuth/bindings | absent |
| L15 | MCP remote/stdio/OCI/static/dynamic/OAuth/headers/policy/revoke/meta | absent |
| L16 | templates save/ls/rm/export/load/cache/mirror/exclusions | absent |
| L17 | kits v1/v2/v3/sets/capabilities/signatures/provenance/volumes | absent |
| L18 | sbxenv schema/plan/apply/update/exec/rm/approval/stale/cleanup | absent |
| L19 | skills off/readonly/readwrite/import/list/rm/update | absent |
| L20 | models/providers/GPU/upstream proxy/registry mirror | absent |
| L21 | TUI/dashboard/setup/diagnose/events/logs/stats | absent |
| L22 | clipboard/browser/display/USB/audio/remote-control | absent/blocked |
| L23 | macOS/Linux/Windows packaging/signing/upgrade/recovery | partial macOS |

### 7.2 Cloud C01–C12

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

### 7.3 Governance/audit, API, agents, kits

| Группа | IDs | Требование | Статус |
|---|---|---|---|
| Governance | GOV-01–GOV-09 | presets/approvals/domain/HTTP/org policy/filesystem/monitoring/sign-in/MCP/Cedar | absent |
| Audit | AUD-01–AUD-06 | delivery/local JSONL/schema/search/audit API/SIEM | absent |
| Cloud CLI | CLD-01–CLD-06 | local-vs-cloud/usage/move/policy/credentials/env | absent |
| API | API-01–API-20 | auth/concepts/errors/limits/pagination/lifecycle/kits/processes/reconnect/files/ports/TTL/volumes/snapshots/images/secrets/policy/MCP/env/SDK | absent/blocked |
| Agents | AG01–AG11 | Claude/Codex/Copilot/Cursor/Devin/Docker Agent/Droid/Gemini/Kiro/OpenCode/Shell | absent (shell label only) |
| Kits | KIT01–KIT09 | v1/v2/v3/sets/signatures/base/workload/mixins/volumes/capabilities | absent |
| Cross-cutting | X01–X10 | CLI matrix/supply chain/resources/observability/daemon/TTY/install/support/security/ledger | partial/absent |

Детали каждого ID и acceptance — в разделах ниже и в [docs/REVERSE-ENGINEERING.md](docs/REVERSE-ENGINEERING.md). Никакая строка не становится `verified-parity` без общего fixture.

## 8. Milestones M0–M9

| ID | Результат | Критерий выхода |
|---|---|---|
| M0 | pinned toolchain/runtime/images/patches, requirements ledger, reproducible build | clean environment собирает patched runtime; все IDs имеют owner/status |
| M1 | daemon/RPC, SQLite, operation journal, reconcile, exec streams | kill на каждом create/delete checkpoint; restart не теряет snapshot и не удаляет чужое |
| M2 | Docker engine/storage/cp/ports | offline load/run/build/compose; stop/start сохраняет store; no host socket; disk-full predictable |
| M3 | network foundation: DNS/dialer/HTTP/CONNECT/TLS/revoke/audit/IPv6 capability | positive controls + crash/rebind/redirect/bypass matrix; unsupported IPv6 explicitly false |
| M4 | credentials/OAuth/MCP | canary не в guest/log/snapshot для brokered mode; wrong-host injection blocked; MCP revoke/SSRF/host-process |
| M5 | clone/templates/kits/env | deterministic plan digest, stale approval rejection, interrupted apply recovery, v1/v2/v3 TCK |
| M6 | agents/skills/settings/TUI/integrations | каждый adapter: pinned image/auth/args/PTY/error; SSH opt-in/cleanup; fake clients |
| M7 | release/cross-platform/supply chain | macOS+Linux suite, SBOM/NOTICE, signatures, upgrade/rollback, independent review |
| M8 | cloud API/service | OpenAPI drift, auth/tenant/quota/stream/recovery/budget suite |
| M9 | governance/audit/org control | effective-policy precedence, offline/stale, emergency revoke, audit delivery/SIEM, RBAC |

Зависимости: M0 → M1 → M2/M3 → M4/M5 → M6 → M7; M8/M9 после M1/M3/M4 и отдельных ADR. M2 offline можно делать параллельно M3; online registry ждёт M3. Cloud/governance не блокируют core alpha, но блокируют full transfer.

## 9. Security invariants

1. Default deny egress; отсутствие policy/gateway запрещает старт; audit failure не отключает enforcement.
2. Все outbound paths (TCP/UDP/DNS/HTTP/HTTPS/QUIC/DoH/IPv6) проходят контролируемую границу; unsupported путь явно отключён, не «не тестировали».
3. Positive control для каждого запрета; deny без него inconclusive.
4. Host Docker socket не монтируется; guest root не получает host keychain/credentials.
5. Credential injection только host broker; sentinel не является полномочием; redirect/DNS rebind/TLS hostname проверяются.
6. Workspace direct — явное доверие host inode/hardlink; safe profile — private copy/clone.
7. Host hooks/MCP stdio — явные approvals, ограниченный env/cwd, process-group cleanup; guest policy их не ограничивает.
8. `stop/rm` удаляют только owned resources; partial failure не сообщает успех.
9. Secrets не попадают в logs/SQLite/snapshots/archives; redaction tests.
10. Independent adversarial review до production security claims.

## 10. Ветки, PR и качество

- `main` защищён; разработка только в `feature/<id>-<slug>`, `fix/<id>-<slug>`, `chore/<slug>`.
- PR обязателен: минимум 1 review, green CI, no force-push в main, squash merge; PR body содержит ID требований, evidence, риски, cleanup.
- CI: `gofmt -l`, `go vet ./...`, `staticcheck ./...`, `golangci-lint run`, `gosec`, `govulncheck`, `go test -race ./...`, fuzz regression, generated API check, license/SBOM.
- Каждый модуль проходит свои checks; integration job собирает `go.work`/tagged modules без `replace`.
- Не коммитить секреты, бинарники, raw credentials, чужие sandbox IDs.
- Любое изменение security-контракта требует ADR/PLAN update и evidence.

Подробные правила — [AGENTS.md](AGENTS.md).

## 11. Ближайшие PR

1. **M0:** перенести runtime recipes/pins/patches в `build/runtime` отдельного репозитория, manifest с hashes, clean build; requirements ledger.
2. **M1:** `klorq-api` protobuf, `klorq-store` SQLite/migrations, `klorq-control` journal/reconcile, thin CLI; JSON migration.
3. **M2:** containerd Go client adapter, cgroup/capabilities fix, offline `docker load/run`, store persistence, safe cp.
4. **M3:** policy compiler/dialer/gateway revision ACK/revoke/audit, fake DNS/HTTP/TLS fixtures, explicit IPv6 capability.
5. **M4:** keychain + sentinel broker + fake OAuth/PKCE + MCP remote/stdio policy.

## 12. Definition of Done

- [ ] Все L01–L23, C01–C12, GOV/AUD/CLD/API/AG/KIT IDs имеют implementation и validation status.
- [ ] Docker baseline и Klorq проходят общий contract corpus на macOS ARM64 и Linux; Windows — отдельно.
- [ ] Klorq nested Docker: load/pull/run/build/compose, no host socket, store persistence.
- [ ] Credential canary не попадает в VM/log/snapshot; OAuth fake provider; revoke.
- [ ] MCP policy/revoke/host stdio; clone; v1/v2/v3 kits; sbxenv TCK.
- [ ] Network positive controls для TCP/UDP/DNS/HTTP/HTTPS/IPv6; no tested bypass; independent review.
- [ ] SBOM/license/NOTICE/provenance; signing/upgrade/rollback; backup/restore.
- [ ] Governance/audit/cloud tenant suites; tenant isolation и budget.
- [ ] Ни одного `verified-parity` без общего fixture и evidence.

## 13. Оценка

До M0/M2 оценка недостоверна. Ориентир после spike: M0–M1 3–4 недели, M2–M3 4–6, M4–M5 4–6, M6 3–4, M7 3–5, M8 5–8, M9 3–5. Это не обязательство; внешние runner/tenant/audit зависят от доступных сред.
