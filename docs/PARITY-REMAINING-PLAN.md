# Дорожная карта до полного parity с sbx v0.50.1 (2026-11-01)

> **Execution update 2026-11-01:** D2 network v2 (domains/globs/global scope/
> rule IDs), D2b settings, D4 host-keychain storage, D5 codex/kimi/dsh and local
> kits, the nerdbox multi-layer fix and P-37 are released in API v0.0.9/core
> v0.0.8/gateway v0.0.6/runtime v0.0.13/SDK v0.0.10/daemon v0.0.19/CLI v0.0.19.
> See `docs/PARITY-BATCH-2026-11-01.md`. Still open here: D4 guest injection/
> OAuth/ref-command, D2 filesystem/HTTP/IPv6/SNI binding, D5 OCI kits/signatures/
> seeds/MCP, remaining P-39 command families, M7 gates.

База: `PARITY.md` (31 findings), PLAN.md §14/§16.4. Закрыто: P-01, P-05(kimi),
P-06, P-07, P-10..P-16, P-17/18/19, P-22..P-23, P-30..P-36, D1, D3, D7, M0.
Ниже — всё, что осталось, в порядке исполнения, с примерами кода и тестами.
Каждый пункт: failing repro → focused test → live check → evidence → PLAN update.

---

## Этап 1. D2 Policy v2 (P-02/P-03/P-21) — блокирует P-01..P-04 финально

**Чего нет:** domain-aware DNS, filesystem/HTTP policy, global+per-sandbox scopes,
rule IDs, provenance, rich JSON. Default egress (P-02) работает только с явным
`--dns-upstream`.

### 1.1 API-модель (`modules/sandboxes-api`)

```protobuf
// proto/sandboxes/v1/policy.proto — additive, не ломать PolicyRule v1
message PolicyRule {
  string rule_id = 1;            // "rul_<hex>", deterministic из content hash
  PolicyScope scope = 2;         // SCOPE_GLOBAL / SCOPE_SANDBOX
  ResourceType resource_type = 3; // NETWORK | FILESYSTEM | HTTP
  PolicyAction action = 4;       // ALLOW | DENY
  // network target: domain/wildcard/CIDR v4+v6/port-range/proto
  NetworkTarget network = 5;
  // filesystem target: path + read/write класс
  FilesystemTarget filesystem = 6;
  HttpTarget http = 7;           // methods + path prefixes (позднее, этап 1.4)
  string provenance = 8;         // "user" | "profile:balanced" | "org"
  map<string,string> labels = 9;
}

message NetworkTarget {
  oneof match {
    string domain = 1;           // "api.example.com"
    string wildcard = 2;         // "*.example.com"
    string cidr = 3;             // "10.0.0.0/8", "::/0"
  }
  string protocol = 4;           // tcp|udp|any
  uint32 port_start = 5;         // 0 = any
  uint32 port_end = 6;
}

service SandboxService {
  rpc AddPolicyRule(AddPolicyRuleRequest) returns (AddPolicyRuleResponse);
  rpc RemovePolicyRule(RemovePolicyRuleRequest) returns (...);
  rpc ListPolicyRules(ListPolicyRulesRequest) returns (...); // scope-filtered
}
```

Правила: `buf generate`, source SHA refresh в `version/version.go`,
`make generate-check` без drift; major-правило AGENTS.md §2 соблюдено (additive).

### 1.2 Gateway: domain-aware DNS (`modules/sandboxes-gateway`)

```go
// internal/policy/resolver.go — новый пакет
type Resolver struct {
    upstream string        // --dns-upstream
    rules    atomic.Pointer[compiledRules]
    cache    *dnsCache     // TTL-aware, DNS-rebind guard (PARITY evidence)
}

// Resolve до передачи upstream: match domain/wildcard rules, pin IP,
// проверить CIDR-правила против ВСЕХ A/AAAA ответов; fail-closed.
func (r *Resolver) Resolve(ctx context.Context, q dns.Question) ([]dns.RR, error)
```

Позитивный контроль: rebinding-фикстура (TTL=0, ответ меняет IP) должна быть
deny; `FuzzResolver` seeds в репо.

### 1.3 Filesystem policy v1 (daemon + guest mount table)

```go
// modules/sandboxes-daemon/internal/service/policy_fs.go
type FSRule struct {
    Path        string  // "/etc", glob на later
    Class       string  // "read" | "write"
    Action      string  // "allow" | "deny"
}
// Первый этап — enforcement на workspace mount: ro-bind подmount'ы
// для deny-write путей; guest rootfs read-only уже есть.
```

### 1.4 Acceptance D2

