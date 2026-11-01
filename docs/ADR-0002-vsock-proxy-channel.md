# ADR-0002: per-VM vsock channel for the service proxy broker

Статус: **accepted (transport); фазы 1–3 выпущены; daemon integration
`feature/P-04-enable-secret-proxy` и runtime mount/init support
`feature/P-04-mount-proxy-helper` в работе, локальный CI-equivalent run прошёл.
OAuth providers/refresh и independent review остаются незакрытыми.**
Дата: 2026-11-02. Владелец: D4 / stage 2. Связано: P-04/P-38, ADR-0001.

## Контекст

`${proxy:service}` должен подставлять placeholder в guest и заменять его
реальным секретом только на host в момент запроса. Интеграция daemon/runtime реализована в рабочих ветках, прошла локальный CI-equivalent verification run, но ещё не прошла live VM acceptance и независимый security review. В выпущенном daemon v0.0.29 транспорт не включён, поэтому существующее поведение остаётся fail-closed. Host loopback listener не доказывает identity sandbox, поэтому не подходит.

Проверенное состояние nerdbox (pinned shim, macOS ARM64):

- shim запускает libkrun с `-vsock-cid=3`, `-vsock-rpc-port=1025`,
  `-vsock-stream-port=1026`;
- используются `krun_add_vsock_port` / `krun_add_vsock_port2` и
  «hybrid vsock»: host подключается к сокету, libkrun бриджит его в
  guest vsock port; shim применяет `github.com/mdlayher/vsock`;
- guest получает virtio-vsock (device id 0x13, PF_VSOCK); **host CID = 2**,
  CID 3 — собственный CID гостя (connect → ENODEV). Порты 1025/1026
  зарезервированы nerdbox.
- `/dev/vsock` — misc-устройство с динамическим minor (`/proc/misc`),
  в контейнере его нет; guest helper обязан создать ноду (major 10).

Значит, отдельный порт брокера можно добавить, не изобретая транспорт.

## Решение

