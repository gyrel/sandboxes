# Docker Sandboxes: консолидированные результаты реверс-инжиниринга

Дата: 2026-10-29. Объект: `sbx v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4` на macOS 27.0 build 26A428, arm64. Документ объединяет ранее собранные evidence; raw-артефакты и промежуточные отчёты удалены из репозитория. Это не юридическое заключение и не доказательство полной совместимости.

## 1. Разрешение и границы

Владелец задачи подтвердил применимое основание для (1) изучения установленной версии и поведенческих сравнений, (2) использования результатов для Klorq, (3) распространения Klorq. Ограничения сохранены: не извлекать и не публиковать чужие секреты/персональные данные, не копировать проприетарный код или брендинг, использовать synthetic credentials и контролируемые endpoints. Docker-specific analysis допустим в этом scope; утверждения ниже всё равно имеют classification и limits.

Классы: **OBSERVED** — конкретная команда/байты/событие; **DERIVED** — воспроизводимое преобразование; **INFERRED** — гипотеза; **UNKNOWN** — не проверено. Raw output, если он существовал, не включён; сохранены identity, method и ограничения.

## 2. Инвентаризация установки

| Артефакт | Размер | SHA-256 |
|---|---:|---|
| `Contents/MacOS/sbx` | 149981456 | `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e` |
| `Contents/MacOS/sbx-gui` | 6652592 | `ab033d17bb0c6483b27ff38ea7cb934d94dd48eebfb80e312a77e035d774ba8e` |
| `Contents/MacOS/llmman` | 57712208 | `c091f9c78dbf372e063b4763c0b98f6ed7be03f8a776688fc70069f3ffd8682e` |
| `Helpers/containerd-shim-nerdbox-v1` | 22443952 | `ae0d93744362c2646c62bcffed3279eae6d15ee7f1b29161f8d1a87f0aaeb654` |
| `Helpers/lib/libsailor.dylib` | 137874992 | `09e770f9e88a8af2248cfb5aad21f8f01c4514d932c3a418a358d1623a76a73e` |
| `Resources/libexec/nerdbox-kernel-arm64` | 19941888 | `c8da1c5027124d53b915ca541368bb19c37bc9a8a4f758ca02fbaf003acc7f67` |
| `Resources/libexec/nerdbox-rootfs-arm64.erofs` | 27205632 | `115bdd6ffa959942219a084aab63414611ad07d83683085b86ab1c3459242c87` |
| `Helpers/mkfs.erofs` | 311808 | `210ec18d5e9c3d9ec5fad97b619e6e7d3fcb842899d564767de07b95c0bfc0d9` |
| `Helpers/mkfs.ext4` | 619520 | `48e68e6c4b5c6debdff847d8d537b401c53885fc651b375758d9b0233e9f1e48` |

`codesign -dv` показывает identifier `com.docker.sandboxes`, TeamIdentifier `9BNSXJN65R`, stapled notarization ticket. `codesign --verify --strict` в проверенной сессии вернул `invalid signature (code or signature have been modified)` для bundle, `sbx` и shim; `spctl --assess` — internal error. Это противоречит более раннему успешному запуску; причина не установлена. Наличие metadata/ticket не считать успешной валидацией.

`go version -m` для shim: Go 1.27.3, module `github.com/docker/docker-next/cmd/containerd-shim-nerdbox-v1`. Docker EROFS rootfs содержит `vminitd`, `crun` и Sailor runtime, **но не Docker Engine**: engine находится в workload image. Docker `vminitd` — `github.com/docker/docker-next/guest/vminitd`, зависит от `containerd/nerdbox v0.2.5` и `sailorguest`; в нём есть guest services `docker.vminitd.services.filesystem`, `policybind` и cgroup handling.

## 3. CLI и документация