- `ksbx policy allow network --sandbox X example.com:443` → rule с domain match,
  `policy ls --json` показывает `rule_id/scope/resource_type/provenance`.
- Deny wins cross-scope; org-deny приоритетен (AGENTS.md §8).
- Filesystem: `deny write /out` → guest write → EROFS/EPERM, audit record.
- Тесты: unit (compiler table), fuzz (target parser), race, live VM E2E
  (DNS+TCP через gvproxy, fixture DNS на 192.168.127.254).

---

## Этап 2. D4 Secrets broker (P-04/P-38) — блокирует агентный auth

**Чего нет:** service secrets, OAuth, `secret import/--ref/--command`, инжект
в guest. Registry-only сейчас.

### 2.1 Дизайн (зафиксировано в PLAN §16.4)

- Хранение: только host keychain (macOS Keychain через `go-keyring` или shell-out
  `security`), никогда SQLite/logs/snapshots.
- `ksbx login <agent>` (REG-01 ветка уже есть: `feature/REG-01-ksbx-login`).
- Daemon broker: gRPC `GetSecret` с sandbox-scoped ACL; guest получает env при
  старте через vminitd channel, не через CLI flags.

### 2.2 Интерфейсы

```go
// modules/sandboxes-core — контракт (не зависит от keychain impl)
type SecretRef struct {
    Service  string  // "openai" | "anthropic" | "github" | "kimi" | "deepseek"
    Sandbox  string  // пусто = global
    Scopes   []string
}
type Broker interface {
    Get(ctx context.Context, ref SecretRef) (string, error)  // value только в память
    Set(ctx context.Context, ref SecretRef, value string) error
    Delete(ctx context.Context, ref SecretRef) error
    List(ctx context.Context, sandbox string) ([]SecretMeta, error) // без values
}

// daemon: инжект при Start
type EnvInjector interface {
    // resolve refs вида "${secret:openai}" из spec.Env
    Inject(ctx context.Context, spec *runtime.Spec, sandbox string) error
}
```

### 2.3 CLI

```text
ksbx secret set <service> [--sandbox NAME]        # prompt, value не в argv
ksbx secret ls [--sandbox NAME]                   # meta only
ksbx secret rm <service> [--sandbox NAME]
ksbx login <agent>                                # OAuth device flow, AG/L14 план
```

### 2.4 Acceptance

- Negative: `strings sandboxes.db | grep TOKEN` пусто; guest rootfs не содержит
  значения после stop; snapshot/restart — токен перезапрашивается.
- Positive: `run -d kimi` с `secret set kimi` → `exec kimi --version`
  аутентифицирован (live, owned sandbox).
- Правило fail-closed: broker down → старт sandbox с secret-ref ОТКАЗАН, не
  старт без env (AGENTS.md §8).

---

## Этап 3. D5 Агенты и kits (P-05 остальное, P-39 часть)

### 3.1 Оставшиеся агенты — preview-статус

Реестр уже есть (`internal/agent/registry.yaml`). Добавить preview-записи с
pinned digest, пометка `preview: true` (не default):

```yaml
# modules/sandboxes-cli/internal/agent/registry.yaml
agents:
  codex:
    image: ghcr.io/klorq/sandbox-codex:0.1.0
    digest: "sha256:..."        # digest pinning обязателен
    status: preview             # available | preview | unsupported
    requires: [docker-engine]   # P-06 gate
  gemini:   { image: ..., status: preview }
  opencode: { image: ..., status: preview }
  dsh:
    image: ghcr.io/klorq/sandbox-dsh:0.1.0
    status: preview
    ui_port: 8080               # web UI → D7 ports recipe
```

### 3.2 dsh (DeepSeek Harness) — новый агент вне sbx-parity

Рецепт `agents/dsh/Dockerfile`:

```dockerfile
FROM node:22-slim@sha256:<pin>
RUN npm install -g @deepseek-ai/dsh@<pinned-version>
# Образ анонимен: никаких ключей; UI слушает 0.0.0.0:8080 внутри guest
ENTRYPOINT ["dsh", "web", "--host", "0.0.0.0", "--port", "8080"]
```

Исследование до кода: license в `deepseek-ai/deepseek-harness` (решение
2026-11-01: использовать под лицензией компонента как есть, декларировать),
auth flow dsh (env? config?) — определяет точку инжекта D4.

UI-рецепт:

```sh
ksbx run -d dsh --name dsh-<uniq>
ksbx ports add dsh-<uniq> 127.0.0.1:18080:8080/tcp4
open http://127.0.0.1:18080   # loopback-only; token в URL — вопрос D5/D4
```

