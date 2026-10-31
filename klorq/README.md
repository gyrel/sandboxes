# Klorq Sandboxes (MVP)

Klorq — локальные microVM-песочницы для coding-агентов. Это **работающий MVP**, а не полный функциональный аналог Docker Sandboxes: он реализует ядро локального сценария на открытых компонентах (containerd + nerdbox/libkrun + gvisor-tap-vsock) и не использует бинарники, код или внутренние протоколы Docker Sandboxes.

Проверено 2026-10-29 на macOS 27.0 ARM64: создание VM, `exec`, workspace bind mount, `cp` в обе стороны, stop/start, удаление, IPv4 egress policy с audit, публикация TCP-порта.

## Что уже работает

- `create` / `run` / `ls` / `start` / `stop` / `rm`
- Одна microVM на sandbox: отдельный containerd task с runtime `io.containerd.nerdbox.v1`
- Mountless sandbox и direct RW workspace; дополнительные `:ro` mounts
- `exec` с exit code, cwd, env, TTY и user
- `cp` host↔sandbox через приватный exchange-каталог
- Host-enforced IPv4 egress policy: default deny, allow/deny по CIDR/protocol/port, revision, JSONL audit
- TCP publish `HOST_PORT:GUEST_PORT` на `127.0.0.1`
- Изолированный containerd namespace `klorq`, собственный root/state и gateway-сокет на sandbox
- `doctor` для проверки runtime/gateway/image

## Требования

- macOS ARM64 с установленными `containerd` и `ctr` (проверено), либо Linux с KVM (не проверялось)
- `libkrun` ≥ 1.18
- `nerdbox` runtime bundle: `containerd-shim-nerdbox-v1`, `nerdbox-kernel-arm64`, `nerdbox-rootfs*.erofs`
- `e2fsprogs` (`mkfs.ext4`) и `erofs-utils`
- Klorq policy gateway: `gvproxy` с `-require-egress-policy` (patch из исследования)
- Go 1.27 для сборки

Пример окружения:

```sh
export KLORQ_HOME=$HOME/.klorq
export KLORQ_RUN_DIR=/private/tmp/klorq-run
export KLORQ_NERDBOX_DIR=/path/to/nerdbox/_output
export KLORQ_LIBKRUN_PATH=/opt/homebrew/opt/libkrun/lib
export KLORQ_GVPROXY=$HOME/.klorq/bin/gvproxy-policy-v2
```

`KLORQ_NERDBOX_DIR` должен содержать shim, kernel и EROFS rootfs; `KLORQ_LIBKRUN_PATH` — каталог с `libkrun-*.dylib`.

### Сборка gateway

Gateway — не Docker-бинарник, а модифицированный открытый `containers/gvisor-tap-vsock` из исследования:

```sh
git clone https://github.com/containers/gvisor-tap-vsock
cd gvisor-tap-vsock
git checkout 1cd3f0426b07b3a683d47c671edff8ca261225db
# Apply the Klorq policy patch described in ../PLAN.md and ../docs/REVERSE-ENGINEERING.md.
go build -o "$HOME/.klorq/bin/gvproxy-policy-v2" ./cmd/gvproxy
```

## Сборка Klorq

```sh
cd klorq
make build          # bin/klorq
make check
./bin/klorq doctor
```

## Быстрый старт

```sh
# mountless, без сети
./bin/klorq create --name scratch --agent shell

# команда внутри VM
./bin/klorq exec scratch uname -a
./bin/klorq exec -e FOO=bar scratch /bin/sh -c 'echo $FOO; exit 37'

# workspace: текущий каталог, RW
./bin/klorq run --name project .

# дополнительные RO mounts
./bin/klorq create --name project --agent shell ~/src/app ~/docs:ro

# копирование
./bin/klorq cp ./local.txt project:/tmp/
./bin/klorq cp project:/tmp/result.txt ./result.txt

# разрешить TCP к конкретному IP:port (default deny)
./bin/klorq create --name net --agent shell --allow 10.0.0.0/8:443
./bin/klorq policy ls net
./bin/klorq policy deny net 10.1.2.3/32:443
./bin/klorq policy clear net

# порт
./bin/klorq create --name web --agent shell --publish 8080:3000
# внутри web запустить сервер на :3000, затем:
curl http://127.0.0.1:8080/

./bin/klorq stop scratch
./bin/klorq start scratch
./bin/klorq rm -f scratch
```

Политика задаётся в формате `CIDR[:PORT]`, по умолчанию TCP; UDP — префикс `udp:`:

```sh
./bin/klorq policy allow net udp:1.2.3.4/32:53
```

## Архитектура