1. **Отдельный vsock порт на sandbox** (например, 1027, выделяется
   daemon'ом из диапазона 1027–1126). Порт регистрируется patched shim
   из аннотации `io.klorq.proxy=port=1027,socket=/run/klorq/<id>.proxy.sock`.
   Патч shim — в `sandboxes-runtime/build/patches`, pinned upstream,
   отдельный manifest hash.
2. **Guest helper** `klorq-proxy-helper` — статический Linux ARM64 Go binary,
   монтируется read-only в sandbox (`/tmp/klorq-proxy-helper`) и запускается
   init-wrapper'ом до агента. Он слушает `127.0.0.1:3128`, принимает HTTP API
   requests (CONNECT запрещён) и туннелирует их в vsock `2:<port>`.
3. **Host broker** в daemon: один unix-сокет на sandbox (путь передаёт
   shim), принимает соединения от libkrun, выдаёт token только через
   per-VM bootstrap route и затем проверяет token, привязывает
   соединение к sandbox ID, делает `RoundTrip` с реальными credentials
   из keychain, применяет network policy повторно, стримит ответ с
   лимитами и deadline.
4. **Identity**: токен создаётся при Create/Start, хранится только в памяти
   daemon и helper, передаётся по выделенному per-VM vsock channel при каждом
   запросе и ротируется при restart. В файлы, argv, env и SQLite не попадает.
5. **Env contract**: `${proxy:service}` разворачивается в placeholder в credential env и service-specific base URL; helper передаёт запрос через host broker;
   реальный секрет не попадает в env/argv/rootfs/snapshot.

## Инварианты и fail-closed

- Нет broker'а, токена, порта или policy allow → helper возвращает 502,
  direct fallback запрещён.
- Broker принимает только объявленные service host/method/scope; всё
  остальное — 403, включая redirect на другой origin (Authorization не
  пересылается).
- Токен проверяется на каждое соединение; отозванный/просроченный токен
  закрывает поток.
- Audit: request id, sandbox, service, host, method, decision; без
  query/body/токенов.
- Broker не логирует и не сохраняет значения секретов; память секрета
  обнуляется после запроса там, где это возможно.

## Почему не альтернативы

- Host loopback + bearer: токен виден любому процессу guest и не
  доказывает sandbox identity; отклонено.
- TSI/gvisor user-mode networking: запрещён как production default.
- Прокидывать Docker socket/сеть: запрещено.

## Поэтапная реализация

1. **Shim patch + порт** — runtime v0.0.18; pinned patch и live echo evidence описаны выше.
2. **Broker core** — текущая ветка daemon `feature/P-04-enable-secret-proxy`: per-sandbox Unix socket, token bootstrap по каналу, host secret injection, DNS/IP checks, policy callback и revoke/refresh. Изменения не выпущены; локальные tests/lint/vuln прошли в `GOWORK=off`.
3. **Guest helper + запуск** — runtime branch `feature/P-04-mount-proxy-helper` монтирует статический ARM64 helper и запускает через `/bin/sh`; helper слушает loopback, использует vsock и запрещает CONNECT. Init wrapper отсутствует, поэтому нужен shell в образе. Изменения не выпущены; локальные tests/lint/vuln прошли в `GOWORK=off`.
4. **Env/CLI** — CLI branch `feature/P-04-enable-secret-proxy-cli` передаёт `${proxy:service}` как create metadata и placeholder/base URL в exec env. Поддерживается один из шести сервисов на sandbox и одна закреплённая credential env переменная. Approval-based `--ref`/`--command` не реализованы.
5. **OAuth/refresh/revoke** — базовые host secret set/remove и обновление/отзыв активного broker добавлены; OAuth refresh, single-flight rotation и restart recovery не реализованы.
6. **Hardening/release** — PRs открыты: [runtime #20](https://github.com/KLORQ/sandboxes-runtime/pull/20), [daemon #29](https://github.com/KLORQ/sandboxes-daemon/pull/29), [CLI #34](https://github.com/KLORQ/sandboxes-cli/pull/34). CI passed on code revisions; после добавления SBOM artifact steps CI reruns. Не завершены review/merge, live VM и cross-VM acceptance, fault tests, независимый security review и M7 gates. Release tag не готов.

## Критерии приёмки

- Две owned VM: A получает authenticated ответ, B — 403/deny.
- Значение секрета отсутствует в guest env/rootfs/snapshot/log/SQLite.
- Kill daemon/broker/helper во время запроса → клиент получает ошибку,
  direct fallback нет, процессы и сокеты убраны.
- Broker restart не дублирует запрос и не оставляет потоков.
- Cross-sandbox token reuse, wrong host, redirect, revoked token — deny.

## Риски

- Патч shim и vsock порт затрагивают pinned runtime; нужен отдельный
  security review и manifest hash.
- Helper в guest видит токен: компромисс неизбежен для guest-initiated
  модели; идентичность остаётся per-VM, не per-process.
- Произвольные образы без `/bin/sh` требуют отдельного wrapper-контракта.

## Реализация broker socket (follow-up 2026-11-02)

`listenPrivateUnix` не удаляет существующий объект по заданному пути. Он
принимает только абсолютный короткий путь внутри реального каталога с mode
`0700` и owner UID daemon-процесса; существующий файл/socket/symlink вызывает
ошибку и остаётся нетронутым. Это не заменяет descriptor-relative создание
каталога: вызывающий код обязан выделять уникальный sandbox-каталог и владеть
его lifecycle. Регрессионные тесты прошли в итоговом race run; независимый security review остаётся обязательным.


Локальные CycloneDX SBOM artifacts (module deps + test deps, license evidence) и SHA-256 manifest: `/private/tmp/ksbx-P04-evidence-20261102-0146/manifest.json`. CI публикует такие artifacts после завершения текущих PR runs.
