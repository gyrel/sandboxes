# PATHS — фактическая карта компонентов (S0.1 inventory probe)

Живой документ: подтверждённые architect-ом пути/исполнители/привилегии по текущим тегам (api .38, core .15, daemon .99, runtime .65, gateway .21, guest .8, sdk .35, cli .74, slogx .2.0). Обновлять при срезе, меняющем исполнение. Для брифов исполнителей — только эти пути; гипотезы плана Qwen помечены там как S0.1-подтверждаемые.

## Исполнение и привилегии (текущий macOS-путь, ориентир для портов)

| Что | Где исполняется | Привилегии | Windows/Linux-заметка |
|---|---|---|---|
| containerd (+ctr, erofs snapshotter/differ конфиг) | host, дочерний процесс daemon-keepera: `sandboxes-daemon/cmd/sandboxesd` → `internal/containerdsvc` (per-child random socket generation, stable symlink) | rootless-совместимо на macOS; Linux rootful пока | Linux: keeper уже доказан в Lima; Windows: containerd не используется (whpx-путь) |
| nerdbox shim | `runtime/bin/containerd-shim-nerdbox-v1`, запускается containerd; LIBKRUN_PATH asset search (патч `runtime-asset-search`), PATH не участвует | guest-граница через vsock | Linux-сборка существует (scripts/build-nerdbox-shim.sh + libkrun-linux); Windows — не применим (QEMU whpx runner) |
| libkrun/libkrunfw/kernel | guest-hypervisor вызовы из шима | macOS: Hypervisor.framework entitlements не требуются (framework default) | Linux: /dev/kvm (rootful-группа), KVM fd-pin merged; Windows: QEMU -accel whpx, WHP feature-on |
| EROFS слои (rootfs/diff) | differ/snapshotter внутри containerd-плагина (runtime `internal/ocilayer/capture.go`, `ctr/config.go`); монтирование слоёв — в шиме guest-side | host-mount не требуется (userspace differ) — важно для Windows S3.1 | Windows: host НИКОГДА не монтирует; применение слоёв userspace Go + guest-side `mkfs.erofs` (в госте erofs-utils; digest-verified) |
| ext4 docker-volume диск | **host `mkfs.ext4` из daemon**: `sandboxes-daemon/daemon.go`, `internal/service/service.go` (validated fd path, тест TestEnsureDockerVolumeFormatsThroughValidatedFileDescriptor) | Linux: e2fsprogs + loop device; macOS: Homebrew keg e2fsprogs (launcher probe) | Windows: нет ни mkfs, ни loop — либо гостевой формат, либо unsupported для dockerVolume (решение по S3.8) |
| egress policy/gvproxy | бинарь из патча `build/patches/gvproxy-egress-policy-v2.patch` (upstream gvisor-tap-vsock `0b0819c…`), стартует daemon/gateway-lib `sandboxes-gateway/gateway.go`; services API на virtio-serial/TCP loopback | none special | Windows: QEMU `-netdev socket` к gvproxy (unauthenticated bearer — известный P2-риск), transport probe S3.9; Linux: тот же патч применим |
| audit JSONL | внутри gvproxy: `pkg/types/egress_policy.go` (очередь 256, best-effort — меняется на fail-closed по S1.6/Y3d) | — | контракт-смена фиксируется в PLAN §5.7 |
| journal ADR-0009 | `runtime/internal/journal` (write/recover, os.Root), consumer `daemon/internal/service` (`RecoverRuntimeJournal`, `journal_events.go` — события с v0.0.99) | маркеры `<name>.rheic-token 0600 в bundle-каталоге | Windows: os.Root reparse-семантика ограниченная → отдельный containment-слой S3.6 |
| peer-cred | секретный канал: `daemon/internal/secretproxy/peercred_linux.go` (+ darwin эквивалент) | SO_PEERCRED uid | основной gRPC сокет — unix path permissions; Windows named-pipe SDDL/peer-SID = S3.5 (не покрыто) |
| vault | keychainchunks + servicesecrets (macOS Security.framework) | — | Linux Secret Service (S2.6), Windows CredMan (S3.7) — не реализованы |
| observability primitives | `slogx/events` (33 конструктора, docs/events.md), `slogx/redact` (13 правил + BundleGuard), `core/ids` (ULID op/req) | — | едины для всех ОС |
| launcher/managed verify | `bin/rheicd-launch.sh` (bundle, src в runtime v0.0.65: `scripts/alpha/*` + build/{manifest,digests}); daemon `runtimeVerification` (v0.0.92+), `--allow-unmanaged-runtime` явный escape | — | Windows launcher.ps1 S3.10; linux launcher + systemd S2.8/L1c |
| CLI diagnose | `sandboxes-cli/internal/command/diagnose*.go` (host report + verify; bundle builder в работе Y2d) | — | платформы уже зондируются diagnose_platform_*.go |
| guest helper | `sandboxes-guest/{cmd,guest}`: executable поддерживает version и link-skills; `guest.Info` не является wire-протоколом | внутри VM | host–guest transport и handshake в этом модуле не найдены; место для op-id propagation S1.7 требует отдельного исследования shim/vsock |
| whpx runner | `runtime/whpx/{runner,command}_windows.go` (~25 funcs, скелет без E2E) | WHP on | центральный блок P0.3 |

## Чего нет в репо (закрыто L1b или остаёт открытым)
- alpha-assembler скрипты: были только в scratch → materialized в runtime v0.0.65 (`scripts/alpha/`).
- `RUNTIME-ARTIFACTS.json` генерация для published r4: инструментарий теперь in-repo; старые архивы не пере-верифицируются этим инструментом (forward-only).
- Linux launcher и unit подготовлены как шаблоны, но не проверены на native host; Windows launcher (S3.10) остаётся открытым. `scripts/evidence/collect.sh` и `collect.ps1` существуют, однако S0.3 не закрыт: требуемые manifest и межплатформенная проверка ещё не подтверждены.

## IMAGE-PIPELINE (текущий macOS, по шагам)
1. pull OCI layers (containerd, registry auth через host vault-референсы) — daemon, без elevated.
2. layers→EROFS differ/snapshotter (userspace capture, whiteout folding anchored) — containerd плагин.
3. guest boot: shim → libkrun (kernel+initrd+rootfs erofs) — Hypervisor.framework.
4. template save: guest-side diff capture (ocilayer) → OCI archive; export детерминированный tar (workspace исключён, whiteouts проверены roundtrip v11).
5. docker-volume: host mkfs.ext4 по validated fd → virtio-blk.
Windows-эквивалентность: шаги 1-2 исполнимы userspace; 3 требует QEMU/whpx (S3.2-3.3); 4 уже guest-side; 5 требует решения по формату (guest-side mkfs или unsupported).
