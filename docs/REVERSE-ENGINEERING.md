# Docker Sandboxes: консолидированные результаты реверс-инжиниринга

## Managed containerd candidate evidence correction — 2026-11-13

Read-only source/test review of daemon PR #93 at `54cc93430ed09b75fde9d005ebbf38f8bda8a815` narrows the claim in the root plan checkpoint. `TestPinnedContainerdKeeperSmoke` waits for `ctr version` and then sends orderly SIGTERM; it does not create a container/task, start the nerdbox guest, SIGKILL containerd, or inspect task/rootfs mounts. The recorded daemon reattach smoke starts packaged containerd and reattaches after a clean daemon exit with an empty runtime-assets directory, so no guest lifecycle or daemon-only SIGKILL is established. The mount-propagation test is a synthetic tmpfs helper test and remains useful only for namespace propagation.

The SIGKILL restart limitation is reproduced from code and a targeted stale-path test: `superviseContainerd` retries after child exit, but `removeStaleSocket` refuses any existing socket node. Pinned containerd v2.4.2 `pkg/sys/socket_unix.go:CreateUnixSocket` unconditionally removes its configured path before binding, so keeper-side `Lstat`/dial checks cannot safely authorize unlink. The current behavior fails closed and can leave an unusable keeper marker/state; no recovery behavior is claimed. A candidate design needs a fresh, collision-resistant socket/config generation for every child and an authenticated/owner-controlled active endpoint that daemon clients can rediscover after daemon restart, or an inherited listener owned by keeper. Tests must include child SIGKILL, active foreign socket, stale generation retention, endpoint rotation, same-UID task admission, and live task continuity.

An idle-stop inventory is also not atomic: same-UID direct `ctr` can create a task after `tasks ls`. Retaining the Linux keeper across daemon shutdown avoids killing admitted user work but means a stop/cleanup operation is not implemented. Do not infer rootfs mount safety from the synthetic propagation test: pinned containerd bundle deletion invokes recursive filesystem removal without a mount-boundary guard, and previous foreign-tmpfs control showed data inside that mount can be removed. This evidence supersedes any broader interpretation of “restart/reattach” in the 2026-11-13 plan entry. All conclusions are source/test review, not independent security review or M7 approval.

### Socket-generation and live guest follow-up — 2026-11-13

The daemon PR #93 commit `f9f394f64edf2183fccafc357e4119c11828a805` replaces the fixed containerd child socket with a per-child random socket/config generation. A stable `containerd.sock` symlink is atomically repointed inside the private service directory; old generation paths are retained and never unlinked. Active socket files, unexpected file types and symlinks outside the managed basename pattern are refused. This addresses the pinned v2.4.2 pre-bind unlink behavior without keeper-side stale-path deletion. Unit controls and an opt-in Linux pinned-containerd smoke pass, including SIGKILL of the owned child and readiness on a new endpoint.

The scoped ARM64 QEMU/Lima acceptance then ran an Alpine `io.containerd.nerdbox.v1` task through that keeper: a guest exec marker succeeded, containerd alone received SIGKILL, the task remained `RUNNING` after generation rotation, and a second guest exec marker succeeded. The task and container were removed; task/container inventory and service-path mounts in the keeper namespace were empty before owned keeper shutdown. Raw log is `/private/tmp/rheic-daemon-managed-containerd-validation-20261113/guest-task-sigkill-recovery-20261113.log` (SHA-256 `a5fb4cd4b7e2e64a05f269a37315f8539cc9ab1244911d2fd32104bdca086e97`). This test drove the keeper's internal launcher directly with `ctr`; it did not exercise daemon RPC, daemon-only SIGKILL or the daemon `Service.Close` reattach API. Therefore it closes only child-containerd crash recovery and establishes one real guest task execution/recovery path, not full M7, rootfs cleanup, or release readiness. The separate foreign-tmpfs `Bundle.Delete` control and its mount-boundary risk remain open.

### Managed-service acceptance and long Unix socket paths — 2026-11-13

The daemon PR #93 follow-up adds an opt-in test through the actual `containerdsvc.Start`/`Service.Close` lifecycle. On an owned Ubuntu 24.04 ARM64 QEMU/Lima guest with nested KVM it started a pinned Alpine Nerdbox task, executed a marker inside the guest, detached the service, reattached it, verified the same keeper PID and mount namespace plus a still-running task, then executed a second guest marker. Cleanup removed the uniquely named task/container and checked both inventories for that ID; the VM was stopped/deleted afterward. Raw output: `/private/tmp/rheic-daemon-managed-containerd-validation-20261113/service-guest-detach-reattach-final-20261113.log`, SHA-256 `15859e71411f9f111b44920be046521d04b0fc78132faeaad96bd0215474b626`. This validates Linux service detach/reattach for this one guest path, not daemon-only SIGKILL, daemon RPC, foreign-mount/rootfs cleanup, native Linux/rootless, Darwin, or Docker parity.

The acceptance first failed when Go's long test temp path exceeded Linux AF_UNIX's socket pathname limit (including containerd's `.ttrpc` suffix). Linux now resolves managed sockets into private `/tmp/.rsbx-<uid>` and uses a stable state-hash endpoint plus random generation names; it validates private directory ownership/mode and rejects a mounted socket directory. A focused regression checks the configured socket plus `.ttrpc` remains below 100 bytes. Darwin and other platform helpers still use a socket below the state path. This is an implementation workaround for path length, not an authenticity boundary against same-UID actors. On daemon commit `12598c7229a4f14300bfee32acd1168f8d502ea8`, Go 1.27.4 race suite, vet, strict host and Linux/ARM64 lint, govulncheck, tidy/verify, supported cross-builds and all three 30-second fuzz targets passed; all 12 required CI checks on draft PR #93 passed, while optional attestation was skipped. The candidate remains under PR review and does not satisfy M7 or release gates.

### Combined guest crash recovery and service reattach — 2026-11-13

At daemon candidate commits `c485e9e80f3393027a67cbb9e6bd051afa6cddea` and `fbdb847be86497a57dc0ceed7a5feac867199870`, the opt-in Linux integration test combines three boundaries in one test-owned state: (1) it starts an Alpine Nerdbox microVM guest via `containerdsvc.Start`, (2) SIGKILLs only the direct managed containerd child and waits for a different child PID plus successful `ctr version` readiness, then verifies the same task is still `RUNNING` and guest exec succeeds, and (3) detaches and reattaches the service while the task remains live, verifies keeper PID/mount namespace continuity and another guest exec, then removes the task/container and checks both inventories. It passed on a uniquely named Ubuntu 24.04 ARM64 QEMU/Lima VM with nested KVM. Raw output `/private/tmp/rheic-daemon-managed-containerd-validation-20261113/service-guest-sigkill-restart-detach-reattach-final-20261113.log`, SHA-256 `c9aa2222a64bf31e51dc0a12bfa05280297fb9e4d1404682591d72b461ba0ab2e`.

The first run exposed a test cleanup gap: the generation cleanup removed `<generation>.sock` but missed containerd's `<generation>.sock.ttrpc`. The test helper now removes only socket nodes whose filename carries the same state hash, and only after the owned keeper stops; unit regression covers both endpoints. After the passing live run, an independent inspection found no keeper marker, process, test mount, or matching `.sock`/`.sock.ttrpc` nodes. The Lima VM was deleted. Hosted lint on `c485e9e` found staticcheck QF1001; the expression was rewritten and strict golangci-lint 2.14.0 reports 0 findings on `fbdb847`. All 12 required CI checks on that latest commit pass; optional attestation was skipped by workflow condition. This evidence is for the tested Linux ARM64 stack only. It does not cover killing the daemon process while preserving guest recovery, native bare-metal Linux, rootless, Darwin lifecycle, foreign-mount-safe bundle deletion, signed artifact provenance, Docker same-version parity, or M7 review.

> Текущее имя проекта — Rheic, canonical CLI — `rsbx`. Далее сохранены исторические наблюдения с исходными именами Rheic/ksbx; это не текущие команды или бренд.

Дата: 2026-10-29. Объект: Docker Sandboxes upstream CLI `sbx v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4` на macOS 27.0 build 26A428, arm64. В этом документе `sbx` всегда означает оригинальный Docker CLI; текущие команды Rheic пишутся с префиксом `rsbx`, а исторические `ksbx` references сохранены только как часть прежних наблюдений. Документ объединяет ранее собранные evidence; raw-артефакты и промежуточные отчёты удалены из репозитория. Это не юридическое заключение и не доказательство полной совместимости.

## 1. Разрешение и границы

Владелец задачи подтвердил применимое основание для (1) изучения установленной версии и поведенческих сравнений, (2) использования результатов для Rheic, (3) распространения Rheic. Ограничения сохранены: не извлекать и не публиковать чужие секреты/персональные данные, не копировать проприетарный код или брендинг, использовать synthetic credentials и контролируемые endpoints. Docker-specific analysis допустим в этом scope; утверждения ниже всё равно имеют classification и limits.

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
- Ключевые расхождения: docs заявляют SSH agent forwarding **enabled by default**, Docker Engine в sandbox, local presets/approval, cloud L7 unsupported. Историческое решение Rheic — SSH opt-in и default-deny; после выбора цели клона совместимые defaults требуют отдельного security-дизайна и проверки, а текущее расхождение не является parity.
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
- Security recheck: небезопасный `nerdbox-rheic-cgroup-caps.patch` удалён и исключён из build manifest. Он применял `CAP_SYS_ADMIN`, `CAP_NET_ADMIN`, `CAP_SYS_MODULE`, `CAP_SYS_PTRACE` ко всем workload, сбрасывал `NoNewPrivileges` и делал RW bind всего guest `/sys/fs/cgroup`; доказательств необходимости/изоляции не было. Nested Docker остаётся заблокированным до отдельного guest-only cgroup/capability дизайна и интеграционных негативных тестов.
- Gateway source recheck (2026-11-04): текущий `sandboxes-runtime/build/patches/gvproxy-egress-policy-v2.patch` содержит DNS-name policy checks, DNS-to-address bindings (включая CNAME validation/TTL), TCP destination checks and TLS ClientHello SNI checks; gateway validates/renders TCP domain rules and requires an explicit DNS upstream. Unit/patch tests cover domain/DNS/SNI cases, but they do not establish deployed-binary or live-VM enforcement; the opt-in gateway live test only verifies configuration reload. Treat effective domain policy as implementation present, runtime validation unknown. Daemon branch `feat/P-04-registry-guest-integration` now wires the pull handler into guest Docker Hub pulls with policy-checked resolved IPs; this is source/fixture evidence only, not live private-image pull or complete parity. Push and registries other than Docker Hub remain unsupported in this slice.
- Свежий owned mountless recheck: guest-private marker и Docker volume сохранились после stop/auto-start/stop; cleanup подтверждён.
- Ограничения: guest PID1 kill не изменил `/proc/1/stat` и не доказал отказ init; нет полного fault matrix (daemon/shim/guest/gateway kill, power loss, concurrent create/stop/rm), peak RAM/CPU/disk и Linux/Windows runtime.
- Lifecycle timings (3 warm runs, cached template): create median 3.095 s, first guest probe 1.081 s, stop 1.139 s, exec after stop/start 2.545 s, rm 1.115 s. Это end-to-end CLI, не hypervisor boot/RSS benchmark.

## 6. Workspace, cp и Git

- `sbx run` без пути монтирует cwd; `create` без пути — mountless; WORKDIR шаблона, Docker templates — `/home/agent/workspace`.
- Direct mount сохраняет absolute host path; изменения видны сразу; extra workspaces можно `:ro`; RO-файл внутри RW не описан как отдельный mount.
- Dynamic: RO mount отклоняет запись root (`Read-only file system`); host write виден в guest; guest rename виден на host; mountless marker переживает stop/start.
- Hardlink alias: pre-created same-volume hardlink внутри RW workspace позволил guest изменить inode с именем снаружи mount. Symlink absolute/relative в этом namespace target не открыли. Это ограничение direct RW; safe profile должен использовать private copy/clone или race-safe alias detection.
- `sbx cp`: sandbox path absolute; между sandbox нельзя; directory import сохранил host UID ownership, отделил hardlink inode и сохранил broken absolute symlink; внешний symlink destination отклонён. `cp -L` 50 операций/115093 swap не показал утечку, но это не race-freedom proof.
- Clone mode: host repo RO в `/run/sandbox/source`, private clone в VM, Git daemon, remote `sandbox-<name>`; dirty/untracked не обещаются; worktree с `.git`-файлом отклоняется. В Rheic clone ещё не реализован.

## 7. Сеть и enforcement

- Live Rheic VM recheck, 2026-11-07, macOS/arm64 with pinned nerdbox v0.2.5 and gvproxy commit `0b0819c174331f5b86d96db3ab7aad7dd126078e`: an owned ARM64 Linux guest booted (`Linux 6.12.44`, `aarch64`). An explicit TCP allow to a host-controlled HTTP endpoint succeeded; deny-all blocked TCP/443 and UDP/443, and audit JSONL recorded both deny decisions; IPv6 connect failed `Network unreachable`. Policy-path AAAA queries now fail closed with SERVFAIL and no binding; IPv6 CIDR rules and IPv6 destination addresses are rejected/dropped by the pinned gateway patch. This is evidence for the tested IPv4 policy path and unsupported IPv6 behavior only. UDP/443 deny blocks the common QUIC port but does not detect/classify QUIC or prevent QUIC on another explicitly allowed UDP port. Pinned `sbx v0.50.1` `policy check network --help` says it evaluates host/port only and ignores URL method/path; no `policy check http` command is exposed. HTTP method/path filtering is therefore not part of the documented policy contract; no runtime HTTP-path claim is made. TLS interception remains unimplemented. Evidence and artifact hashes are in PLAN.md § Local Linux VM + egress acceptance; Docker Hub guest pull and unauthenticated controlled-registry push/pull across two owned VMs passed later in this session; this does not test vault-backed registry credentials, auth realms, redirects, Windows, or same-version sbx runtime behavior. Detailed hashes are in PLAN.md.

### Linux shim runtime smoke — 2026-11-09

- Environment: Lima 2.3.0 on macOS 27.0 / Apple M3 Max, Ubuntu 24.04.5 ARM64 guest, nested KVM. This does not qualify a native Linux host.
- Pinned sources: containerd 2.4.2 (`b7a25261e029d68978bbf290df0a62fc819b3c51`), nerdbox v0.2.5 (`28c86e8e16c62a08079531ebe99e24a7bdad3d62`), libkrun 1.19.6 (`227b2de6ed323fe180e02f871c5f325a90c13cc2`), libkrunfw 5.6.2 (`f14ac64ca8a04c6c9d76cac1c61ee050809c88c9`). The initial runtime shim was built from project commit `c4e5d49`; the follow-up pinned-source recipe is commit `2afcdf9`, logo commit `43388e5`, Linux prefix-negative-control test commit `cc51f89`, and loader-precedence disclosure `4103080` (local branch head).
- The pinned Alpine index `sha256:2e0b81d60597f449baa56dc25d355367869d2dca4cd57e866f1e2b52af3eb55f` ran two owned ctr tasks. The initial task printed `RHEIC_NERDBOX_PINNED_TASK_OK`; the follow-up using freshly built libkrun/libkrunfw printed `RHEIC_PINNED_RECIPE_TASK_OK`. Both exited 0 on guest kernel `6.12.109 aarch64` and had empty container/task records after cleanup. A separate live process-map observation confirmed the shim loaded `/tmp/rheic-libkrun-prefix-repro/lib64/libkrun.so.1.19.6` from its explicit `LIBKRUN_PATH`. The exact shim, kernel, rootfs, libraries, task logs, containerd logs, checks and all eight module test logs are listed in `/private/tmp/rheic-linux-evidence-20261109/final/SHA256SUMS` (manifest SHA-256 `dae33c0c17cfd23f2d865d13891058647e76f6eb6d5bbe7993489326cd13f954`).
- Static review of pinned nerdbox source found that it searches `PATH` before `LIBKRUN_PATH`; an empty PATH element becomes the current directory. A library placed in an earlier writable path could therefore be loaded before the verified prefix. The process-map capture proves the controlled smoke used the intended library, but no conflicting-path negative control was run. Per AGENTS, changing this security-sensitive loader behavior awaits owner direction.
- The smoke exposed two setup prerequisites: the scratch guest rootfs needs a static crun new enough for the OCI spec emitted by containerd, and the shim must skip nerdbox's unused `krun_get_shutdown_eventfd` loader field because Linux libkrun does not export that macOS-only symbol. A production shim build with the committed patch passed. These findings do not prove the full product daemon lifecycle, network policy, release reproducibility or `sbx` parity.
- The temporary VM build environment is isolated with no host mounts. A fresh task with explicit `io.containerd.nerdbox.v1` printed `RHEIC_SHUTDOWN_GRACE_OK`, exited 0, and `ctr --rm` left no task/container records. It reproduced libkrun `deferring proxy removal` followed by TTRPC `use of closed network connection`. The seven-second pause started only after `ctr run --rm` returned and the shim/VM had shut down, so it did not prove that the live five-second reaper processed queued proxies. Pinned source review found that the TTRPC warning is a redundant close (`Client.Close` closes the connection before the VM manager closes it again). Later live-shim testing confirmed reaper cleanup and reconnect while the VM is running; task teardown drops the per-VM context before the reaper timeout, so its individual removal event remains unobserved, without evidence of a live leak. Filtered task/log output: `/private/tmp/rheic-shutdown-triage-20261109a/evidence/retest.log`, SHA-256 `19eef30d0717897b6b013da04b4b204ffa08ef6448f41d71afe9189223723fa4`. The initial retest setup used the wrong kernel suffix (`aarch64`); nerdbox v0.2.5 requires `arm64`, corrected for this run. The runtime manifest pins libkrun/libkrunfw commits and the kernel archive digest. `scripts/build-libkrun-linux.sh` completed end to end on Ubuntu 24.04.5 ARM64. Build output hashes differed from the earlier manual build, so this validates source pins/build operation, not bit-for-bit reproducibility. The build image/toolchain has no digest pin and generated prefix metadata is unsigned/self-attested; independent release provenance remains open.
- Runtime development branch `feature/linux-shim-build` commit `ea93e951cc5caadb30bfcf22e5272aa643b58d75` now carries `nerdbox-ttrpc-close-once.patch`, which avoids the duplicate TTRPC connection close confirmed by pinned nerdbox/ttrpc source. The two close-counting tests passed with `-race` on Darwin/arm64 and in the Lima Ubuntu 24.04.5 ARM64 Lima guest. The full patch chain built the native macOS shim and a Linux/arm64 shim in the guest (`CGO_ENABLED=1`), plus a Linux cross-build. Runtime module race tests, vet, strict lint, manifest tests, and shell syntax checks passed. Checksummed evidence: `/private/tmp/rheic-nerdbox-ttrpc-evidence-20261109/SHA256SUMS` (manifest SHA-256 `e91c904824e8045660742e3f38707e3f174bdf535e0ac717512f3eee09fce937`). No full task smoke was run with the patched shim, and libkrun proxy cleanup/reconnect remains unverified. This runtime branch is not in daemon `.49`'s release dependency graph.
- Follow-up commit `4dfa7bd` on the same runtime branch preserves the raw `nerdbox-kernel-arm64` generated by the pinned Linux build, records its digest, and makes prefix verification detect missing or modified kernel images. A fresh full libkrun/libkrunfw/Linux-kernel build and Linux/ARM64 `go test -race -count=1 ./internal/manifest` passed in the isolated Ubuntu 24.04.5 guest. Evidence is in `/private/tmp/rheic-nerdbox-ttrpc-evidence-20261109/libkrun-full-smoke-build-v2.log`, `libkrun-prefix-info-v2.txt`, and `linux-manifest-tests-v2.log`. This closes only build artifact availability and verifier coverage; a full task run with the newly patched shim remains unverified. The build output does not claim bit-for-bit reproducibility.
- Runtime development branch `feature/linux-shim-build` commit `0307a15` adds Linux host rootfs mount cleanup after successful VM shutdown. The initial task smoke with the patched TTRPC close fix had left an EROFS layer mounted under the containerd task bundle; containerd then warned `read-only file system` during bundle cleanup. Two subsequent Alpine task runs with the new cleanup patch exited successfully, left no task/container records or EROFS mounts, and emitted no duplicate-TTRPC-close or bundle-cleanup warning for those IDs. The patch keeps mounts if VM shutdown fails and its tests cover duplicate and invalid targets plus unmount errors. The same test run exposed that GPT threshold 128 generated an impossible 129-partition descriptor; the patch now sets it to 126, and the pinned nerdbox `internal/shim/task` race suite passed. The official Docker Sandboxes v0.50.1 Linux ARM64 guest rootfs was used only as a local temporary fixture and not copied into the repository. Checksummed evidence `/private/tmp/rheic-linux-patched-shim-smoke-20261109/SHA256SUMS` (manifest SHA-256 `607c366d501e35fe3a8faaa669100a8cd1ae839cb7ce30fbed414786aecc61e5`). Later live-shim testing confirmed that deferred proxies are reaped after about five seconds while the VM remains running and a subsequent connection succeeds. During task teardown, the shim calls `krun_free_ctx` and exits before that interval; the absent later reaper log therefore does not demonstrate a live proxy leak. An explicit reaper-removal event during task teardown and native Linux host acceptance remain unverified. This runtime branch is outside daemon `.49`'s dependency graph.

Создан независимый PoC на `containers/gvisor-tap-vsock` commit `1cd3f0426b07b3a683d47c671edff8ca261225db`, не Docker gateway.

- v2 patch: `-require-egress-policy` fail-closed; protocol/CIDR validation; deny precedence; SIGHUP revision reload; JSONL audit; TCP/UDP flow registry закрывает активные потоки при revoke. Patch SHA-256 `dd5907fb04acb41b8c7f9fe7a3f7c963be2db17de1d8cac4ad261e093079e41c`; binary `2d15b9e84aaf854b4a6a04f498636ed88e81748bcfd010731a64dc81192787dc`.
- Positive controls: TCP allow/deny; UDP allow/deny (host log, не exit code); static DNS; gateway stop fail-closed; reload r1→r2; TCP/UDP revoke; controlled DNS answer change (rebind analogue) blocked.
- Default gvproxy permissive: nil policy allows; empty rule = allow-all; guest-reachable `/services/forwarder/*` has optional bearer auth; no policy revision/audit in v1. v2 fixes some, not all.
- IPv6: parser/annotations can represent v6, but pinned gvisor stack registers IPv4/ARP only; TSI docs support AF_INET stream/datagram, not IPv6/ICMP. No same-path IPv6 positive control exists; no negative-only claim.
- Not implemented: domain/wildcard rules, DNS TTL/CNAME/rebinding proof, HTTP method/path/query, CONNECT/TLS interception, DoH/QUIC, bypass matrix, host/admin endpoint auth, multi-OS independent audit. Security gate remains open.
- Rheic currently IPv4 CIDR/port policy, post-NAT, revision/audit/revoke; default deny; TCP publish create-time.

## 8. Credentials и OAuth

- Docker: host keychain/Secret Service/Credential Manager; service/custom/registry secrets; global/sandbox scope; `--ref`/`--command`/refresh cache; `secret import`; registry host-only or sandbox; OAuth PKCE/state; sentinel → header injection; `oauth passthrough` explicitly reduces isolation; MCP secrets `mcp:<server>:<placeholder>`.
- Rheic MCP host-vault header implementation in local API `v0.0.23`, SDK `v0.0.21`, daemon `v0.0.49`, and CLI `v0.0.42` candidates: `rsbx secret set mcp:<exact-server-name>:<placeholder>` stores a global host-vault value. `rsbx mcp add ... --secret-header 'Authorization: Bearer ${placeholder}'` sends only the placeholder over RPC and stores it in registry state; daemon resolves it per HTTPS request. `--header` is the static/non-secret field. Remote requests stay on the exact allowlisted HTTPS host, redirects are rejected, and missing vault entries fail closed. This is fixture evidence, not live guest or Docker runtime parity; see PLAN.md for the unresolved syntax/upgrade security gates.
- Candidate security correction, 2026-11-09: only values submitted through the typed vault-header field are guaranteed to be references. Static custom header values are stored as caller-declared non-secrets; name-based checks cannot detect every credential. The candidate also loads legacy registry `Headers` from daemon v0.0.48 without applying new registration checks and continues sending them. This can preserve and transmit a previously stored literal credential such as `X-API-Key` after upgrade. Treat the legacy-value migration/handling and trusted approval scope as release blockers; no static-header contract change is made until the owner chooses documented-static, safe-name allowlist, or vault-only semantics. No Docker runtime parity claim exists for custom static header behavior.
- Current official local-sandbox docs: Docker Hub private image pulls reuse the `sbx login` session; other registries use `sbx secret set --registry`, host-only for daemon pulls or all/single-sandbox scope for authenticated in-sandbox pulls through the host proxy. Registry credentials stay host-side. `docker login` is used for Buildx v3 kit publishing and is a fallback for v2 kit pull/push; it is not the general local-sandbox login contract. Sources: https://docs.docker.com/ai/sandboxes/configuration/credentials and https://docs.docker.com/ai/sandboxes/usage/.
- Docker OAuth behavior rechecked 2026-11-05 against official documentation/schema and the installed binary (runtime evidence is limited to kit validation): `/opt/homebrew/bin/sbx` has Go build metadata `v0.50.1+dirty`, Go 1.27.3, darwin/arm64, SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`. A synthetic Docker Kits v2 `spec.yaml` with nested OAuth endpoint, resource hosts, sentinels, `~` credential path, structure, response fields, and `skipIfEnv` passed `sbx kit validate --offline`; the uniquely named temp fixture was cleaned by `TemporaryDirectory`. The isolated `feature/L14-OA-02-openai-oauth` worktrees now recognize the tested `schemaVersion: "2"`, `kind: sandbox`, `name`, `sandbox.image`, and nested `credentials` subset and carry nested generated API/SDK messages. This is schema acceptance only: CLI does not yet implement Docker remote/OCI kits, mixins, signatures, or the full v2 schema. Daemon `SandboxServer.Create` still rejects generic OAuth. Broker prototype is not attached to guest CONNECT/TLS, credential files are not materialized in guest, and no same-scenario guest runtime comparison was run. Docker's local Codex OAuth and account/registry/provider flows remain separate. Full local race tests after schema edits pass for CLI/SDK/daemon; API race/vet pass. Updated status and limits are in PLAN.md §5.6.1. No user account, browser, or keychain entry was accessed. Sources: https://docs.docker.com/ai/sandboxes/configuration/credentials/, https://docs.docker.com/ai/sandboxes/agents/codex/, https://docs.docker.com/ai/sandboxes/customize/kits-v2/, https://github.com/docker/sbx-kits-contrib/blob/main/spec/SPEC-v2.md.
- Docker v2 host-field acceptance probe, 2026-11-05: local `sbx v0.50.1` accepts the five synthetic `tokenEndpoint.host` inputs `127.0.0.1`, `localhost`, `a..example.test`, `-bad.example.test`, and `bad-.example.test`. It accepts a passthrough credential with no sentinels, rejects a non-passthrough credential with no sentinels, and accepts omitted `resourceHosts`. The local kit parser mirrors those schema-level inputs; the daemon's separate broker validator is stricter and generic OAuth is still rejected at Create. Thus schema acceptance does not grant a runtime network route. The parser unit fixture mirrors the positive/negative controls, and all probe temp roots were auto-cleaned. No OAuth runtime requests or credentials were used.
- Docker v2 optional nested-object probe, 2026-11-05: with the same local `sbx v0.50.1`, offline validation accepts passthrough credentials both when `sentinels` is omitted and when `sentinels: {}` and `responseFields: {}` are explicitly empty. It rejects `credentialFile: {}` because a credential-file path is required and rejects `tokenEndpoint: {}` because its host is required. Synthetic fixtures used uniquely named temporary directories automatically removed by `TemporaryDirectory`; no account, runtime network request, or credential was used. Raw matrix `/tmp/docker-sbx-oauth-optional-presence-20261105.log`, SHA-256 `e0a82d322f9a56b4beea418853bad260c76e448ca9cd541008e3eeafd32a3f83`. This is schema-validation evidence only, not sandbox runtime OAuth parity.
- Same-input CLI comparison, 2026-11-05: built local `rsbx` from the OAuth feature worktree and ran `rsbx kit inspect <directory> --format json` against synthetic cases accepted/denied by the installed original `sbx kit validate --offline`. Results match for five controls: normal OAuth `spec.yaml` (accept), passthrough without sentinels in `spec.yml` with numeric `schemaVersion: 2` (accept), omitted resource hosts (accept), missing sentinels without passthrough (deny), and IPv4 token host accepted at schema level (accept). Both sanitized result logs have SHA-256 `5374752bf5f634d43610a543fcaf503b09e1e214727ae6ce7a9a3c54d04e7dcf` under `/tmp/rheic-sbx-parity-20261105-0100/`. This local CLI comparison does not test sandbox creation or runtime OAuth; daemon fail-closed rejection remains in place. A positional-flag parsing mismatch discovered during the probe was fixed and covered by a CLI runner test.
- Directory spec precedence probe: with a valid `spec.yaml` and malformed `spec.yml` in the same temporary directory, both original and local CLI accept the directory, confirming `spec.yaml` takes precedence. Sanitized logs both hash to `aec09eff400c6d17705d37e96be0766093a31ec88290b94227a23441d0a61b5f`. Both temporary directories were automatically removed.
- Official documentation rechecked 2026-10-30 (documentation, not a new runtime observation): the registry proxy supports both image pull and push, and the Docker Hub path reuses the `sbx login` session. All-sandboxes entries added after a sandbox is created are not picked up by that existing sandbox; sandbox-scoped entries can be used for existing sandboxes. The registry realm is HTTPS, exact host/path, with no URL userinfo/query/fragment; same-host and documented built-in relationships are accepted without an extra endpoint, other hosts need explicit configuration. Host-only, all-sandboxes and named-sandbox scopes are distinct. Sources: https://docs.docker.com/ai/sandboxes/configuration/credentials/ and https://docs.docker.com/ai/sandboxes/workflows/authentication/.
- Current official credential docs rechecked 2026-11-05 (documentation evidence, not a new `sbx v0.50.1` runtime probe): Docker describes registry proxy support for guest pull **and push**; Docker Hub credentials reuse `sbx login`; non-Hub credentials use `secret set --registry`. Host-only scope supports template/kit pulls; all-sandboxes and named-sandbox scopes additionally allow proxy-authenticated guest operations. Docs describe a trusted `--registry-auth-endpoint` bound to exact HTTPS realm host/path and say `docker login` credentials are fallback for v2 kit pull/push, not general local sandbox login. The installed binary's v0.50.1 help/static evidence is narrower and does not prove which of these current documented paths were active in that version. Version-matched runtime result remains `unknown`. Source: https://docs.docker.com/ai/sandboxes/configuration/credentials/ (sections “Registry credentials” and “Trust a private registry authentication endpoint”).
- Version-bound recheck 2026-11-04: installed macOS arm64 `sbx v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4` (SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`) describes `--registry` in `secret set --help` as pull credentials and documents host-only, all-sandboxes and named-sandbox scopes. Current official credentials docs explicitly say the host proxy supports guest image pull and push, and that host credentials are not written to the sandbox. This is a documentation/help discrepancy for the same product family, not proof that the installed version can or cannot push. Static binary strings/function names expose registry upload and authorization paths but establish neither their connection to guest traffic nor successful or secure runtime behavior. No registry push runtime probe was run; treat compatibility as documented target with runtime status unknown until a controlled registry test is available. Source: https://docs.docker.com/ai/sandboxes/configuration/credentials/.
- Docker documents a private Docker Engine per VM, no direct host daemon or cross-sandbox network, and network policy on host-proxied traffic; outbound TCP destinations require allow rules and UDP is disabled by default. The documentation does not establish the transport identity mechanism, exact proxy topology, treatment of issued registry tokens, active-transfer revocation or behavior for every redirect/range failure. Those details remain UNKNOWN until version-bound controlled probes; they must not be inferred from claims about host-side stored credentials. Sources: https://docs.docker.com/ai/sandboxes/security/ and https://docs.docker.com/ai/sandboxes/security/defaults/.
- Read-only local identity check on 2026-10-30: `/opt/homebrew/bin/sbx version` reports `v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`. No registry or sandbox experiment was run in this recheck; current documentation and historical baseline cannot establish behavior of that installed binary without a new controlled probe.
- Read-only CLI help probe on 2026-11-04, same binary/version and SHA-256: `sbx secret set --help` describes host-only, all-sandboxes and named-sandbox registry scopes, a trusted HTTPS cross-host auth endpoint, and proxy use for guest registry login. This is the advertised CLI contract, not runtime evidence for credential transport, revocation, push success, or endpoint enforcement. Raw output `/tmp/docker-sbx-registry-help-20261104.log`, SHA-256 `be6303362cd7d0ad0eb9e2f02698fdb03f38b273c1d3b7217eab959ff6b40779`.
- `secret rm` same-binary help comparison, 2026-11-05: original `/opt/homebrew/bin/sbx` v0.50.1 exposes aliases `remove/delete/unset`, optional interactive selection, service/OAuth/custom-secret deletion, registry scopes, `--all`, and `--force`. The Rheic CLI worktree now implements aliases, the interactive selector, `--all` over currently indexed supported credential types, terminal confirmation with a noninteractive fail-closed default, `--force`, and matching registry default/all-sandboxes/named-sandbox scopes. Custom/placeholder-secret removal remains unsupported. Global `secret rm openai` also logs out the host OpenAI account; `--oauth` selects OAuth-only removal and `--sandbox` only removes that sandbox's API key. The earlier help output predates these follow-ups and is surface evidence only, not runtime parity. Latest raw help and local check evidence are recorded in PLAN.md; CLI checks use `/tmp/rheic-oauth-kit.work` local SDK code and do not replace standalone tagged-dependency CI.
- Follow-up on the pinned same binary, 2026-11-05: `/opt/homebrew/bin/sbx` remains v0.50.1+dirty, SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`. Read-only `sbx secret rm --help` explicitly exposes `--placeholder` removal and says `--all` covers custom secrets in addition to service secrets, OAuth tokens, and registry credentials. Raw help `/tmp/docker-sbx-secret-rm-help-20261105.log`, SHA-256 `76b3efa37f24260d38e257a5faa784f61c0af59b444e4d40ed24cb2b0a8d368a`. This is the advertised command contract only; no placeholder value was queried or removed. Rheic has no custom-secret persistence model, so these operations remain unsupported and fail closed.
- Push-path static probe on 2026-11-04, same local `sbx v0.50.1` artifact (SHA-256 above): bounded byte-window inspection found strings for `X-Registry-Auth` validation, a `push,pull,delete` action set, and a missing upload `Location` error under `/v2/<name>/blobs/uploads`. This proved only that the binary contains write-related code paths; it did not establish routing, credential handling, authorization, redirect policy, or runtime success. The later Docker Hub auth-forward implementation entry below supersedes the then-current pull-only status; runtime behavior remains unknown pending a controlled VM comparison.
- Rheic transport inspection 2026-11-04: the initial `cmd/rheic-proxy-helper` rejected `CONNECT`; its configured registry route was HTTP forwarding, and `internal/secretproxy` stripped guest `Authorization`. A subsequent user-authorized implementation adds a per-sandbox TLS forward path with a native-vault CA, guest-only public CA bootstrap, scoped synthetic bearer sentinels, and host-side token exchange. A synthetic controlled registry/auth contract fixture passes pull, Docker Distribution upload init/PATCH/finalize, manifest PUT, issued-session cancellation and negative authorization controls. The existing gateway `RegistryTransport` remains read-only; daemon write requests use a separate IP-pinned method/path transport. Fresh race tests and all local static/security checks passed on Go 1.27.3 Darwin/arm64; local TLS fixtures validate CONNECT, certificate hostname and SNI/Host binding. No external registry, live VM acceptance, or same-platform `sbx` runtime comparison was run, so runtime behavior and parity remain unknown. Raw local check evidence and hash are recorded in PLAN.md; do not call this runtime parity before those gates pass.
- OAuth CLI recheck on 2026-10-30, macOS arm64: original `/opt/homebrew/bin/sbx` SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`. Read-only `sbx login --help` and `sbx logout --help` exit 0; login offers browser login and `--username`/`--password-stdin`, while logout describes stopping local sandboxes and has `--force`. `sbx secret set --help` describes local `--oauth` for global OpenAI only; cloud differs. A freshly built local `ksbx login --help` exits 2 and exposes registry-specific flags instead. These are CLI help/exit observations, not proof of an actual browser, token exchange, account state, revocation, or logout runtime effects. Raw synthetic-free output and exit codes: `/var/folders/fm/1fc0jlhn2xz5blchxdbzy58h0000gn/T/ksbx-oauth-evidence-qqj89ivv/`; SHA-256 for sbx login help `a5f14d4416ea750911985e5fc5df0473e600b5df68c05b4d8d01e420c7a5761b`, secret help `0d185bc2dd8651566eb24123d92fcdbe6bb8c793c799dccc24f0608b85a606ab`, ksbx login help `88f4a0fbd6c43574be502c3cc9b6fe28672e619ce22a6a93b341264a94fd9f0a`. Temporary artifacts are not durable CI evidence.
- Docker Hub grant recheck on 2026-10-30: official `docker/cli` source commit `8c8a77521af82b08bf3499cafb4c0e2e7b024936`; relevant file hashes: `internal/oauth/manager/util.go` `7eb1cb0e9ec3af3a3feb9e4b3d05a2a93af171374b782ea528e94fc19207d9ac`, `internal/oauth/api/api.go` `aeb99157cfb7f5409d1e511d249f352527c9677d813f1f05ae0ff8b2e76c7521`, `internal/oauth/manager/manager.go` `1bbba24a3674649af9f146c7f40dd1a014f241d1ee9c4b4d516780b8e8cf0b7e`, registry login `7f54bb9f62c6d758ae41d58f79fb94a9834c26e898f3b817b4c4f58a88819bc3`, logout `a616a648a2f385ef7c677e4c7d03f3e66423b2ec095a3824294bb38b6e461fdb`. Source defines the public Docker client ID `L4v0dmlNBpYUjGGab0C2JtgTgXr1Qz4d` and describes Auth0 `/oauth/device/code`, `/oauth/token`, `/oauth/revoke`, scopes `openid offline_access`, audience `https://hub.docker.com`, and Hub `/v2/access-tokens/desktop-generate` (PAT endpoint success is HTTP 201). The same client ID and Docker login endpoints are present in strings of the installed `sbx v0.50.1` binary (SHA-256 above). This is a public client identifier, not a secret; Rheic follows the Docker account flow and does not need its own OAuth registration. `sbx login` documentation confirms browser login and supports username/PAT stdin for headless login. `sbx logout --help` says stop running local sandboxes; `--force` skips confirmation. These source/help observations do not prove all runtime effects of the installed `sbx`. No device code was requested, no browser opened, and no account/keychain state changed.
- Account-command help parity recheck, 2026-11-05, same installed `sbx v0.50.1` binary/hash: read-only `sbx login --help` and `sbx logout --help` show `Description`, `Usage`, `Examples`, command flags and global `--cloud`/`--debug` flags; logout's documented action is “Stop running local sandboxes and sign out of Docker” and it offers `-f, --force`. Rheic CLI was updated to match the command descriptions/examples/long flag presentation, local logout description, and `-f` behavior/completions; its unsupported global flags are intentionally not advertised. Raw Docker/Rheic login help hashes: `4317a9e76b9bac459b1f94e89b6f473c6faf839d69b2909e783c29057f2a0230` / `2bdceef91cfccacbd66e86df661f1726727825e5eccb32e190bc6a4f51fc3b30`; logout hashes: `9e5e0b39dd850b26f2f83b22c13fb2de9924a99d56082a87bd28ab3fadefeb24` / `0a416a15f2b5c79bd3f2783e9a3fdaa1f73c5a4c43b845466f261e567aaa9457`. Docker output is help-only baseline evidence; no login/logout action or credential state was accessed. This does not establish browser, token, stop, or revocation runtime parity; details and test limits are in PLAN.md.
- Install documentation rechecked: on macOS Docker provides `brew install docker/tap/sbx`, supports Apple silicon on macOS 14+, and documents browser-based Docker OAuth through `sbx login`. Docker Desktop and a host Docker Engine are not required. This is the account sign-in flow, whereas Rheic's current `ksbx login` stores registry credentials only; account OAuth and a released Rheic installer remain unimplemented. Source: https://docs.docker.com/ai/sandboxes/install/.
- Dynamic: synthetic custom secret scoped to sandbox A reached controlled HTTP host as real value; same request from sandbox B carried placeholder; after secret removal next A request carried placeholder; marker absent from checked env and `/proc/1/environ`. Only HTTP local, no TLS/redirect/OAuth/refresh.
- Rheic registry status after the 2026-11-05 forward implementation: Docker Hub guest pull/push is covered by controlled synthetic fixtures and standalone daemon checks, but no owned-VM guest Docker or same-platform `sbx` runtime comparison has passed. Non-Hub guest registries, explicit custom auth endpoint binding, and Docker credential-store fallback remain unimplemented. Host-only credentials are excluded from guest auth; Docker account login stores credentials host-side. `ctr images pull` remains anonymous and outside the guest broker. Gateway source contains DNS binding/CNAME and TLS SNI checks, but deployed-binary/live VM enforcement remains unknown. Do not mount host `~/.docker/config.json` or pass credentials in ctr args/env. No registry runtime-parity claim.
- L14-OA-04 follow-up, 2026-11-02: the previous one-time-code/Enter UX gap is implemented on feature branches. Additive API PR #9 introduces a bidirectional device-login stream; only the printable user code and validated same-issuer HTTPS URL cross the local RPC. CLI prints those values, waits for Enter before daemon browser launch/polling, and explicitly instructs the user to paste the URL and code if browser launch fails. Daemon treats only the typed browser-unavailable result as non-fatal and continues device polling; cancellation/deadline and other handoff errors still stop login. EOF and Ctrl-C stop before handoff; stream cancellation during polling stops local work. The provider-issued device code is not revoked on cancellation and remains valid until provider expiry. Synthetic service + gRPC + SDK + CLI controls pass; CLI and daemon gates pass, and the daemon Linux amd64 cross-build passes. API CI run 41460268251 was green before the subsequent status addition. No live browser, real account, or provider behavior is claimed; PKCE loopback still lacks a manual callback fallback.
- L14-OA-11 follow-up, 2026-11-02: API PR #9 now also adds `AccountService.Status`. It reports only whether OAuth tokens or the Docker PAT ownership marker are stored in the host vault. SDK and CLI expose this as `ksbx login --status`; this does not establish validity, expiry, or upstream acceptance. Unknown providers fail closed, vault errors fail unavailable, and no names/tokens/fingerprints leave the daemon. Synthetic present/absent, unconfigured-provider and vault-failure controls pass; all four local `make test check lint vuln` gates pass, with daemon gates rerun after the vault-failure control. The contract fingerprint is `4fcb2fa016d8b60ee5fa01f109234a7d22985775cea50c78b104683ac9a74e17`; updated API CI run 41462852773 passed. No live keychain/account was inspected. Service-secret proxy refresh integration, process-crash rotation recovery, cross-platform behavior, actual provider verification and independent review remain open.

