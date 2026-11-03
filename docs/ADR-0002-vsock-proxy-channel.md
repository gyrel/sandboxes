# ADR-0002: per-VM vsock channel for the service proxy broker

Статус: **accepted (transport); shim channel выпущен; broker, runtime
mount/init и CLI env integration реализованы на PR branches #20/#29/#34 и
имеют зелёный CI/SBOM. Review, live owned-VM acceptance и independent security
review остаются незакрытыми; released daemon продолжает fail-closed.**
Дата: 2026-11-02. Владелец: D4 / stage 2. Связано: P-04/P-38, ADR-0001.

## Контекст

`${proxy:service}` должен подставлять placeholder в guest и заменять его
реальным секретом только на host в момент запроса. Интеграция daemon/runtime
реализована в PR branches и прошла локальный CI-equivalent verification и
remote CI, но ещё не прошла live VM acceptance и независимый security review.
В выпущенном daemon v0.0.29 транспорт не включён, поэтому существующее
поведение остаётся fail-closed. Host loopback listener не доказывает identity
sandbox, поэтому не подходит.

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

1. **Отдельный vsock порт на sandbox**: текущая интеграция использует порт
   1027; порт 1027 и Unix socket из `/tmp/kp-<hash>/p.sock` передаются
   patched shim аннотацией `io.lickren.proxy`. Поскольку каждая VM имеет
   отдельное отображение, порт может повторяться между VM.
2. **Guest helper** `lickren-proxy-helper` — статический Linux ARM64 Go binary,
   монтируется read-only в `/tmp/lickren-proxy-helper`. Runtime запускает его
   shell supervisor через `/bin/sh`; helper слушает `127.0.0.1:3128`,
   принимает HTTP API requests (CONNECT запрещён) и туннелирует их в host
   CID 2, port 1027. Образы без `/bin/sh` не поддерживаются.
3. **Host broker** в daemon использует отдельный owner-only Unix socket на
   sandbox, принимает guest channel через shim, выдаёт per-VM token bootstrap
   route и проверяет token на каждом API request. Broker принудительно задаёт
   фиксированный upstream host, инжектирует credential из host keychain и
   повторно проверяет network policy. DNS разрешается host-side и
   ограничивается public unicast IP. Request body ограничен 64 MiB; headers,
   dial, TLS handshake и response header имеют лимиты/deadline; response body
   stream не имеет общего size cap.
4. **Identity**: token создаётся при Create/Start и восстановлении канала
   после daemon restart, остаётся в wipeable byte buffers daemon и
   запрашивается helper по выделенному per-VM vsock channel. Он не хранится в
   host-файлах, argv, env или SQLite. Активный токен стабилен между exec; при
   остановке/отзыве broker закрывается.
5. **Env contract**: `${proxy:service}` разворачивается в placeholder в
   provider credential env и service-specific loopback base URL; helper
   отправляет запрос через host broker. Реальный secret не попадает в
   env/argv/rootfs/snapshot. Поддержан один provider на sandbox.

## Инварианты и ограничения реализации

- Нет broker/token/порта или policy allow → helper возвращает 502/403; direct
  fallback запрещён.
- Upstream host жёстко задан provider contract; произвольный host guest не
  выбирает. HTTP method, path и query scope пока не ограничиваются; это
  открытый security/parity gap.
- Reverse proxy не следует за upstream redirect. Location может быть возвращён
  клиенту; последующий запрос через helper всё равно направляется на фиксированный
  provider host.
- Token проверяется на каждом API request; отозванный канал закрывается.
  Отдельный audit log с request ID/decision пока не реализован.
- Broker не пишет секрет в логи/SQLite; его byte-buffer обнуляется при
  refresh/revoke/stop и после обработки запроса там, где это возможно.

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
6. **Hardening/release** — PRs открыты: [runtime #20](https://github.com/QUOINER/sandboxes-runtime/pull/20), [daemon #29](https://github.com/QUOINER/sandboxes-daemon/pull/29), [CLI #34](https://github.com/QUOINER/sandboxes-cli/pull/34). Daemon CI run 41389237906 passed и опубликовал SBOM вместе со статическим Linux ARM64 helper и checksum (SHA-256 helper `02802b16b12bae2990b07fca621850d8b237c28ca1401b087061594a438853c5`). Это не signed release asset. Не завершены GitHub review/merge, live VM и cross-VM acceptance, fault tests, независимый security review и M7 gates. Release tag не готов.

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
