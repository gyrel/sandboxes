# Единый план исполнения: локальная microVM-изоляция Rheic

> **Owner update, 2026-11-16:** The temporary project rule in `AGENTS.md`
> permits merging PRs after mandatory CI passes without a separate owner
> approval or PR review, and permits isolated, owned VM tests within the
> assigned task. Earlier approval requirements below are historical where
> they conflict. M7 security gates and product consent requirements remain.

Дата обновления: **2026-11-14**. Release/M7 факты сверены с `PLAN.md`, текущими draft PR и свежими runtime acceptance; исторические execution notes ниже сохранены как журнал.
Baseline: Docker `sbx v0.50.1` (`ddb0268d…`), macOS 27 ARM64. Продукт — Rheic,
canonical CLI — **`rsbx`**, организация `rheic`, Go namespace `github.com/rheic/*`.

**Актуальное решение владельца от 2026-11-13:** цель — клон isolation boundary
Docker Sandboxes, а не Docker как продукт. В scope входят отдельная microVM/kernel
на sandbox, явные workspace shares, отсутствие host Docker socket, host-enforced
network policy, brokered credentials, cross-sandbox isolation и надёжный VM
lifecycle. Docker Engine/Compose внутри guest, Docker CLI surface, 11 built-in
agents, kits/skills parity, cloud и governance не являются требованиями этого
release, если только конкретный компонент не нужен для доказательства самой
изоляции. Сохранять собственный `rsbx` UX. Не ослаблять fail-closed и approval
инварианты ради совпадения с baseline. Старые full-product parity этапы ниже —
исследовательский журнал, не поддерживаемый legacy Rheic surface; исполнять
только isolation-relevant части и не сохранять прежние CLI/API/config/storage
контракты ради совместимости. При alpha-breaking migrations сохранять данные
явным forward-only способом с backup.

Документ остаётся единым заданием для агента-исполнителя и заменяет прежние
`PARITY-REMAINING-PLAN.md` и `D6-GPT-MULTILAYER-FIX.md`; выполненные этапы повторно
не реализовывать. При расхождении применять `AGENTS.md`, затем актуальную сводку `PLAN.md`;
исторические заметки этого документа не переопределяют текущий release status.
Источники фактов: `docs/PARITY.md`, `docs/REVERSE-ENGINEERING.md`,
`docs/PARITY-BATCH-2026-11-01.md`, `docs/SECURITY-REVIEW-2026-11-01.md`,
`docs/HANDOFF-2026-11-02.md`, `docs/ADR-0001-http-policy-proxy.md`,
`docs/ADR-0002-vsock-proxy-channel.md`.

## 1. Цель и критерий завершения

Цель — локальное изоляционное поведение, наблюдаемое у Docker Sandboxes, без
копирования проприетарного кода и брендинга. Нужны одинаковые security-relevant
границы и результаты общих положительных/отрицательных fixtures на pinned
`sbx`; parity команд, Docker Engine и cloud не требуется.

Isolation release считается готовым только когда:

1. Для каждого поддерживаемого host/runtime есть доказательство собственного
   guest kernel на sandbox и negative controls на host/VM boundary, workspace,
   network, credentials и cross-sandbox isolation.
2. Lifecycle и fault matrix подтверждают безопасное восстановление и cleanup
   только owned ресурсов; неподдержанные пути fail closed.
3. Docker `sbx` isolation scenarios проходят side-by-side на той же версии,
   ОС/архитектуре с сохранённой identity/evidence; неприменимые Docker product
   features не блокируют isolation release.
4. Нет permissive fallback или секретов в SQLite/log/argv/snapshot/evidence.
5. Пройдены M7: воспроизводимые и подписанные релизы, SBOM/NOTICE, upgrade/
   rollback, полный fault matrix и независимый security review.

Cloud, governance, Docker Engine parity and the Docker built-in agent catalog
are deferred/out of scope for this release. At least one controlled guest
workload is sufficient to validate the isolation contract; it does not imply
general agent compatibility.

## 2. Проверенное состояние и ближайшие release gaps — 2026-11-09

### Свежий runtime checkpoint — 2026-11-14

