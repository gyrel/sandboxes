# ADR-0002: per-VM vsock channel for the service proxy broker

Статус: **accepted (transport); фазы 1–3 (транспорт) выпущены:
runtime v0.0.18 (vsock-порт + live echo) и v0.0.19 (Config.ProxyPort/
ProxySocket), daemon v0.0.29 (broker + guest helper). Не включено:
start-path (broker/токен/монтирование helper), env-контракт
`${proxy:service}`, OAuth/revoke (фазы 4–6).
Дата: 2026-11-02. Владелец: D4 / stage 2. Связано: P-04/P-38, ADR-0001.

## Контекст

`${proxy:service}` должен подставлять placeholder в guest и заменять его
реальным секретом только на host в момент запроса. Текущая реализация
fail-closed: host proxy есть, но guest→host транспорт отсутствует.
Host loopback listener не доказывает identity sandbox, поэтому не подходит.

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
2. **Guest helper** `klorq-proxy` — статический Go binary, монтируется
   read-only в sandbox (`/usr/local/lib/klorq/klorq-proxy`) и запускается
   init-wrapper'ом до агента. Он слушает `127.0.0.1:3128+offset` в guest,
   принимает HTTP CONNECT/GET, добавляет per-VM токен и туннелирует
   байты в vsock `3:<port>`.
3. **Host broker** в daemon: один unix-сокет на sandbox (путь передаёт
   shim), принимает соединения от libkrun, проверяет токен, привязывает
   соединение к sandbox ID, делает `RoundTrip` с реальными credentials
   из keychain, применяет network policy повторно, стримит ответ с
   лимитами и deadline.
4. **Identity**: токен создаётся при start, хранится только в памяти
   daemon и в guest tmpfs (0600), ротируется при restart, живёт не дольше
   sandbox. Guest name/IP сами по себе identity не являются.
5. **Env contract**: `${proxy:service}` разворачивается в
   `http://127.0.0.1:<local-port>` плюс placeholder-заголовок/переменную;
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

1. **Shim patch + порт** — сделано (runtime v0.0.18): аннотация
   `io.klorq.proxy=port=...,socket=...`, регистрация через
   `krun_add_vsock_port2` в connect-режиме, host unix socket; live echo
   `ping`/`pong` на owned VM, evidence
   `/private/tmp/ksbx-proxy-channel-evidence.462ff6f0`.
2. **Broker core** — сделано (daemon PR #26, unreleased): unix-сокет 0600,
   per-VM токен (constant-time), guest credentials вырезаются, host secret
   инжектируется, streaming через reverse proxy; тест «wrong token → 403,
   upstream не вызван».
3. **Guest helper + init wrapper**: helper готов (daemon PR #27, unreleased):
   loopback listener, vsock/unix транспорт, токен, отказ CONNECT, создание
   `/dev/vsock`; тест с реальным broker. Осталось: init-wrapper, monte в
   sandbox, запуск при start и cleanup process group.
4. **Env/CLI**: `${proxy:service}` → local proxy, `secret set/openai`
   flows, `--ref`/`--command` только с approval.
5. **OAuth/refresh/revoke**: single-flight refresh, atomic rotation,
   restart recovery, logout; fault tests (kill daemon/broker во время
   стрима).
6. **Hardening**: independent security review, cross-VM negative test,
   audit export, docs.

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