- Help capture: 120 local + 77 cloud records; 197 discovered records в повторном capture, 14 hidden/legacy probes. `help exit=0` часто root-help fallback и не доказывает наличие/работу команды.
- Команды: sandbox lifecycle, `exec/cp/ports`, `daemon`, `policy`, `secret`, `settings`, `template`, `mcp`, `env`, `kit`, `skills`, `setup`, `tui`, `diagnose`, cloud `ttl/volume/move`.
- Документация: 111 страниц `/ai/sandboxes/**` и `/ai/sandboxes-api/**` (16 core, 32 agents/kits/config/workflows, 63 cloud/governance/API). Документация latest и не pinned к 0.50.1; расхождения фиксируются.
- Ключевые расхождения: docs заявляют SSH agent forwarding **enabled by default**, Docker Engine в sandbox, local presets/approval, cloud L7 unsupported. Klorq выбирает SSH opt-in и default-deny как более строгие intentional differences.
- CLI defaults/aliases/error codes: help-only, кроме отдельных execution probes. `exec` exit 37 → 37; missing sandbox → 125; missing command в существующем sandbox → 127; invalid create name → 1.

## 4. Статический анализ shim и Go

Для shim SHA-256 `ae0d9374…` выполнены `go tool nm/objdump` и ограниченная Ghidra-декомпиляция.

- `(*vmManager).NewInstance` по `0x1005812ec` вызывает `github.com/docker/sailor/go/sailor.New`; `0x100581540` — `(*Config).AddBlockDevice`; `0x1005818cc` — `(*Config).AddFsDeviceWithPolicy`.
- `(*vmInstance).Start` вызывает `SetKernel` (`0x100583e94`), `SetInitrdData` (`0x100584008`), `SetCmdline` (`0x100584590`), `AddVsockInprocListen` (`0x100584a04`), `AddVsockInprocDial` (`0x100584ae8`), `Create` (`0x100584ccc`), `VM.Run` (`0x100585444`) и `ttrpc.NewClient` (`0x100585db8`).
- `AddFS` вызывает `AddFsDeviceWithPolicy` (`0x100582df4`), `allowlistAdd` (`0x100582ecc`), условный `filepath.EvalSymlinks` (`0x100582f20`). `AddDisk` вызывает `restoreAttachments.addBlockDrive` (`0x100583464`).
- `AddNIC` вызывает `sailor.(*Config).AddNetDeviceUnix` (`0x10058372c`); `Shutdown` — `VM.Stop`, `VM.CloseContext`; `StartStream` — `consumeRestoredStream`, `trackStream`.
- Task RPC call sites: `Create` → `bundle.Load`, `transformMounts`, `blockMounter.FromBundle`, `networksProvider.InitArgs`, ttrpc bundle `Create`, `MountAll`, `forwardIO`, `bindSockets`, guest task `Create`, `startSocketForwarding`; `Start/Exec/Delete/Wait/Shutdown` — соответствующие ttrpc clients.

Прямые `CALL` подтверждают интерфейсы, но не аргументы, условия и достижимость всех ветвей. Ghidra full Mach-O import падал с `AddressOutOfBoundsException`; после удаления только `LC_SEGMENT_64 __DWARF` из копии (SHA-256 `57be4a03…`) импорт 28 сегментов прошёл partial. Go symbol/RTTI analyzers сообщили `Untested Go version [1.27.3]`; декомпиляция AddFS/AddDisk завершилась, но C-псевдокод и типы не являются восстановленным Go. Go 1.27.3 ABIInternal ARM64: строки/срезы/интерфейсы multi-register, R16/R17 scratch, R18 reserved; runtime write barriers/morestack не бизнес-логика.

Открытый nerdbox v0.2.5 `28c86e8e16c62a08079531ebe99e24a7bdad3d62` изучен отдельно: shim entrypoint `io.containerd.nerdbox.v1`; task plugin → sandbox plugin → libkrun VM manager; `localsandbox.Start` создаёт VM, добавляет disks/filesystems/NICs, требует CPU+memory вместе, ждёт vsock RPC; `vmInstance.Start` использует kernel cmdline `root=/dev/vda rootfstype=erofs ro init=/sbin/vminitd`, vsock RPC 1025/stream 1026; task `Create` загружает bundle, mounts, IO, socket forwarding; `Wait` ждёт IO drain; `Shutdown` размонтирует block volumes, останавливает VM, закрывает ttrpc/libkrun. Это source-only карта, не доказательство поведения Docker fork.