Daemon M2.2 candidate: `sandboxes-daemon` branch
`feature/M2.2-managed-containerd-private-namespace`, head
`6c08ea1dbaf30194ade12fcac4818795cf6bd773`, draft PR
[#93](https://github.com/rheic/sandboxes-daemon/pull/93). Linux starts managed
containerd in an owned private mount namespace and rotates fresh socket/config
generations. The opt-in Ubuntu 24.04 ARM64 QEMU/Lima acceptance exercises one
Alpine Nerdbox guest across managed containerd child SIGKILL/restart and daemon
service detach/reattach, verifies guest exec and task continuity, and removes
only the unique test task/container. Cleanup was fixed to wait for STOPPED and
remove while attached. A rootless negative control passed as `nobody` with
`CapEff=0`: `CLONE_NEWNS` returns `EPERM` before any launcher child runs. Full
Go 1.27.4 race suite, vet, strict golangci-lint (0 issues), govulncheck, tidy,
format and cross-builds pass on the local candidate. Follow-up bounds managed
binary version probes by five seconds and 64 KiB, including when a child keeps
the output pipe open, and sets the containerd namespace explicitly in the
adapter. Hosted run `43594660690` passes all 12 required checks (attestation
skipped by workflow condition); prior run `43504386586` also passed. This
verifies rootless refusal, not rootless workload support.

Runtime M2.2 candidate: `sandboxes-runtime` branch
`feature/M2.2-containerd-bundle-no-xdev`, head
`b2506f065077c809e7a045be754df9e82043cc35`, draft PR
[#40](https://github.com/rheic/sandboxes-runtime/pull/40); hosted run
`43595202601` passes all 12 required checks. The updated pinned
containerd v2.4.2 patch preflights
the whole bundle and work tree, checks again after quarantine rename, and uses
the same non-mutating preflight for direct tree cleanup. Failed work cleanup
leaves the bundle available for retry, and a missing bundle can clean its
expected orphan work directory. Tests now cover mounts in
`bundle/mounts/0`, file bind mounts, raced mounts after rename, direct cleanup
preservation and work-cleanup retry. The full Linux ARM64 containerd runtime
package test binary passed with `-count=2` in an owned Ubuntu 24.04 ARM64 Lima
VM, including the orphan-work/missing-bundle recovery control. Two clean pinned
builds were byte-identical. The exact patch, binary and log hashes are in PLAN.md.
Prior heads `cacc4bc15cdea33b9c336b6f59a66df6f86e8dec` and
`8a0808898bd230b198347a368a3dddc471ba23c6` passed their respective hosted CI
runs `43572537249` and `43594677853` (12/12 each).
These are Ubuntu 24.04 ARM64 Lima/QEMU VM results hosted on macOS with nested
KVM, not native Linux acceptance. The daemon PR still does not install or
enforce the patched artifact; the package candidate remains unsigned and no
trusted digest or attestation is verified at runtime.

Still open for an isolation release: native Linux host acceptance; supported
rootless workload implementation or owner-approved unsupported status; Darwin
VM/task lifecycle and cleanup acceptance; daemon consumption plus
fail-closed artifact digest/provenance enforcement (security contract decision
is pending owner input); same-version Docker `sbx v0.50.1` isolation scenario
matrix on each claimed host/runtime; full fault/upgrade/rollback evidence; and
independent M7 security review. The owner said they will perform the independent
review tomorrow. Keep both PRs draft and do not merge, tag, or publish until
applicable gates are satisfied. Cloud, Docker Engine/Compose guest support,
full Docker CLI/agent catalog, Windows WHP, and governance remain out of scope.

Local baseline availability check on 2026-11-14 confirmed `/opt/homebrew/bin/sbx`
is pinned Docker Sandboxes v0.50.1 (SHA-256
`a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`), but
`sbx ls` and the uniquely named no-workspace `sbx create` were rejected because
the local CLI is not signed in. No baseline sandbox was created; the live
side-by-side matrix remains unrun. Read-only version/auth log:
`/private/tmp/rheic-sbx-baseline-auth-20261114.log`, SHA-256
`86733d203391201485a44be2bf0692106e1e65d6c7c91ae37788d489be8bbbd9`.

Финальные локальные release candidates находятся в отдельных чистых worktree:
API `.24` (`06a2ed356221fb9f285904ab35104c3e1a247bf0`), SDK `.22`
(`ba15e251e33448131a48a56ede25a2f78c21b8d0`), daemon `.50`
(`6d21f3a25da538565744f700aebf3e482b1fe223`) и CLI `.43`
(`f1da820a6deaff75a79c99e1afca7a990ded2d3c`). Downstream `go.sum` теперь
содержит hashes точных API/SDK module archives. Кандидаты проверены с
`GOWORK=off`: все четыре прошли fresh Linux ARM64 race suites, module verify,
tidy-diff и module inventory. Evidence и SHA-256 находятся в `PLAN.md`.
Финальный CLI дополнительно прошёл vet и strict lint (0 issues). Изменения
пока локальные; hosted CI по тегированным исходникам не запускался.

MCP security remediation завершена в daemon `.50` и совместимых API/SDK/CLI
кандидатах: статические legacy `headers` не принимаются, schema v1/v2 мигрируется
до запуска RPC, managed backups очищаются, credential values должны идти через
host vault. Alpha migration удаляет прежние значения заголовков, включая
безвредные; это явно согласованное владельцем изменение, но требует внимания
операторов при обновлении.

M7 release gate остаётся fail-closed. Все восемь окружений требуют reviewer,
запрещают self-review; `v*` creation rulesets имеют ноль bypass actors.
Environment-level `M7_EXTERNAL_SECURITY_REVIEW_APPROVED_COMMIT` не задан ни в
одном репозитории. GitHub отклонил встроенную Actions integration как
неподходящего actor (HTTP 422). Для автоматического создания тегов нужен
установленный и разрешённый eligible GitHub App; кроме этого, нужны независимое
review точных SHA, exact-SHA approval и hosted CI. Не восстанавливать
OrganizationAdmin bypass. Подробные live evidence и residual risks — в
[PLAN.md](../PLAN.md) и
[security review](SECURITY-REVIEW-2026-11-07.md).

Linux evidence включает Ubuntu 24.04.5 ARM64 Lima guest на macOS-хосте, nested
KVM pinned Alpine task smoke, свежие race/module checks и P-04 service-level
Create/Exec/Stop/Start/revoke/Delete acceptance с синтетическим Secret Service
credential. Последний прогон прошёл только с root daemon, rootful containerd и
временным root-owned keyring (`PLAN.md`, 2026-11-10 addendum). Он не закрывает
native Linux host и обычный пользовательский режим: user daemon не может читать
root-owned containerd snapshots/FIFOs, rootless EROFS не имеет доступа к loop
device, а запуск daemon от root не подтверждает доступ к пользовательскому
D-Bus vault. Не добавлять sudo-wrapper или расширение device permissions без
least-privilege дизайна и review. Linux shim/build worktree ещё не входит в
daemon `.50` tagged dependency graph. Loader precedence (PATH before
`LIBKRUN_PATH`) требует отдельного security решения владельца; не менять его
молча. Same-version `sbx v0.50.1` isolation cases, сетевые крайние случаи и
fault matrix остаются открыты. Windows WHP остаётся целевой локальной платформой,
но неподтверждённой; не включать её в supported release до native acceptance.
Cloud tenant, полный Docker-product parity и governance/M8/M9 исключены из
текущего release scope.

На финальных кандидатах daemon `.50` и CLI `.43` Go/Linux ARM64 бинарные сборки,
повторённые в одном и том же Go 1.27.3 окружении с отключённым VCS stamping,
совпали побайтно. Это подтверждает same-environment repeatability Go-бинарей,
но не нативной libkrun/kernel/rootfs-связки и не provenance полного bundle.
Evidence: `/private/tmp/rheic-linux-reproducible-go-builds-20261110.log`, SHA-256
`bd3d6652a62fed7ec2abd5f0c374c578a7e30af35dd97dfaf77d588afa5131df`.

**Следующие gaps по приоритету:**

1. Закрыть M7: eligible GitHub App, independent human review точных кандидатов,
   exact-SHA approval и зелёный hosted candidate CI. После этого отдельно
   разрешить публикацию по правилам репозиториев.
2. Подключить Linux shim/build к daemon release dependency graph; определить
   least-privilege доступ к rootful containerd snapshots/FIFOs и пользовательскому
   vault; затем провести обычный-user и native Linux host/runtime lifecycle
   acceptance с изолированными owned ресурсами. Проверить loader конфликтный
   PATH только после решения по security contract.
3. Провести side-by-side isolation matrix с Docker `sbx v0.50.1`: per-sandbox
   VM/kernel, host/workspace boundary, network policy and bypass controls,
   credential boundary, cross-sandbox isolation, lifecycle and failure cleanup.
   Не расширять сравнение на Docker CLI, Engine/Compose, agents, kits или cloud.
4. Закрыть оставшиеся fault/reproducibility/provenance gates и platform evidence.
5. Cloud/governance M8/M9 и остальные full-product P-01…P-39 gaps отложены и
   не блокируют текущий локальный isolation release.

Статусы ниже исторического снимка на 2026-11-06 сохранены для контекста; выше
указанная сводка и `PLAN.md` отражают текущее состояние.

## 2.1 Историческое состояние на 2026-11-03

Поздние execution notes ниже описывают последовательность изменений, а не
текущий status ledger.

**Policy RPC train + TUI slice 2026-11-06:** слиты и протегированы
API [#15](https://github.com/rheic/sandboxes-api/pull/15) → `v0.0.17`
(RefreshPolicies/ResetGlobalPolicy RPC), SDK
[#15](https://github.com/rheic/sandboxes-go-sdk/pull/15) → `v0.0.17`
(curated Refresh/ResetGlobal), daemon
[#48](https://github.com/rheic/sandboxes-daemon/pull/48) → `v0.0.35`
(refresh re-applies effective policy к running sandbox'ам через live-update
path; reset удаляет stored global rules + profile и применяет live,
sandbox-rules не трогает), CLI
[#47](https://github.com/rheic/sandboxes-cli/pull/47) → `v0.0.38`
(`policy refresh`/`policy reset --force`/confirmation; `policy approval`
остаётся fail-closed). CLI
[#48](https://github.com/rheic/sandboxes-cli/pull/48) → `v0.0.39`:
интерактивный TUI — create-flow (`n`: форма name/agent/image/profile/
workspace с валидацией, submit через SDK), `s`/`x` start/stop с проверкой
состояния, `d` confirm-delete (force для running), `a` attach-hint;
fake-screen/fake-SDK тесты. Все post-merge main CI зелёные. Ограничения:
attach-интеграция в TUI и PTY-live-smoke не выполнялись; approval flow
открыт.

**CLI parity slice 2026-11-06 (P-14/P-22):** CLI PR
[#46](https://github.com/rheic/sandboxes-cli/pull/46) слит, tag `v0.0.37`.
Три slice'а по baseline-захватам pinned `sbx v0.50.1` (help + `settings ls
--json`, 49 записей, evidence `/tmp/rheic-research-cuu2th`): (1) `rsbx
diagnose` — 4 секции (INSTALLATION/PLATFORM/STORAGE/CONNECTION), 18
градуированных проверок со сводкой pass/fail/warning/skip, exit 1 при fail
(daemon unreachable, socket, auth); (2) `rsbx settings` — полный каталог 49
Docker-ключей + 4 Rheic-расширения, evaluated value/source/default/type/
restart/description, type-aware set/unset (bool/int/json/string), unknown
keys rejected, unconsumed keys round-trip как overrides; (3) `rsbx policy
log` читает gateway audit JSONL (`EgressDecision`) с фильтрами
sandbox/--type/--limit; `policy inspect RULE_ID|SANDBOX`; `policy
refresh/reset/approval` — честные fail-closed заглушки (нужны daemon RPC).
Bilingual docs/site обновлены, `dev.sh check` прошёл. Все 11 CI jobs зелёные
(фиксы: Sysctl только darwin, disk-space проверки по ОС, Windows skip для
perm-теста). Это surface/unit evidence; live side-by-side и daemon RPC для
refresh/reset/approval открыты.

**Актуальная дельта на 2026-11-06 (вечер):** решение владельца: до завершения
полной реализации merge разрешён при полностью зелёном CI без ожидания
review (независимый security review и финальный review переносятся на
post-implementation milestone; зафиксировано в `AGENTS.md`). Release train
проведён: слиты API #14 → tag `v0.0.16`; runtime #29 → `v0.0.23` (compress
v1.20.2 приехал с #29; PR #30 закрыт как superseded); daemon #45 и #47 →
`v0.0.34` (PR #46 superseded); SDK #14 → `v0.0.16`; CLI #42, #43, #44, #45 →
`v0.0.36`. Все post-merge main CI зелёные; daemon и CLI проверены standalone
`GOWORK=off` против опубликованных тегов. Открытых PR нет. Dynamic secret
sources (`--ref`/`--command`) теперь выпущены end-to-end (API v0.0.16 → SDK
v0.0.16 → daemon v0.0.34 → CLI v0.0.36); Windows-фикстура ожидания в тесте
daemon заменена с `timeout` на `ping`. Это реализация по synthetic/unit
evidence; live provider acceptance, platform runtime acceptance и независимый
review остаются открытыми.

**Актуальная дельта на 2026-11-05:** API и Go SDK PR #13 слиты и теги
`v0.0.15` опубликованы; CLI PR #40 слит. Daemon PR #41–#43 слиты: Docker Hub
broker теперь включает pull и registry upload flow, OpenAI OAuth добавлен.
Это реализация, не production parity: owned-VM registry pull/push, другие
registries и независимый security review не пройдены. По письменному запросу
владельца после проверки зелёного CI также слиты runtime PR #28, daemon PR #44
и CLI PR #41; post-merge main CI для всех трёх прошёл. Они включают
multi-service proxy routes, DNS/CIDR enforcement, vault/index rollback и запрет
`${secret:service}` в guest env. Локальный bounded security self-review и
focused race checks прошли; они не заменяют независимый review. Полные M7
gates, Linux KVM и Windows WHP по-прежнему открыты.

Инфраструктура и релизы:

- Организация `rheic`, все 8 репозиториев public, namespace
  `github.com/rheic/*` в module paths (проверено на тегах). CLI binary `rsbx`.
- Последние опубликованные module tags: API `v0.0.14`, core `v0.0.11`, gateway
  `v0.0.13`, runtime `v0.0.22`, SDK `v0.0.14`, daemon `v0.0.32`, CLI
  `v0.0.34`, guest `v0.0.4`. Daemon #35/#36 и CLI #39 merged; root Mach-O
  helper удалён из daemon.
- Runtime PRs [#24](https://github.com/rheic/sandboxes-runtime/pull/24),
  [#25](https://github.com/rheic/sandboxes-runtime/pull/25) и
  [#26](https://github.com/rheic/sandboxes-runtime/pull/26) слиты после полного
  green CI, включая Windows Build/Test: WHPX launch argument checks, pipe ACL
  positive/negative tests и cleanup после аварийного выхода QEMU. Это тесты
  scaffold, не интеграция Windows VM в production backend. Открыт upstream gvproxy PR
  [#765](https://github.com/containers/gvisor-tap-vsock/pull/765) (bearer
  auth для services mux и защищённый egress-policy reload): DCO и Packit
  matrix зелёные; ждёт maintainer `approved`/`lgtm` labels и финального
  OpenScanHub результата.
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
  helper, host broker с keychain credential; секреты нельзя передавать через
  guest env/argv. Поддерживаются host-only/all-sandboxes/named scopes, несколько
  service routes, revoke, restart recovery; macOS live acceptance 2026-11-03
  (CLI lifecycle). Service proxy проверяет DNS/CIDR policy на resolved IP в
  ожидающем merge PR #44; production DNS/TLS egress и независимый review
  остаются открытыми.
- Docker account: `login` (device OAuth + one-time-code handoff + браузер,
  `--username/--password-stdin` PAT), `logout` (revoke + scoped cleanup),
  `login --status`. Registry credentials — отдельная surface.
- TUI: read-only dashboard (tcell v3, брендинг), `template ls/inspect`,
  `kit ls/inspect` + `--kit FILE` (локальные kits, host-side git seeds),
  `daemon status/start/stop/restart/log-level`, `settings ls/get/set/
  unset` (малая матрица ключей), `secret set/ls/rm/import`, `agents`,
  `diagnose` (4 секции), `completion`, `version` (client/server).
- Docs: билингвальный MkDocs `docs/site/` (tracked), повторяемая сборка
  gvproxy/shim (same-host byte-identical), preflight pinned-source verifier.

Явные `unsupported`-заглушки (exit ≠ 0 — это правильно, не парити-заглушки):
`volume`, `env`, `mcp`, `move`, `ttl`, `setup`, `skills`; `template save/load/rm`;
`kit` — только `ls/inspect` локальных FILE-kits. Settings валидирует единицы
ключей против ~40 у sbx; `diagnose` — 4 секции против 17 проверок sbx.

Windows: host-слой слит и fail-closed (named-pipe DACL gRPC, state locking,
gateway Windows host, SDK pipe transport, CLI), WHPX/QEMU process owner +
защищённый virtio-serial pipe — scaffold. Strict cross-lint теперь проходит
для runtime Windows-кода; PR #24 добавляет проверки построения QEMU аргументов,
PR #25 проверяет ACL pipe, PR #26 — обработку выхода QEMU и cleanup.
**Windows ещё не поддерживается**: нет production `runtime.Backend`, гостевого
агента/control protocol, workspace transport, disk/image lifecycle и daemon
wiring; пакетный QEMU network channel остаётся отдельным security blocker.
Физический host acceptance не проводился.

Linux: UTM Debian ARM64 VM создана, установка гостя не завершена; KVM-адаптер
и platform evidence отсутствуют.

Standalone `GOWORK=off` checks для SDK/daemon/CLI после новых Rheic tags
прошли. В plan checkout остаются незакоммиченные bilingual landing/docs и
обновление `PLAN.md`; их docs build прошёл, они не заменяют продуктовые M7 gates.

M7 не закрыт: independent security review, подписи/notarization/provenance для
текущих артефактов (workflows готовы, пакеты не перепубликованы), clean-room
kernel/rootfs, installer upgrade/rollback, платформенные suite, финальный
side-by-side parity suite. L19-релизы (API `v0.0.29`, SDK `v0.0.27`, runtime
`v0.0.41`, guest `v0.0.8`, daemon `v0.0.74`, CLI `v0.0.64`) закрывают только
readonly shared-skills слайс и не закрывают M7 или общий isolation release;
readwrite, старт после рестарта daemon и native assets остаются явными
ограничениями.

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
   в отдельном evidence-каталоге. Обновить `docs/PARITY.md` и `PLAN.md` фактическим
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
| 0 | Brand-polish, tags, ledger/docs | process | logo/readme branches and local release candidates prepared; module candidates clean; public docs are a separate docs-only repository/branch | internal plan branch and public `origin/main` have no common ancestor; publish docs through a clean branch from `origin/main` |
| 1 | Network policy: IPv6, QUIC, ECH/DoH, filesystem rules, policy commands | P-02/P-03/P-21 | IPv6/QUIC are opt-in candidate/live-tested on macOS; full ECH/Retry controls, filesystem rules, full parity remain open | Linux/KVM and runtime fixtures |
| 2 | Secrets/OAuth, scopes/audit, fault matrix | P-04/P-38 | host vault and scoped proxy slices implemented; provider/account coverage and independent security review remain open | synthetic-only validation; reviewer/M7 |
| 3 | Registry pull/push broker | P-04/P-06 | owned-VM pull/push/redirect/realm controls passed; custom ports/IP literals and broader registry parity open | controlled VM/runtime matrix |
| 4 | Agents, models, skills, SSH | P-05/P-39 | shell/Gemini launch probes; read-only shared skills released and validated on macOS and Linux/KVM; readwrite and Git skills update deferred; remaining built-ins and same-version provider/runtime parity incomplete | safe provider fixtures and baseline comparison; readwrite security design |
| 5 | Kits/templates/env/volumes/clone | P-13/P-39 | env lifecycle implemented; clone/full schema/credential-scope runtime parity incomplete | same-version fixtures |
| 6 | MCP gateway | P-39 | typed host-vault headers in local API/SDK/daemon/CLI candidates; approval/policy executor remains fail-closed; no production trusted approval provider | independent review and policy design |
| 7 | Local CLI/TUI/diagnostics | P-14/P-22/P-39 | release candidate includes CLI/TUI logo; several parity command families remain unsupported or incomplete | API and security-dependent stages |
| 8 | Runtime depth and fault matrix | P-06/M7 | key network paths tested; 27+ layer and durable journal gaps remain | runtime design/evidence |
| 9 | Cloud control plane + TS SDK | P-39/M8 | not implemented | separate tenant and budget |
| 10 | Governance/audit | M9 | self-hosted MVP partial; filesystem/MCP/secrets org rules, offline behavior and multi-tenancy open | policy contract and multi-tenant design |
| 11 | Linux/Windows, installer, M7 | release | macOS install path and live evidence; Linux/KVM read-only shared-skills slice validated, including daemon-restart pin recovery; native Linux host/rootless, broader fault matrix and independent review open; Windows WHP remains deferred | platform-specific runners and external reviewer |

**P-13 environment CLI gate — 2026-11-07.** CLI PR #49 was rebased onto current
main as `0790ea4d4884ccaffd4d6654e4a708f247e547d6`, merged as
`cc74301b9fc00f3d0de652f2b1195615627df2dc`, and its post-merge main CI run
`42377058033` passed all 11 jobs, including Windows build/test, race, lint,
vulnerability scan and SBOM. Fresh standalone macOS checks also passed:
`GOWORK=off go test -race -count=1 ./...`, vet, tidy, strict lint (0 issues),
govulncheck (no findings), formatting and diff checks. Three 30-second fuzz
targets passed; raw logs and hashes are recorded in the task evidence under
`/tmp/rheic-env-lifecycle-20261107/`. Docker help captures for env
run/exec/rm are `/tmp/rheic-p13-sbx-env-{run,exec,rm}-help-20261106.txt`;
their hashes and behavioral limits are in `docs/REVERSE-ENGINEERING.md`. No
live VM was started, so this closes the CLI implementation slice only, not
runtime parity, credential bindings, complete schema, reconciliation, kits,
volumes, clone or host-command support. No tag was created.

После каждого этапа повторять side-by-side smoke и не переходить к cosmetic UX,
пока предыдущий security-зависимый путь не закрыт.

## Этап 0. Housekeeping: завершить brand-проход и привести документы к фактам

Оценка: 1–2 дня. Это разблокирует честный подсчёт parity и чистые ветки.

1. Во всех 8 модулях: закоммитить локальный brand-polish (LICENSE/NOTICE/
   README/settings на `chore/rheic-brand`), прогнать `make test check lint
   vuln` + `GOWORK=off go mod tidy -diff`, PR → merge → patch-теги в порядке
   зависимостей (API → core/gateway/runtime/guest → SDK → daemon → CLI).
2. План-репозиторий: закоммитить накопленные обновления `PLAN.md`, `docs/PARITY.md`,
   `docs/*`, удаление `klorq/`; добавить `docs/site/` в git. Legacy-модуль
   `rheic/` удалён 2026-11-13 после проверки ссылок: отдельный бинарь `rheic`,
   JSON state/runtime implementation, MVP guide и старый VM E2E больше не входят
   в активную ветку. Его прежние проверки остаются только исторической записью;
   acceptance выполняется по отдельным релизным модулям и их актуальному runtime.
3. Актуализировать `docs/PARITY.md` под факты 2026-11-03: P-04 broker выпущен
   (строки «released daemon remains fail-closed» устарели), rename в `rsbx`,
   обновить статусы P-01…P-39. EN/RU website now distinguishes state-only mode
   (no VM) from limited macOS ARM64 VM lifecycle, guest `dockerd` startup, and
   nested workload commands blocked by `unshare`; CLI/security/credentials
   guides use the same P-04 proxy limitations.
4. Исправить устаревшие снапшоты: шапка `PLAN.md` (строки 5–7 — теги `rheic`
   опубликованы, PR слиты), строка «Docker Engine blocked» в §2 (opt-in профиль
   выпущен; broad rootfs patch удалён — это разные вещи), статус ADR-0002
   (transport + broker выпущены; review открыт).

Acceptance: все модули на свежих тегах, рабочие деревья чистые, `docs/PARITY.md`
согласован с released-фактами, `docs/site` в git и `./docs/site/dev.sh check`
проходит.

Checkpoint 2026-11-06: the plan/docs/site portion is committed locally on
`docs/stage0-housekeeping`; `./docs/site/dev.sh check` rendered English and
Russian pages. `docs/site/` is tracked. Latest GitHub tags were inventoried as
API `v0.0.15`, core `v0.0.11`, gateway `v0.0.13`, runtime `v0.0.22`, SDK
`v0.0.15`, daemon `v0.0.32`, CLI `v0.0.34`, and guest `v0.0.4`. The eight
module roots are clean but point at historical branches, so this does not
replace standalone checks against current `main`/tags. Latest GitHub `main`
CI runs are green for all eight modules: API `42058379278`, core `41673177389`,
gateway `41673169790`, runtime `42079747812`, SDK `42059229093`, daemon
`42079977466`, CLI `42080000954`, guest `41700705848`. Core, gateway, and guest
latest recorded runs are from 2026-11-03; no fresh run was triggered. The
plan checkout has no configured Git remote, and `gh repo view rheic/sandboxes`
cannot resolve a repository, so this local documentation commit cannot be
published as a PR from the current checkout. Fresh standalone checks against
current module `origin/main` were run on 2026-11-06; runtime and daemon exposed
GO-2026-6865, and their v1.20.2 fixes are in green but unreviewed PRs #30/#46.
Do not mark Stage 0 complete until those fixes are reviewed, merged and tagged,
and a publishable plan-repository remote is available.

Site status sync 2026-11-06: EN/RU CLI and credentials guides state that
`rsbx env plan` is a static preview: no paths use the current directory and
optional user defaults, while explicit files/directories skip user defaults;
apply and lifecycle subcommands remain unsupported. Guides distinguish `run --env`
from declarative plan preview, and distinguish multi-service support merged in daemon
PR #41 from published daemon tag v0.0.32. Provider route PR #45 is still under
review. `./docs/site/dev.sh check` rendered both languages; raw output
`/tmp/rheic-docs-site-status-sync-final2-20261106.log`, SHA-256
`989bda95a5e11b3a35ca93b2c31d991cb984e4f0044a58d5c5977240bd5236ad`.

Fresh standalone audit, 2026-11-06: detached worktrees were made at current
GitHub `origin/main` for all eight modules; original user checkout branches
were not switched. `GOWORK=off make check test lint vuln` passed for API
(`a660fcb`), core (`4155a6d`), gateway (`9269e91`), SDK (`80657dd`), CLI
(`4c67cd4`) and guest (`b4e091e`). API `buf lint` and `buf generate` drift
check passed. Runtime main `b027665` and daemon main `96ca84f` both failed
govulncheck with reachable GO-2026-6865 in `klauspost/compress v1.20.0`.
The exact raw pre-fix scans are `/tmp/rheic-runtime-precompress-govuln-20261106.log`
(SHA-256 `0fd4411fa9f6e3a34ba02db2d47af447689dea0e2c92dfe8d99f604b6b3507d0`)
and `/tmp/rheic-daemon-precompress-govuln-20261106.log` (SHA-256
`849a751a8db0451199f2564402ecadef9fb358289fd4d8e76b669292fa644cd8`). Both
modules now pin `v1.20.2` in PR branches; standalone race/vet/lint/vuln/tidy
and Linux/amd64 + Windows/amd64 builds pass. Runtime PR #30 CI run
`42206547926` and daemon PR #46 CI run `42206545452` are green across all jobs,
including Windows tests, SBOM and fuzz smoke; review is pending. The fixes are
not in `main` or released tags yet. Post-fix standalone logs are recorded under
`/tmp/rheic-main-audit-{api,core,gateway,runtime,go-sdk,daemon,cli,guest}-20261106.log`.
SHA-256 by module: API `043cf59f9c091911c015c2ec3f676cdbe5451a8ca26ed8d6ba320b79b53a8607`,
core `69ffe55c6ebb71362f02c1864d8910e5d01626816ff6611c44866c459d7df729`,
gateway `fcb8d608c4e8217425236e38d6baf84e9e4836299179402e139efe715653c178`,
runtime `23b10b5163fccaf52291dca12655de3874bea6de9c1327910ad6f5055a9ee909`,
SDK `d17a61bd316beba260fce64f0a87b6a3a885b04e39d72e203b1d459c2c80cefd`,
daemon `fec6c71241e1f258e7b78a2bb9d59dfac22d041b1838892455cb2f8933970b43`,
CLI `9398ead993e970b28ac4b4dd27f3ea523408dd73140b6da2b7aefcbd41474e1f`,
guest `a63db42d5c3b84961238ca5491cb021886767eefcaa8c403000146a115590f9a`.
Fuzz logs: gateway policy `/tmp/rheic-main-gateway-policy-fuzz-20261106.log`,
gateway registry `/tmp/rheic-main-gateway-registry-fuzz-20261106.log`, runtime
manifest `/tmp/rheic-main-runtime-manifest-fuzz-20261106.log`, daemon OAuth
`/tmp/rheic-main-daemon-oauth-fuzz-20261106.log`, and CLI kit
`/tmp/rheic-main-cli-kit-fuzz-20261106.log`; all targets passed for 30 seconds.
SHA-256: gateway policy `767965923374111913a8120bee405a3e698dbf393cd0d698cf5606deb1ed16e1`,
gateway registry `88ed231f5d0c29e6a28fda5573c2e53a12cd93e1958298bdfb74d01cd06a9fd7`,
runtime manifest `179b123ccfc28442d7e44962929a9b3d8a61674894a52fffb3d72e63866b250b`,
daemon OAuth `c599a8497e45b0ad60649f980f39dc4de9c917f6c062789eb06591c2bc6a8496`,
and CLI kit `e9906c5d1558a529aafdd52e016e249f26937418f041216d1e7a620b4f94f0f5`.
This is static/module validation, not independent security review or platform
runtime acceptance.

Site preview update, 2026-11-06: EN/RU CLI documentation now includes
`env.projectDir`/`env.fileDir` workspace references and declared-port preview
limits. `./docs/site/dev.sh check` passed for both languages after the update.
Raw `/tmp/rheic-docs-site-plan-audit-20261106.log`, SHA-256
`fbd3b1b2d9f6576166fa983a9b2dc871eaa3a77cfdd09867da11d15a49b875ae`.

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

CLI parity follow-up (local worktrees, 2026-11-05): `secret set` now uses a
create-only RPC so concurrent non-force writes cannot replace an existing host
credential; `--force` uses the explicit overwrite RPC. `secret rm --all` removes
currently inventoried service secrets, registry credentials, and Docker/OpenAI
account credentials only after all inventories/statuses load successfully.
Custom-secret storage is unavailable and is explicitly excluded; a failure
during deletion may leave a partial result. API PR #13 contains the new RPC and
is green on CI but still awaits independent review; downstream SDK/daemon/CLI
changes are local and not released. This is source/unit evidence, not runtime
parity. Interactive credential selection, custom/placeholder deletion, and a
daemon-atomic all-credential transaction remain open.

1. **OAuth service secrets**: `secret set <service> --oauth` для baseline
   сервисов sbx (anthropic, copilot, cursor, devin, droid, github, google,
   groq, mistral, nebius, openai, openrouter, xai): PKCE loopback и/или device
   grant по документации провайдера, refresh/revoke, issuer/endpoint binding.
   Сначала synthetic provider, реальный аккаунт — только выделенный тестовый.
2. **`--ref` (1Password/AWS) и `--command` реализованы локально** в
   последовательных feature worktrees API/SDK/daemon/CLI
   (`feature/P-04-dynamic-secret-refs`): проверяемые `op://`/AWS ARN либо
   явная host-shell команда, host keychain source envelope, captured
   `OP_ACCOUNT`/`AWS_PROFILE`, изолированный временный cwd, урезанный env,
   timeout, bounded output, cache/on-demand и очистка процесса/временных файлов.
   API/SDK contract bump до v0.0.16. API, SDK, daemon и CLI unit/race suites,
   vet и strict lint прошли; daemon также собирается для Windows/amd64, а
   тестовый пакет resolver cross-compiles; Windows environment test now checks
   preservation of standard profile/config/temp variables for provider CLIs.
   Это compile evidence, а не execution on Windows. Fuzz-тесты декодирования source и
   валидации reference прошли по 30 секунд каждый. Это source/build evidence:
   API PR [#14](https://github.com/rheic/sandboxes-api/pull/14) открыт; все 10
   CI jobs в run `42110026151` passed, независимого review пока нет.
   SDK/daemon/CLI commits остаются локальны, тегов нет.
   Live provider acceptance не выполнялся, а
   Windows process-tree поведение не подтверждено на Windows. `--command` запускает код с правами
   пользователя daemon и не изолирует его от host-файлов; документация
   предупреждает про writable mounts и helper files.
3. **Scopes и audit**: per-service method/path/query scopes (сейчас фиксированный
   upstream host); request-level audit (request ID, host, method,
   нормализованный path без query, decision, rule ID). Response total size cap
   покрыт тестами границы и потокового превышения (daemon PR
   [#37](https://github.com/rheic/sandboxes-daemon/pull/37) смержен после
   зелёного CI; остальные P-04 acceptance и независимый review открыты).
4. **Генеризация**: несколько services на sandbox (сейчас один); helper без
   зависимости от `/bin/sh`. Запуск helper напрямую с фиксированными argv
   реализован и смержен в runtime PR #27; daemon docs синхронизированы в PR #38.
   Проверка обнаружила PID 1 signal edge case: SIGTERM/SIGINT handler и
   bounded HTTP shutdown добавлены и смержены в daemon PR #39; Linux/arm64
   Docker race, vet и все GitHub CI jobs прошли. Несколько service secrets на
   sandbox реализованы в daemon PR #41; его Windows/Linux CI зелёные, но он
   открыт без review approval и не считается смерженным или security-reviewed.
   Поэтому acceptance для multi-service setup/revoke/fault поведения остаётся
   открытым до review и version-matched `sbx` проверки.
5. **Fault matrix**: kill daemon/broker/helper во время streaming/refresh;
   OS/power crash cleanup; production DNS/TLS egress (acceptance шёл через
   test-only dial override); cross-VM deny в production-конфигурации.
6. **OAuth account-flow интеграция**: refresh wiring, crash-safe rotation
   (процесс-краш во время ротации refresh-token).
7. **Independent security review** брокера (M7 gate) — после пунктов 1–6.

Dynamic-source checkpoint, 2026-11-06: local API, SDK, daemon and CLI branches
carry fixed-provider `--ref` and opt-in `--command` implementations. API and SDK
versions are bumped to v0.0.16 and downstream manifests consume those versions;
local builds use temporary workspaces because these tags are not published yet.
macOS/arm64 and Windows/amd64 daemon builds pass, and the resolver test package
cross-compiles for Windows. API/SDK/daemon/CLI builds, vet, strict lint and fresh
race suites pass; daemon source and route tests plus CLI flag tests ran. The
`FuzzDecodeSecretSource` and `FuzzValidateSourceReference` 30-second fuzz runs
also passed; raw hashes are recorded in PLAN.md. The CLI TUI was launched in a
PTY and exited cleanly on `q`; its daemon-unavailable screen is expected when no
daemon/socket is running. No provider credentials were accessed. This is not a
release, security review, or Docker runtime parity result. Remaining: branch
review/CI and dependency release train; provider-backed runtime behavior and
owned-VM authenticated-proxy acceptance against pinned `sbx`; exact
error/output comparison; Windows runtime validation; OAuth providers, scopes
and request audit.

Acceptance: synthetic provider на каждый адаптер; две owned VM (A —
authenticated response, B — placeholder/deny); секрет отсутствует в guest
env/rootfs/snapshot/log/SQLite; wrong host/SNI/redirect/cross-scope/revoked/
expired fail-closed; restart не дублирует запросы; audit без секретов; review
записан и учтён.

Security follow-up, 2026-11-06: a static review found dynamic-source cache
invalidation could race with an in-flight lookup and let a stale source
repopulate the account-only cache. Daemon commit `e494c00` keys cached values by
the normalized source fingerprint and invalidates all account fingerprints;
the regression test and full local race/vet/lint/vulnerability gates pass. The
same branch upgraded `klauspost/compress` to v1.20.2 after GO-2026-6865 was
reported. These fixes are unmerged; API v0.0.16 is unpublished and API PR #14
still awaits review, so downstream standalone CI remains blocked. Independent
security review is still required.

## Этап 3. Registry pull/push внутри guest Docker

Статус на 2026-11-05: на ветке daemon
`feat/P-04-registry-guest-integration` реализован synthetic-tested Docker Hub
pull **и push** протокол. Host-bound TLS forward path обрабатывает scoped
bearer challenge, manifest/blob reads, manifest PUT, OCI upload POST/PATCH/PUT,
ротацию upload `Location` и отмену только выданной upload-сессии. Транспорт
ограничен известными Docker Hub authorities, TLS SNI/HTTP Host проверяются,
адреса pin-ятся после policy/DNS-проверки; bearer и sentinel не должны уходить
на blob origin. Controlled Registry v2 fixtures покрывают pull/push сценарии
и отказы при неверном scope/repository, утечке auth, неизвестной или чужой
upload-сессии, foreign host/location и попытке удалить artifact. Свежие
standalone `GOWORK=off` race, vet, strict lint, govulncheck, module tidy и
Windows/amd64 test cross-compile прошли; raw evidence и хэши находятся в
`PLAN.md` (запись от 2026-11-05).

Это **не** live parity: owned-VM private pull/push, nested Docker build/run,
same-platform сравнение с Docker `sbx v0.50.1`, registries кроме Docker Hub,
credential fallback из Docker credential store, `--registry-auth-endpoint`,
и independent security review открыты. Официальная документация Docker
описывает host proxy для pull и push: Docker Hub использует `sbx login`, а
другие registries — scoped `secret set --registry`; host-only scope нужен для
pull kits/templates, all-sandboxes/named-sandbox — для гостевого pull/push.
Это документированный target; runtime поведение установленного `sbx v0.50.1`
остаётся отдельной проверкой. Ветка основана на daemon P-04 service-secret PR
и остаётся незамерженной до обязательного независимого review. Не монтировать
`~/.docker/config.json`, не передавать PAT/tokens в guest env/argv.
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

1. Pull handler на базе per-VM broker/vsock: `/v2/`-only, scope из validated
   method+URL, all-sandboxes/named grants; host-only остаётся запрещённым.
2. Streaming: bounded streaming с backpressure и request deadline;
   upload-session ownership, `Location` rotation и отмена только выданной
   upload-сессии реализованы для Docker Hub и покрыты fixtures. Ещё нужны
   controlled range/resume, aggregate/concurrency limits, большие и оборванные
   transfers. Каждый redirect и новый host требуют policy/auth decision;
   Authorization не пересылать на другой origin. `DELETE` выданной
   upload-session должен оставаться отделён от удаления manifest/blob.
3. Guest Docker config/live path: подтвердить, что daemon запускает `dockerd`
   с правильным host-bound broker route для pull и push; проверить private
   pull, `docker push`, `docker run` и `docker build` в owned VM. Fixture-level
   HTTP protocol сам по себе не доказывает работу полного guest Docker path.
4. Добавить поддерживаемые не-Hub registries: credential lookup по exact
   registry authority, same-host/built-in auth realms и отдельный allowlisted
   `--registry-auth-endpoint` с HTTPS/точным host+path binding; не отправлять
   credentials на challenge realm до проверки. Сверить Docker credential-store
   fallback и поведение kit/template pull/push.
4. large/chunked/interrupted/concurrent transfers; logout/revoke/restart.

Acceptance: controlled Docker Hub Registry v2 + auth fixtures и synthetic
cross-scope/wrong-realm/write-deny controls — **pass**. Остаются минимум два
controlled registry/auth configurations (Docker Hub + non-Hub custom realm),
public/private pull/push в двух owned VM; cross-VM/wrong realm/service/scope/
write-deny на живом datapath; `docker pull/push/run/build` без секретов в
inspect/log; Docker credential-store fallback; logout/revoke/restart; и
семантика добавления global grant после create, сверенная с тем же Docker
`sbx` version/platform. До этих проверок и independent review registry parity
остаётся **unknown**.

Production acceptance блокируют nested workload операции, которые сейчас
упираются в `unshare`, отсутствие owned private-image live pull и независимого
security review. Gateway source содержит DNS binding и TLS SNI enforcement,
однако это не заменяет live VM проверки. До них функция остаётся неподтверждённой
для production; не заявлять полную registry parity.

## Этап 4. Агенты, модели, skills, SSH (P-05/P-39)

Статус released CLI: available — shell, kimi (extension), codex; preview —
claude, copilot, devin, docker-agent, droid, gemini, kiro, opencode (+ dsh
extension); unsupported — cline, cursor. Локальная feature-ветка P-05 теперь
делает все 11 Docker built-ins launchable через `rsbx run` с закреплёнными
multi-platform образами и отдельным `rsbx agents list`; их статус остаётся
preview до provider-auth, owned-VM lifecycle и security acceptance. 2026-11-06:
на macOS arm64 live-прошли pinned Docker shell и Gemini CLI image launch через
CLI/daemon; Gemini version command прошёл с синтетическим invalid key override,
без provider call. `--rm` удалил оба sandbox. Полные P-04 synthetic service/
vsock acceptance также повторно прошли на owned VM. Это закрывает две image
launch/version fixtures, но не model auth/prompt или parity остальных агентов. Kimi/dsh остаются Rheic extensions. Остаток этапа: auth,
agent-specific prompt/lifecycle, image review и независимая security acceptance.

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
3. `kimi`/`dsh` — поддерживать как Rheic extensions (dsh UI loopback-only);
   absence декларированной лицензии у third-party компонентов — release/legal
   risk, не присваивать чужую лицензию.

### 4.2 Models, skills, SSH

- Models: provider/model config без записи секретов в settings, custom endpoint
  allowlist, local/hosted providers; GPU — явный `unsupported` до Linux NVIDIA
  runner.
- Skills: modes off/readonly/readwrite/import/list/rm/update, project-vs-user
  source, pinned content, approval; host user config не импортировать молча.
  Состояние 2026-11-19: `off`/`readonly`, host import/list/rm released;
  readonly проверен на macOS (private snapshot) и Linux/KVM (fd-pinned store);
  `readwrite` и Git `add/update` намеренно не поддерживаются.
- SSH: терминация на daemon (guest sshd не обязателен), host keys, managed
  `ProxyCommand`, forwarding по exact allowlist, cleanup; agent forwarding
  default как у sbx — отдельный security approval; editor integrations только
  через стабильный SDK.

Acceptance: агент становится `available` только после pinned-image E2E (version,
prompt fixture, auth, args, stop/start, cleanup); negative: unknown agent,
unpinned/unsigned image, auth missing; лицензии/NOTICE/SBOM на каждый образ.

## Этап 5. Kits, templates, environments, volumes, clone (P-13/P-39)

Статус: `kit ls/inspect` + `--kit FILE` (локальные kits, host-side git seed —
частично); `template` ls/inspect (save/load/rm — заглушки); `env plan` —
ограниченный preview; merged CLI PR #49 adds `env create/run/exec/rm` для
поддерживаемого подмножества (agent/name/workspace/ports/env/resources).
Credential bindings, reconciliation, full schema, kits integration and complete
runtime parity remain absent; `volume`/`--clone` отсутствуют.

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

Checkpoint 2026-11-06: captured pinned `sbx v0.50.1` `env` and `env plan`
help; it confirms plan/create/run/exec/rm, ordered environment-file inputs,
home defaults and approval before apply. Implemented a deliberately limited
`rsbx env plan [PATH...]`: explicit files/directories or no-argument current
directory plus optional user defaults, ordered merge, strict YAML field
validation, bounded input, path resolution and redacted environment key
display; `--name` overrides the preview name. Follow-up evidence from the Docker
v0.43.0 release notes confirms `${{ env.projectDir }}` and `${{ env.fileDir }}`
are supported in the pinned v0.50.1 baseline. The preview now expands these
references in primary and additional workspace paths, keeps `projectDir` tied
to the first explicit input (or working directory for default loading), and
resolves `fileDir` against each declaring file. Unknown references fail closed.
The pre-release Docker docs revision `a698d3a0e6363403d3fd300ac2815215d88758f5`
also confirms the port declaration fields and ordered list merging. Preview now
validates and displays declared sandbox/host ports, protocol and host IP; it
does not bind sockets and leaves omitted defaults explicit. Focused tests cover
merge order, user defaults, per-file paths and ports. It performs no daemon calls,
state reconciliation, approval, create/run/exec/rm, host commands, secret
resolution or file writes. The synthetic Docker runtime probe was rejected before process start because
the proposed cleanup command contained `rm -rf`; no fixture was created. Thus
this implementation is unit-tested parser/CLI behavior, not output/runtime
parity. Standalone `GOWORK=off make check test` passed on the feature branch;
strict lint and govulncheck passed; the existing kit fuzz target completed its
30-second smoke. Linux/amd64 and Windows/amd64 builds passed. CLI PR #43 is
open at head `87a1278`; default-path head `11d4bd4` passed CI run
`42201473935`, and the name-override head passed `42202070681`, both across all
11 jobs. Review is pending. Its parser rejects YAML aliases and bounds tree
depth/node count. The bilingual docs check also passed. The preview
remains partial and unpublished. Same-version behavior and the remaining
environment lifecycle still require evidence. Raw help identities and probe
limits are in `docs/REVERSE-ENGINEERING.md`. The environment-reference and port
preview follow-up is in the same PR; it does not close P-13 or establish
output/runtime parity.

Follow-up 2026-11-06: CLI PR #43 head `a80620f` adds the documented directory
references and static port preview. Local standalone checks, both cross-builds,
30-second fuzz runs and the English/Russian docs build passed. GitHub CI run
`42205492288` passed all 11 jobs, including Windows Test/Build and SBOM. PR
review remains pending; do not merge based on CI alone. Raw fuzz evidence is
`/tmp/rheic-p13-env-preview-fuzz-20261106.log` (SHA-256
`e9b809cb3f205ce21e51f84936aea10cda19945f35c1e61c300995170857ef75`).

## Этап 6. MCP gateway (P-39)

Статус: partial (API PR #16 has `MCPCall` + redacted `ListMCPServers`; CI green and review absent; SDK wrappers local-only; runtime and registry absent).
Remote HTTP, local stdio и OCI, static/dynamic registration,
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

Checkpoint 2026-11-07: API PR [#16](https://github.com/rheic/sandboxes-api/pull/16)
at head `9090c66` proposes `MCPCall` and redacted `ListMCPServers` at candidate API `v0.0.18`
(`v0.0.17` was published from main while the PR was open). Prior CI run
`42291440904` passed all 10 jobs; review is not recorded. The call request identifies sandbox,
registered server and tool and carries JSON arguments; it grants no authority.
Daemon-side registry resolution, policy checks, bounded validation and
approval remain mandatory. Generated bindings and protobuf contract tests
cover both RPCs. The contract caps arguments at 1 MiB and results at 4 MiB.
Standalone race, vet, lint, vulnerability, tidy and deterministic generation
passed; raw log `/tmp/rheic-api-mcp-repro-20261107.log`, SHA-256
`5bf169a5d7e7370800d65a904b16491fdea454b149a729f3122a0998982e381c`. CI run
`42294760288` passed all 10 jobs for this head; review is not recorded. SDK commits
`dbdf09d`, `39f6db3`, `533e1b2`, `5aaf360` and `a79911b` add local `Call`/`List`
wrappers and enforce those limits; race/static/vuln and Windows cross-build
pass with a temporary workspace replacement (raw log
`/tmp/rheic-sdk-mcp-repro-20261107.log`, SHA-256
`3ac729d499d118d93a027281a1cd9cc9497fd196575f8f747466a0caee59cc38`).
Standalone SDK `go mod tidy -diff` remains blocked until API v0.0.18 is tagged;
no SDK PR is open. SDK follow-up commits `50e8125` and `5f90237` raise the bounded client
gRPC receive cap to 5 MiB so a 4 MiB JSON response plus protobuf framing fits;
the daemon must use a matching bounded send cap. Tests accept exactly 4 MiB and
reject 4 MiB + 1 byte. Race/static/vuln and Windows cross-build pass with raw
log `/tmp/rheic-sdk-mcp-grpc-boundary-20261107.log`, SHA-256
`cadd75142ce9b507e25001aac2429cb65c33bbe9c96f34700be4a44ee282d05a`.
Docker
v0.50.1 has no `mcp call`, so that CLI is a Rheic extension. Daemon registry,
stdio manager, approval/policy and CLI remain absent. No runtime parity is
established. The proposed inventory omits the signed-in identity Docker help
says it displays; this remains a parity/security release blocker pending an
approved safe display contract and runtime comparison.

Dependency order is API #16 review/merge/tag, standalone SDK update and
PR/tag, then daemon-owned registration/persistence, stdio process manager and
approval policy, then CLI `mcp ls/call`. Docker also has registration and
load/unload/inspect/auth/remove flows; Rheic currently has no registry source,
so inventory/call cannot work end to end yet. Do not run host stdio commands
until restricted env/cwd, bounded lifetime/output, explicit approval and
process-tree cleanup pass tests. Same-version runtime comparison and
independent security review remain required before closing P-39/M7.

Docker CLI check against installed `sbx v0.50.1` on macOS/arm64 confirms the
environment command set is `plan/create/run/exec/rm`; there is no `env apply`
or `env ls`. Continue to use Docker's `create` as the provisioning operation,
and do not invent aliases unless the product plan deliberately changes.
CLI PR [#49](https://github.com/rheic/sandboxes-cli/pull/49) is merged at
`cc74301b9fc00f3d0de652f2b1195615627df2dc`; all 11 post-merge CI jobs passed
in run `42377058033`. Standalone checks and three 30-second fuzz runs passed.
No live VM was created; this is not full lifecycle parity.

## Этап 7. Полный local CLI, TUI и diagnostics (P-14/P-22/P-39)

Статус: 6 семейств — явные заглушки (`volume`, `move`, `ttl`, `setup`,
`skills` и часть MCP workflow); `env plan/create/run/exec/rm` реализованы
частично и merged в CLI PR #49; `template save/load/rm` — заглушки; `kit` — только `ls`;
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

1. **Linux KVM**: установлен Lima 2.3.0 с изолированным Ubuntu 24.04.5 ARM64
   guest; nested KVM boot и pinned nerdbox/containerd task smoke прошли
   2026-11-09 (details in PLAN.md). 2026-11-19 на `rheic-linux-kvm-20261109`
   прошёл полный read-only shared-skills e2e (live edits, removal, restart,
   stale-link cleanup) на released CLI/daemon/guest и runtime `v0.0.39`;
   обнаруженный virtiofs `EIO` исправлен bind-pin mount. Это не закрывает
   native Linux host/rootless или общий isolation release. Дальше: reproducible libkrun/libkrunfw
   pins, native Linux runner acceptance, runtime capability matrix, netns,
   Secret Service, path behavior и process cleanup; не переносить
   macOS-hosted VM evidence на native Linux.
2. **Windows WHP**: daemon `cmd/sandboxesd/buildBackend` currently hardcodes
   `ctr.NewBackend`; it does not select or own `whpx.Runner`. The WHPX package
   only builds QEMU args and owns a process/guest pipe; OCI image-to-disk,
   workspace, guest RPC, lifecycle integration, and a safe packet channel are
   absent. Production `runtime.Backend` на WHPX/QEMU (scaffold слит),
   guest-агент RPC по защищённому virtio-serial pipe, workspace transport,
   disk/image lifecycle, аутентификация пакетного канала QEMU (сейчас
   unauthenticated TCP — bearer защищает только services API), daemon wiring,
   native Windows CI для daemon/SDK/CLI (у gateway есть), физический host
   acceptance (решение владельца: реализация сейчас, тесты позже на железе;
   Apple Silicon VMs не заменяют WHP evidence).
   Docker's current install guide defines the supported local host as Windows
   11 x64 Intel/AMD with Windows Hypervisor Platform. QEMU documents
   `-netdev socket` as a TCP connection between virtual machines; its TLS
   examples cover character-device TCP, not this packet backend. Therefore
   adding `tls-creds` to the current `-netdev socket` argv is not an evidenced
   fix. The packet transport needs an authenticated design and positive/negative
   controls before any Windows backend may advertise networking. Sources:
   [Docker install requirements](https://docs.docker.com/ai/sandboxes/install/),
   [QEMU network backends](https://www.qemu.org/docs/master/system/qemu-manpage.html),
   [QEMU TLS coverage](https://www.qemu.org/docs/master/system/tls.html).
3. **Installer**: bundle раскладывает patched shim раньше stock на PATH
   собственного containerd; не менять существующую установку пользователя;
   upgrade/rollback/migrations с backup и interrupted-upgrade tests.
4. **Clean-room rebuild** kernel/rootfs/shim/gvproxy из pinned recipes: два
   build digest совпадают, build image digest pin (same-host
   byte-reproducibility для gvproxy/shim уже есть).
5. **SBOM/NOTICE** для Go modules и каждого agent image; license/vuln scan;
   неизвестные лицензии разрешать документированно.
6. **Signing/provenance** (частично закрыто 2026-11-07: daemon `v0.0.36` и CLI `v0.0.40` публикуют checksums+SBOM+SLSA provenance, проверено `gh attestation verify`; остальные модули и macOS notarization без Apple Developer ID остаются открытыми): signed tags/artifacts, macOS codesign/notarization,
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
| V-10 | Статус kimi/dsh/cline как Rheic extensions сверх baseline | этап 4 |

## 6. Сквозной набор тестов перед заявлением parity

```sh
# В каждом модуле — released tags и независимый CI
GOWORK=off go test -race -count=1 ./...
GOWORK=off go vet ./...
GOWORK=off golangci-lint run ./...
GOWORK=off govulncheck ./...

# Side-by-side: одинаковые owned fixture, нормализация только ID/port/time
rsbx run -d --name parity-<uniq> --policy-profile sbx-compat shell .
rsbx exec parity-<uniq> -- docker info
rsbx exec parity-<uniq> -- docker run --rm hello-world
rsbx ports add parity-<uniq> 127.0.0.1:0:8080/tcp4
rsbx policy ls --json
rsbx stop parity-<uniq>
rsbx rm parity-<uniq>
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
`docs/PARITY.md` и указания фактического released-tag либо unreleased статуса.


Follow-up 2026-11-06 (P-13 arguments): CLI PR #43 head `a140a16` validates the
Docker-documented argument declarations: exactly one of a default value or
`required: true`, and at most one of enum or RE2 pattern. Repeatable
`--env-args-file` inputs merge in order; repeatable `--env-arg` inputs override
them. Values are transient, redacted from preview and not retained in the
returned plan. Direct CLI argument values may appear in host process listings;
help and both localized guides recommend files for sensitive values.
`env.args` interpolation now applies once in supported YAML values; unquoted
substitutions retain YAML scalar typing, quoted and embedded substitutions
remain strings, escaped `$${{ ... }}` stays literal, and substituted content is
not expanded again. References in keys and within `args` declarations fail
closed. Invalid defaults in earlier files are rejected even when a later file
redefines the argument. Per-scalar and per-document expansion limits prevent
input amplification. Kit arguments remain unsupported. Standalone
`GOWORK=off make check test lint vuln`, Linux/amd64 and Windows/amd64 builds,
30-second `FuzzParseArgumentValues` (13,706,801 executions),
`FuzzInterpolateArgumentReferences` (14,588,319 executions), and
`FuzzDecodeDocument` (757,188 executions, no failures; throughput stalled for
part of the run) pass. Raw logs: `/tmp/rheic-p13-env-args-fuzz-20261106.log`
(SHA-256 `602ec272f53a1ec9c02e60eb894145873666e438ee79a51db463a90078e36db3`),
`/tmp/rheic-p13-env-args-interpolation-fuzz-20261106.log` (SHA-256
`a6b6cdf53694e6d17a0fc459e5ce827b99ed7f1dc0ddbc567f5eecfeb94af639`), and
`/tmp/rheic-p13-env-args-decode-fuzz-20261106.log` (SHA-256
`f24f9dd87be3191f717fe119ce7bde1157e145b374c70eef7d422f1e39974fa8`). The parser now uses two bounded passes: it validates argument declarations,
records SHA-256 identities, resolves values, then reopens each source and aborts
if its contents changed. Combined input is capped at 32 MiB and declarations
at 20,000; argument defaults and values are cleared from transient maps before
return. Commit `6bcbc3e` passed CI run `42212554281` across all 11 jobs,
including Windows Test/Build and vulnerability/SBOM jobs. Local race/vet/lint
and cross-builds pass; local govulncheck could not reach `vuln.go.dev` due DNS,
so the successful CI vulnerability scan is the available current evidence. PR
review remains required.
None of these checks validates apply/approval, stale-plan behavior, or runtime
parity.


Follow-up 2026-11-06 (directory references): CLI PR #43 commit `9004356` now
expands `${{ env.projectDir }}` and `${{ env.fileDir }}` in any supported YAML
value, in the same pass as `${{ env.args.NAME }}`. This avoids re-expanding
reference-shaped text that came from an argument value. Directory references in
YAML keys and argument definitions are rejected; unknown and malformed
`${{ env.* }}` expressions fail closed, while `$${{ ... }}` remains literal.
Tests cover interpolation outside workspace fields, workspace arguments, escaped
literals and invalid references. Full race/vet/lint, both cross-builds, tidy,
bilingual docs build and the 30-second environment-reference fuzz run
(14,090,174 executions) pass. Raw log `/tmp/rheic-p13-env-refs-fuzz-20261106.log`,
SHA-256 `4a635f1396a7dc020e4f55dbab05c311dcab97f4fea08e38da0d4a0d21cc6517`. Official Docker `sbx-releases` tag `v0.42.0` (commit `bdfd32b`) documents
environment args and `${{ env.args.NAME }}` before the pinned v0.50.1 baseline;
the pinned v0.50.1 help capture confirms `--env-arg` and `--env-args-file`. The
Docker v0.43.0 release notes document the directory references. CI run
`42231986885` passed all 11 jobs for `9004356`; commit `8e066ea` changes syntax
validation to a linear pass, and CI run `42232424708` passed all 11 jobs,
including Windows Test/Build, SBOM and vulnerability scan. PR review remains
required. This is still a static subset, not runtime
output parity.


Follow-up 2026-11-06 (bounded interpolation): commit `8e066ea` changes reference
syntax validation from nested matching to a single ordered scan, avoiding
quadratic work on a near-limit scalar containing many `${{ ... }}` tokens.
Focused tests, strict local lint and the pinned golangci-lint v2.14.0 pass. The
preceding head `9004356` passed CI run `42231986885`; current head `8e066ea`
passed all 11 jobs in CI run `42232424708`.

Follow-up 2026-11-06 (argument input bounds): commit `7e5d168` caps the
combined `--env-args-file` and `--env-arg` input at 8 MiB and the merged set at
20,000 values. This prevents an arbitrary number of individually bounded
argument files from accumulating without limit. Regression tests cover the
combined-byte and value-count limits. Full race/vet/strict lint/govulncheck,
tidy, Windows/amd64 build and test-package compile passed. A 30-second
`FuzzParseArgumentValues` run completed 12,929,649 executions; raw log
`/tmp/rheic-p13-env-args-bounds-fuzz-20261106.log`, SHA-256
`a379a7dd800ce2130d2cfc4d5150d2856683feb4fd6bed2ccbf565e7113b8b95`.
CI run `42233593858` passed all 11 jobs for `7e5d168`. PR review and runtime
parity remain open.


Follow-up 2026-11-06 (preview redaction): security review found that an `env.args` value interpolated into visible metadata could bypass output redaction. CLI commit `57a0dd0` tracks taint through name, agent, workspace, port and sandbox-option preview fields and masks affected fields; regression coverage asserts synthetic values are absent from stdout. Full local race/static/vulnerability checks, Windows cross-builds and CI run `42235592810` passed. PR #43 is still open awaiting review; this does not close runtime parity or lifecycle behavior.


Fuzz follow-up 2026-11-06: commit `aa9bfdd` exercises preview redaction-reference scanning from `FuzzDecodeDocument`. The 30-second run completed 532,071 executions without failures, but throughput stalled for part of the run. Raw log `/tmp/rheic-p13-env-redaction-fuzz-20261106.log`, SHA-256 `8e4047adbc4850ef6bcc80d81aa510224e3a967c6b3b059a45820e4f5b2ea467`. CI run `42236268906` passed all 11 jobs. Investigate the local throughput stall before making performance claims.


P-05 internal review follow-up (2026-11-06): daemon PR #45 head `e893d89` received a bounded maintainer security pass across fixed upstreams, credential scope, per-sandbox route tokens, host header replacement, domain policy and resolved-address authorization. No confirmed defect was found. Local race/static/vulnerability checks, Windows/amd64 build/test-package compile and policy positive/negative controls passed; raw logs and hashes are recorded in `PLAN.md`. CI run `42188431974` is green. No provider endpoint or `sbx` runtime comparison was exercised; this is not independent review or M7 sign-off.


Follow-up 2026-11-06 (P-13 kit v3 descriptors): CLI PR
[#44](https://github.com/rheic/sandboxes-cli/pull/44) (`18422b3`, ветка
`feature/P-13-kit-v3-descriptor`) добавляет распознавание Docker kit v3
источников: dispatch по `schemaVersion: "3"` / `# syntax=docker/sandbox-kit:3`
и layout `<kit>/<kit>.yaml` (v2 `spec.yaml` и Rheic kits сохраняют
поведение). Strict decode и валидация публичного sandbox-kit-spec grammar:
top-level fields, capability entries и одноуровневые groups (формат
type, duplicate/singleton arity, network-policy@1/@2 exclusivity), args
(mutexы, RE2), provides/requires/integrates/conflicts (грамматика имён,
constraint operators, literal-only constraint fields), sets (published refs,
sha256 digest), NUL, declared-arg checking для `${{ kit.args.X }}`. `rsbx kit
inspect` печатает descriptor (table/json/yaml); `rsbx run --kit` fail-closed —
v3 kits требуют kit builder и runtime capability support, не реализованы.
30+ negative table tests, race/vet/strict lint (0 issues)/govulncheck/fuzz
30s (234,803 execs)/Linux+Windows cross-builds прошли локально; smoke:
inspect exit 0, run --kit exit 2 с явным сообщением. Это offline parser
evidence: builder, arg expansion, OCI annotations, signatures и live `sbx`
comparison открыты; runtime parity не заявляется. PR открыт без review.

Linux runtime build note (2026-11-10): the pinned ARM64 libkrun/libkrunfw/kernel recipe now remaps its unique temp checkout to normalize Rust paths. Two clean builds in the same Ubuntu 24.04.5 ARM64 guest matched library, kernel, and metadata hashes. See `PLAN.md` for exact hashes/evidence. This closes only same-guest artifact repeatability; no packaged Rheic guest init/rootfs, daemon wiring, native Linux host run, full sbx parity, or M7 approval is established.


2026-11-13 checkpoint: an isolated containerd v2.4.2 prototype now has a
Linux descriptor-relative `openat2(RESOLVE_NO_XDEV)` deletion path and
descriptor-anchored `renameat2(RENAME_NOREPLACE)` with retry-preserving
rollback. Six targeted Linux ARM64 cases passed inside Ubuntu 24.04.5 ARM64
Lima, including an owned tmpfs negative control and stale hidden-name
collision. The mount marker survived, rollback preserved the original name,
and the test cleaned only its own mount. The prototype is not packaged or
integrated with Rheic's managed containerd, so the host-containerd mount
cleanup release gate remains open. See PLAN.md for identity, logs, hashes and
limits.


2026-11-13 follow-up: containerd v2.4.2 bundle-boundary patch is committed as
runtime PR #40 (draft, commit `83678b4`). The pinned Linux/ARM64 builder
produced identical `containerd` and `ctr` hashes twice, and an Ubuntu ARM64 VM
reported `2.4.2+unknown` for both. Seven controls exercise `Bundle.Delete`
itself; the owned tmpfs marker survives rejection and the bundle name is
restored for retry. CI was pending. The output is still unsigned and not
installed/verified by the daemon. Native Linux/rootless acceptance, exact
artifact provenance enforcement, independent review and M7 remain open.


2026-11-13 final test correction: the tmpfs negative control now exercises
`Bundle.Delete` in production order, with an empty rootfs so it reaches sibling
bundle cleanup; it checks the uniquely owned marker and refuses unexpected
capability-probe skips. Seven controls pass on the updated Linux/ARM64 test
binary. Runtime PR #40 head `42a029e` has all 12 required hosted CI checks
green; no product release gate is marked closed by this isolated candidate.