## 9. MCP и SSH

- Docker MCP: host gateway endpoint per sandbox; remote HTTP, local stdio, OCI/host Docker; static/dynamic; OAuth/DCR/custom headers; server/tool/resource/prompt policy; meta-tools; SSRF/private/link-local/metadata warnings; local stdio runs outside VM with host privileges.
- Dynamic fake stdio MCP: registration, host execution, initialize, tools/list, tools/call (`fixture-pong`), unload removed tool; no policy/OAuth/revoke.
- SSH: Docker docs default agent forwarding enabled; прежний план Rheic предусматривал opt-in. Совместимый default требует согласования security-контракта и проверок; forwarding в новом модульном продукте не подтверждён. SSH ends at daemon, guest sshd not required; managed config/ProxyCommand, host key, local forwarding limited to guest loopback; six desktop/editor integrations. Runtime SSH signing/cert/cleanup not tested.
- Source audit: Windows `win-sshproxy` uses host `net.Dialer`; macOS/Linux gvproxy passes virtual network stack. Separate platform trust boundary, not proven guest bypass.

## 10. Kits, templates, environments

- Kits v3 recommended; v1/v2 supported. v3 requires sbx ≥0.45 and all-v3 composition; workload/mixin/set; OCI descriptor annotation `vnd.docker.sandbox.kit.descriptor`; capabilities with min version/local restrictions; signatures/provenance; source allowlist; persistent volumes survive rm; host mount only declared exact path; kit install runs root inside sandbox.
- Templates: save/ls/rm/export/load; container FS only, excludes mounts and `/var/lib/docker`; guest-resident secrets can be captured; agent config files recreated; cache pull policy.
- `sbxenv.yaml` schemaVersion 1: args, merge precedence, plan/apply/update/exec/rm, host lifecycle/credential commands require approval, stale plan; cloud subset.
- Dynamic: template save non-TTY requires terminal/`--force`; `--force` not in help; PTY attempt hung >150 s; template not created, sandbox removed. Kits v3 upstream unit tests passed, not Rheic TCK.
- Rheic partial implementation, 2026-11-06: feature branch `feature/P-13-env-plan-preview` adds `rsbx env plan [PATH...]` as a static preview. Explicit paths merge in order and skip home defaults; no paths read current-directory `sbxenv.yaml` with optional `~/.sbxenv.yaml` defaults merged first, following the pinned Docker help surface. `--name` overrides the preview name and is accepted after positional paths. Parser accepts only the implemented schema subset, rejects unknown fields, YAML aliases and extra documents, caps files at 1 MiB, parse trees at 20,000 nodes and nesting at 64, resolves relative workspaces against the declaring file, and retains only sorted environment variable names (values are discarded). CLI never queries daemon state, quotes workspace paths to prevent terminal control-character injection, and rejects other env subcommands. Default resolution and name override have synthetic unit coverage, not same-version runtime output evidence. Standalone `GOWORK=off make check test lint vuln`, module tidy, Linux/amd64 and Windows/amd64 builds passed; `FuzzDecodeDocument` ran 30 seconds without failure (619,183 executions). CLI CI runs `42201473935` (default paths) and `42202070681` (name override) passed all 11 jobs. This does not implement full YAML semantics, stale-plan/state comparison, approval, apply/create/run/exec/rm or host commands. Same-version read-only `sbx env --help` and `sbx env plan --help` captures from installed `sbx v0.50.1` are `/tmp/rheic-p13-sbx-env-help-20261106.txt` (SHA-256 `37ab79d99bfdc8842fbc5862e7b69643ea19660e709d12ae667bf75d3fb5a8ef`) and `/tmp/rheic-p13-sbx-env-plan-help-20261106.txt` (SHA-256 `e7d8149adaa4dd2bcb82960513267d8373a37fc5562da4f6d5046f78997c50a1`). The official Docker `sbx-releases` tag v0.42.0 (commit `bdfd32b`) establishes that `args` and `${{ env.args.NAME }}` interpolation predate v0.50.1; its release notes also describe environment precedence. The versioned Docker release notes for v0.43.0 establish that `${{ env.projectDir }}` and `${{ env.fileDir }}` references were already part of environment files before the v0.50.1 baseline ([Docker Sandboxes release notes](https://docs.docker.com/ai/sandboxes/release-notes/#0430)). Follow-up on CLI PR #43 now expands those references in any supported YAML value: `projectDir` uses the first explicit path's directory (or the working directory when loading user defaults), while `fileDir` uses each declaring file's directory. Focused tests, full standalone checks, and both 30-second package fuzz runs pass. Unknown directory references are rejected. The synthetic Docker `env plan` runtime probe did not run: the execution tool rejected the command before process start because its cleanup trap used `rm -rf`; no fixture was created and no Docker state or credentials were touched. Thus this is parser/CLI unit evidence plus Docker help/release-note evidence, not output/runtime parity. Keep P-13 partial until same-version fixtures and remaining lifecycle/security behavior are validated. Follow-up 2026-11-06: CLI PR #43 head `a140a16` adds schema validation for `args` declarations (default xor required, enum xor RE2 pattern), ordered `--env-args-file` values and higher-precedence repeatable `--env-arg` values. Values are validated transiently, omitted from the returned plan and rendered only as redacted names. Help and EN/RU docs warn that command-line values can appear in process listings; sensitive values should use an args file. Commit `f4e9e36` adds one-pass `${{ env.args.NAME }}` interpolation across supported YAML values. Plain scalar substitutions are reparsed as YAML scalars (so numeric options remain numeric); quoted/embedded references remain strings; escaped `$${{ ... }}` remains literal; substituted text is not recursively expanded. Field-name and `args`-block references are rejected. Defaults are validated before later-file merges, and expansion is size bounded. Kit arguments remain unsupported. Standalone checks, Linux/amd64 and Windows/amd64 builds and three 30-second fuzz targets passed: parse values 13,706,801 executions (`/tmp/rheic-p13-env-args-fuzz-20261106.log`, SHA-256 `602ec272f53a1ec9c02e60eb894145873666e438ee79a51db463a90078e36db3`); interpolation 14,588,319 (`/tmp/rheic-p13-env-args-interpolation-fuzz-20261106.log`, SHA-256 `a6b6cdf53694e6d17a0fc459e5ce827b99ed7f1dc0ddbc567f5eecfeb94af639`); document parser 757,188 without failure, but throughput stalled during part of the run (`/tmp/rheic-p13-env-args-decode-fuzz-20261106.log`, SHA-256 `f24f9dd87be3191f717fe119ce7bde1157e145b374c70eef7d422f1e39974fa8`). Commit `6bcbc3e` also removes parsed YAML from retained source state: a bounded first pass records argument declarations and SHA-256 file identities, then a second pass reopens each input and rejects changed files. Combined input is capped at 32 MiB; argument declarations at 20,000; transient argument maps are cleared. CI run `42212554281` passed all 11 jobs, including Windows Test/Build, SBOM and vulnerability scan. Local race/vet/lint and both cross-builds passed; local govulncheck was blocked because DNS could not resolve `vuln.go.dev`. PR review remains pending; live runtime semantics and parity remain unknown.

P-13 preview follow-up, 2026-11-06: the official Docker `environment-files.md`
revision `a698d3a0e6363403d3fd300ac2815215d88758f5` (published before the
v0.50.1 release) documents the `ports` list fields `sandbox`, optional `host`,
`protocol`, and `hostIP`, as well as list concatenation. The CLI PR now parses
and validates those declarations, merges port lists in file order, and shows
the declared values in static preview. Omitted host ports are displayed as
ephemeral; omitted protocol and hostIP remain labeled `default` rather than
guessing effective host binding behavior. No socket is opened. Focused tests
cover list merge, port bounds/protocol and IP validation, and preview output.
Standalone CLI checks, module tidy, Linux/amd64 and Windows/amd64 builds pass;
both 30-second fuzz targets passed (`FuzzDecodeDocument`: 856,200 executions,
raw `/tmp/rheic-p13-env-preview-fuzz-20261106.log`, SHA-256
`e9b809cb3f205ce21e51f84936aea10cda19945f35c1e61c300995170857ef75`). The
bilingual docs build passed. Updated CLI PR #43 head `a80620f` passed all 11
CI jobs in run `42205492288`; review is still pending. This schema slice is
not Docker runtime parity.

**Environment command surface check, 2026-11-06.** Read-only help from the
installed macOS/arm64 Docker `sbx v0.50.1` binary (`/opt/homebrew/bin/sbx`,
SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`)
shows `env plan/create/run/exec/rm`; `env ls` and `env apply` are not commands.
Rheic should map provisioning to Docker's `create` behavior and must not add
aliases that diverge from this baseline without an explicit product decision.
Official references: [environment files](https://docs.docker.com/ai/sandboxes/configuration/environment-files/),
[`sbx env`](https://docs.docker.com/reference/cli/sbx/env/). This confirms
command/help surface only; no runtime environment was created.

**MCP API contract, 2026-11-07 (updated).** API PR #16 at head `9090c66`
(`v0.0.18` candidate) proposes `SandboxService.MCPCall` and redacted
`ListMCPServers`. Call requests carry no approval token or executable command;
daemon-side registry resolution, policy, bounded validation and approval are
mandatory. Inventory excludes credentials, header values and OAuth identity,
and must not start servers or auth flows. Local race/static/vuln, tidy and
deterministic generation checks passed after defining a 1 MiB argument limit
and 4 MiB result limit; raw log `/tmp/rheic-api-mcp-repro-20261107.log`
(SHA-256 `5bf169a5d7e7370800d65a904b16491fdea454b149a729f3122a0998982e381c`).
CI run `42294760288` passed all 10 jobs for this head; no review is recorded. API
`v0.0.17` was published while the PR was open, so this candidate uses
`v0.0.18`. SDK commits `dbdf09d`, `39f6db3`, `533e1b2`, `5aaf360` and
`a79911b`, `50e8125` and `5f90237` add local `Call`/`List` wrappers, enforce those size limits, and configure/test the bounded gRPC framing limit.
SDK race/static/vuln and Windows cross-build checks pass with a temporary
workspace replacement; raw log `/tmp/rheic-sdk-mcp-repro-20261107.log`
(SHA-256 `3ac729d499d118d93a027281a1cd9cc9497fd196575f8f747466a0caee59cc38`).
The gRPC client receive cap is 5 MiB so a 4 MiB JSON result plus protobuf
framing fits; the daemon must configure a matching bounded send cap. A focused
SDK follow-up tests the exact 4 MiB positive boundary and that 4 MiB + 1 byte
reaches the SDK validator (log
`/tmp/rheic-sdk-mcp-grpc-boundary-20261107.log`, SHA-256
`cadd75142ce9b507e25001aac2429cb65c33bbe9c96f34700be4a44ee282d05a`).
`go mod tidy -diff` still cannot run standalone until API v0.0.18 is tagged
(`unknown revision`); the SDK branch is local and must not be published before
that dependency exists. This is contract evidence, not gateway runtime or
parity. Daemon registry, stdio manager, approval flow and CLI remain absent.

**MCP CLI surface check, 2026-11-07.** Read-only help from the same installed
`sbx v0.50.1` binary lists `mcp add/auth/inspect/load/ls/rm/unload`. `mcp ls`
reports registered gateway servers and their transport/usability/auth state;
it does not invoke tools. Captures:
`/tmp/rheic-p39-sbx-mcp-help-20261107.txt` (SHA-256
`1b388e00fba0d98a8876f7af0366224f497833053b04e0bf070a54e18353297b`) and
`/tmp/rheic-p39-sbx-mcp-ls-help-20261107.txt` (SHA-256
`07a4a8600e0a93d5a34cbeeee285191beb9a2a24279841177742cce0184a0779`). The
API PR #16 now proposes a redacted local inventory RPC, but daemon registry
and registration/load-state implementations remain absent. `mcp call` must not
be exposed until daemon approval and registry policy enforcement are
implemented. `mcp call` is a planned Rheic extension, not a Docker CLI parity
claim. The proposed list omits the signed-in identity Docker's help says it
shows; treat that as an open parity/security difference. This is help-surface
evidence only; no MCP server was contacted.

**MCP registry and process boundary check, 2026-11-07.** Read-only help for
`sbx mcp add/load/inspect/auth` confirms that `add` records either a remote URL
or a local stdio executable plus args/cwd; local stdio runs on the host with
full permissions. `load` attaches an existing registration to a sandbox;
`auth` can start remote OAuth and has separate status/removal subcommands.
Captures and SHA-256: `mcp add --help`
`/tmp/rheic-p39-sbx-mcp-add-help-20261107.txt`
(`4531e05061263549fbf73e1afe572f3c2cce7d4a955535101753697ea4e2bed2`),
`load` `81743c79a87d1e50a2e7bff85889e095f24daf4bd0ddd7f2e117cd2528d39dd1`,
`inspect` `e933567b3889b463a84cd3e02bbe38873328b7d7617042b78554dd51035a8892`,
and `auth` `a750351ee075e2dcabae71b434a67ce361afb240fa60b12a2cf97e8d4a460eaa`
(all under `/tmp/rheic-p39-sbx-mcp-*-help-20261107.txt`). At this initial
baseline-inspection checkpoint, no command had been run to register, authorize,
load, or invoke an MCP server, and the Rheic implementation had not yet been
started. The later implementation evidence below supersedes the earlier
statement that no daemon registry existed. The implementation remains
fail-closed until trusted approval and policy enforcement are provided.

**MCP header secret syntax recheck — 2026-11-09.** Same-platform read-only help
for pinned `sbx v0.50.1` (binary SHA-256
`a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`) says
`sbx mcp add --header 'Authorization: Bearer ${api-key}'` resolves the
placeholder from the host secret store at connect time. The documented flag is
`--header`; the help does not list Rheic's separate `--secret-header`. This is
help-surface behavior only: no malformed registration, server contact, or
registry mutation was probed. Evidence bundle:
`/private/tmp/rheic-sbx-mcp-baseline-20261109/SHA256SUMS`, SHA-256
`a429e1602b05171e180de3dfe2d54c20a2cb5ffe57e71c1fbdaf4c8ea478e8d0`.
Rheic's explicit flag split is a confirmed syntax difference, not runtime
parity; current status and owner/security decision are in PLAN.md.

The official Go MCP SDK v1.8.0 `mcp.CommandTransport` starts the configured
`exec.Cmd`; its close path signals/kills that direct process. Source capture
from module cache: `mcp/cmd.go`, SHA-256
`88356531c73e1c9a3d5a0775b303919891baf36ef3e955c3368579ea3eb00bc4`; the
tagged source is [available here](https://github.com/modelcontextprotocol/go-sdk/blob/v1.8.0/mcp/cmd.go).
It does not establish descendant process-group/job-object cleanup. Rheic must
wrap or replace that lifecycle before using `CommandTransport` for host MCP
servers; the upstream SDK transport alone is insufficient evidence.

**Current MCP approval documentation check, 2026-11-07 (not pinned to the
baseline binary).** Current Docker documentation describes MCP tool-use policy
as default-deny and `@requireApproval` as a per-request, in-session MCP
elicitation; approval is denied if the originating client cannot present the
prompt. The [policy reference](https://docs.docker.com/ai/governance/reference/mcp-policy/)
and [MCP gateway guide](https://docs.docker.com/ai/sandboxes/mcp-gateway/) were
retrieved 2026-11-07, but these pages are not versioned to the installed
`sbx v0.50.1` baseline (released 2026-10-28). The [release notes](https://docs.docker.com/ai/sandboxes/release-notes/)
date v0.51.0 to 2026-11-03 and say approval-gated MCP calls proceed after
approval, including with newer clients; they don't establish when this flow
first shipped. Treat this as current-documentation evidence only; confirm
behavior with the pinned binary and a controlled positive/negative runtime
probe before choosing Rheic's approval transport. This evidence did not prove
that the same flow exists in the pinned binary. Rheic's current local
implementation still fails closed until its daemon has a production trusted
approval provider and applicable policy enforcement.

**Pinned binary approval-string probe, 2026-11-07.** The installed target is
Mach-O arm64, SHA-256
`a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`; `go
version -m` reports Go 1.27.3, module `github.com/docker/sandboxes`
`v0.50.1+dirty`, VCS revision `ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`,
and `vcs.modified=true`. The binary includes static strings `host MCP approval
pending`, `MCP approval also covers later gateway restart`, `requireApproval`,
and `approval digest mismatch — request modified since ApprovalRequired was
raised`. Captured output:
`/tmp/rheic-sbx-mcp-static-20261107.txt`, SHA-256
`fd951108d61f141cf3ace3e25067e2e8821043faa2e89e69dc68cb51c43b3bee`. This is
static-string evidence only: the binary bundles MCP, agent, and policy code;
the strings do not identify reachable call paths or prove approval behavior.
`sbx --version` is unsupported on this build; version identity comes from Go
build metadata plus the binary hash. A controlled same-version runtime probe
is still needed to distinguish host registration approval from per-tool-call
elicitation and determine whether the approval survives restart.
The bounded public-source lookup `git ls-remote
https://github.com/docker/sandboxes.git refs/tags/v0.50.1` returned GitHub
“Repository not found” (raw output `/tmp/rheic-sbx-source-availability-final-20261107.txt`,
SHA-256 `d3240caef0ad765821657ebee6c47b74c1fb386bdc06218c32d7f9e91ad7268b`).
This only rules out that candidate public URL; source elsewhere may exist.

**Environment lifecycle implementation, 2026-11-07.** CLI PR #49 head
`a2ef8ef` adds `rsbx env create/run/exec/rm` for the supported subset
(agent/name/workspaces, ports, environment variables and CPU/memory). Create
and run require terminal approval or invocation-scoped `--force` before
creating a missing sandbox. Run checks name/agent/workspace, then reuses an
existing match without re-provisioning. Exec supports the Docker-style
optional `--`, default current-directory config and existing exec flags.
`rm` checks the same name/agent/workspace identity, confirms in a terminal by
default and supports `--force`; credential bindings are not removed. Values
stay in a separate execution loader, pass shared exec validation (including
guest-secret reference rejection), and are cleared after use. Unsupported
schema fields fail closed. Docker `sbx v0.50.1` has no `env apply` or `env ls`;
those aliases are not added. Credential provisioning/removal,
`--prune-bindings`, state reconciliation, full schema support, live VM and
same-version runtime comparison remain open. Local standalone race, vet,
strict lint, vulnerability scan, tidy, Windows/amd64 build and test-package
compile passed; raw log path/hash are in `docs/EXECUTION-PLAN.md`. CI run
`42285475984` passed all 11 jobs; review is absent. No runtime parity is claimed.

**Baseline version boundary, 2026-11-07.** Docker release notes date v0.51.0
to 2026-11-03, after the pinned v0.50.1 baseline. The v0.51.0 notes explicitly
add an interactive create offer to `env exec` and confirmation-based adoption
when `env run` finds a matching sandbox whose environment records were lost.
Those newer behaviors are not silently treated as v0.50.1 requirements.
Likewise, the current MCP gateway page contains details newer than the pinned
binary; it is supplemental architecture research, not same-version runtime
evidence. Sources: [Docker v0.51.0 release notes](https://docs.docker.com/ai/sandboxes/release-notes/#0510),
[current MCP gateway documentation](https://docs.docker.com/ai/sandboxes/mcp-gateway/),
[official MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk), and
[MCP stdio transport specification](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2025-11-25/basic/transports.mdx).
The SDK implements protocol client/server and stdio transport APIs; a future
Rheic daemon integration must still add its own host-command approval,
restricted execution context and process-tree cleanup. No package has been
added yet.

## Fresh module vulnerability audit — 2026-11-06

Standalone audit used detached worktrees at `origin/main`: runtime `b027665`
and daemon `96ca84f` both reported reachable GO-2026-6865 in
`github.com/klauspost/compress v1.20.0`, fixed upstream in v1.20.2. Runtime
traces reached `ctr.Backend.Exec`; daemon traces reached
`registrycredentials.Store.ExchangeScopedToken`. Raw scans:
`/tmp/rheic-runtime-precompress-govuln-20261106.log` (SHA-256
`0fd4411fa9f6e3a34ba02db2d47af447689dea0e2c92dfe8d99f604b6b3507d0`) and
`/tmp/rheic-daemon-precompress-govuln-20261106.log` (SHA-256
`849a751a8db0451199f2564402ecadef9fb358289fd4d8e76b669292fa644cd8`). Both
PR branches now pin v1.20.2. Standalone race/vet/lint/vuln/tidy, Linux/amd64
and Windows/amd64 builds passed, and GitHub CI is green for runtime PR #30
(`42206547926`) and daemon PR #46 (`42206545452`). Both await review and merge;
the vulnerable dependency remains in the released main/tags until then. This
does not replace independent security review or close M7.

Fresh standalone checks for API, core, gateway, SDK, CLI and guest passed.
The API generated-code drift check (`buf generate`) and `buf lint` passed.
Post-fix full module logs and hashes are indexed in `docs/EXECUTION-PLAN.md`.
Gateway policy/registryauth, runtime manifest, daemon OAuth and CLI kit fuzz
targets each passed a 30-second run; this is not platform runtime acceptance.

## Windows compatibility scope — 2026-11-03

- Docker's current install documentation specifies Windows 11, x64 Intel/AMD,
  and the Windows Hypervisor Platform for local sandboxes. Its public
  architecture documentation describes per-sandbox Linux microVMs, direct
  filesystem passthrough for workspaces, isolated Docker Engine state, and
  host-side outbound TCP policy/credential proxying. These are documented
  user-visible behaviors; the pages do not identify Docker's Windows VMM or
  guest-control transport.
- The inspected `sbx v0.50.1` artifact is the macOS arm64 build. Static source
  analysis records a Windows `win-sshproxy` path using host `net.Dialer`, while
  the observed macOS/Linux gateway uses the virtual network stack. This does
  not reveal the Windows guest IPC, workspace, or QEMU implementation. No
  Windows `sbx` binary or Windows host execution evidence is available in this
  RE set.
- Therefore the Windows implementation follows the documented platform and
  behavior contract but does not claim internal transport parity. QEMU WHPX
  and the private virtio-serial pipe are Rheic implementation choices. They
  must retain the same workspace isolation, per-sandbox persistence, private
  Docker Engine, and host-enforced network policy before any parity claim.
- QEMU 11.1's invocation reference documents a single duplex Windows named
  pipe for `-chardev pipe`. Its `-netdev stream` transports are TCP, Unix-domain
  sockets, or an already-open socket handle; the documented interface does
  not offer a Windows named-pipe transport for Ethernet frames. The private
  virtio-serial ACL therefore protects guest control only. Windows gateway
  startup remains fail-closed until the packet transport has an authenticated
  and access-controlled design. Source: [QEMU system invocation reference](https://www.qemu.org/docs/master/system/qemu-manpage.html), sections `-chardev pipe` and `-netdev stream`.

## 11. Агенты, модели, TUI, интеграции

- 11 local agents: Claude Code, Codex, Copilot, Cursor, Devin, Docker Agent, Droid, Gemini, Kiro, OpenCode, Shell.
- Auth classes: API key, host OAuth, device flow, proxy-managed OAuth, multi-provider; args after `--`; project config only; user-level host config not imported; YOLO/auto-approve varies.
- Gemini docs conflict: Authentication allows interactive Google login with sandbox scope; Base image describes OAuth disabled/API-key proxy. UNKNOWN until a pinned image probe.
- Models: local/hosted/custom endpoint for Claude/Codex/OpenCode; `--model` not cloud/v3; Ollama external; GPU experimental NVIDIA VFIO Linux x86_64 only.
- Settings: `browser.enabled`, `clipboard.imagePaste`, `claude.remoteControl`, `env.rememberHostCommands`, `ssh.agentForwardingEnabled` default true, `ssh.agentSocketPath`, `skills.defaultMode`, `kit.allowedSources`, proxy scopes.
- TUI dashboard/network panel; diagnose/events/logs/stats; six integrations (VS Code, Cursor, Claude Desktop, ChatGPT, Orca, T3 Code).
- Rheic TUI decision: user asked not to use Bubble Tea; use stable `github.com/gdamore/tcell/v3` v3.6.0 terminal runtime, with CLI-owned dashboard widgets over `sandboxes-go-sdk`. This is a planned dependency, not implemented parity. Official release history: https://github.com/gdamore/tcell/releases.
- Rheic: only shell label; no agents/TUI/settings/integrations.

**P-05 follow-up — 2026-11-06 (CLI PR #42; not a release).** The
installed Docker baseline remains `sbx v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`,
binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`.
Its read-only run help lists exactly Claude, Codex, Copilot, Cursor, Devin,
Docker Agent, Droid, Gemini, Kiro, OpenCode, and Shell. Rheic CLI branch
`feature/P-05-agent-availability` wires all eleven names to Docker-published
multi-platform template images pinned by manifest digest, adds `rsbx agents
list`, and applies the dedicated guest Docker profile. The change is rebased on
current CLI `main`; local standalone checks and all PR CI jobs pass. OCI manifest inspection
confirmed linux/amd64 and linux/arm64 for all eleven. ARM64 image configs use
`agent`, `/home/agent/workspace`, `tini`, and the `start-docker=true` template
label. Registry digests/configs were captured with `crane` in
`/tmp/rheic-p05-docker-agent-images-20261106.txt` (SHA-256
`9d6fde2e0b35390d37cb8afaa63ec49a67913b90c944877dcfc3df6b1003fc3b`). No image
layers were pulled, no sandbox was created, and no provider account was used.
Shell and Gemini have owned-VM image launch/version probes recorded in `PLAN.md`;
the other nine have not passed an owned-VM launch probe. All Docker built-ins
remain `preview`
until per-agent auth, guest startup, nested Docker, stop/start, cleanup, and
independent security acceptance pass. Kimi and DSH remain Rheic extensions;
Cline remains unsupported. Current public agent pages describe default flags
and auth, but are not version-pinned to v0.50.1; no runtime default-command
parity claim is made from those pages. The actual agent launch command still
needs same-version `sbx` comparison. Historical released-CLI observations above
are unchanged.

## 12. Cloud, governance, audit

- Cloud separate backend/store: no host paths/hardware/local models/skills; separate credentials/policy/templates/volumes; TTL/onTimeout, autoResume, volumes, snapshots/fork, move, public HTTPS ports, SSH certs; API v1 experimental, 58 operations/187 schemas; control vs sandbox bearer split; async 202, idempotency/ETag/pagination/limits.
- Cloud defect documented: `docker exec`/compose exec/healthchecks may see VM filesystem instead of target container; do not reproduce as feature; test canary paths.
- Governance: local presets open/balanced/locked; org allow grants, local deny narrows; approvals; HTTP method/path/query; filesystem policy mount-time; MCP registration/use; Cedar policy reference; sign-in enforcement; audit JSONL local, schema, search/export, SIEM; governance API 8 operations/21 schemas.
- Rheic: absent; no tenant/budget; cloud runtime UNKNOWN/blocked.

## 13. Свежий Docker baseline (2026-10-29)

После восстановления login/keychain, `sbx diagnose`: authenticated, daemon healthy, 17 passed/1 skipped.

- Mountless owned sandbox: guest-private marker and Docker volume persisted across stop/auto-start/stop; cleanup verified.
- Docker baseline cached `docker/sandbox-templates:codex-docker`: `docker info` → `29.7.2 overlayfs cgroupfs`; `docker pull alpine:3.22` (digest `sha256:2e0b81d60597f449baa56dc25d355367869d2dca4cd57e866f1e2b52af3eb55f`); `docker run --rm alpine:3.22 echo docker-ok`; synthetic `docker build`; `docker compose version` v5.5.0; host Docker socket absent.
- This validates Docker baseline, not Rheic nested engine. Rheic guest `docker info` works after vminitd cgroup patch, but nested `docker load/run/build/compose` remains blocked by `unshare: operation not permitted` and default `CapEff`; registry DNS in policy mode unavailable.

## 14. Ограничения и неизвестные

- Подпись установленного bundle конфликтует с прежней успешной проверкой; provenance не подтверждена.
- Guest kernel/rootfs versions Docker установки, полный package inventory и точный VMM configuration — UNKNOWN.
- Полный CFG/data-flow shim/Sailor, CLI→daemon/credentials/MCP цепочки, conditional branches — UNKNOWN.
- IPv6, domain/TTL/rebinding, HTTP/TLS/CONNECT, DoH/QUIC, bypass matrix и independent adversarial review — не закрыты.
- Secrets OAuth/refresh/TLS/redirect/snapshot/logs — не проверены.
- MCP policy/OAuth/revoke, SSH signing/cert/cleanup — не проверены.
- Kits v1/v2 runtime, TCK, signatures/provenance, persistent volume GC — не проверены.
- Agents (кроме shell/partial Codex), TUI, models/GPU, Windows/Linux, cloud tenant/RBAC/tenant isolation/billing/DR — absent/unknown.
- Ни один результат не даёт `verified-parity`; для него нужны общие contract tests Docker и Rheic на одной платформе.

## 15. Что из этого следует для Rheic

1. Использовать открытый стек: containerd Go client + nerdbox/libkrun VM + virtiofs + policy gateway; не копировать Docker shim/Sailor.
2. Guest init должен сам готовить cgroup2 и capabilities для workload image с Docker Engine; Docker baseline подтверждает, что engine находится в workload image.
3. Сеть строить как host-controlled policy datapath с positive controls; default deny, fail closed, revision/audit/revoke, IPv6 либо явно отключён, L7 — отдельный proxy.
4. Credentials — только host broker; sentinel injection; host-only guarantee только для поддерживаемых HTTP(S); passthrough — явный режим с другой гарантией.
5. MCP/SSH/workspace/templates/kits/env — отдельные контракты и evidence, не «одна кнопка».
6. Cloud и governance — отдельные control planes, stores и тесты; local MVP не должен притворяться cloud.

- Validation note, 2026-10-30: affected API/SDK/CLI/daemon modules pass fresh `go test -race -count=1 ./...`, `go vet ./...`, and strict `golangci-lint`. `govulncheck` reports standard-library vulnerabilities in local Go 1.27.0, with upstream fixes in 1.27.2/1.27.3, plus imported-module advisories whose vulnerable symbols are not reported as called. Update the pinned CI/toolchain image before treating the security scan gate as green. Raw output and hashes are in `/private/tmp/ksbx-pat-auth-check/`; no user credentials were used.
# Controlled CLI comparison — 2026-10-30

На macOS arm64 `sbx v0.50.1` (binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`) для `exec` с уникальным отсутствующим sandbox вернул exit 125 и сообщение о несуществующем sandbox. Свежесобранный `ksbx` вернул exit 2: команда `exec` отсутствует. Raw baseline: `/private/tmp/ksbx-sbx-exec-missing.txt`, SHA-256 `284a103a5ccde305a4a737b49b934fb959d766d8ad5ef2849bb4981c06a6871b`. Это проверка только отсутствующего объекта, без создания VM; lifecycle и active sessions не исследованы этим запуском.

Дополнительный локальный эксперимент с отдельным уникальным именем: `sbx create --no-progress --cpus 2 --memory 2g --pull missing shell` не завершился в течение 150 секунд. Причина неизвестна; последующие `exec` и `ls` подтвердили отсутствие собственного sandbox, cleanup сообщил not found. Без успешного создания нельзя сделать вывод о поведении guest Docker или сессий. Raw: `/private/tmp/klorq-probe-7b32067a570158be.log`, SHA-256 `4f684b4c9b8dca3b6d4cbaec8085e5724af16fd590c60451cd8f3bd6d3f607bf`.

Повтор с большим ожиданием на том же Mac успешно создал отдельный mountless `shell` sandbox из `docker/sandbox-templates:shell-docker`. `exec` передал код 7, Docker Engine сообщил версию 29.9.2, а `docker run --rm hello-world` скачал и выполнил arm64 image. После остановки `sbx exec` автоматически запустил sandbox; созданный sandbox удалён, проверено его отсутствие. Raw: `/private/tmp/klorq-probe-e7c68ef138ad5b1c.log`, SHA-256 `5d7e8f518aafc416249102e6940697430d3dda5126dff908a47afd4084896517`. Авторизация приватного registry и поведение Rheic этим экспериментом не проверены.

## Controlled `run`/PTY comparison — 2026-10-31

macOS arm64, original `sbx v0.50.1` (binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`). A uniquely named, owned `shell` sandbox was created with `sbx run --detach --name rheic-cmp-0e016202 shell <temp-workspace>`. Exit 0; stdout contained progress plus a final UUID (`7d349513-8c52-4cb2-8b5b-55cb4fc0756b`), stderr contained the detached/running notice. The sandbox used `docker/sandbox-templates:shell-docker`, a read-write workspace and host-sized CPU/memory (14 CPU, 18 GiB). `sbx ls` showed `running (detached)`; its documented `--detach` contract is to print the sandbox ID, while the human-facing progress is not an ID-only format.

`sbx exec -t NAME /bin/sh -c '…'` with a piped stdin reported a TTY in the guest. `sbx exec -it NAME /bin/sh -c "stty size; read …; stty size"` under a 25×90 PTY printed `25 90`; after a PTY resize to 41×101, SIGWINCH and input `hello-tty`, it printed `got:hello-tty` and `41 101`. This confirms PTY allocation, input and terminal-resize propagation for this version. `sbx run --name rheic-cmp-0e016202 -- -c 'printf reattach-ok'` exited 0, reattached to the existing sandbox and passed the shell args; stdout included terminal-title escape sequences around `reattach-ok`, stderr the attach messages. A non-TTY `sbx run --name …` without `--detach` failed with exit 1 and `error: inspect exec: context deadline exceeded` after printing the prompt, so non-TTY attach behavior is not established as a contract by this probe.

Cleanup used only the owned name: `sbx rm --force rheic-cmp-0e016202` exited 0 and `sbx ls` then showed only the pre-existing unrelated `my-sandbox`; that sandbox was not touched. Raw log `/private/tmp/ksbx-stage1-evidence.LNFzt5/sbx-compare.log`, SHA-256 `00d1ea227533d28192f8a05d35931e29ffc536914046dc3a25d1783b543e5d57`; the probe script is preserved beside it. This is a single local observation, not a cross-version or cloud contract. Rheic's current `ksbx run` prints only the `sb_…` sandbox ID for `--detach`, uses its own name format, and does not reproduce the Docker progress UI or UUID; those differences are intentional current gaps, not parity.

## Controlled `exec -e/-u` and `ls` format comparison — 2026-10-31

Same macOS arm64 host and `sbx v0.50.1` binary hash (`a1e506d1…`). A unique owned `shell` sandbox was created with `sbx run --detach --name rheic-env-fc7a3d56 shell <temp-workspace>` and removed afterward. `sbx exec -e FOO=bar -u 1000:1001 NAME /bin/sh -c 'printf …'` printed exactly `FOO=bar UID=1000 GID=1001`; `-u 0:0 id -u` printed `0`; `-e A=command` was visible to the guest. This confirms the documented Docker-style `-e` and numeric `-u` behavior for this binary; it does not establish name resolution or host-variable copy behavior, which were not probed.

`sbx ls --format json` returned an array with `name`, `id`, `agent`, `status`, `last_used_at`, `workspaces`, `created_at` and, for a running detached sandbox, `detached: true`; YAML had the same fields, and `-q` printed names only. The `agent` was the real agent label (`shell`), unlike Rheic's current empty value because its local store does not record an agent. Cleanup used only the owned name (`sbx rm --force`), and `sbx ls` confirmed the unrelated pre-existing `my-sandbox` remained untouched. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/sbx-env-ls-compare.log`, SHA-256 `b1986a3d9423c4cc96d4b91e00e391843c6f9e84e9b0d982e82f8c2a8def051e`.

Rheic parity status after this observation: `exec -e` with explicit `KEY=VALUE`, repeated overrides, `--env-file`, and numeric `uid[:gid]` are implemented and match the observed outputs; explicit host-env copy (`-e NAME`, unset skipped) is implemented; user names and Docker's terminal/signal nuances are not. `ksbx ls` supports table/json/yaml/quiet, with additional `image`, `generation`, `updated_at`; Docker's `last_used_at`, `detached` and real `agent` remain absent. The JSON schema is therefore close but not a byte-for-byte contract.

## `run` sizing / lifecycle command surface — 2026-10-31

Read-only help capture of `sbx v0.50.1` (binary hash above) confirms the local `run` flags `--cpus int`, `-m/--memory string` (binary units, 512 MiB minimum), `-e/--env`, `--env-file` and `--rm`, plus `--name` and `--detach`. `sbx stop SANDBOX...` accepts several names and supports `--format/--json`; `sbx rm SANDBOX...` has `--all`, `-f/--force`, `--format/--json`; `sbx prune` removes only stopped sandboxes and has `--dry-run`, `--force`, `--filter until=...`. This is a help-level observation; no live CPU/memory shape or prune/filter behavior was probed in this step. Capture: `/private/tmp/ksbx-stage1-evidence.LNFzt5/sbx-lifecycle-help.log`, SHA-256 `fd9c31201dcf992d06f152b213c14a952582754d2f2c8a64e4b2817f9e616a81`.

Rheic now implements `run --cpus/--memory` (new sandboxes; reuse warns), `run -e/--env-file`, `run --rm`, multi-name `stop`/`start`/`rm`, `get` by name, and `prune` with `--dry-run/--force`. It implements `rm --all` with confirmation/force, `prune --filter until=` and structured stop/rm/prune output; it does not implement Docker's auto sizing defaults or live verification that the guest VM shape matches the requested CPU/memory. `rm`/`prune` fail closed without `--force` when stdin is not a terminal.

## `cp` surface — 2026-10-31

Read-only `sbx cp --help` for the same `v0.50.1` binary states that exactly one of SRC/DST is `SANDBOX:PATH` and the other is local; two-sandbox copies are unsupported. A directory itself is placed at the destination: if the destination does not exist it is created, and if it already exists as a directory the source is placed inside it. `-L/--follow-link` follows source symlinks, but a local path inside a sandbox workspace must not escape the workspace through symlinks/junctions even with `-L`. Capture: `/private/tmp/ksbx-stage1-evidence.LNFzt5/sbx-cp-help.log`, SHA-256 `3b04521c61038b7239f39f7ec634109595043bbcaac63e3c432ebcf3f87fa2a1`. No live Docker cp transfer was performed in this step.

Rheic implements host↔guest copies for regular files and directory trees over the existing non-TTY exec session. An existing guest directory receives the source inside it, matching the documented Docker rule; guest→host uses an exact target or an existing host directory. Source symlinks/special files are rejected by default, while top-level `-L/--follow-link` is supported in both directions. `-L/--follow-link` follows nested file and directory symlinks and fails closed on cycles. The documented workspace-symlink boundary applies to every followed link: when the local source is inside a sandbox workspace, its resolved target must remain inside that workspace, including when the workspace path is itself a symlink. Host extraction is `os.Root`-based, rejects traversal/absolute/symlink/hardlink/special entries, sanitizes modes and bounds entries/bytes. Ownership, xattrs, sparse files and guest-to-guest copies are not preserved. Live Rheic evidence is in PLAN (`ksbx-cp-final.log`); these are intentional partial-parity limits, not a claim of Docker cp equivalence.

## Workspace mounts — 2026-10-31

Original `sbx run`/`create` help documents additional workspace paths after the agent, with `:ro` making a path read-only; a read-only argument may be a single file held out of a writable workspace. It also documents direct workspace binding and clone mode. This is help/documentation evidence; no new Docker mount experiment was run in this step.

Rheic now supports up to 16 absolute host directories mounted at the same guest path, each independently RW or RO, via repeated `create --workspace PATH[:ro]` or `run shell PATH... [PATH:ro]`. The set is persisted and survives stop/start; reattach with an explicitly different set/mode fails closed. Live owned-VM evidence: both mounts readable, RO write failed with `Read-only file system`, RW write reached the host, RO mount survived stop/start. Rheic does not yet implement Docker's single-file RO hold-out, per-mount cache modes, hardlink/symlink workspace boundary enforcement, or clone mode; it also does not support extra workspace paths ending in a file. These are partial-parity limits.

**Explicit guest mount destinations, 2026-11-14.** Read-only help from the pinned local Docker `sbx v0.50.1` binary (`macOS/arm64`, SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`) documents `--clone` as a create-time option: mount the host Git repository read-only, use a private in-container clone, and expose agent commits through `sandbox-<name>` on the host. Help captures: create SHA-256 `6e3c3a4cf359a6d27eacc709dfa388de1f7266eff3422ad69773a126d670a12c`; run SHA-256 `5ff8202c0faff7e988a0c93391b900a9d41fbaaefb6bae390576ca2857179725`. This is CLI/help evidence only. The 2026-11-14 live-probe preflight found the daemon running, but `sbx ls --format json` returned `not signed in to Docker`; no login or sandbox creation occurred, so dirty/untracked behavior, guest workdir defaults and remote side effects remain unverified. Local, unpushed API/SDK candidate branches now define `Workspace.guest_path`, `CreateRequest.clone`, and `Sandbox.clone_info` at API contract 0.0.25; the SDK version-gates new fields. Core commit `c9cc0d44e42e810123440ad6ae30321c06a0f7a1` adds clone model types, while the runtime/daemon branches still only carry `GuestPath`; daemon clone request mapping and lifecycle are in progress and not validated. These separate module branches pass local strict checks as applicable; SDK/daemon checks use temporary GOWORK against feature sources because released dependency tags do not yet contain the fields. The daemon bumps SQLite schema to 3 and backs up before migration so older daemons refuse newer state rather than discard the workspace destination. Clone execution remains unimplemented: private guest checkout/bootstrap, upload-pack-only Git daemon, endpoint lifecycle and host remote ownership/reconciliation are outstanding. Static source review of gvproxy pinned at `0b0819c174331f5b86d96db3ab7aad7dd126078e` confirms TCP port 0 binds ephemerally but current `/all` reports the requested `127.0.0.1:0`, not the actual address. A separate gateway/runtime branch is adding an authenticated Git-specific route that returns and verifies the held loopback tuple; exact-pinned forwarder package tests pass after applying the local patch.

## Port publishing — 2026-10-31

Read-only `sbx v0.50.1 ports --help` documents listing, publish and unpublish; `[[HOST_IP:]HOST_PORT:]SANDBOX_PORT[/PROTOCOL]`; ephemeral host ports when omitted; loopback default with IPv4/IPv6 family expansion; protocols tcp/udp/tcp4/tcp6/udp4/udp6; publishing starts a stopped sandbox; unpublish removes a mapping and reports leftovers. Capture: `/private/tmp/ksbx-stage1-evidence.LNFzt5/sbx-ports-help.log`, SHA-256 `7034ad2953713787e75a344275646cdd04df88208f7abe523372e5c4f8f673d8`. No Docker live port experiment was run in this step.

Rheic now implements create-time TCP publishing (`--publish HOST:GUEST[/tcp]`), rejects an occupied host port at create time, persisted port metadata, `ksbx ports SANDBOX` table/json/yaml, ports in `ls`/`get`, gateway config forwards, and reapplication on stop/start and exec auto-start. Live evidence with the patched gvproxy and an owned VM confirmed host `127.0.0.1:18080` reaches a guest listener on `8080`, including after restart. Rheic also implements live `ports --publish HOST:GUEST` / `--unpublish HOST:GUEST` by reconciling gvproxy's private forwarder API, with persistence and no VM restart. Live evidence: host access failed before publish, succeeded immediately after publish, and failed immediately after unpublish. Rheic also supports an ephemeral loopback host port when the host side is omitted (`--publish GUEST`), allocating it at the CLI and returning the chosen mapping in `ports`, and supports TCP or UDP (`/udp`) forwards. On the unreleased D7 branch the API/SDK/daemon/gateway/CLI model additionally carries `host_ip`, accepts loopback `HOST_IP` (`127.0.0.1`/`::1`) and `tcp6`/`udp6`, and renders IPv6 locals as `[::1]:PORT`; public/non-loopback binding is rejected fail-closed. D7 live owned-VM E2E passed 2026-11-01 on a uniquely named sandbox (`d7ports750bb965`, cleanup verified): create-time tcp4/tcp6, dynamic udp4/udp6, dynamic tcp4/tcp6 publish/unpublish, ephemeral `[::1]` tcp6, stop/start with TCP re-verified, rm with no leftovers; result SHA-256 `8e770548e07dbe39ea85b0219c57c246d0b582eb6ec297a6b572b6f8ec6643f6`, evidence `/tmp/klorq-d7-live-evidence-d7ports750bb965`. Caveats: a guest UDP listener must bind `0.0.0.0` (BusyBox `nc -u` latches onto its first peer — a guest-tool quirk, not a Rheic defect), and a host `[::1]` udp6 forward is delivered to the guest's IPv4 `192.168.127.3`; guest-side IPv6 listeners/data path are not claimed. This is partial parity.

## Egress policy — 2026-10-31

Read-only `sbx v0.50.1 policy --help` documents persistent global/sandbox access policies with allow, deny, list, inspect, remove, approvals, profiles, check, log, refresh and reset subcommands. This is command-surface evidence; no Docker policy enforcement experiment was run in this step. Capture: `/private/tmp/ksbx-stage1-evidence.LNFzt5/sbx-policy-help.log`, SHA-256 `1db73eb8fdddb66fb8100ea2028b348ddb86575443989ba796153c6d52fa0956`.

Rheic implements create-time IPv4 CIDR allow/deny rules (`--allow-network`/`--deny-network`, optional `udp:`), default-deny enforcement through the patched gvproxy, persistence, reapplication on stop/start, inspection through `ls`/`get`, plus `ksbx policy ls` and a local `ksbx policy check` evaluator (deny wins, port 0 means any, default deny). Live evidence: allowed sandbox reached a controlled host HTTP fixture through the gateway host IP, a sibling without the rule was refused, and the rule survived restart. Rheic also implements live add/remove/revoke: `policy allow|deny SANDBOX CIDR[:PORT]` and `policy rm SANDBOX CIDR[:PORT]` update a running sandbox through the verified gateway SIGHUP ACK without restarting the VM, and persist the result. Live evidence: default deny blocked a host fixture, `policy allow 0.0.0.0/0:18084` made it reachable immediately, `policy rm` revoked it immediately. Rheic still does not implement domain/wildcard rules, approvals, profiles, reset/init/refresh/log, IPv6 policy, or the full policy command tree. This is partial parity.

## Exec user names — 2026-10-31

`sbx exec --help` documents `-u, --user` as `name|uid[:group|gid]`. Rheic originally accepted only numeric IDs. The native runtime now resolves non-numeric users with a controlled root probe inside the running guest: `/bin/sh -c 'id -u "$1" && id -g "$1"'` with the name passed as a positional argument; named groups use `awk -F: '$1==n {print $3}' /etc/group`. Validation rejects NUL/oversized/non-token names and unknown users fail closed with exit 125. Live owned-VM evidence verified `root`, `nobody`, `nobody:nogroup` (gid 65533 on Alpine), numeric `0:0`, and a missing user; see `ksbx-user-final.log` SHA-256 `37c51c2f9fa9eeb7e1193ca73a6cfe7d41c3b8553700713a16bd5ebceda52cb0`. Limits: requires `/bin/sh`, BusyBox/Coreutils `id` and `awk`; no NSS/LDAP; names are syntactically restricted; the probe runs as root before the requested process. Host-to-guest interactive signal forwarding and detach keys remain gaps; 125/126/127 and signal exit codes are covered.

## Create grammar — 2026-10-31

Read-only `sbx v0.50.1 create --help` documents `sbx create AGENT|SANDBOX_KIT [PATH...]`, `--name`, optional PATH (mountless when omitted), `:ro` extra workspaces, and available agents claude/codex/copilot/cursor/devin/docker-agent/droid/gemini/kiro/opencode/shell. Rheic now accepts `ksbx create AGENT [PATH...]` with `--name`, auto-names `<agent>-<8 hex>` when omitted, supports mountless create and `:ro` paths, and keeps the legacy name-first/repeated `--workspace` forms. Only the shell agent is executable; other documented agents and kit references fail closed before connecting. Live state-only evidence: `create --name dev shell work /tmp:ro` stored agent shell and two workspaces; `create shell work` auto-named; both removed. Raw `ksbx-create-final.log` SHA-256 `ae363514c63d873d3a7d5f287a99c4004aeba5bb9913cf5fbf24676c11407278`.

## Gateway policy reload — 2026-10-31

The pinned patched gvproxy reloads only egress policy on SIGHUP and appends `egress policy reloaded revision=N` to its log. `gateway.Manager.Reload` now writes the new policy, records the log offset, signals SIGHUP, and requires the matching appended revision before returning success; non-advancing revisions are rejected and a missing acknowledgement stops the gateway and fails closed. Live host-side test passed (revision 1 start, revision 2 reload, duplicate revision 2 rejected, clean stop); manual ACK log `gvproxy-reload-ack.log` SHA-256 `4fdd00ea417680607587963de177761c447e9d7f6e2602930dfd0059dd90f373`, test output `gateway-reload-live.txt` SHA-256 `dcf98ca2e7ba8c451be1f987d55e2515a3719b3cd04661ff23ad5d936d6d8c8c`. This is infrastructure only: no daemon API/CLI dynamic policy path and no live VM policy swap; forwards are not reloadable.

# ksbx v0.0.6 vs Docker sbx v0.50.1 — parity audit (2026-10-31)

## Scope and method

Released artifacts were tested side by side on macOS 27 ARM64:
`ksbx` v0.0.6 + `sandboxesd` v0.0.7 with the released patched gvproxy/nerdbox
runtime and `docker.io/library/alpine:3.22`; original `sbx` v0.50.1
(`ddb0268d…`) with its `docker/sandbox-templates:shell-docker` image. Tests used
only uniquely named owned sandboxes and temporary workspaces. `my-sandbox` was
not modified or removed. Raw outputs and a manifest are in
`/private/tmp/ksbx-parity-audit.LMdiIC/evidence/` (manifest SHA-256
`5db875a028ef6e95031020384a5501467320820f79009279fd55b91ecf671a81`).

This is a behavioral audit, not a claim that every command was exercised. Rows
marked **help surface** come from the installed help text; rows marked **live**
were reproduced with owned resources. The released ksbx already includes the
policy-check fix (single IPv4 destination; empty protocol defaults to TCP).

## Critical / security-relevant differences

| ID | Observed difference | Evidence |
|---|---|---|
| P-01 | **Default network policy is opposite.** `sbx policy ls` reports `local-policy` allowing all network, filesystem read and filesystem write; `sbx policy check network` returned `Allowed` for an arbitrary public IP. `ksbx` defaults to deny with no rules and returned `denied: default deny`. | `policy-defaults.txt`, `policy-compare.txt` |
| P-02 | **Default egress works in sbx and not in ksbx.** Owned sbx sandbox fetched `https://example.com`; owned ksbx sandbox failed DNS (`bad address 'example.com'`). | `internet.sbx.*`, `internet.ours.*` |
| P-03 | **Policy model is smaller.** sbx has global/sandbox network policies, filesystem rules, HTTP methods/paths, domains, wildcards, CIDRs, IPv4/IPv6 and rule IDs; ksbx stores only per-sandbox IPv4 CIDR/protocol/port allow/deny rules. | `policy-compare.txt`, `help-diff.txt` |
| P-04 | **Service secrets and broker are absent.** `sbx secret ls` shows global service secrets and OAuth configuration; ksbx is registry-credential-only and never injects a service secret or proxies authenticated API traffic. | `secret ls` live output; README/PLAN |
| P-05 | **Agent isolation differs.** ksbx supports only the shell agent on Alpine; sbx ships built-in agent templates (claude, codex, copilot, cursor, devin, docker-agent, droid, gemini, kiro, opencode, shell) with agent-specific images and tooling. | `help-diff.txt`, `defaults.txt` |
| P-06 | **Guest Docker Engine is absent.** sbx's shell template is Ubuntu with Python/curl and Docker-oriented tooling; ksbx's Alpine guest has BusyBox `nc`/`wget` and no Docker Engine. | `defaults.txt`, live probe |
| P-07 | **Default resources differ by an order of magnitude.** Owned sbx shell sandbox: 14 CPU / 18 GiB. Owned ksbx: 2 CPU / 1024 MiB. | `sbx-create.out`, `ls-compare.txt`, `defaults.txt` |

## High-impact behavioral differences

| ID | Observed difference | Evidence |
|---|---|---|
| P-10 | **`run -e` persistence.** `sbx run -d -e PARITY_BAKED=baked shell …` followed by `sbx exec … printf "$PARITY_BAKED"` prints `baked`; ksbx prints empty because `-e` applies only to the attached session and is lost with `--detach`. | `run-env.txt` |
| P-11 | **Run reuse/prompt.** sbx prompts to reuse an existing sandbox when no `--name` is given (and `--new` skips the prompt); ksbx always creates a new sandbox. In a non-TTY with stdin `/dev/null`, sbx stayed attached to the interactive shell, while ksbx exited 0 on stdin EOF. | live run comparison; `sbx run --help` |
| P-12 | **Single-file read-only workspaces.** sbx accepts `DIR DIR/hold.txt:ro` and holds that file out of the writable workspace; ksbx rejects it with `workspace … is not a directory`. | `single-file-ro.txt` |
| P-13 | **Run/create flags and images.** sbx supports `-p/--publish`, `-t/--template`, `-v/--volume`, `--new`, `-e` at create, and `--clone`; ksbx lacks these (it has `--publish` long-only, `--image`, `--cpus`, `--rm`, `--env-file`, `--allow-network`, `--deny-network`). | `help-diff.txt`, `surface.json` |
| P-14 | **Default/auto names and IDs.** sbx derives `shell-<workspace-basename>` and uses UUID sandbox IDs; ksbx uses `shell-<8 hex>` and `sb_<hex>`. | `defaults.txt`, live `run` |
| P-15 | **`exec` non-executable path.** `ksbx exec … /etc/passwd` exits 126; `sbx exec` exits 127 with the same OCI message. Missing executable is 127 in both. | `exec_notexec.json`, `exec_missing.json` |
| P-16 | **`exec` error stream.** ksbx writes the start-failure message to stderr; sbx writes it to stdout; both return 127 for a missing command. | `exec_missing.json` |
| P-17 | **`ports --unpublish` grammar.** sbx accepts a bare guest port (`--unpublish 8080`) and proceeds to resolve the sandbox/mapping; ksbx rejects it at parse time with `unpublish must be HOST:GUEST[/tcp]`. | live output; `help-diff.txt` |
| P-18 | **Port model/JSON/table.** sbx exposes `host_ip`, `host_port`, `sandbox_port`, protocol `tcp4`; ksbx exposes `host`, `guest`, protocol `tcp`. sbx supports host IPs, tcp6/udp6; ksbx is loopback-only tcp/udp. | `ports-*.out`, `ports-*.json` |
| P-19 | **Port operation UX.** sbx prints `Published 127.0.0.1:PORT -> GUEST/tcp4` and `Unpublish requested …`; ksbx prints only `updated ports for … (N)`. | `ports-eph.*`, `ports-unpub.*` |
| P-20 | **Policy command grammar.** sbx uses `policy allow|deny|rm network`, global or `--sandbox`, with domains/wildcards/rule IDs; ksbx uses `policy allow|deny|rm SANDBOX CIDR[:PORT]` and has no network subcommand/global default. | `policy-compare.txt`, `help-diff.txt` |
| P-21 | **Policy output.** sbx prints NETWORK/FILESYSTEM sections and rich JSON (`rules`, `policy_id`, `scope`, `resource_type`, `provenance`, `actions`); ksbx prints `No policy rules (default deny)` and an array of `{action,protocol,cidr,port}`. | `policy-compare.txt`, `policy-defaults.txt` |
| P-22 | **`ls` JSON/table.** ksbx adds `image`, `ports`, `allow`, `deny`, `cpus`, `memory_mib`, `generation`, `updated_at`; sbx emits only name/id/agent/status/last_used_at/workspaces/created_at/detached. Table headers/status symbols/mode formatting differ. | `ls-compare.txt`, `table-lifecycle.txt` |
| P-23 | **Lifecycle UX.** sbx has no `start` command (reattach/restart via `run --name`); ksbx has `start` and `wait`/`get` extras. `stop`/`rm` print human results in sbx, operation records in ksbx. | `table-lifecycle.txt`, `surface.json` |

## Medium/low differences

| ID | Observed difference | Evidence |
|---|---|---|
| P-30 | `ksbx --help` shows only the socket flag; subcommand help is empty for `create`, `create -h`, `prune`, `rm`; `completion --help` is treated as a shell name. sbx has full Cobra help for every command. | `help-diff.txt`, `surface.json` |
| P-31 | `version` prints `0.0.6`; `--format json`/`--json` are ignored. sbx prints version/revision and a client/server JSON object with API version. | `version.txt` |
| P-32 | `diagnose` reports 3 lines (socket/daemon/counts); sbx reports installation, platform, storage, connection, policy and 17 checks. | `diagnose.txt` |
| P-33 | `completion bash` is a 5-line static word list; sbx emits a 426-line Cobra completion script. | `completion.ours`, `completion.sbx` |
| P-34 | Invalid flag exits 2 in ksbx (`ksbx ls: flag provided…`) and 1 in sbx (`error: unknown flag…`, `try … --help`). Error quoting/prefixes differ; `get` is an extra ksbx command. | `surface.json`, `help-flags-errors.txt` |
| P-35 | `cp -L` outside a workspace is refused by both, but messages differ (`openat … path escapes from parent` vs a workspace-specific explanation). | `cp_follow_escape.json` |
| P-36 | `prune --dry-run` renders `ID/NAME/STATE`; sbx renders `Would remove N stopped sandboxes` with AGENT/STOPPED/WORKSPACE. | live prune output |
| P-37 | `cp` ownership/xattrs/sparse-file preservation was not established; ksbx extraction sanitizes modes/ownership and rejects symlinks/hardlinks/special files. | source/tests |
| P-38 | `secret ls` columns/scopes differ (registry-only vs service+registry); no `secret import`, `--ref`, `--command`, OAuth service secrets. | live output, help |
| P-39 | Missing command families: attach, move, ttl, daemon, mcp, reset, settings, template, tui, volume, env, kit, setup, skills. ksbx has no cloud/TUI surface. | `help-diff.txt`, `surface.json` |

## Behaviors that matched in this audit

- `exec` env (`-e`), host-env bare key, numeric user, user name, workdir, exit 42, missing command 127, SIGTERM 143.
- `cp` host→guest file into an existing guest directory, guest→host file, directory copy, existing-directory placement, `-L` safe link, and workspace escape refusal.
- Dynamic TCP port publish/unpublish and ephemeral allocation (both sides); ksbx additionally covers UDP, but schema differs.
- JSON core fields `name`, `id`, `agent`, `status`, `last_used_at`, `workspaces`, `created_at`, `detached` for `ls`.
- `create`/`run` mountless, workspace selection, `:ro` directory, `--name`, detach, stop/rm.
- `policy` per-sandbox live add/remove in ksbx works, but the policy model and default differ as above.

## Not established / not exercised

- Interactive TUI, PTY resize/signal forwarding, SSH, agent prompt UX.
- Agents/kits/templates/settings/mcp/volume/ttl/move/cloud.
- Guest Docker Engine, registry pull broker, service-secret proxy, filesystem policy, approvals.
- Cross-platform Linux behavior and M7 supply-chain/signing gates.

**Bottom line:** ksbx v0.0.6 is a working local sandbox CLI/runtime, but it is not behaviorally equivalent to sbx v0.50.1. The largest gaps are the opposite default network policy, missing service secrets/agents/kits/Docker Engine, different default resources/image, and divergent policy/ports/help/version/JSON contracts. The list above is the current complete audit (31 findings); it supersedes earlier partial parity claims.

## D6 nerdbox multi-layer observation (2026-11-01)

- nerdbox v0.2.5 `internal/shim/task/mount.go` uses `gptLayerThreshold = 8`.
  Above it, plain EROFS mounts are packed into one GPT VMDK and mounted as
  `/dev/vdX1..n`; at or below it, each becomes a raw virtio disk.
- Controlled 9-layer image: `shim-zeroext-true` fails at `/dev/vdc1`
  (`erofs invalid argument`); `gptUseZeroExtents=false` fails identically.
- Raising `gptLayerThreshold` to 128 makes 9- and 19-layer images boot on raw
  disks; 19-layer codex reaches Docker 29.9.2/overlayfs and codex 0.165.0.
- This is a shim/runtime observation, not a product API decision.

## Domain policy and settings observations (2026-11-01)

- Docker `sbx` accepts exact domains, `*.example.com`, `**.example.com`,
  single-label `?`/`[]` globs, optional ports and repeated `--protocol`; a bare
  `*` is rejected. Global rules are the default scope; `--sandbox` narrows them.
- The local Rheic implementation keeps the same user grammar but adds a
  host-side DNS binding: a domain rule is not a static CIDR. The patched
  gvproxy authorizes the DNS name, resolves it through the configured DNS
  upstream, records returned addresses with their TTL, and enforces the
  domain/protocol/port rule at connect time. Unmatched names get DNS REFUSED
  and no address is recorded.
- Released runtime v0.0.16 (refreshed gvproxy egress patch) binds the TLS SNI to the
  recorded DNS name before forwarding a domain-only TCP flow, so an allowed
  address cannot be reused by a client presenting another name or no name.
  The implementation inspects a bounded ClientHello, rejects ECH, and revokes
  a flow on policy reload. Unit tests cover matching, wrong and missing SNI,
  revocation, TTL zero and expiry, denied aliases, CNAME loops, reordered
  answers and rebinding.
- The same patch resolves A/AAAA only through the explicitly configured
  upstream, follows a bounded CNAME chain, applies the shortest observed TTL,
  and rejects stale concurrent answers. Another follow-up retries a truncated
  UDP A/AAAA reply over TCP to the same upstream; a local fixture covers the
  retry, a response still truncated over TCP, and a mismatched question.
- Live owned-VM matrix (2026-11-01, controlled DNS and TLS fixtures, patched
  gvproxy `9db7bb83…`): allowed domain + SNI connected; unlisted name on the
  same IP and unlisted DNS were denied; TTL=2 expired the binding, and a
  refresh re-allowed it; a rebind answer revoked the old address and switching
  back restored it; invalid TLS bytes, TCP/853 and UDP/443 produced no
  upstream bytes. Audit records carry a stable reason and the matched policy
  rule ID. Evidence `/private/tmp/ksbx-egress-v3-evidence.b6c74987`.
- These are Rheic implementation tests and owned-fixture runs, not evidence of
  Docker `sbx` behavior. HTTP Host/method/path/query policy, IPv6 enforcement,
  ECH and a complete DoH/DoT bypass matrix remain open. CNAME chains are
  covered by a live controlled run and by fake-DNS tests. A gateway process
  exit cannot reuse the guest's unixgram peer, so the daemon now detects the
  loss, stops the sandbox, and removes the stale sockets; the next `start`
  recreates the network. A malformed ClientHello is denied (`tls-hello-invalid`)
  rather than falling back to an IP grant.
- DoT/QUIC are covered only by flow policy (no allow rule means no upstream
  bytes), not by protocol detection. Domain-only UDP rules are rejected.
- Read-only `sbx policy check network --help` says that bare hosts and IPs use
  port 443, `--protocol` selects TCP or UDP, and URL checks use only host/port.
  Capture `/private/tmp/klorq-sni.ZtSWXR/sbx-policy-check-help.log`, SHA-256
  `3d2036600ba16c782f22e247bc8e1f65e2a0438712ee2032ac551359d7bfb33d`.
  Unreleased Rheic work implements these forms through a daemon rule
  simulation; the local state-only test is not evidence of `sbx` enforcement
  or of a running-gateway decision.
- `ksbx settings` stores host overrides in a strict mode-checked TOML file.
  DNS upstream changes and existing gateway consumers require a daemon restart;
  new sandboxes consume profile/resource/volume overrides at create time.
- Service secrets are host-keychain-only and indexed without values. There is
  no guest injection in the released build, so this is storage parity, not D4
  runtime parity. Branches `feature/P-04-enable-secret-proxy` (daemon),
  `feature/P-04-mount-proxy-helper` (runtime), and
  `feature/P-04-enable-secret-proxy-cli` (CLI) implement the host-backed path.
  PR #20/#29/#34 have green CI on current feature heads; daemon run 41441148651
  and CLI run 41440017718 include the latest acceptance/harness changes. Owned
  macOS VM acceptance now covers broker/backend, daemon service and CLI flows,
  cross-VM denial, credential revoke, broker loss, full daemon SIGKILL, and owned
  containerd process-group loss with fail-closed behavior and persistent-state
  recovery. This does not simulate OS/power loss. Raw identities, hashes and limits are in
  PLAN.md. These PRs are not merged or released, and there is no independent
  security or formal PR review. Runtime parity remains partial: one service per
  sandbox; `/bin/sh` required; HTTP method/path/query scopes, total response-size
  cap, request audit and OAuth refresh are absent. Host OS crash cleanup,
  OAuth account token expiry/refresh and production DNS/TLS egress are
  unverified. Synthetic DNS pinning/TLS hostname controls pass; synthetic
  OAuth expiry/rotation/error controls pass but are not wired into account CLI
  or the service-secret proxy. Service API credentials remain opaque provider
  values. Treat
  these as open security/parity gaps, not accepted behavior.
  A 2026-11-02 fuzz follow-up exercised the OAuth token error parser for 30
  seconds (2,962,092 inputs) with no crash or unredacted provider details; exact
  `invalid_grant`, transient-error and malformed UTF-8 seeds were included.
  Raw evidence identity/hash is in PLAN.md. Daemon commit
  `99ee1ef56017de2258dececc5463a7aed5190086` is pushed to PR #29; CI run
  41442694629 passed. This is parser robustness evidence; provider integration
  and OAuth account-flow wiring remain unverified.


- **OAuth kit contract follow-up, 2026-11-05:** Docker-v2 kit field parsing and API/SDK serialization are now represented on local worktrees. Daemon unit-tested broker primitives mask token responses and restore refresh credentials, but they are not connected to the daemon's TLS CONNECT gateway or guest file provisioning. The Create RPC rejects generic OAuth config with `FailedPrecondition`, so the current behavior remains fail-closed and must not be called compatible. This is implementation evidence only, not Docker runtime evidence. Local full module gate identities/hashes are in PLAN.md.
- **Kit v3 parser follow-up, 2026-11-09:** The earlier probe above is historical: CLI commit `24a8301530860042338fa2026a86910d3f480ee6` added strict offline v3 descriptor parsing and `<kit>/<kit>.yaml` lookup and is an ancestor of CLI `origin/main` `ea243c4bcb56dd7d1ab8fcf0ddc762c03c3eef8b`. Unit tests cover representative descriptors, schema rejection and directory layout. `kit run --kit` remains fail-closed for v3 because no builder/runtime capability pipeline exists; no v3 TCK or runtime parity is claimed. Current official Docker docs say v3 requires an all-v3 composition, while v2 remains supported. The public `docker/sandbox-kit-spec` repo describes the v3 format as an OCI image annotation + layers, a build frontend and runtime conformance suites, and labels the spec experimental. Sources: https://docs.docker.com/ai/sandboxes/customize/ and https://github.com/docker/sandbox-kit-spec. Project gap status and scope are corrected in PLAN.md.
- **Credential-removal surface and live-route invalidation, 2026-11-05:** The same pinned Docker `sbx v0.50.1` help output documents interactive selection, aliases `rm/remove/delete/unset`, optional service name, `--all`, `--all-sandboxes`, `--force`, `--registry` and `--sandbox`. Rheic now implements interactive selection and `--all` for its inventoried credential types; custom/placeholder removal is still unsupported. Docker's credential documentation says service credential add/update/remove applies to already-running local sandboxes without restart: https://docs.docker.com/ai/sandboxes/configuration/credentials/. Rheic's OAuth worktree closes active OAuth and Docker Hub registry routes on credential removal, with synthetic Unix tests for route removal and cancellation ordering. This change has local workspace test evidence only; no same-platform live credential-revocation comparison was run.
- **Credential-removal follow-up, 2026-11-05:** Local `rsbx secret rm` has the original aliases, terminal selection and confirmation, `--force`/`-f`, `--all` (limited to supported indexed Rheic credential types), and registry default/all-sandboxes/named-sandbox scopes. `secret rm openai` removes the global API key and logs out the host OAuth account; `--oauth` removes only OAuth, while `--sandbox` removes only the named sandbox API key. Custom/placeholder deletion remains open. Selector and scope behavior have synthetic tests; latest race/static evidence and hashes are recorded in PLAN.md. No runtime parity is implied by help or unit tests.
- **Credential set selector follow-up, 2026-11-05:** Same pinned Docker `sbx v0.50.1` says omitting SERVICE in `secret set` opens an interactive service picker. Rheic now offers a tcell picker for its supported service list; Enter chooses, q/Escape/Ctrl-C cancels, and non-TTY callers must provide SERVICE explicitly. Synthetic test selects `github` and verifies the selected provider/value; full CLI race and static gates are recorded in PLAN.md. Dynamic `--ref`/`--command`, refresh/verification controls and general cross-host registry auth endpoint remain unsupported and are not presented as implemented. This closes only the interactive service-choice surface; no source parity or runtime parity is claimed.
- **Settings/diagnose/policy surface capture, 2026-11-06:** pinned `sbx
v0.50.1` exposes 49 settings keys via `settings ls --json` (types bool/int/
string/json, defaults, descriptions; restart column in table output marks
proxy/no_proxy, daemon.log.*, mcp.forceLocalGateway, ssh.*,
tls.allowNegativeSerial). `sbx diagnose` prints 18 graded checks in four
sections (INSTALLATION 5, PLATFORM 3, STORAGE 4, CONNECTION 6 plus daemon
health counted in installation output) with a pass/fail/warning/skip
summary. `sbx policy log` aggregates gateway audit by host/decision/rule
with `--type all|network`, `--limit`; `policy approval` has
ls/respond/inspect; `policy refresh` polls governance; `policy reset`
deletes the local store and stops the daemon (confirmation/`--force`).
Capture: `/tmp/rheic-research-cuu2th/sbx-helps.txt`, `settings-ls.json`
(49 records), `sbx-helps-2.txt`. This is read-only help/output surface
evidence; no sandbox was modified.

**Root CLI help surface recheck, 2026-11-05:** Pinned Docker `/opt/homebrew/bin/sbx v0.50.1 --help` groups sandbox, management, experimental, and other commands. Rheic `rsbx --help` now groups its implemented local commands, documents limited local kit/template support, and lists recognized unsupported Docker command families; `agents` now returns an explicit unsupported message instead of an unknown command. Help hashes are Docker `83282d9482c2c1017e6de5c9e76d6568de70c7a7ac2227e1eb65a3683f28177a` and Rheic `6180d74d0b3897fe44a09e600eccc54315560e8e1e33f3fa4ca811e5cb71332d`. This improves discoverability without claiming missing command implementation or runtime parity.
- **Secret-list and set help comparison, 2026-11-05:** Same-version `sbx secret ls --help` exposes `ls/list`, filters `--global`, `--sandbox`, `--service`, `--quiet`, and `--format/--json`; Rheic provides the `list` alias, those filters (including `-g`/`-q`), and output formats. `sbx secret set --help` additionally documents interactive service selection, dynamic `--ref`/`--command` sources, `--refresh`, `--no-verify`, `--show-error`, force-overwrite, registry `--all-sandboxes`, and cross-host `--registry-auth-endpoint`; Rheic rejects unsupported dynamic sources. Atomic create-only API/SDK/daemon/CLI support is present in unpublished feature worktrees; CLI uses it to reject concurrent duplicate writes, with `--force` selecting overwrite. The separate API dependency PR remains open pending review/release, so standalone tagged-dependency checks remain blocked. Read-only raw help outputs and prior check logs are recorded in the preceding evidence entries; these are surface comparisons only, no source execution or secret mutation.
- CLI kit decoder fuzz probe, 2026-11-05: 30-second Go fuzz command returned PASS after 983,330 executions without a crash; raw log `/tmp/rheic-cli-kit-fuzz-20261105.log`, SHA-256 `9e2200f77c953598ece19de4670fd8c775931b5f6273b537a1328c29b2203f12`. Counter stopped increasing after 9 seconds and remained flat to completion; a single-worker short recheck also showed a plateau. Replayed 566 cached inputs individually; none exceeded 50 ms (`/tmp/rheic-cli-kit-replay-20261105.log`, SHA-256 `92ee3a05cde4ae711e21305115721f5fc4a8bcc8220ea515674b790db994eee3`). No crashing or slow corpus input was reproduced. Fuzz-generation throughput plateau remains unexplained, as tracked in PLAN.md; do not represent this as a complete performance review.
- Daemon OAuth classifier fuzz probe, 2026-11-05: 30-second standalone `FuzzClassifyTokenError` run returned PASS after 29,525 executions with no crash; log `/tmp/rheic-daemon-token-classifier-fuzz-20261105.log`, SHA-256 `3aa753c7d35de6f1283d2c9d2daf2534b379842c73ae659f97b35cc113434919`. Counter flatlined after 3 seconds. Replayed all 222 cached inputs; none exceeded 50 ms (`/tmp/rheic-daemon-token-classifier-replay-20261105.log`, SHA-256 `c2c4c44cf3e6265cb8621c0e593ff86f7836346f14659d953ad453c75f298144`). No slow input was isolated; the fuzz throughput behavior is unresolved and recorded in PLAN.md.
- **Secret import follow-up, 2026-11-05:** The installed pinned Docker `sbx v0.50.1` advertises `secret import [SERVICE]` with `--all`, `--force`, `--dry-run`, and supports flags after SERVICE. Rheic now documents and completes `secret import`, rejects inventory errors before writing, uses atomic create unless `--force` explicitly chooses overwrite, and has synthetic tests for list-failure/no-write and argument ordering. `secret set-custom` is recognized and fails closed with an explicit unsupported message because placeholder substitution is not implemented. Fresh race, vet, strict lint, govulncheck and EN/RU docs build passed; hashes and paths are in PLAN.md. Help comparison is not runtime parity; no host environment secret or live Docker sandbox was used. Dynamic refs/commands/refresh and custom-secret runtime support remain open.
- **OAuth precedence during import, 2026-11-05:** Docker `sbx secret import --help` states that a stored provider OAuth credential takes precedence and causes the matching API-key environment variable to be skipped. Rheic now checks status for its locally supported OpenAI OAuth session before importing `OPENAI_API_KEY`, skips when present, and fails before any writes when status is unavailable. Synthetic negative/positive controls and the full local checks passed; exact evidence hashes are in PLAN.md. This does not implement other provider OAuth import checks or establish live runtime parity.
- Secret-import grammar recheck, 2026-11-05: pinned v0.50.1 help exposes `-f` as an alias for `--force`; added the shorthand and verified the Docker-style post-positional form `secret import SERVICE -f` with a synthetic test. Full local race/static/vulnerability checks passed; hashes are in PLAN.md. No runtime credentials were used.
- Secret list help, 2026-11-05: installed `sbx secret ls --help` presents a description, `ls/list` aliases, examples, and global/sandbox/service/quiet/output filters. Rheic had emitted the Go flag parser's generic usage. Added an explicit help surface for both aliases matching the options that are implemented. Full local race/static/vulnerability and Linux/Windows build checks passed; evidence hashes are in PLAN.md. No runtime secret inventory was read.
- Secret import overwrite behavior, 2026-11-05: pinned Docker help states interactive mode asks before overwrite, `--all` skips existing values, and `--force` overwrites without prompting. Rheic now matches these modes, shows only a last-four preview in confirmation, and reports a declined import as a decline rather than missing env. Synthetic positive/negative controls and full local checks passed; hashes are in PLAN.md. This is implementation evidence, not live sandbox parity.
- Full secret help comparison rerun, 2026-11-05: raw SHA-256 values for Docker v0.50.1 and Rheic `secret ls`/`secret import` are listed in PLAN.md. Docker import help additionally documents per-entry confirmation, overwrite confirmation, `--all` skip-existing, `--force` overwrite-without-prompt, last-four preview and OAuth precedence. Rheic's implementation now covers these for supported services, with OAuth-status checking currently limited to OpenAI. Added explicit `set-custom --help` explaining that Docker performs placeholder substitution while Rheic fails closed because it is not implemented. Help remains surface evidence; no runtime secret values or sandbox state were inspected.
- **Post-merge dynamic-secret help comparison, 2026-11-05:** Read-only help was captured from pinned `/opt/homebrew/bin/sbx` v0.50.1 (`ddb0268…`, binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`) and a fresh `rsbx` build from CLI PR #41 source (`aa9729f`, binary SHA-256 `636d66e668be47171f4624d274420149ecb9e113a0da0fdb15486e344fcb5aec`). `sbx secret set --help` advertises `--ref`, `--command`, `--refresh`, `--no-verify`, `--show-error`, and registry options; Rheic explicitly marks `--ref`/`--command` unimplemented and has no refresh/verification or registry options on this service command. Docker `secret set-custom --help` documents arbitrary host patterns, guest placeholder env, header substitution, scopes, dynamic sources and refresh; Rheic fails closed and stores nothing. Help hashes: Docker/Rheic `secret set` `16751cdcb2705c2c990a37a095f792961091c217ee1700a5159dc07e8d797110` / `7b15a235b449f620e38e52da1b76a4a8e5c8ac453537aeb6b79d473a5347c123`; Docker/Rheic `set-custom` `c1b3124d80d875a9356296b02016a0ea06daa9b2896bf22feb28d3497b33e720` / `b6c7102e331a978f7075b5b6754329b4bfef0d87060dfc874182f5de91863021`. Raw output is under `/private/tmp/*-20261105.log`. This is a concrete CLI-surface difference, not behavior or runtime parity. Docker's `--command` executes host code, so implementation requires a bounded resolver, isolated working directory/environment, timeout and process-tree cleanup before it can be exposed.
- Secret import preview runtime probe, 2026-11-05: with synthetic values, Docker `sbx v0.50.1` dry-run showed only the last four characters and masked all characters for short values; an interactive `n` control skipped without writing. Rheic now uses the same preview style, but its dry-run probe failed closed because the local `sandboxesd.sock` was absent; no same-environment runtime parity was established. Raw outputs, hashes, limitations and full unit/static checks are recorded in PLAN.md. Synthetic values only; no sandbox was touched.
- Same-environment import dry-run, 2026-11-05: with the same synthetic `GH_TOKEN`, Docker `sbx v0.50.1` and Rheic against an isolated local state-only daemon both exited 0 and emitted byte-identical masked output (SHA-256 `1466001c206c90bac9284ec9cbe9be560fcf624d0d1deff5b8e954c6dc12fc8c`). The daemon used only unique `/tmp` state and no containerd, VM or networking; it was stopped and all owned state removed. This validates one dry-run scenario, not writes or sandbox runtime; full setup/evidence paths are recorded in PLAN.md.
- Secret import prompt negative control, 2026-11-05: with an isolated state-only daemon and synthetic `GH_TOKEN`, piping `n` into Docker and Rheic produced byte-identical prompt plus `0 secrets imported · 1 skipped` summary (SHA-256 and raw paths in PLAN.md). Both exited 0 and did not write; temporary daemon state was cleaned. Unit tests cover default-yes Enter and EOF cancel. No success write was run against Docker's user keychain.
- Import prompt/summary follow-up, 2026-11-05: Docker's `Y/n` prompt defaults to import on Enter and emits an indented imported/skipped count. The Rheic isolated-runtime `n` negative control now matches Docker byte-for-byte; unit tests cover Enter and EOF without mutating a keychain. Raw logs/hash and full checks are in PLAN.md. Positive keychain writes remain intentionally unprobed against Docker's shared host vault.
- Empty-environment secret import probe, 2026-11-05: with both GitHub token variables explicitly empty, Docker and Rheic emitted byte-identical missing-env text and exited 0 (SHA-256 and paths in PLAN.md). Rheic used isolated state-only daemon state which was cleaned. No credential or sandbox was touched.
- Empty-env dry-run, 2026-11-05: Docker emits the usual missing-variable diagnostic even with `--dry-run`; Rheic now does likewise and tests both forms with explicitly empty synthetic variables. Docker output hash/path and local checks are in PLAN.md. No credential or sandbox was touched.
- No-env all-services import probe, 2026-11-05: with every supported host env explicitly empty, Docker and Rheic both exit 0 and give identical next-step guidance apart from their command names. Raw output hashes/paths are in PLAN.md. Rheic's state-only daemon was cleaned; no credential or sandbox was touched.
- Secret import completion surface, 2026-11-05: added the implemented `--dry-run` flag to shell completions and covered it in tests. No runtime state was touched; implementation and local test details are in PLAN.md.
- Invalid service import, 2026-11-05: Docker returns exit 1, lists supported services, and points to import help. Rheic now matches and rejects before daemon connection; raw Docker help error hash/path and test status are in PLAN.md. User input remains quoted in diagnostics.
- Secret import extra-argument control, 2026-11-05: Docker exits 1 with an `accepts at most 1 arg(s)` message and help hint. Rheic now matches and fails before daemon access; raw evidence path/hash and test are in PLAN.md.
- Final secret-import local verification after the empty-env and argument-error fixes passed race suite, vet, strict lint, govulncheck, Linux/Windows build, and bilingual docs build. Exact raw evidence hashes are in PLAN.md. These checks are local and do not satisfy published-dependency CI/review gates.
- Standalone CLI gate recheck at current local feature head fails because tagged SDK v0.0.15 remains unpublished and no corresponding sum is available (`GOWORK=off` failure SHA-256/path in PLAN.md). Local workspace checks do not substitute for CI; the feature branch remains unpushed until its API/SDK dependency tags and review gates are satisfied.
- Secret-import invalid-flag runtime control, 2026-11-05: fresh runs of Docker `sbx v0.50.1` and the Rheic CLI both returned exit 1 and emitted only the normalized unknown-flag message plus `secret import --help` hint. After normalizing the executable name, outputs were byte-identical (SHA-256 `72800b9b33567889f3655118f5c3b92c51e8de82684112f617bf38a31c8c4d4a92`); the implementation suppresses the extra Go `flag` usage block. The parser rejects before daemon/client access. Commit `b04b0e9`; synthetic invalid flag only, no secret or runtime state touched.
- Import help scope recheck, 2026-11-05: Docker `sbx v0.50.1` and Rheic help hashes are Docker `9ef8cb6fb4af12b5cd25466a8432380577cd65edd0b64acff0cc6c630008ec42` and Rheic `5cebeb90e30c815f64e7f8e39f8f268f0a8a4bc3eb8cc5a4712a6c4cc420baf5`. Help now accurately describes Rheic's implemented import modes and OpenAI-only OAuth precedence (commit `2832400`). Docker documents OAuth precedence for additional providers including Anthropic; Rheic does not yet check those providers. This is an open behavior gap, not resolved by help text. Full local CLI checks passed; standalone tagged CI is still blocked by unpublished SDK/API dependencies.
- Secret removal scope validation, 2026-11-05: Docker `sbx secret rm --all-sandboxes --force` without `--registry` returns exit 1 and a specific requirement message. Rheic now matches the diagnostic and exit status and rejects before connecting to the daemon (commit `ae7a877`). The normalized live outputs are byte-identical, SHA-256 `994517515a8544bc10106c45886156e67b794247164e4d40ed24cb2b0a8d368a`. Synthetic invalid-argument probe only; no credential write/removal or sandbox action occurred. This does not establish broader `secret rm` parity.
- Secret removal scope follow-up, 2026-11-05: pinned `sbx v0.50.1` comparison covered deprecated `--global`, legacy positional sandbox scopes, scope conflicts, extra arguments to `--all`, and all four removal aliases. Eleven invalid-argument probes matched byte-for-byte after executable-name normalization (matrix SHA-256 `fa15729cc212ed21b2fff887b185ed7971f241c9b8d5d6dedf8544c93427b831`). Rheic implements the tested aliases/warnings and rejects tested conflicts before daemon access; fake-client tests verify global and sandbox scope routing. Fresh full CLI race/static/vulnerability checks and Linux/Windows/macOS builds pass; hashes and limits are recorded in PLAN.md. Probes used synthetic invalid values only and did not mutate credentials or sandboxes. This is scoped CLI behavior evidence, not live credential-removal parity; PR #40 remains blocked on the unpublished SDK v0.0.15 dependency.
- Named secret removal preflight, 2026-11-05: safe non-interactive Docker probes showed target-existence checks precede confirmation. Missing synthetic sandbox-scope targets return a target-specific error; a no-force request for an existing local service refuses non-terminal stdin with exit 1 and Docker's exact `stdin is not a terminal` message. Rheic used to reject non-TTY before checking metadata and now preflights service/registry inventory, rejects missing targets, and fails closed on inventory/status errors. It renders the observed pre-confirmation service API-key table without a value in the secret column and sanitizes displayed metadata, legacy warnings, and prompt controls; fake-client tests check the table bytes and sanitization. Registry table behavior and exact interactive prompt remain unverified. Fake tests cover no mutation on absent targets or inventory failure. Docker queried local secret inventory metadata during probes; no secret values were printed and no credential was removed. The positive-target implementation is not validated by live removal. Build and verification hashes and limits are recorded in PLAN.md.
- Dynamic service-secret source implementation, 2026-11-05: to close part of the `sbx secret set --ref` gap, local API/SDK/daemon/CLI worktrees now carry fixed-provider references for 1Password `op://` and AWS Secrets Manager ARN. Resolution uses fixed argv without a shell, fresh temporary cwd, an allowlisted inherited environment, bounded output and deadline, host-keychain storage, and cached or on-demand refresh. `--command` remains disabled. API/SDK/daemon/CLI build, vet and lint evidence is recorded in `docs/EXECUTION-PLAN.md`; no tests, real provider credentials, live sandbox, or Windows runtime probe were used. These are unpublished implementation changes and do not establish CLI output, credential-refresh, revocation or proxy parity against Docker. Target docs: https://docs.docker.com/ai/sandboxes/configuration/credentials and https://docs.docker.com/reference/cli/sbx/secret/set/.
- Dynamic secret command follow-up, 2026-11-06: extended the same unpublished feature branches with explicit `--command` support. Docker's current reference says command output is the value, execution happens through a host shell in a fresh temporary directory, and `OP_ACCOUNT`/`AWS_PROFILE` are captured when a reference is registered. Rheic implements `/bin/sh -c` on macOS/Linux and `cmd.exe /d /s /c` on Windows, stores the source in the host vault, snapshots those provider selectors, and keeps the existing timeout/output/process cleanup bounds. Windows starts the process suspended, assigns it to a kill-on-close Job Object, then resumes its primary thread to reduce child-process escape; its resolver environment also preserves USERPROFILE/APPDATA/LOCALAPPDATA and required Windows system/temp paths for provider CLIs. A Windows-only test checks these variables, but it is only cross-build/source evidence, not a Windows runtime probe. Only synthetic commands ran; daemon tests cover source/cache/proxy behavior, bounded-output rejection, filtered environment/fresh cwd, timeout and provider-error redaction, while CLI help now warns that host commands can access host files. No provider CLI, user credential or keychain item was accessed. Docker also explicitly warns that helpers are not confined from host files and should be kept outside writable sandbox mounts; Rheic README now carries that warning. Race-suite evidence is recorded in PLAN.md; exact version-matched runtime behavior remains unknown.
- `secret set --help` comparison, 2026-11-06: pinned Docker `sbx v0.50.1` exposes the source flags and registry options together and additionally implements `--registry-auth-endpoint`. Rheic local help now documents the implemented service source and registry credential subsets in one place, explains host-only vs brokered scopes, warns about host command access, and states that cross-host registry auth endpoints are unsupported. Raw read-only help hashes: Docker `16751cdcb2705c2c990a37a095f792961091c217ee1700a5159dc07e8d797110`; Rheic `c51d3579f1d950eb15738bc6edb4012259e377efcdf70ee901f9ecc1bc6657ea`. Outputs are in `/tmp/{sbx,rsbx}-secret-set-help-20261106.log`. This is command-surface evidence only; no registry or service credential was changed.
- Docker TUI recheck, 2026-11-06: on this host, the pinned `sbx v0.50.1` was not signed in; `sbx tui` entered the device-login flow before rendering the dashboard. The probe was terminated before authentication and did not create or change a sandbox. The existing Docker daemon had been running since 2026-10-29 and was not started or stopped by this probe. Its temporary transcript contained a one-time device code, so that raw file was deleted instead of retained as evidence. This run does not establish TUI screen parity; the earlier authenticated TUI comparison remains historical and must be repeated after sign-in in a controlled session.

**P-05 auth follow-up — 2026-11-06.** In the local CLI feature branch, `rsbx run claude` now selects an existing host `anthropic` API key from the global or matching sandbox scope and passes only the proxy reference into the guest environment. The existing daemon route injects the actual value on the host. Focused tests verify selection and preservation of explicit environment overrides. Codex continues to use the existing host OpenAI API-key/OAuth handling. No live agent sandbox was created and no provider account was signed into. Current Docker credential documentation says Claude API keys are host-proxied while subscription OAuth can prompt inside the sandbox; that latest documentation is not proof of v0.50.1 behavior. Rheic does not enable guest OAuth because credentials may persist in sandbox storage; a host-side OAuth adapter is still required for that path. Gemini now has a fixed Google API-key proxy route for `generativelanguage.googleapis.com` with the `x-goog-api-key` header, guest header override protection, sandbox policy authorization, and CLI-managed `GOOGLE_GEMINI_BASE_URL`. OpenCode and Docker Agent now receive scoped proxy references for the seven fixed API-key services (OpenAI, Anthropic, Google, Groq, Mistral, OpenRouter and xAI); tests assert no secret values are put in the guest environment and unrelated sandbox scopes are ignored. Provider-side setup and live requests are unverified. Other preview agents still lack complete secure credential handoff. This is implementation evidence, not runtime parity.


**P-05 fixed provider proxy follow-up — 2026-11-06.** Added fixed daemon proxy aliases for Copilot/GitHub, Cursor and Factory Droid API keys, in addition to Google Gemini API keys. The aliases are bound to the documented fixed upstream host set, share only the provider's stored host credential, replace guest-provided Authorization values, use a distinct loopback port, and go through the existing per-sandbox network policy check. The CLI emits the base route marker plus internal route markers only when a matching global or sandbox-scoped key exists. Synthetic tests cover host/env/credential mappings, unique ports, route setup, scope selection and Google key replacement. Docker's current credential documentation lists these provider hosts and key names, but the pages are not version-pinned to `sbx v0.50.1`; treat the map as provisional until same-version runtime probing. No provider account or sandbox was used. A daemon `govulncheck` also exposed GO-2026-6865 in transitive `klauspost/compress v1.20.0`; updated to v1.20.2, the fixed release, and the repeat scan is clean. OAuth or account-login parity remains unknown for Cursor, Droid, Devin, Claude subscription, Google account/Vertex and Kiro. Kiro's current Docker guide says the device-flow credential persists in guest storage; Rheic does not allow that by default, so this confirmed current-doc behavior is a release blocker pending a host-side broker or a documented product exception.

The daemon route implementation is now in [PR #45](https://github.com/rheic/sandboxes-daemon/pull/45), rebased on current `main` at `e893d89784a0e9c4b006a0307390ab48a3f5231c`; CI run `42188431974` passed all required jobs (attestation skipped by workflow policy). This code is security-sensitive and has not had independent review. The CLI agent registry/launch slice is in [CLI PR #42](https://github.com/rheic/sandboxes-cli/pull/42); all agents remain preview, and passing CI plus shell/Gemini probes do not establish complete agent or provider parity.

**P-05 `run --help` and agent inventory comparison — 2026-11-06.** Read-only same-version probe: installed Docker `sbx v0.50.1`, binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`; `sbx run --help` capture SHA-256 `5ff8202c0faff7e988a0c93391b900a9d41fbaaefb6bae390576ca2857179725`. Docker's help names 11 built-ins (claude, codex, copilot, cursor, devin, docker-agent, droid, gemini, kiro, opencode, shell). Rheic lists the same 11 as `preview`, plus its own extensions; this is name-surface comparison only, not availability parity. Capture `/tmp/rheic-p05-rsbx-agents-list-20261106.txt`, SHA-256 `895b7dbff1cd53f0999781e1c58ff1336fd6b5d60c3e32f086c60b860f981cd0`. The updated Rheic P-05 branch commit `9573452` builds binary SHA-256 `0f3e1ac3b934933ccfbeaa71ce21b60106e8ccd15c5a323945594e97cf6b52cf`; its help capture SHA-256 is `49180840b46ee8086fb2478daaf6336459a6a9dd03070a8eade44cc5f8633730`. It documents local reuse/prompt/detach/workspace/agent-argument behavior and discloses that cloud and remote kits are unsupported. Docker help has 125 lines and Rheic has 48; cloud/OCI kits, mixins, skills, MCP and other commands remain gaps. The focused help test, vet and build pass; CLI PR #42 CI run `42189333175` passed all required jobs, including Windows tests, lint, SBOM and vulnerability scan. No sandbox was started, and the probe does not establish run/agent runtime parity.

**L19 agent skills baseline — 2026-11-09.** Same-version Docker CLI: `sbx v0.50.1`, macOS/arm64 binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`. The documented/observed contract includes Git-backed `skills add` with optional names and force, source-tracked update, host import from six ordered agent-specific directories, list formats, removal, a persistent host store, and creation-time `off`, `readonly`, and `readwrite` modes. The Linux ARM64 `.deb` SHA-256 is `2ebbb351dd90b590e32356c10c48af0cf67a3507738f91234f4c84805e324cc6`; guest binary SHA-256 `d3e01d90b60cbceb5ca5624ff2e8d37d10708769a0f534517950b264aa07edcc`. In isolated Lima Ubuntu 24.04.5, a custom `XDG_STATE_HOME` routed all operations to a synthetic store. Ten captured invocations for import dry-run/import/list/remove and local Git add/update/list/remove returned 0. Import followed a top-level skill-directory symlink, skipped an in-skill symlink, gave duplicate names to the first source, replaced an existing skill directory rather than merging, and imported an empty directory. `add` rejected a synthetic skill without YAML frontmatter; a valid guest-local Git repository supported add v1 then update v2. Repository update rejects imported skills. All guest sources/store entries were synthetic and cleaned; no host skill store or sandbox was touched. Raw commands/output/statuses and checksums: `/private/tmp/rheic-sbx-skills-audit-evidence-20261109/`, manifest SHA-256 `a0e7498bccf9c6a91debd130466704085ab7db9800dc6dec6a2c03568b5617d6`. Docker references: [skills workflow](https://docs.docker.com/ai/sandboxes/workflows/agent-skills/), [add](https://docs.docker.com/reference/cli/sbx/skills/add/), [update](https://docs.docker.com/reference/cli/sbx/skills/update/). Rheic's L19 remains unimplemented; adding it affects host source trust, persistent store replacement, per-sandbox mount mode, and default behavior, so this probe is baseline evidence only, not a new security contract or parity claim.


**P-05 owned-VM follow-up — 2026-11-06.** On macOS arm64, an isolated containerd 2.4.2 instance using the manifest-pinned nerdbox/libkrun/gvproxy artifacts booted the Rheic VM path. Synthetic service-secret lifecycle and two-VM vsock isolation acceptance passed (raw logs/hashes in `PLAN.md`). The Docker shell built-in image at manifest digest `sha256:b178ca62ec2e79af2a044e3ec321bdb72188690e1c15d573ea5524b397554d3d` launched through the P-05 CLI branch; a guest shell fixture returned `P05_SHELL_AGENT_OK`, exit 0, and `--rm` left no sandbox listed. The first attempt documented a Rheic image-reference issue: containerd resolves `docker/sandbox-templates` as host `docker`, while Docker CLI's short-name resolution supplies `docker.io`; Rheic now pins the fully qualified `docker.io/docker/sandbox-templates@sha256:…` references. A second owned VM run launched the pinned Gemini image, supplied only `GEMINI_API_KEY=synthetic-invalid`, and ran `gemini --version` (`0.65.0`) successfully; it did not call a provider endpoint. These are Rheic runtime probes, not side-by-side parity tests against `sbx v0.50.1`, and do not prove model prompts or provider auth. No provider credentials or accounts were accessed.


P-13 directory-reference update, 2026-11-06: commit `9004356` merges argument,
projectDir and fileDir replacement into a single YAML-node pass. The two
directory references now work in all supported values, not only workspace
paths. Unquoted substitutions retain YAML scalar typing, quoted substitutions
remain strings, `$${{ ... }}` remains literal, and substituted content is never
re-expanded. Unknown/malformed references and key-position references are
rejected. Full race/vet/strict lint, Linux/amd64 and Windows/amd64 builds, tidy,
bilingual site build and a 30-second interpolation fuzz run (14,090,174
executions) passed; raw fuzz log `/tmp/rheic-p13-env-refs-fuzz-20261106.log`,
SHA-256 `4a635f1396a7dc020e4f55dbab05c311dcab97f4fea08e38da0d4a0d21cc6517`.
CI run `42231986885` passed all 11 jobs for `9004356`; commit `8e066ea` changes
reference syntax checking to a linear scan and passed all 11 jobs in CI run
`42232424708`, including Windows Test/Build, SBOM and vulnerability scan. PR
review remains pending, and runtime behavior is unverified.


P-13 parser hardening, 2026-11-06: commit `8e066ea` makes environment-reference
syntax validation a linear scan over each scalar; a previous nested match loop
could have performed quadratic work on a bounded but adversarial 1 MiB input.
Focused tests and both local strict lint versions pass. The previous head passed
CI run `42231986885`; current head passed all 11 jobs in CI run `42232424708`.

P-13 argument-input bounds, 2026-11-06: CLI PR #43 commit `7e5d168` applies an
8 MiB aggregate cap across argument files and CLI values and a 20,000-value
limit. Regression tests cover both bounds. A 30-second argument parser fuzz
run completed 12,929,649 executions (log SHA-256
`a379a7dd800ce2130d2cfc4d5150d2856683feb4fd6bed2ccbf565e7113b8b95`). Full
local race/static/vulnerability checks and the 11-job CI run `42233593858`
passed, including Windows Test/Build and SBOM. The CLI PR still awaits review;
runtime semantics remain unknown.


P-13 preview output redaction, 2026-11-06: CLI PR #43 commit `57a0dd0` addresses a static-preview leak where `${{ env.args.NAME }}` values used in visible metadata could otherwise be printed. The implementation tracks argument references per field and redacts name, agent, workspace, port and sandbox-option output while retaining interpolation. A regression test confirms synthetic values are absent from stdout. CI run `42235592810` passed all 11 jobs, including Windows Test/Build, lint, vulnerability and SBOM; PR review remains pending. No live runtime parity was established.


P-13 reference-redaction fuzz, 2026-11-06: CLI PR #43 commit `aa9bfdd` adds `findArgumentReferenceUsage` to the parser fuzz path. A 30-second `FuzzDecodeDocument` run finished 532,071 executions without failure, with a throughput stall during part of the run (raw SHA-256 `8e4047adbc4850ef6bcc80d81aa510224e3a967c6b3b059a45820e4f5b2ea467`). CI run `42236268906` passed all 11 jobs. This is bounded-time fuzz evidence, not a performance bound; investigate the local stall.


P-05 daemon PR #45 internal security review, 2026-11-06: bounded review of route binding, credential scope, host-side header replacement, and policy/address authorization found no confirmed defect. Local race, strict static/vulnerability, Windows compile and positive/negative policy checks passed; CI run `42188431974` is green. This is an internal maintainer pass only. Independent security review, provider runtime acceptance and same-version `sbx` comparison remain open. Evidence hashes are recorded in `PLAN.md`.


**P-39 MCP implementation evidence, 2026-11-07.** Docker baseline remains the
installed `sbx v0.50.1` binary at `/opt/homebrew/bin/sbx`, SHA-256
`a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`. Its
read-only help lists `mcp add/auth/inspect/load/ls/rm/unload`; it does not
provide `mcp call`. No Docker server registration, auth, load, or tool-call
runtime probe was run, so those semantics remain unknown.

**Pinned MCP inventory runtime attempt, 2026-11-07.** Read-only
`sbx mcp ls --json` against the same v0.50.1 binary exited 1 with “not signed
in to Docker” before returning inventory. No login was attempted and no state
was changed. Raw output `/tmp/rheic-sbx-mcp-ls-runtime-20261107.txt`, SHA-256
`d314ccc8c6e0f31af9496275a3175016db755666579e543f0275a8511c2235ed`. This
establishes only that inventory requires a signed-in Docker user in this
environment; it provides no registry or gateway runtime semantics.

API PR #16 head `b12e910be20395a8582d3cc19af7916fc4e7b0a7` passes all 10 CI
jobs in run `42312624488` and is still open without review. Approval RPCs
accept only one-use challenge IDs; those IDs select pending operations and
are not proof of consent. The contract requires a daemon-trusted host approval
provider. SDK local changes add registration, removal, call, list and approval
wrappers without a caller-supplied approval boolean. Daemon local changes
implement a host-local stdio registry and process owner; its approval provider
is injectable for tests, but no production OS-backed provider is configured,
so approval fails closed and host MCP execution is unavailable. CLI local
changes add `mcp ls/add/call/rm` to the existing parser; its terminal prompt is
only a preflight and is not trusted consent evidence. Tests use synthetic MCP
commands only. Local standalone checks for SDK/daemon/CLI cannot pass the real
tagged dependency chain until API v0.0.18 is reviewed, merged and published;
workspace test results are implementation evidence, not release CI.

The current Rheic slice does not implement Docker's remote/OCI servers,
`auth`, `inspect`, `load`, `unload`, gateway integration or signed-in identity
display. The `call` command is a Rheic extension. Persisted command arguments
are not a secret store; recognizable credential option names are rejected,
but arbitrary positional secret values cannot be detected. Host stdio servers
run with host permissions and are not VM-isolated. Treat the production
OS-backed trusted approval provider, remote transports, gateway agent
attachment, OAuth, identity display, arbitrary argument-secret handling,
independent security review and same-version positive/negative runtime
comparison as open blockers. No parity or M7 completion is claimed.

Local MCP implementation commits as of 2026-11-07: SDK `7a340de`, daemon
`839f10e`/`d6a56c3`/`e749d5d`/`dde995c`, CLI
`732455e`/`be06548`/`e2010d9`/`5ac97d2`, rebased on CLI `origin/main`
`749df78`. They are
intentionally not pushed while their candidate API/SDK tags are unavailable.
API PR #16 at
`c1d5a8c` is pushed and all 10 CI jobs passed in run `42315885239`; review
remains absent. Standalone
module validation, production OS-backed approval, independent review and live
Docker runtime comparison are still required.

The trusted approval request intentionally contains only the executable,
server/sandbox/tool identity, configured-argument count, tool-argument key
names and byte count. The terminal preflight also hides values. This avoids
printing request payloads in the consent prompt, but it does not encrypt
persisted command configuration; secrets in registered command arguments are
unsupported and must use a future host credential broker.

**API contract review correction, 2026-11-07.** Cross-module review found the
`MCPCall` proto comment overstated current enforcement: daemon code verifies
the sandbox is present and running, then creates an approval challenge; there
is no MCP-specific policy evaluator. The comment now makes this limitation
explicit and requires policy enforcement before host execution. API PR #16
head `c1d5a8c62b6a81cc0ad9f051adb859948408ebfa` passed all 10 CI jobs in run
`42315885239`; review is still absent. Local race tests, vet, strict lint,
govulncheck and protobuf regeneration passed. This does not resolve the
production trusted-approval blocker or establish security review/parity.

**Linux ARM64 runtime and P-04 acceptance, 2026-11-10.** Docker `sbx`
`v0.50.1` remains the behavioral baseline; see the pinned binary identity and
per-feature probes in `PLAN.md`. In an Ubuntu 24.04.5 ARM64 Lima VM hosted on
macOS, containerd `2.4.2` ran a pinned Alpine image through the Linux ARM64
nerdbox/libkrun shim and kernel `6.12.109`; exec, exit propagation, graceful
stop, and successful task cleanup passed. Abrupt shim death removed task
records but left an EROFS loop mount until targeted cleanup. Rootless EROFS
failed closed because the guest user could not open `/dev/loop-control`.

A daemon `.50` P-04 workflow passed Create, placeholder-only guest Exec,
Stop/Start, credential revocation, denied post-revocation Exec, and Delete
using a guest `vminitd` patched to request only `NETLINK_ROUTE`. It ran with a
root daemon, rootful containerd/`ctr`, and a synthetic root-owned keyring.
Ordinary-user operation remains blocked by root-owned snapshot/FIFO access;
rootless operation lacks loop-device access; root daemon access to the user's
DBus vault is unproven. This is an isolated VM result, not native Linux-host
acceptance or full Docker parity. The patch and reproducible rootfs recipe are
local experimental runtime commit `b693e39`. Exact commands, hashes, fault
cleanup and limits are recorded in the Linux follow-up entries in `PLAN.md`.
Windows runtime remains out of scope for this pass.

**Docker Linux ARM64 CLI credential probe, 2026-11-10.** The official
`v0.50.1` Ubuntu 24.04 ARM64 package was extracted (not installed) in the
same isolated Lima guest and verified against published SHA-256
`2ebbb351dd90b590e32356c10c48af0cf67a3507738f91234f4c84805e324cc6`.
Help exposed registry auth endpoint and credential configuration flags. A
synthetic `127.0.0.1:59337` registry authority was accepted by
`sbx secret set --registry ... --password-stdin` without login or a listening
service. In the no-keychain environment Docker warned it would store the
synthetic value on disk; the isolated config file was mode `0664`. Its value
was not inspected or printed, and the uniquely owned temporary HOME, package
and extracted binary were removed. Raw logs are retained in
`/private/tmp/rheic-sbx-linux-registry-probe-evidence-20261110/`. Help output
SHA-256
`6f5f46b5bc92d81f5021528fb5af012d98aa766fbd7959c4f75e5fadbb5177d6`; probe
output SHA-256
`89f7052bfa12921cb48c770c7a0e04863c43bd79fb0062f6e8f106ee85419e5e`.
This is evidence for CLI configuration/storage behavior only. It does not
establish sandbox pull/forwarding, redirects, credential scope, or runtime
parity for custom ports. Since the guest lacked a validated nested-KVM path,
no Docker sandbox was created. The evidence does not justify changing
Rheic's fail-closed forwarding policy.

**Docker Linux ARM64 CLI command-surface comparison — 2026-11-10.** The
official `docker/sbx-releases` v0.50.1 Linux ARM64 tarball was downloaded to an
isolated temporary directory and verified against the release asset digest
`2bccab5812d5728e96ff860389ff4ed150c0a81dc7d188d8b95136c6de8b64bd`; the
attached provenance statement names the same tarball digest. Only the `sbx`
ELF was extracted and copied into the owned Ubuntu 24.04.5 ARM64 Lima guest; it
reported `sbx version v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`,
matching the macOS/arm64 binary identity recorded above. Root, `run`, `env`,
`mcp`, `diagnose`, `policy approval`, and `policy approval ls` help output
matched byte-for-byte between the Linux and macOS binaries. `policy --help`
on Linux omits the `approval` entry from its parent command listing, although
explicit `policy approval --help` and `policy approval ls --help` both exist
and match macOS. This is a help-listing difference, not an unsupported command.
Raw CLI capture `/private/tmp/rheic-sbx-linux-arm64-cli-surface-20261110.log`
SHA-256 `de8d4038edf414fc21bc17c050c6dd62b934372fb2e4f801c9f9b1e227a5feea`;
comparison `/private/tmp/rheic-sbx-linux-arm64-cli-help-compare-20261110.txt`
SHA-256 `8e84fd52de59af38b28905b9110ff61e5dab97db7e9fe6f328227c4fd28436cd`.
The guest had no `/dev/kvm`; no Docker sandbox, package installation, daemon,
or system service was started. The temporary binary and release archive were
removed after capture. This closes only the sampled Linux CLI help/version
surface; it is not Linux lifecycle, runtime, or full parity evidence.

**Rheic Linux CLI candidate surface comparison — 2026-11-10.** The retained
Ubuntu 24.04 ARM64 smoke capture for `sandboxes-cli` `.43` commit `ee30683`
contains complete `rsbx --help` and `rsbx run --help` output. The root help
explicitly labels Docker Sandboxes commands `move`, `setup`, `skills`, `ttl`,
and `volume` unsupported; it also says registry kits/builders are unavailable.
The `run` help states that cloud/remote kits are unsupported and that Codex and
shell agents are preview with auth and live-VM behavior not fully validated.
This is direct evidence of CLI/product-surface gaps against the Docker baseline,
not evidence that every Docker command is required for Rheic or that omitted
features work at runtime. Raw capture
`/private/tmp/rheic-linux-cli-candidate-smoke-20261110.log`, SHA-256
`1c03185301c66013780b38388b624c884bf6ac7934969820e994b531791648f7`; binary
SHA-256 `c650d8491ec1c0d71856c756a5b7f0d998709d2fb6350e7ba8f19cf31bbe1f8e`.
The smoke validates only binary build and help output. Linux daemon-connected
lifecycle and full feature parity remain unverified.

**Docker Linux ARM64 nested-KVM runtime control — 2026-11-10.** Created a
uniquely named Ubuntu 24.04.5 ARM64 Lima VZ guest from the pinned image digest
`sha256:50e24e1fb79e89116e939d90aa7738f7af48c442fa1bc2510131e0b39c50348e`,
with nested virtualization enabled and no host mounts. After adding only this
temporary guest user to its `kvm` group and reconnecting, UID 501 could read and
write `/dev/kvm`. The official Docker Sandboxes v0.50.1 CLI binary was extracted
from the previously digest-verified Linux ARM64 archive and reported commit
`ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`. In a fresh isolated `HOME`, a
temporary GNOME Secret Service keyring was created and unlocked using a
one-time synthetic password passed via stdin; no items or credentials were
added. `sbx ls --format json` then exited 1 with `not signed in to Docker; try
sbx login`. No login flow was run and no sandbox was created. Docker's current
[installation guide](https://docs.docker.com/ai/sandboxes/install/) says
sign-in precedes running the first local sandbox, so runtime parity could not
be exercised without an account session. Raw
`/private/tmp/rheic-sbx-linux-runtime-control-20261110.txt`, SHA-256
`efca914a5f4481ffe0af6ca42b766105aebbcbb9fa14322d9c6794b100687db6`. This
confirms the nested-KVM and device-permission prerequisites only; it does not
validate Docker or Rheic sandbox runtime behavior. The owned VM was stopped and
deleted; no sandbox process was found. The host-side verified release archive
and extracted CLI remain in `/private/tmp/rheic-sbx-runtime-control-20261110/`:
the command guard rejected the attempted `rm -rf` cleanup as a disallowed
deletion pattern.

**Linux shim disk budget recheck — 2026-11-10.** Re-review of the nerdbox `v0.2.5` candidate found that converting disk suffix generation to base-26 names did not remove the create-time cap in `internal/shim/task/service.go`: the service still rejects more than 26 aggregate block devices, including libkrun's reserved rootfs disk. The candidate's 126-layer unit path could also generate a GPT VMDK; pinned libkrun `v1.19.6` commit `227b2de6ed323fe180e02f871c5f325a90c13cc2` rejects this format in the recorded Linux build. The updated patch declines Linux raw-block mapping above the 25-container-disk budget before VMDK generation. `setupMounts` catches `ErrNotImplemented` and uses its existing host-mount fallback, sharing the assembled rootfs through virtiofs; rootless acceptance remains unverified. It does not claim that layers beyond this cap are supported. The pinned ARM64 GIC source defines 128 MMIO IRQs (`IRQ_BASE=32`, `IRQ_MAX=159`); this budget is shared by virtio devices, so a 128-block-device limit is unsafe without accounting for fixed and workload-specific devices. The candidate keeps the existing 26 aggregate block-device guard and does not attempt the GPT fallback on this Linux path. A separate compile audit found that the normal-shutdown retry helper was Linux-only even though common service code called it; the patch now defines the ownership-retention helper on non-Linux targets too. Full patch-chain race tests and vet pass on macOS/arm64 and Ubuntu 24.04.5 ARM64; package test binaries compile for Linux arm64/amd64, macOS arm64, and Windows amd64. This is package evidence only; Linux native-host VM behavior, abrupt-shim mount recovery, and full Docker parity remain open. See root `PLAN.md`, Linux shim candidate re-review dated 2026-11-10, for raw log identities and hashes.


**Linux host-mount fallback live control — 2026-11-10.** In the isolated Ubuntu 24.04.5 ARM64 Lima guest, an ephemeral test-only binary built from the pinned nerdbox `v0.2.5` patch chain exercised `setupMounts` as root with 26 synthetic EROFS mounts. The raw block budget guard selected `mountutil.All`; the call succeeded, returned a virtiofs root and made the marker file readable. Raw output `/private/tmp/rheic-linux-large-erofs-host-fallback-live-20261110-retry.log`, SHA-256 `5862325ba7447469262bcb81737030d9f2fbe88d333962351e5acd7a369fe062`. The test mounts, owned loop device and unique fixture directory were verified and cleaned. This narrows the earlier evidence gap to privileged setup mechanics in this VM; no libkrun VM boot, rootless/native-host acceptance, Docker parity or abrupt-shim recovery is implied.

**Committed runtime HEAD live Linux task — 2026-11-10.** Rebuilt exact runtime commit `3535a23e343d5a7ba421509a6c1a9e5d8f7f1168` from a clean committed archive in a fresh Ubuntu 24.04.5 ARM64 Lima guest with nested KVM and no host mounts. The pinned libkrun/libkrunfw/kernel recipe completed after installing the missing Ubuntu `python3-pyelftools` dependency; the generated prefix passed `verify-libkrun-linux-prefix.sh`. Built shim SHA-256 `9ba96154b3443403494346b75e32570dfa141913d93873d45fc37dba4253d9d1`; guest rootfs SHA-256 `96682ae214b6ffe76fd12cc5f3f42a63ba83179733c158b01a213111bb7e6f4a`; libkrun SHA-256 `703d64f6be8cdd4b5c3791350f9a7406d7812e4e26b6f6fdd0133aa20d822acb`; libkrunfw SHA-256 `1c43829016eb180339871dfd26672a081247954002d8ece00a01e60dda592ef5`; kernel image SHA-256 `bfbf8573ee0dc501e65fd3bf70a53a001cb8e50968d8f1266402aa97e505cf55`. Verified the official containerd/nerdctl 2.4.2 ARM64 archive digest, pulled pinned Alpine index `sha256:2e0b81d60597f449baa56dc25d355367869d2dca4cd57e866f1e2b52af3eb55f`, and ran owned task `rheic-runtime-head-smoke-20261110` through `io.containerd.nerdbox.v1`. It printed `RHEIC_RUNTIME_HEAD_3535A23_OK`; containerd logged exit status 0. The live shim map showed the expected built `libkrun.so.1.19.6`; after normal shutdown, task/container records were empty and the exact task mount path was absent. The test used rootful containerd/`ctr` because its overlay snapshot was root-owned. Repeated `deferring proxy removal` warnings remain under investigation. Evidence files and hashes are listed in `/private/tmp/rheic-runtime-head-3535a23-live-20261110/SHA256SUMS` (manifest SHA-256 `841be25f9f553051876fa7659eacd3a8563781e7add57c14392066734bd9e7a3`). Scope is limited to macOS-hosted nested-KVM ARM64: no native Linux host, normal-user daemon/vault integration, independent reproducibility, Docker parity, abrupt-shim recovery, or release/M7 gate is closed by this task.

**MCP header syntax update — 2026-11-10.** The newer CLI `.43` candidate branch `feature/P-39-mcp-header-syntax-parity` (commit `704019544ec232a7ca275ee4cb844abbe4a32582`) now accepts Docker's `--header` spelling as an alias for vault-placeholder references only. Values are sent through typed `secret_headers`; literal values remain rejected and no static header map is populated. Thus the earlier statement above describes the `.42` candidate at that time, not the newer `.43` branch. Docker permits public/literal custom-header behavior that Rheic intentionally does not reproduce under its vault-only security contract. This is CLI parser/test evidence, not live Docker or guest runtime parity; see the latest PLAN.md addendum for checks and evidence identity.

**Containerd dead-shim cleanup hook and mount ownership — 2026-11-10.** Static source review of pinned containerd v2.4.2 and nerdbox v0.2.5 confirms the sequence: containerd `binary.Delete` dispatches the runtime action with the task bundle path before `b.bundle.Delete()` (`core/runtime/v2/binary.go:154`); `pkg/shim/shim.go` passes it as `shim.Opts.BundlePath` to `manager.Stop`; and `pkg/shim/manager/manager_unix.go` waits for the shim PID lock to be released before returning SIGKILL status. This establishes a bundle-scoped recovery hook after shim death and before bundle cleanup. Rheic's current patch still keeps host mount ownership in process memory and unmounts during graceful service shutdown; SIGKILL discards that list and leaves the reproduced EROFS mount. Do not recover from a bundle path or path-only receipt alone: an after-mount receipt leaves a crash window, while prewritten intent can refer to a substituted mount; pathname validation followed by unmount also needs a race-resistant design. Required implementation/evidence: crash-safe receipt protocol bound to task and bundle identity plus kernel mount identity; exact validation and race-resistant unmount; retain receipt on all failures; Linux SIGKILL positive and stale/missing/foreign/reused-mount negative controls. Exact pinned delete wiring is confirmed, but abrupt-shim recovery remains a release blocker until implementation and live Linux evidence exist. Separately, two clean builds of the exact shim against the pinned source and same verified prefix produced identical ELF SHA-256 `9ba96154b3443403494346b75e32570dfa141913d93873d45fc37dba4253d9d1`, closing same-environment shim repeatability; full environment/toolchain pinning and cross-environment/full-bundle provenance remain open. This does not change the observed Docker baseline or assert parity.

**Runtime PR rebase and validation — 2026-11-10.** GitHub reports runtime PR #37 at head `3535a23e343d5a7ba421509a6c1a9e5d8f7f1168` as draft and behind `main` `787956d4d8c84b20a6a37638b6d9a0f4cd304aa4`, with green checks but no review decision. A local-only rebase in `/private/tmp/rheic-runtime-pr37-rebase-20261110` completed without conflicts at `a5bd9a8808fbbc97fa832d02dec983e81416591e`; Go race/build/vet, strict lint, govulncheck, module verification/tidy, and manifest fuzz smoke passed. Two clean builds of the exact candidate shim produced identical ELF SHA-256 `9ba96154b3443403494346b75e32570dfa141913d93873d45fc37dba4253d9d1`, matching the earlier live candidate output; libkrun and libkrunfw hashes also match prior same-environment outputs. The kernel Image matches that repeatability series but differs from a separate live-build image, so cross-environment/full-bundle provenance remains open. The evidence and SHA-256 manifest are in `/private/tmp/rheic-linux-shim-repeat-20261110/evidence` (manifest hash `953b13416ca23102e35865bfc0b05aba7e97d8fd65993307063a6761591b8634`). This candidate is not published and has no independent review. Native Linux acceptance, rootless privilege integration, safe SIGKILL mount recovery, and full behavior parity remain unverified.

**Linux packaged proxy reaper scope update — 2026-11-11.** The bounded run recorded in `PLAN.md` (alpha package verifier addendum) observed 72 of 72 exec-session proxy IDs removed by libkrun's reaper in 5.000–5.011 seconds during 24 repeated guest exec sessions; the same shim remained responsive and its open-FD/socket count did not grow during the second batch. Four IDs deferred at final task teardown were released when the shim exited. This is direct evidence for repeated exec-channel close/reconnect and deferred cleanup on the rootful macOS-hosted Ubuntu 24.04.5 ARM64 nested-KVM package path. It does not establish recovery from abrupt host socket/network disconnects, native Linux-host behavior, rootless operation, or Docker parity. Accordingly, this narrows the earlier open proxy gate but does not close the broader fault/reproducibility gates.

**Daemon status output surface — 2026-11-12.** Read-only `sbx daemon status --help` from macOS/arm64 `sbx v0.50.1` (binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`) advertises `--format table|json|yaml` and `--json`. CLI branch `feature/P-22-daemon-status-formats` implements those format selectors for Rheic's existing report and a help message. Raw help capture SHA-256 `22081ba043d11a7c6427a4845c49122ff5a3ed98e39301d56d5556d0142861ef`; runtime report schema, errors and exit status were not compared. Separately, the same binary rejects `sbx df` as unknown; no disk-usage command is inferred from its help. No Docker daemon or sandbox state was modified.

**Skills offline synthetic fixture — 2026-11-13.** On pinned macOS/arm64 `sbx v0.50.1`, isolated HOME import, list and removal worked without account login; import copied an ordinary file and omitted a nested symlink, and `ls --json` exposed a store path and skill-name array. Only a synthetic uniquely named fixture was used and its temporary HOME was removed. Method and evidence hashes are in PLAN.md; other edge cases and guest linking remain untested.

**Skills import precedence and conflicts — 2026-11-13.** Docker `sbx v0.50.1` synthetic isolated-HOME import accepted directories without a valid `SKILL.md`, followed a top-level directory symlink, skipped nested symlinks, and selected `.agents/skills` before `.claude/skills` for duplicate names. Noninteractive overwrite without `--force` failed without changing the fixture; `--force` replaced it. See PLAN.md for scope and raw evidence; no real skills, credentials or sandbox were accessed.

**Skills listing control comparison — 2026-11-13.** In owned synthetic macOS/arm64 homes, pinned `sbx v0.50.1` and the Rheic skills-list branch returned the same ordinary entry names in JSON and quiet modes. For a name containing a newline, both rejected quiet output, preserved the name in JSON, and rendered a space in table output. Docker `ls` also listed non-hidden directories, files and symlinks; product-specific store paths differ. Raw normalized comparison and limits are recorded in PLAN.md. Git import, replacement, guest links and other edge cases remain unverified.

**Skills import preview comparison — 2026-11-13.** Isolated identical synthetic source trees on macOS/arm64 produced matching would-import/would-replace decisions in Docker `sbx v0.50.1` and Rheic preview, including source precedence and a top-level directory link. Rheic adds an explicit notice that actual import is not implemented, and its product-specific store path differs. Neither preview changed its fixture store; non-preview Rheic invocation was rejected. Raw evidence and remaining safety work are in PLAN.md.

**Skills removal Docker alignment — 2026-11-13.** Following the owner's explicit direction to match Docker, the CLI candidate follows the configured skills-store symlink and lets OS ACL permissions govern `rm`. Same-input synthetic macOS/arm64 comparison matched Docker `sbx v0.50.1` for store-symlink deletion and a state-directory ACL granting `everyone add_file,delete_child`; unselected entries remained intact. A separate pinned Linux ARM64 Docker binary probe established nested-mount behavior: Docker removes the selected skill's file inside a synthetic tmpfs, then returns `EBUSY` when the mountpoint cannot be removed. After this partial failure, Docker `skills ls --json` succeeds with an empty array, repeated `skills rm` reports the skill absent, and hidden recovery staging remains. Rheic's Linux candidate matches these side effects, exit statuses and follow-up behavior; the rerun also passed Linux ACL, symlink retarget, explicit-target containment and cancellation-stage controls. The checks used isolated homes, uniquely labelled disposable volumes, synthetic entries and private container mount namespaces; all owned resources were cleaned. Exact hashes and limits are recorded in PLAN.md. CLI commits `6d0271c`, `af67d21` and `c91eb6b` are local only; Go race, vet, lint, tidy, vulnerability and cross-build checks passed after the final change. This completes only sampled removal cases and does not establish full skills or local Sandboxes parity; independent M7 review remains required before release.

**Correction: packaged Linux shim SIGKILL cleanup — 2026-11-13.** The 2026-11-10 static review above accurately described its then-current candidate but is superseded for the merged runtime path: runtime PR #37 was merged as `79c2f24c0acf4d3c184893f978a4ad6693fd265e` and tagged `v0.0.30`; its `nerdbox-linux-host-mount-cleanup` patch SHA-256 is `33f33178bb4a0b52a6013fba9c2beee3a56f6aa5ffab6162e74b87862ba80b7b`. The exact packaged Go 1.27.4/crun 1.30.1 Linux ARM64 test killed owned shim PID `392108` in rootful Ubuntu 24.04.5 ARM64 Lima on macOS. Before/after mountinfo, tasks and bundle show the EROFS mount/task/bundle gone; containerd retained container metadata until the test client removed it. Result SHA-256 `8e795059a628438b0708aeca08e2afffb919066a8dcb2baaea286c597e083b0f`; evidence directory `/private/tmp/rheic-alpha-evidence-20261111/linux-smoke-go1.27.4/sigkill/`; enclosing manifest SHA-256 `bebc3120d230b5ffbb7d408bd32759a7611b9b392e066697bfc12367cf7f3a4f`. This is a positive control only for that packaged rootful nested-KVM path. It does not establish native Linux/rootless behavior, stale/foreign/reused-mount negative controls, or same-UID race resistance; the pathname validation/unmount race remains open and must not be described as solved.

**Same-UID race review of v0.0.30 dead-shim mount cleanup — 2026-11-13.** Static review of manifest-pinned `nerdbox-linux-host-mount-cleanup` patch (`33f33178bb4a0b52a6013fba9c2beee3a56f6aa5ffab6162e74b87862ba80b7b`) found that `cleanupBundleMountsWith` validates bundle and fixed `mounts`/`rootfs` targets with `Lstat`, then invokes pathname-based `mount.UnmountRecursive`; the recursive helper enumerates mountinfo and later issues unmount syscalls by path. `umount2(2)` accepts a target pathname and flags, but has no expected-mount-ID or mount-fd argument ([Linux man-pages: umount(2)](https://man7.org/linux/man-pages/man2/umount.2.html)). `open_tree(2)` can return a detached cloned mount object tied to an fd, but that object is distinct from the original mount and is destroyed on close if never attached ([Linux man-pages: open_tree(2)](https://man7.org/linux/man-pages/man2/open_tree.2.html)). Therefore an `Lstat`/mount-ID/fd precheck followed by `umount2(path)` cannot establish atomic identity against same-UID path substitution. The existing SIGKILL positive control does not test a foreign/replaced mount and does not close this race. A candidate architectural direction is to create a dedicated shim mount namespace before mount setup, verify it differs from the parent, recursively mark it private, and rely on namespace teardown; Linux mount-namespace documentation specifies that private mounts do not propagate events to peers and recommends changing propagation in a newly created namespace ([Linux man-pages: mount_namespaces(7)](https://man7.org/linux/man-pages/man7/mount_namespaces.7.html)). This direction is not implemented or validated in released runtime `v0.0.30`; native/rootless behavior and positive/negative live controls remain open. An incomplete, non-applicable patch prototype was discarded without commit, push, or resource changes. Keep the same-UID race as a release blocker until the replacement design passes source, cross-platform, and live Linux evidence.

**Private mount-namespace candidate follow-up — 2026-11-13.** The direction described in the preceding same-UID review is implemented only in an uncommitted runtime worktree based on `v0.0.30`, not in the published runtime. In an owned rootful Ubuntu 24.04.5 ARM64 Lima VM, the normal task and shim-SIGKILL controls passed; the shim used a distinct mount namespace and a synthetic foreign tmpfs stayed mounted after shim death. The negative control also exposed a parent-cleanup side effect: containerd's pinned `Bundle.Delete` runs `mount.UnmountRecursive(rootfs)` then `os.RemoveAll(hiddenPath)`, and the latter deleted a marker file inside that still-mounted foreign tmpfs. Thus shim-private namespace teardown prevents the shim from unmounting that mount but does not by itself make containerd's subsequent bundle deletion safe against a same-UID mounted-path substitution. No same-UID race-closure or release-parity claim is supported. See PLAN.md, “Private mount-namespace runtime candidate,” for worktree, tests, raw evidence hashes, cleanup, and scope limits. Native Linux/rootless controls and independent security review remain open.

**Pinned containerd bundle deletion boundary — 2026-11-13.** Static inspection of pinned `github.com/containerd/containerd/v2 v2.4.2` (`core/runtime/v2/bundle.go`, SHA-256 `1bf558ae172f76f04e6afed8a79429f504788978624f6ab64359810fecb9cf83`) found `Bundle.Delete` unmounts only `rootfs`, removes it, then renames the bundle and calls `os.RemoveAll` on the hidden path. Go 1.27 `RemoveAll` has no mount-boundary guard; the probe's mounted descendant under `bundle/mounts` therefore retained the mount while losing the marker file. The source has no mounted-descendant deletion test. This is a host containerd behavior and cannot be corrected by the Nerdbox shim patch alone. A viable fix requires a host containerd change that refuses to traverse mount boundaries with race-safe descriptor-relative operations and preserves/retries failed hidden bundles; a dedicated namespace only limits which mounts containerd sees and does not protect against already-visible mounts. Rheic currently does not own or patch the installed containerd daemon. Ordinary-user FUSE propagation into its namespace is unverified. No host patch or acceptance test was performed; see PLAN.md for options and release status.

**Containerd service namespace boundary — 2026-11-13.** A private mount namespace must be created for the containerd *service* on Linux so containerd creates and later cleans its snapshotter mounts in the same namespace while host mounts created after startup do not propagate into it. A one-call namespace around `Bundle.Delete` is incompatible: it hides containerd's legitimate rootfs unmount from its original namespace and does not stop `os.RemoveAll` from traversing sibling mounts. The released daemon consumes an arbitrary external containerd socket and neither launches nor verifies the service; the unmerged managed-service candidate adds a private-namespace launcher, service supervision, startup rejection for unexpected state mounts, and tests for host mount non-propagation. Rootfs cleanup acceptance remains open; rootless requires explicit unsupported/fail-closed behavior until qualified. This is not applicable to macOS mount namespaces; Darwin FUSE/mount cleanup needs its own controls. Pinned containerd 2.4.2 built and ran `--version` as macOS/arm64 (SHA-256 `8d1fae65c4a4fc208c029e862a359db6724ba3edb560d25a0bdfaccd83026f38`), which is compile/version evidence only, not task or mount safety evidence.

**Managed containerd candidate evidence — 2026-11-13.** The daemon candidate commits `4c68cbb765166f41995cc74dd09526103a8239f2` and `54cc93430ed09b75fde9d005ebbf38f8bda8a815` in `/private/tmp/rheic-daemon-managed-containerd-20261113` on `feature/M2.2-managed-containerd-private-namespace` implements a daemon-owned Linux launcher/keeper instead of accepting an arbitrary external socket. This remains a candidate and does not change the released daemon behavior. Source checks show the Linux launcher creates a mount namespace, recursively privatizes mounts before service-state writes, checks the state tree for existing mounts, and records keeper PID/start-time/mount-inode/boot-ID identity. On the explicitly created Ubuntu 24.04 ARM64 Lima VM, the final Go 1.27.4 full race suite passed with opt-in real containerd smoke enabled (log SHA-256 `b73608fe6fdfe100a28b4306c5c720f84414dab9dba1bb75a1952b634358cbf1`); package tests confirmed keeper/child namespace identity, child restart in the same namespace, keeper-death fail-closed behavior, bounded crash-loop, no host↔keeper propagation for uniquely owned tmpfs controls, and refusal to unlink active or stale socket paths. An env-gated smoke using packaged `containerd`/`ctr` 2.4.2 confirmed generated-config startup, gRPC version readiness and orderly keeper/containerd SIGTERM; it created no guest task and did not test containerd SIGKILL recovery. A cross-built candidate `sandboxesd` then started the packaged v2.4.2 service, remained able to query its server after daemon SIGTERM, and reattached a second daemon to the same keeper PID and containerd UUID. That smoke passed an empty, read-only runtime-assets directory and is not guest runtime acceptance. Log SHA-256: Linux keeper/containerd package tests `4eca7f7874f83412e88d49e737d924841acfe14c9d231323c00be208a64f41b7`; final candidate daemon stop/reattach `1e5962229b8f41c35a175cf120597b9bcedc93971a6184e38ee8ecbfa64d11af` (same keeper PID, namespace inode and containerd UUID across daemon reattach; owned keeper/containerd stopped and mounts verified clean). Draft PR #93 has all 12 required CI checks passing on commit `54cc93430ed09b75fde9d005ebbf38f8bda8a815`; attest was skipped by workflow condition. These are live evidence for service process and mount propagation only, not guest microVM isolation, rootfs cleanup, Docker parity or a release security boundary. The candidate intentionally detaches the Linux keeper at daemon shutdown because task enumeration followed by stop is not atomic against same-UID task admission; there is no idle-stop command yet. The candidate follow-up removes the start-readiness signal path: it detaches the watcher and preserves the keeper when readiness fails; focused and full race suites pass. This avoids killing a task admitted by a same-UID client during readiness, at the cost of retaining an unready keeper for a later retry. It also refuses stale socket unlink, so a socket left by SIGKILL can make automatic containerd restart fail closed. Runtime binary and asset authenticity is still owner/mode based without immutable digest/signature checks. Darwin has neither this Linux mount namespace nor qualified active-task/FUSE cleanup semantics. An independent review of the latest code found no new direct P0 exploit but confirmed these P1 lifecycle/recovery blockers; the M7 release gate remains open. The candidate was pushed in commits `4c68cbb765166f41995cc74dd09526103a8239f2` and `54cc93430ed09b75fde9d005ebbf38f8bda8a815`; draft daemon PR [#93](https://github.com/rheic/sandboxes-daemon/pull/93) is open with all 12 required CI checks passing (attest skipped by workflow condition). No tag, merge or release was made.

**containerd v2.4.2 stale-socket behavior — 2026-11-13.** The pinned source `pkg/sys/socket_unix.go` (source SHA-256 `4ce670f97fa00f598c0adcb30f0640c67ac27a5cb8c7453d210d4075e3d01ea8`) shows `CreateUnixSocket` calls `unix.Unlink(path)` unconditionally before `net.Listen`; `GetLocalListener` then chmods/chowns that pathname. Therefore, checking and unlinking an inode in the Rheic keeper cannot by itself make restart race-safe: a replacement can occur between validation and unlink, and containerd itself repeats pathname deletion on every restart. The current candidate chooses to preserve and refuse any leftover socket, which fails closed but means SIGKILL recovery may be unavailable. A safe fix needs a separate protected service identity/socket directory or a containerd-supported inherited listener/identity-aware bind contract, followed by real crash/restart controls; no patch or runtime probe has implemented either option.


**Containerd v2.4.2 fail-closed deletion prototype — 2026-11-13.** An isolated, uncommitted prototype against exact upstream commit `b7a25261e029d68978bbf290df0a62fc819b3c51` replaces Linux `RemoveAll` traversal with descriptor-relative `openat2` resolution using `RESOLVE_NO_XDEV` and no symlink/magic-link traversal; non-Linux behavior is unchanged. `atomicDelete` anchors both rename and cleanup to a held parent descriptor and uses `renameat2(RENAME_NOREPLACE)`; on failure it restores the original name without overwriting a collision. On a rootful Ubuntu 24.04.5 ARM64 Lima guest (Linux 6.8.0-147-generic), six controls passed: normal tree, symlink escape/cycle, existing hidden-name collision, missing path, plain file, and opt-in tmpfs descendant. The tmpfs marker and mount remained intact after the expected error, the bundle name was restored, and only the owned test mount was detached. This is VM evidence, not native Linux or rootless acceptance. The prototype is not part of a Rheic or upstream containerd release; packaging, artifact identity/provenance, concurrent same-UID mount races, recovery behavior under interruption, independent security review, and integration into the managed service remain open. Evidence and hashes are in PLAN.md.


**Containerd bundle-cleanup build candidate — 2026-11-13.** The prototype is now represented in `sandboxes-runtime` branch `feature/M2.2-containerd-bundle-no-xdev` at `83678b4ee09d92276fedfbbf202fa91ad3e8f938`, draft PR [#40](https://github.com/rheic/sandboxes-runtime/pull/40). The manifest pins the exact v2.4.2 commit and patch digest; the builder emits Linux/ARM64 `containerd` and `ctr` and was byte-identical across two clean builds. Seven targeted Linux VM cases now exercise actual `Bundle.Delete`, including tmpfs marker preservation and retry under the original bundle name. This remains a macOS-hosted VM, not native Linux; PR CI was pending at recording time. No patched containerd artifact is signed or consumed by the managed daemon yet. Native Linux/rootless/concurrent-mount review and M7 remain release gates; see PLAN.md for hashes and evidence scope.


**Containerd deletion probe correction — 2026-11-13.** The mount test now invokes `Bundle.Delete` rather than only `atomicDelete`, so it follows production order (rootfs unmount/removal, then bundle cleanup). The fixture uses an empty rootfs to reach the sibling-mount path. It also checks unique marker ownership and fails unexpected `openat2` probe errors instead of skipping. Seven targeted Linux ARM64 cases pass on the updated test binary; see the latest PLAN.md follow-up. Runtime PR #40 head `42a029e` has all 12 required CI checks green. This improves evidence quality but does not change the open integration/native Linux/rootless/M7 gates.

**Packaged containerd artifact identity follow-up — 2026-11-13.** An isolated derivative of the unsigned `.51` local alpha bundle now contains the exact patch and Linux/ARM64 containerd/ctr produced from runtime PR #40 head `42a029e4595269ef185217ec806daf178821dd5a` (source commit `b7a25261e029d68978bbf290df0a62fc819b3c51`). Its `RUNTIME-ARTIFACTS.json` records artifact and patch digests; the package verifier checks these declarations against bytes on disk. Freshly extracted archive verification passed (41 files, 2 symlinks), a digest-mismatch negative control failed closed, and two deterministic archives had the same SHA-256 `47be8205ad7ee8eab5d3cd755d82995b413e4096282df3e888d75139cd89d8a9`. This is package integrity evidence only: it is unsigned, lacks package attestation, the daemon does not enforce these hashes or select the patched binary by default, and no new runtime acceptance was inferred from repackaging. Refer to PLAN.md for exact hashes and remaining gates.

**Patched-containerd guest lifecycle cross-check — 2026-11-14.** The managed daemon candidate was exercised against the patched v2.4.2 containerd artifact from the local unsigned package, rather than an unpatched build. On Ubuntu 24.04 ARM64 under Lima/QEMU with nested KVM hosted by macOS, a pinned Alpine task remained executable after containerd child SIGKILL/restart and managed-service detach/reattach. The run also exposed a test cleanup race: killing the task and immediately removing it can race task-state transition, and closing the service first can strand an orphan shim. The test cleanup now waits for STOPPED and removes the owned task while the service is attached; the final run passed and post-run inspection found no owned shim, service process, mount, or task/container record. This corroborates the local runtime behavior for this exact artifact and VM only. It does not establish native Linux, rootless, Darwin, Docker baseline parity, or independent security acceptance. Exact build/test/archive hashes and limitations are in PLAN.md.

**Platform status documentation correction — 2026-11-14.** EN/RU status pages previously said Linux KVM was wholly unqualified. They now distinguish the nested-KVM guest acceptance in a macOS-hosted Lima VM from native Linux-host/rootless qualification, which remains open. Bilingual MkDocs strict build passed; raw log and digest are recorded in PLAN.md.

**Concurrent bundle deletion race control — 2026-11-14.** The runtime candidate now has an opt-in same-UID Linux control that attaches a uniquely labelled tmpfs after the owned bundle's atomic rename and during recursive deletion. Ten consecutive guest runs passed on macOS-hosted Lima/QEMU Ubuntu 24.04 ARM64 with nested KVM: the race mount was rejected and preserved, the bundle name restored, marker bytes and synthetic ownership retained, and cleanup succeeded after detaching only the test-owned mount. Exact runtime commit, patch/binary/test hashes and log are recorded in PLAN.md. This is evidence for that VM/kernel, architecture and candidate patch; native Linux, rootless, interruption, Darwin and Docker same-version comparisons remain unverified. The code remains a draft PR and is not installed/enforced by the released daemon.

**Managed runtime rootless boundary — 2026-11-14.** A non-root Ubuntu 24.04 ARM64 process with `CapEff=0` attempted the managed launcher; `CLONE_NEWNS` failed with `EPERM` before the child command executed. The launcher has no permissive fallback. The Linux negative-control test and exact evidence are recorded in PLAN.md and daemon PR #93. This establishes the current rootless refusal path only; no rootless VM/task workload acceptance or support claim is made.

**Final Linux bundle deletion matrix — 2026-11-14.** Eight opt-in controls on final runtime PR #40 test binary passed twice on macOS-hosted Ubuntu 24.04 ARM64 Lima/QEMU with nested KVM. Matrix included regular/symlink deletion, hidden-name collision, missing/file cases, existing mount rejection, concurrent post-rename mount rejection, and ordinary atomic deletion; evidence hash and cleanup details are in PLAN.md. This repeats one VM class and does not qualify native Linux, rootless workloads, or other host platforms.

**Pinned containerd rootfs unmount behavior — 2026-11-14.** In v2.4.2, `Bundle.Delete` calls `mount.UnmountRecursive(rootfs)` before `atomicDelete`; the pinned Unix implementation enumerates all mountpoints below the target and unmounts deepest-first. A rootful Ubuntu 24.04 ARM64 Lima/QEMU probe confirmed a synthetic tmpfs below `rootfs` is detached before the fail-closed atomic remover runs, after which `Bundle.Delete` returns `directory not empty`. This is separate from the fixed sibling-mount traversal race. Source audit found this cleanup reachable not only from task deletion but from task creation-error cleanup, dead-shim deletion, and startup recovery. Consequently a private namespace applied only to the running shim does not cover every caller; a private namespace around managed containerd reduces propagation to the host but does not establish ownership of mounts visible within that namespace. Pinned Nerdbox v0.2.5 source traces rootfs mount assembly to guest `vminitd`, while the host shim advertises mount capabilities to containerd; this suggests a fail-closed no-host-mount rule may fit Rheic's dedicated managed containerd, but source inspection alone does not prove all task inputs or generic containerd safety. The fix needs ownership-aware behavior across all cleanup callers while preserving intended runtime mounts. This remains open pending the owner's policy decision. See PLAN.md for pinned source hashes, evidence identity, scope and remaining design blocker. The test was macOS-hosted VM evidence, not native Linux acceptance.

**Containerd bundle deletion fail-closed follow-up — 2026-11-14.** Following the owner direction to match Docker Sandboxes behavior for the local isolation runtime, runtime PR #40 head `7f3f070a` replaces recursive rootfs unmount during Linux bundle deletion with a non-mutating descriptor-relative mount preflight. It checks host-side rootfs and the expected work path, rejects unexpected mounts/paths, validates `bundle/work` against the configured work root, and preserves work data when atomic bundle removal fails. This addresses the earlier observed detach-before-guard behavior in the draft candidate; it does not qualify the released daemon because PR #40 is still draft and the daemon does not install/enforce the patched artifact. Eight boundary controls passed twice, including rootfs tmpfs preservation, unexpected work symlink rejection, expected work cleanup and ordinary deletion; the concurrent same-UID post-rename mount control passed 10/10. The exact Linux ARM64 test binary SHA-256 is `f8327dd48805ecfa5e737aa3b4b4b9876562d32077f913d852ece63fae79dd3b`; raw Ubuntu 24.04 ARM64 Lima/QEMU guest log SHA-256 is `e42c145beffaf577fd5f4e67dcf665f3ce7972f37e6140a0210490ab81eb4395`. The patch SHA-256 is `96cc463e214da4c0295bbe8d612bd840178497cddcea1fb685e2ab8abb5ccaf5`. Two clean builds were byte-identical: containerd `40243665e06dfe423f60a1aab90285d524073eb92ea46743b6f4832283525ce` and ctr `02206e8f70ead7101f0c441ee472f6651500f0e5353f8581a7b6f72ef6f7e5d7`. Runtime Go 1.27.4 check/test/lint/vuln passed; pinned source runtime package test/vet and ARM64 test-binary build passed; all 12 hosted PR checks pass on run `43570942583`. The uniquely owned VM and mounts were inspected and removed. Limits remain: macOS-hosted nested-KVM VM only, not native Linux/rootless; no Docker same-version live baseline due `sbx` sign-in rejection; unsigned artifact, no managed-daemon digest/provenance enforcement, no power-loss/interruption qualification, and independent M7 review remains open. See the PLAN follow-up for full hashes and method.

**Orphan work-directory cleanup review correction — 2026-11-14.** A follow-up callsite review found startup recovery in `ShimManager.cleanupWorkDirs` still used path-based `os.RemoveAll` for orphan work directories, bypassing the new mount-confined remover. Runtime PR #40 commit `030f9d64bb1f80d7d14c3a3d24e7730974e3dc63` routes this caller through the platform-specific `removeTree`. Added an opt-in Linux regression control which mounts a uniquely labelled tmpfs below an orphan work directory, asserts the mount and marker survive startup cleanup, then detaches only the test-owned mount and verifies cleanup succeeds. The test passed twice in an owned Ubuntu 24.04 ARM64 Lima/QEMU VM on macOS with nested KVM; raw log SHA-256 `d8918a83e82b120452aaf4e6e7f947170fe778eab372a00b4c69ef7e4270994a`; Linux ARM64 test binary SHA-256 `bb7cf51623194fac215f3812c9bf499c966941f6f9ca108eaf5e06fa7bbbfc35`. Pinned containerd source package test and ARM64 test-binary cross-build passed. Runtime `GOTOOLCHAIN=go1.27.4 make check test lint vuln` passed; the pinned patch manifest validates and one clean Linux/ARM64 containerd/ctr build completed with hashes recorded in PLAN.md. The uniquely named VM, owned mounts, processes and temporary test directories were checked and removed. Hosted CI for the new commit was pending when recorded. This corrects the earlier candidate summary: bundle deletion alone did not cover the startup orphan-work cleanup caller. Native Linux/rootless acceptance, daemon artifact enforcement, Docker runtime comparison and independent M7 review remain open.

**Full containerd cleanup-callsite review correction — 2026-11-14.** Review of pinned v2.4.2 production cleanup paths found two further bypasses: `loadShim` recursively unmounted `rootfs` when container metadata was missing, and `NewBundle` used `os.RemoveAll` when replacing an existing work directory and during failed-creation rollback. Runtime PR #40 commit `cacc4bc15cdea33b9c336b6f59a66df6f86e8dec` removes the direct recovery unmount and routes bundle-creation rollback and stale work-path replacement through the same confined remover. The regression control `TestNewBundleRejectsReplacingMountedWorkTree` proves a stale mounted work path is rejected with its marker/mount intact and the partially created bundle is cleaned; it passed twice alongside rootfs and orphan-recovery controls in the owned Ubuntu ARM64 Lima/QEMU VM. Final raw log SHA-256 `e7ae8ebb6239909322a58983969099c5ba77237af1bf205c0b89c03146881a8e`; final Linux ARM64 test binary SHA-256 `317cbb430fd4bf6c0277f14ec66846b57c454a6299e3b5f65195eece5164489c`. The exact patch SHA-256 is `5c80753e55df45875829b4f29e242579374411e07c0e208a8a0912faa6e16bf6`; one clean pinned build produced containerd `c45feb584017c9c7b755374693f262518cc618ce40a3003ae6af40855417a216` and ctr `686fe6c4d6c235a048557c429fb15afeb176f0737ed0f32017d7b9dea0ebd6fe`. The runtime race suite, vet, strict lint and govulncheck passed; hosted CI for this exact head was pending when recorded. The owned VM and all labelled mounts were inspected and removed. This supersedes the previous cleanup-candidate scope summary; native Linux/rootless acceptance, daemon artifact enforcement, Docker same-version comparison, interrupted cleanup recovery and independent M7 review remain open.

**Docker baseline access check — 2026-11-14.** The local `/opt/homebrew/bin/sbx` identifies as Docker Sandboxes v0.50.1 (`ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`; binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`). Read-only `sbx ls` and an attempt to create a uniquely named, no-workspace sandbox both failed with `not signed in to Docker`; creation was rejected before a sandbox was made. No authentication or existing sandbox was changed. Therefore this host yielded only CLI version/help evidence; the side-by-side live isolation matrix remains unverified. Raw version/auth output: `/private/tmp/rheic-sbx-baseline-auth-20261114.log`, SHA-256 `86733d203391201485a44be2bf0692106e1e65d6c7c91ae37788d489be8bbbd9`.

**Model-assisted cleanup and daemon probe follow-up — 2026-11-14.** OpenCode with DeepSeek Flash reviewed read-only snapshots and found that the prior bundle preflight missed sibling mounts such as `mounts/0`, file bind mounts, direct `removeTree` callers, and retry behavior when work cleanup fails. Runtime PR #40 commit `8a0808898bd230b198347a368a3dddc471ba23c6` now scans the whole bundle/work tree before mutation, scans the quarantined bundle again after rename, applies the same preflight to direct cleanup, removes work first, and keeps a failed cleanup retryable. A unique Ubuntu 24.04 ARM64 Lima/QEMU VM with nested KVM passed the full Linux runtime package test binary twice (60 PASS events); regression controls check marker plus sibling preservation for mounts outside `rootfs`, file bind mounts, the post-rename race, direct cleanup and work retry. Binary SHA-256 `f555c952d0fcfeb5d967cfea8e75dbdd765ea366e1bc8e59faeb2818e5806b3e`; raw test log `/private/tmp/rheic-bundle-preflight3-acceptance-20261114.log`, SHA-256 `98dead153c302d78d5299b2ba0f3920c0880352cd7101a4a33e5266c395d9697`. Patch SHA-256 `4d476981728a1781c022e8380bf01ce121f926835456213bb9d2abf0592b9ba3`; two pinned builds matched containerd `508a5e5956acc54d19350663f539916fc0c5cac95c674cd89a240c00ddc46af9` and ctr `686fe6c4d6c235a048557c429fb15afeb176f0737ed0f32017d7b9dea0ebd6fe`. Daemon PR #93 commit `6c08ea1dbaf30194ade12fcac4818795cf6bd773` explicitly sets the managed containerd namespace and bounds version probes to five seconds/64 KiB, including when a child keeps the output pipe open. Race tests cover sleeping, overlong and forked-writer processes. Its full Go 1.27.4 race/static/vulnerability suite, module tidy/verification and native, Linux/ARM64 and Windows/AMD64 builds passed; raw log `/private/tmp/rheic-daemon-checks-final2-20261114.log`, SHA-256 `136af026922f6d34b032ae6fe4594f989d38e53f59e7b33796180e33438aeb61`. Hosted runs `43594677853` and `43594660690` pass all required CI checks; the daemon attestation job is conditionally skipped. These are model-assisted findings, not independent security review. Remaining: runtime artifact trust-root and provenance enforcement, stale keeper/artifact identity, Darwin shutdown cleanup, parent/inode race recovery, native Linux/rootless qualification, live Docker same-version matrix, and independent M7 security review. The strict bilingual MkDocs build passed, and changed-document Gitleaks found no leaks (log SHA-256 `a9ef9a37b109b5e60302c87ac2d363e8623bf04892b09d59cd9f28f3c5e86dff`). No parity, merge or release claim is made.

**Missing-bundle orphan-work follow-up — 2026-11-14.** A final lifecycle pass found that idempotent `Bundle.Delete` on a missing bundle did not remove the trusted work path left by a crash between work and bundle creation. Runtime PR #40 commit `b2506f065077c809e7a045be754df9e82043cc35` now removes only its derived expected work path and has a twice-passing regression case. The full Linux/ARM64 package binary passed with `-count=2` (48 PASS events) on a separately owned Ubuntu 24.04 ARM64 Lima/QEMU VM with nested KVM; log SHA-256 `48ae0a460d70eada85e133ced21ec94f5bd6d156daa140ed9d3d63f2a28a9b57`, binary SHA-256 `051ba1deedae40784ce8f27b98cd0ff7a2e57a6d19899f5387c300912191b37c`. Final patch SHA-256 `14c8a4a21989c10a4445a9e3ee72684c358d3772b4349b57b30214d120bb7d7b`; two clean builds matched containerd `e4352abcfb9052bc165d53b64377bd00dee709b463b2b87e6f1ee96da2d96b1d` and ctr `686fe6c4d6c235a048557c429fb15afeb176f0737ed0f32017d7b9dea0ebd6fe`. Runtime race/static/lint/vulnerability/manifest checks passed; hosted CI run `43595202601` completed successfully with all 12 required checks green.

**Containerd tombstone recovery and namespace path controls — 2026-11-14.** Runtime PR #40 head `ec2108c85888c358fa56b96652903f49fc8a83db` changes containerd v2.4.2 cleanup. Method/evidence: source patch pinned to commit `b7a25261e029d68978bbf290df0a62fc819b3c51`; two Go 1.27.4 Linux/ARM64 builds byte-identical (containerd SHA-256 `a6555b633058b80d59b55ceea9fae4512130a08148f73db3f9a4637d9b125b66`, ctr `686fe6c4d6c235a048557c429fb15afeb176f0737ed0f32017d7b9dea0ebd6fe`); patch SHA-256 `cf44cc3ee127e9793d952f565854346779c7592df288b3f2062d3683c34360b6`. Linux/ARM64 full package controls passed in a privileged container; Darwin package race tests passed. Runtime `make check test lint vuln`, cross-builds, `make runtime-verify`, manifest fuzz and SBOM generation passed with Go 1.27.4. See PR #40 for raw-log hashes. Behavior found in source: startup tombstones are recovered only after container/sandbox/shim stores establish absence; ambiguous ownership preserves visible and hidden work paths; failed task deletion retains retry state; Linux descriptor-relative preflight rejects symlink ancestors, namespace-parent mounts and tested directory swaps. Non-Linux deletion fails closed. Limits: these are source-derived and controlled Linux-container/Darwin test results, not native Linux/rootless evidence. Same-UID mutation of trusted ancestors and the final name-to-unlink interval are not closed; artifact provenance enforcement, installer integration, Docker same-version probes and independent M7 review remain open. Hosted CI for the updated draft head was pending when recorded. No behavioral parity claim.

**Docs build verification — 2026-11-14.** `./docs/site/dev.sh check` rendered English and Russian successfully after the evidence updates (log SHA-256 `b4fbf4029085878c27d63866456dd3d44a5fc7796cfadc284c05f3380d793d2a`). MkDocs printed an upstream 2.0 advisory; the strict docs check exited successfully.

**Runtime bundle inventory scope — 2026-11-14.** PR #41 head `b0a21836375c4fb973cdff4173d5ec34eebfc021` adds an experimental per-file inventory verifier and synthetic contract CI. The inventory walk uses the already-open `os.Root`; the `required-roles` label means a minimum declared role subset, not a complete package. Platform comparison checks only the manifest-declared label and does not inspect executable headers/ABI. Method/evidence: Go 1.27.4 full race/static/vulnerability checks and synthetic positive/negative contract script pass; raw combined log SHA-256 `99eb23bd8f8b20e043d72044518d9fab1b3e35aa3215faefc553d1c96df5138d`; independent read-only audit passed for those scope corrections. Limit: staging tree must be private and quiescent; same-UID concurrent mutation is outside this tool's guarantee. No complete Darwin/Linux payload recipe, attested publishing, installer verification, daemon integration, or live payload acceptance exists. Hosted CI was pending at record time. This is not provenance evidence or runtime parity.

**Draft CI and local daemon socket lifecycle — 2026-11-14.** Runtime bundle inventory PR #41 passed all hosted checks, including synthetic contract fixtures. Daemon PR #94 head `162d25cd09321ff6ae6768924c02b75545856be7` is stacked on draft PR #93; hosted CI run `43607499675` was pending. Method: Go 1.27.4 `make check test lint vuln`, Linux-host-independent Unix socket crash harness, SIGKILL/restart and alias dial tests, parent symlink/ownership/permission negative controls; raw full-check log SHA-256 `5ffc15aff3ad017aeeaecc4750364937573e9f80c470b1ca27fc3a9d5b9676bf`. Independent read-only review confirms cross-UID path retarget controls after requiring real root/current-user-owned ancestors and only permitting root-owned sticky writable ancestors. Same-UID alias path mutation remains outside the documented trust boundary; stale generation files remain on disk. No new managed guest acceptance was run for this patch. This is endpoint lifecycle evidence, not guest isolation or Docker parity. PR #40/41/94 remain drafts pending owner/M7 review and required release gates.

**Hosted CI reconciliation — 2026-11-14.** Runtime cleanup PR #40 passed all 12 checks in run `43601202750`; bundle inventory PR #41 passed runtime CI plus its synthetic contract workflow (`43606986946`, `43606986979`). Daemon socket PR #94 passed required checks in run `43607499675`; conditional attestation was skipped. Gitleaks found no leaks in the daemon commit (redacted log SHA-256 `3935d344eaa4fd8ec17fb8e96044b14abe5ae5c7f19a5d78472366bfe5dadf0b`). CI does not resolve the documented same-UID race scope or remaining artifact/runtime/M7 gates. All PRs are drafts, unmerged and unreleased.

**Same-UID cleanup boundary — 2026-11-14.** Independent source review of containerd PR #40 concludes: ancestor replacement can be addressed only by pinning trusted state/work root FDs and converting creation/load/cleanup/recovery to descriptor-relative operations. Linux does not provide a name-conditional unlink syscall, leaving an identity-check-to-`unlinkat` interval if a same-UID process can mutate the parent. Locks, repeated checks, and sibling rename do not remove that race. This is a source-derived kernel/API constraint, not a runtime-tested exploit. PR #40 therefore makes no complete same-UID TOCTOU claim; M7/owner disposition and a stronger service-UID ownership boundary are required if that peer is adversarial.

**Bundle verifier secret scan — 2026-11-14.** Gitleaks scanned the single PR #41 implementation commit with redaction and found no leaks; log SHA-256 `1ecc02753c4af3a26c4f20ca3ab447f18e1eb60569fe50686eb745d3315175ca`. This result does not authenticate or attest runtime payloads.

**Pinned-root conversion scope — 2026-11-14.** Read-only implementation audit stopped before edits: safe root pinning must migrate `NewBundle`/`LoadBundle`/`Bundle.Delete`, task manager and sandbox controller creation, both plugin initialization sequences, shim enumeration/recovery, `cleanupWorkDirs`, and `bundle_recovery.go` checks together. Current setup performs path-based directory creation/permission changes before shim loading; pinning afterward is too late. Proposed design requires a manager-lifetime root handle with descriptor-relative initialization and all later path operations, explicit FD lifetime, and fail-closed non-Linux behavior. No bounded removal-only patch was proposed because it would leave path-based creation/recovery exposed. This is a feasibility conclusion from code-path inspection, not test evidence. Final `unlinkat` name race under a malicious same-UID writer remains a separate ownership-boundary issue.

**Bundle verifier parser and Windows root identity follow-up — 2026-11-14.** Review of draft runtime PR #41 found that Go 1.27 Windows `os.Lstat` retains a pathname for lazy file-ID lookup; calling `os.SameFile` after the name was replaced can therefore resolve both identities to the replacement. The candidate now captures the directory file ID through a Windows handle opened with backup-semantics and open-reparse-point flags, rejects reparse roots, then compares that identity against `os.Root.Stat(".")`. Hosted Windows Test passed on head `d2c43a31b9575c4ddfa9467b770ef6039cb79e6b`; local Windows/amd64 package test compilation passed. The same review found `encoding/json` accepts case-folded aliases such as `platform`/`Platform` for struct fields, while the previous duplicate-key scan compared exact bytes; duplicate checks now use the standard library's field-name folding and reject aliases at every nesting level. Inventory path uniqueness and descendant checks previously scanned existing entries repeatedly; indexed path and ancestor maps make those checks proportional to total path components rather than the square of entry count. Go 1.27.4 race/static/vulnerability checks, contract controls, Windows test compile and hosted Windows Test passed. This hardens parsing and identity consistency only; it does not authenticate the manifest or defend against a same-UID concurrent writer. The PR remains draft pending fresh independent and owner/M7 review.

**Clone client-visible contract, 2026-11-14 (Rheic implementation, not a `sbx` observation).** The managed clone endpoint is `git://127.0.0.1:<port>/<repository>/.git`. The daemon exports exactly the guest clone's Git directory (`<guest_workdir>/.git`) under `git daemon --base-path=<parent> --strict-paths --export-all --enable=upload-pack --disable=receive-pack`, because a Git working tree is not a Git directory and `--strict-paths` otherwise denies every upload-pack request (reproduced: `access denied or repository not exported`). Sibling directories stay unexportable, receive-pack stays disabled and the forward is owned by the gateway. The read-only host source keeps host ownership, so Git reports `dubious ownership` inside the guest; trust is granted only for the single clone command through a throwaway global config (`safe.directory = *` in `/tmp/.rheic-clone-gitconfig`, removed immediately), because Git ignores command-line and `GIT_CONFIG_*` values for protected configuration. Default destination is `<image cwd>/<repository>`, with `/workspace` substituted when the image cwd is `/`; an existing non-empty destination is rejected before any Git side effect. A persisted `GitEndpoint` is reported only while the sandbox is `Running`, and `Reconcile` clears it after a daemon restart. Docker baseline behaviour for the default destination, dirty/untracked handling and the stop/delete remote semantics is still unverified because the local `sbx v0.50.1` requires Docker sign-in.

## 2026-11-17 — version-matched Docker sbx CLI surface comparison

Method: macOS ARM64 static CLI probe (`--help`) without sandbox creation, Docker `sbx v0.50.1` binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`; Rheic `rsbx v0.0.54` release binary SHA-256 `c3aad0a1fbfd3dc497cdaf1bfe55a659a629f9f34139be4a3bd5cb0421124841`. Top-level and 27 matching command help outputs are stored as 56 raw files in `/private/tmp/rheic-sbx-parity-20261117/`; hash of `HELP-SHA256SUMS` is `63199098a3a173c79431d1e75bc5833fa90ad6e0f9306c23b25470b9abe749c2`. Observed Docker surface includes cloud dispatch and `move`/`ttl`/`volume`, local/Git/ZIP/OCI kit references and mixins, template save/load/rm, MCP auth/inspect/load/unload, policy approval, and custom secret flows. Corresponding Rheic help exposes explicit unsupported or smaller local-only surfaces. This is a comparison of documented binary interfaces, not runtime equivalence: no identical scenario, prompt, exit code, guest state, credential effect or cleanup was probed. Product decision: public docs report these as open gaps and avoid a blanket parity claim. No Docker implementation or proprietary code was copied.

## 2026-11-17 — Docker Codex signed-out live probe

Docker `sbx v0.50.1` on macOS ARM64, with a fresh synthetic HOME/XDG/Docker config and uniquely named empty workspace, returned exit 1 before creating a sandbox for both `run --detach codex` and `create codex`: `not signed in to Docker; try sbx login`. No existing Docker sandbox was modified. Rheic `rsbx v0.0.54` against an isolated released daemon/runtime bundle returned exit 1 on `run --detach codex` after an unsuccessful OpenAI OAuth attempt; `create codex` independently reached anonymous retrieval of the pinned Docker Codex template but received Docker Hub `401 Unauthorized`. No guest started. This proves only signed-out negative behavior and different error ordering. The SHA-256 identities, raw sanitized evidence and cleanup checks are recorded in PLAN.md. Full Codex parity, especially provider authentication, guest-visible state and completed agent tasks, remains unknown. No real user credential or proprietary implementation was used.

## 2026-11-17 — authenticated Codex same-input runtime control

On macOS ARM64, Docker `sbx v0.50.1` (SHA-256 in PLAN.md) and Rheic `rsbx v0.0.54` were exercised with the owner's approved account login, one empty owned workspace, separate uniquely named sandboxes, and the identical prompt `Reply with exactly RHEIC_CODEX_PARITY_OK. Do not run commands.` Docker launched `codex-cli 0.165.0` and returned the exact response with exit 0. Rheic, using a locally built daemon from `v0.0.62` plus an unmerged Keychain size fix and runtime native bundle `v0.0.36`, launched the same Codex version but reported `Not logged in` and HTTP 401 from the OpenAI Responses endpoint. An explicit OAuth proxy reference on exec still returned 401. This is observed runtime behavior, not an inference from CLI help or Docker internals. No Docker implementation or credential value was copied.

Rheic's first attempt returned DNS REFUSED because the isolated daemon had no DNS upstream under active egress policy; setting `-dns-upstream 1.1.1.1:53` restored resolution and exposed the independent authentication failure. The released daemon also required a separately built guest proxy helper for this route. The OpenAI browser callback and code exchange passed, while `go-keyring v0.2.8` initially rejected the large record because of its 4096-byte assembled command limit. Local Keychain chunking solved storage only. These are separate boundaries; neither successful browser login nor a running guest demonstrates an authenticated Codex task. Both exact owned sandboxes were deleted, and an unrelated stopped Docker sandbox remained untouched. Full Codex parity is blocked pending guest auth format/lifecycle and same-input positive controls.

## 2026-11-18 — Codex OAuth endpoint correction and live positive control

Rheic daemon `cd97ec3` and CLI `e7597db` now route the host-managed OpenAI OAuth credential to `https://chatgpt.com/backend-api/codex/` instead of the generic `api.openai.com/v1` API-key endpoint. The daemon rejects a request whose normalized path is outside `/backend-api/codex/` before resolving the credential, applies the existing domain plus resolved-IP policy at dial time, and permits HTTP 101 WebSocket upgrades only when the route is `openai-oauth`. Linux ARM64/AMD64 guest helpers are release assets.

Method: macOS ARM64, real nerdbox VM from the project runtime bundle, pinned `ghcr.io/klorq/sandbox-codex:0.1` (image ID `sha256:9e691b40406f264fd63f9e0d48c50fcaa0dff34acdc51dceeaaa63929ea8d652`), Codex `0.165.0`, isolated daemon state/socket and a uniquely named owned sandbox. The prompt was `Reply exactly RHEIC_CODEX_PARITY_OK`. The host OAuth credential was already present from the owner-approved login; no credential value was logged. Codex returned `RHEIC_CODEX_PARITY_OK`, exit 0, through the guest helper and host broker. This is a positive runtime control for the corrected endpoint and credential injection, not a WebSocket-only proof: the live client may have used HTTP fallback, while the synthetic Linux test separately proves a successful bidirectional upgrade. Long-lived stream revocation, installed helper discovery, and independent review remain open.

The same-version lifecycle harness against `sbx v0.50.1` and the candidate `rsbx` reported zero differences across create, workspace read, exit 17, env override, `/tmp` workdir, missing-command 127 diagnostic, `cp -L` roundtrip, stop, auto-start on exec and cleanup. Raw evidence and hashes are in PLAN.md. This is lifecycle behavior only, not network-policy or security-boundary parity.

## 2026-11-18 — upgraded-stream revocation and helper discovery

Rheic daemon `b55518cb` now tracks every hijacked service-proxy connection (WebSocket upgrade and CONNECT tunnel) per route. A policy revision, credential-route revocation, sandbox stop, or proxy teardown closes the affected sandbox's active streams; a generation counter rejects a hijack that races a revision. Normal HTTP handling is unchanged, and only the exact sandbox's streams are selected. This is a source-and-test result, not a live VM test: the synthetic Codex `0.165.0` harness distinguishes transports (`transport=websocket upgraded_streams=2 http_responses=0` versus `transport=http upgraded_streams=0 http_responses=1`), while the live VM prompt remains transport-unclassified. No independent security review was performed.

Rheic daemon `5356b626` resolves the guest helper from `<exe-dir>/rheic-proxy-helper-linux-<goarch>` or `<exe-dir>/bin/...` when `--proxy-helper` is empty. `PATH` is never consulted, explicit paths win, and every candidate goes through the existing static-ELF validator. The state directory is deliberately not searched because it is mutable user data. Release downloads still need `chmod +x`; release assets do not preserve the executable bit.