## 5. VM, процессы и lifecycle

- Отдельная microVM на sandbox; Docker baseline использует cached `docker/sandbox-templates:codex-docker`; host Docker Desktop не требуется.
- Наблюдались `containerd-shim-nerdbox-v1`, `libsailor.dylib`, `nerdbox-rootfs-arm64.erofs`; guest kernel Linux 6.12.44 aarch64 в PoC; точная версия Docker guest kernel остаётся UNKNOWN.
- `stop/start` сохраняет packages/images/files/config; `rm` удаляет VM и содержимое; mountless данные persist до rm.
- Свежий owned mountless recheck: guest-private marker и Docker volume сохранились после stop/auto-start/stop; cleanup подтверждён.
- Ограничения: guest PID1 kill не изменил `/proc/1/stat` и не доказал отказ init; нет полного fault matrix (daemon/shim/guest/gateway kill, power loss, concurrent create/stop/rm), peak RAM/CPU/disk и Linux/Windows runtime.
- Lifecycle timings (3 warm runs, cached template): create median 3.095 s, first guest probe 1.081 s, stop 1.139 s, exec after stop/start 2.545 s, rm 1.115 s. Это end-to-end CLI, не hypervisor boot/RSS benchmark.

## 6. Workspace, cp и Git

- `sbx run` без пути монтирует cwd; `create` без пути — mountless; WORKDIR шаблона, Docker templates — `/home/agent/workspace`.
- Direct mount сохраняет absolute host path; изменения видны сразу; extra workspaces можно `:ro`; RO-файл внутри RW не описан как отдельный mount.
- Dynamic: RO mount отклоняет запись root (`Read-only file system`); host write виден в guest; guest rename виден на host; mountless marker переживает stop/start.
- Hardlink alias: pre-created same-volume hardlink внутри RW workspace позволил guest изменить inode с именем снаружи mount. Symlink absolute/relative в этом namespace target не открыли. Это ограничение direct RW; safe profile должен использовать private copy/clone или race-safe alias detection.
- `sbx cp`: sandbox path absolute; между sandbox нельзя; directory import сохранил host UID ownership, отделил hardlink inode и сохранил broken absolute symlink; внешний symlink destination отклонён. `cp -L` 50 операций/115093 swap не показал утечку, но это не race-freedom proof.
- Clone mode: host repo RO в `/run/sandbox/source`, private clone в VM, Git daemon, remote `sandbox-<name>`; dirty/untracked не обещаются; worktree с `.git`-файлом отклоняется. В Klorq clone ещё не реализован.

## 7. Сеть и enforcement

Создан независимый PoC на `containers/gvisor-tap-vsock` commit `1cd3f0426b07b3a683d47c671edff8ca261225db`, не Docker gateway.

- v2 patch: `-require-egress-policy` fail-closed; protocol/CIDR validation; deny precedence; SIGHUP revision reload; JSONL audit; TCP/UDP flow registry закрывает активные потоки при revoke. Patch SHA-256 `dd5907fb04acb41b8c7f9fe7a3f7c963be2db17de1d8cac4ad261e093079e41c`; binary `2d15b9e84aaf854b4a6a04f498636ed88e81748bcfd010731a64dc81192787dc`.
- Positive controls: TCP allow/deny; UDP allow/deny (host log, не exit code); static DNS; gateway stop fail-closed; reload r1→r2; TCP/UDP revoke; controlled DNS answer change (rebind analogue) blocked.
- Default gvproxy permissive: nil policy allows; empty rule = allow-all; guest-reachable `/services/forwarder/*` has optional bearer auth; no policy revision/audit in v1. v2 fixes some, not all.
- IPv6: parser/annotations can represent v6, but pinned gvisor stack registers IPv4/ARP only; TSI docs support AF_INET stream/datagram, not IPv6/ICMP. No same-path IPv6 positive control exists; no negative-only claim.
- Not implemented: domain/wildcard rules, DNS TTL/CNAME/rebinding proof, HTTP method/path/query, CONNECT/TLS interception, DoH/QUIC, bypass matrix, host/admin endpoint auth, multi-OS independent audit. Security gate remains open.
- Klorq currently IPv4 CIDR/port policy, post-NAT, revision/audit/revoke; default deny; TCP publish create-time.