```text
klorq CLI
  ├─ state.json + flock
  ├─ dedicated containerd (namespace klorq)
  │    └─ nerdbox shim → libkrun microVM
  │         ├─ virtio-fs: workspace + private exchange
  │         └─ virtio-net: unixgram → gvproxy-policy-v2
  └─ one gvproxy per sandbox
       ├─ default-deny egress policy (post-NAT host dial)
       ├─ revisioned SIGHUP reload
       ├─ JSONL audit
       └─ TCP port forwards
```

- Каждый sandbox — отдельный containerd task; nerdbox поднимает отдельную VM с собственным kernel.
- Workspace монтируется в гостя по тому же абсолютному пути; host и guest видят одни файлы.
- `cp` использует `/tmp/klorq-exchange`, приватный RW bind mount, а не stdin `ctr`.
- Gateway обязателен: `-require-egress-policy` не даёт запуститься без policy. Пустая policy = deny all.
- Gateway проверяет destination **после NAT**; DNS-имя не является разрешением.
- `stop` завершает task и gateway; snapshot и файлы sandbox сохраняются. `start` поднимает новую VM на том же snapshot.
- `rm` удаляет container/snapshot, gateway, state и exchange; workspace на host не трогается.

## Безопасность

- Default deny для egress; ICMP в policy mode не регистрируется.
- Gateway не поддерживает permissive fallback: `-require-egress-policy` и проверка схемы.
- Policy revision и audit: `allow/deny`, destination, port, rule, sandbox ID.
- Активные TCP/UDP-потоки закрываются при reload, если новая revision их запрещает.
- Host Docker socket не монтируется. Guest Docker Engine экспериментально запускается после патча vminitd, но nested `docker run/build` пока заблокированы capabilities/unshare (см. ограничения).
- Прямой TSI-доступ к host loopback не используется: VM получает virtio-net через контролируемый gateway.

Это MVP, а не доказательство безопасности. Перед production нужен независимый adversarial review, IPv6, domain/TLS/HTTP L7, fail-closed audit и защита exchange-канала.

## Ограничения MVP

- **Docker Engine в госте — partial.** После патча nerdbox vminitd (cgroup2 bind mount) `dockerd --iptables=false --bridge=none --storage-driver=vfs` запускается и `docker info` работает. Nested `docker load/run/build/compose` пока блокируются `unshare: operation not permitted`, capabilities не поднимаются (`CapEff` default), registry DNS в policy mode недоступен. См. [`PLAN.md`](../PLAN.md) и [`docs/REVERSE-ENGINEERING.md`](../docs/REVERSE-ENGINEERING.md).
- **Нет clone mode.** `--clone` не реализован; direct mount и mountless есть.
- **Credential path частичный.** В Go CLI `ksbx login/logout` сохраняет registry credentials в host OS keychain, но пока не проверяет их и не включает pulls из microVM. OAuth/MCP/cloud/templates/snapshots/TUI и `ksbx mcp`/`ksbx env` не реализованы.
- **Политика только IPv4 и только CIDR/port.** Нет доменов, DNS rebinding/TTL, HTTP method/path, CONNECT, TLS inspection, DoH/QUIC.
- **Порты только TCP и только при создании.** Динамический `ports publish/unpublish` не реализован.
- **Один пользователь и один containerd.** Нет multi-tenant identity/RBAC.
- **macOS ARM64 — единственная проверенная платформа.** Linux/Windows не тестировались.
- **Gateway и nerdbox runtime — внешние зависимости.** Версии нужно фиксировать и собирать самостоятельно; SBOM/license audit не завершён.
- **`cp` не переносит symlink/hardlink и не является race-free.** Exchange-каталог приватный, но остаётся host bind mount.
- **Audit не fail-closed.** Ошибка записи audit не останавливает трафик.

## Проверка

```sh
make test
./test/e2e.sh
```

E2E требует те же env-переменные и запускает реальную VM. Скрипт создаёт временный sandbox, проверяет `exec`, workspace, `cp`, stop/start и удаляет только свои ресурсы.

## Лицензия и происхождение

Код Klorq — Apache-2.0. Используются открытые компоненты:

- containerd (Apache-2.0)
- nerdbox (Apache-2.0, commit из исследования)
- libkrun (Apache-2.0)
- gvisor-tap-vsock (Apache-2.0, commit из исследования)

Docker Sandboxes (upstream CLI `sbx`) не является зависимостью Klorq. В примерах Klorq используется только префикс `ksbx`; `sbx` обозначает оригинальную команду Docker. Бинарники, код и внутренние протоколы Docker Sandboxes не копировались и не поставляются.