### 3.3 Kits/templates (P-39 часть)

```yaml
# kit = agent + workspace seed + MCP allowlist + policy profile
apiVersion: klorq.dev/v1alpha1
kind: Kit
metadata:
  name: codex-go
spec:
  agent: codex
  image: ...digest...
  policy_profile: balanced
  workspace:
    seed: git@github.com:org/repo   # clone в guest при first start
  mcp:
    allow: [filesystem, github]
  mounts:
    - path: /work
```

Acceptance: `ksbx run --kit codex-go` = create+seed+profile одной командой;
kit pinned по digest; unsigned/unknown kit → fail-closed.

---

## Этап 4. D6 продолжение: GPT multi-layer fix (детали — docs/D6-GPT-MULTILAYER-FIX.md)

После подтверждения гипотезы H2 (zeroext=false чинит >8 слоёв):

1. Патч nerdbox: дефолт `gptUseZeroExtents=false` (минимальный дифф) — см.
   план §4.5.
2. Rebuild shim bundle + hashes в evidence.
3. Live: synthetic 9-слойный + codex 19-слойный (после license-чека codex
   образа), stop/start, rm.
4. Security review privileged-профиля dockerd (klorq_privileged.go уже dirty в
   nerdbox-source) — отдельный review по AGENTS.md §8.

---

## Этап 5. P-37 cp metadata

Зафиксировать явные limits (сейчас sanitize modes/ownership, reject
symlink/hardlink/special — это fail-closed и правильно):

- Тест: tar с xattrs/ACL → guest extraction игнорирует, не падает.
- Документ: `cp` не сохраняет ownership/xattr/sparse; sbx-parity не заявлен.
- Решение D8: sanitize (текущее) vs partial preservation — рекомендация:
  оставить sanitize, заявить documented gap (безопасность важнее parity,
  AGENTS.md §1).

---

## Этап 6. P-39 command families (локальный subset)

Очередность по ценности/цене:

| Команда | Объём | Зависимость | Примечание |
|---|---|---|---|
| `env` | S | — | список/инспект env sandbox (P-10 extension) |
| `attach` | S | exec PTY (есть) | re-attach к detached session |
| `settings` (D2b) | M | D2 | daemon settings: dns-upstream, default profile, resources |
| `template` | M | kits (3.3) | template = сохранённый create-spec |
| `volume` | M | P-06 | guest volume ls/inspect/grow |
| `daemon` | S | — | daemon status/logs/restart-запрос |
| `mcp` | L | D4 + gateway | MCP gateway: allowlist stdio/SSE, approval flow |
| `ttl`/`move`/`reset` | M | cloud/containers | local subset или defer |
| `tui` | L | L21 (vetka есть: `feature/L21-cli-tui-dashboard`) | dashboard |
| `skills`/`setup` | defer | — | cloud/Onboarding |

`settings` (D2b) приоритетнее прочего — закрывает P-02 default DNS:

```toml
# ~/.config/klorq/settings.toml (daemon читает; org policy приоритетна)
dns_upstream = "https://dns.example/dns-query"  # или host resolver
default_policy_profile = "deny-all"
default_resources = { cpus = 0, memory_mib = 0 }  # 0 = host-derived (D3)
```

Acceptance: `ksbx settings set dns-upstream …` → daemon reload без рестарта,
`diagnose` показывает effective settings.

---

## Этап 7. M7 release gates

- [ ] Clean-room rebuild rootfs из pinned recipe (PARITY: open).
- [ ] SBOM (`go list -m all` + syft) и license-check каждого модуля и каждого
      agent-образа (kimi: license не декларирован — documented; dsh: прочитать).
- [ ] Signed tags + reproducible build проверка (digest совпал при повторной
      сборке).
- [ ] Полный parity-аудит прогон против `sbx v0.50.1` по чеклисту PARITY.md,
      evidence manifest.
- [ ] Security review: D6 privileged profile, D4 broker, gateway fail-closed
      paths (positive control для каждого deny).
- [ ] Release notes: migration notes, known gaps (UUID IDs, `-v` cloud-only,
      HTTP policy, TUI preview).

## Порядок исполнения (итог)

1. D2 policy v2 (этап 1) → 2. D2b settings (P-02 default DNS) → 3. D4 secrets
   (этап 2) → 4. D5 agents incl. dsh (этап 3) → 5. GPT fix + D6 review (этап 4)
   → 6. P-37, P-39 локальные команды (этапы 5-6) → 7. M7 (этап 7).

Д6 guest Docker Engine core (P-06) и D7 ports уже закрыты и выпущены; они не
в этом списке, кроме GPT-fix и security review.