## 8. Credentials и OAuth

- Docker: host keychain/Secret Service/Credential Manager; service/custom/registry secrets; global/sandbox scope; `--ref`/`--command`/refresh cache; `secret import`; registry host-only or sandbox; OAuth PKCE/state; sentinel → header injection; `oauth passthrough` explicitly reduces isolation; MCP secrets `mcp:<server>:<placeholder>`.
- Dynamic: synthetic custom secret scoped to sandbox A reached controlled HTTP host as real value; same request from sandbox B carried placeholder; after secret removal next A request carried placeholder; marker absent from checked env and `/proc/1/environ`. Only HTTP local, no TLS/redirect/OAuth/refresh.
- Klorq: no keychain/proxy injection/OAuth; must not claim credential isolation yet. Host-only guarantee only for brokered HTTP; TLS interception/CONNECT/passthrough need explicit capability and tests.

## 9. MCP и SSH

- Docker MCP: host gateway endpoint per sandbox; remote HTTP, local stdio, OCI/host Docker; static/dynamic; OAuth/DCR/custom headers; server/tool/resource/prompt policy; meta-tools; SSRF/private/link-local/metadata warnings; local stdio runs outside VM with host privileges.
- Dynamic fake stdio MCP: registration, host execution, initialize, tools/list, tools/call (`fixture-pong`), unload removed tool; no policy/OAuth/revoke.
- SSH: Docker docs default agent forwarding enabled; Klorq intentional opt-in. SSH ends at daemon, guest sshd not required; managed config/ProxyCommand, host key, local forwarding limited to guest loopback; six desktop/editor integrations. Runtime SSH signing/cert/cleanup not tested.
- Source audit: Windows `win-sshproxy` uses host `net.Dialer`; macOS/Linux gvproxy passes virtual network stack. Separate platform trust boundary, not proven guest bypass.

## 10. Kits, templates, environments

- Kits v3 recommended; v1/v2 supported. v3 requires sbx ≥0.45 and all-v3 composition; workload/mixin/set; OCI descriptor annotation `vnd.docker.sandbox.kit.descriptor`; capabilities with min version/local restrictions; signatures/provenance; source allowlist; persistent volumes survive rm; host mount only declared exact path; kit install runs root inside sandbox.
- Templates: save/ls/rm/export/load; container FS only, excludes mounts and `/var/lib/docker`; guest-resident secrets can be captured; agent config files recreated; cache pull policy.
- `sbxenv.yaml` schemaVersion 1: args, merge precedence, plan/apply/update/exec/rm, host lifecycle/credential commands require approval, stale plan; cloud subset.
- Dynamic: template save non-TTY requires terminal/`--force`; `--force` not in help; PTY attempt hung >150 s; template not created, sandbox removed. Kits v3 upstream unit tests passed, not Klorq TCK.
- Klorq: absent.

## 11. Агенты, модели, TUI, интеграции

- 11 local agents: Claude Code, Codex, Copilot, Cursor, Devin, Docker Agent, Droid, Gemini, Kiro, OpenCode, Shell.
- Auth classes: API key, host OAuth, device flow, proxy-managed OAuth, multi-provider; args after `--`; project config only; user-level host config not imported; YOLO/auto-approve varies.
- Gemini docs conflict: Authentication allows interactive Google login with sandbox scope; Base image describes OAuth disabled/API-key proxy. UNKNOWN until a pinned image probe.
- Models: local/hosted/custom endpoint for Claude/Codex/OpenCode; `--model` not cloud/v3; Ollama external; GPU experimental NVIDIA VFIO Linux x86_64 only.
- Settings: `browser.enabled`, `clipboard.imagePaste`, `claude.remoteControl`, `env.rememberHostCommands`, `ssh.agentForwardingEnabled` default true, `ssh.agentSocketPath`, `skills.defaultMode`, `kit.allowedSources`, proxy scopes.
- TUI dashboard/network panel; diagnose/events/logs/stats; six integrations (VS Code, Cursor, Claude Desktop, ChatGPT, Orca, T3 Code).
- Klorq: only shell label; no agents/TUI/settings/integrations.

## 12. Cloud, governance, audit

- Cloud separate backend/store: no host paths/hardware/local models/skills; separate credentials/policy/templates/volumes; TTL/onTimeout, autoResume, volumes, snapshots/fork, move, public HTTPS ports, SSH certs; API v1 experimental, 58 operations/187 schemas; control vs sandbox bearer split; async 202, idempotency/ETag/pagination/limits.
- Cloud defect documented: `docker exec`/compose exec/healthchecks may see VM filesystem instead of target container; do not reproduce as feature; test canary paths.
- Governance: local presets open/balanced/locked; org allow grants, local deny narrows; approvals; HTTP method/path/query; filesystem policy mount-time; MCP registration/use; Cedar policy reference; sign-in enforcement; audit JSONL local, schema, search/export, SIEM; governance API 8 operations/21 schemas.
- Klorq: absent; no tenant/budget; cloud runtime UNKNOWN/blocked.

## 13. Свежий Docker baseline (2026-10-29)

После восстановления login/keychain, `sbx diagnose`: authenticated, daemon healthy, 17 passed/1 skipped.

- Mountless owned sandbox: guest-private marker and Docker volume persisted across stop/auto-start/stop; cleanup verified.
- Docker baseline cached `docker/sandbox-templates:codex-docker`: `docker info` → `29.7.2 overlayfs cgroupfs`; `docker pull alpine:3.22` (digest `sha256:2e0b81d60597f449baa56dc25d355367869d2dca4cd57e866f1e2b52af3eb55f`); `docker run --rm alpine:3.22 echo docker-ok`; synthetic `docker build`; `docker compose version` v5.5.0; host Docker socket absent.
- This validates Docker baseline, not Klorq nested engine. Klorq guest `docker info` works after vminitd cgroup patch, but nested `docker load/run/build/compose` remains blocked by `unshare: operation not permitted` and default `CapEff`; registry DNS in policy mode unavailable.

## 14. Ограничения и неизвестные

- Подпись установленного bundle конфликтует с прежней успешной проверкой; provenance не подтверждена.
- Guest kernel/rootfs versions Docker установки, полный package inventory и точный VMM configuration — UNKNOWN.
- Полный CFG/data-flow shim/Sailor, CLI→daemon/credentials/MCP цепочки, conditional branches — UNKNOWN.
- IPv6, domain/TTL/rebinding, HTTP/TLS/CONNECT, DoH/QUIC, bypass matrix и independent adversarial review — не закрыты.
- Secrets OAuth/refresh/TLS/redirect/snapshot/logs — не проверены.
- MCP policy/OAuth/revoke, SSH signing/cert/cleanup — не проверены.
- Kits v1/v2 runtime, TCK, signatures/provenance, persistent volume GC — не проверены.
- Agents (кроме shell/partial Codex), TUI, models/GPU, Windows/Linux, cloud tenant/RBAC/tenant isolation/billing/DR — absent/unknown.
- Ни один результат не даёт `verified-parity`; для него нужны общие contract tests Docker и Klorq на одной платформе.

## 15. Что из этого следует для Klorq

1. Использовать открытый стек: containerd Go client + nerdbox/libkrun VM + virtiofs + policy gateway; не копировать Docker shim/Sailor.
2. Guest init должен сам готовить cgroup2 и capabilities для workload image с Docker Engine; Docker baseline подтверждает, что engine находится в workload image.
3. Сеть строить как host-controlled policy datapath с positive controls; default deny, fail closed, revision/audit/revoke, IPv6 либо явно отключён, L7 — отдельный proxy.
4. Credentials — только host broker; sentinel injection; host-only guarantee только для поддерживаемых HTTP(S); passthrough — явный режим с другой гарантией.
5. MCP/SSH/workspace/templates/kits/env — отдельные контракты и evidence, не «одна кнопка».
6. Cloud и governance — отдельные control planes, stores и тесты; local MVP не должен притворяться cloud.
