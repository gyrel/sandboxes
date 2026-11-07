# ADR-0006: configurable authenticated registries

Статус: **proposed** (design gate; Docker Hub is the only wired registry).
Дата: 2026-11-07. Владелец: registry broker. Связано: P-04/M3.1, stage 3.

## Контекст

Текущий guest-facing broker — Docker-Hub-only: `sandboxRegistryTransportFactory`
принимает ровно `registry-1.docker.io`, `auth.docker.io/token` и
`production.cloudfront.docker.com`, а guest dockerd ходит в broker через
`--registry-mirror=http://127.0.0.1:43134`. Для произвольного приватного
registry Docker не поддерживает mirror, поэтому dockerd пойдёт напрямую
(или через `HTTPS_PROXY` с CONNECT), а `PullProxy` CONNECT не поддерживает.
Live authenticated acceptance с controlled registry поэтому невозможен без
новой функциональности, а не только теста.

## Решение

1. **Режим A — Docker Hub mirror** (существующий): plain HTTP mirror для
   `registry-1.docker.io`, без изменений.
2. **Режим B — CONNECT MITM proxy** для явно сконфигурированных registry:
   - оператор задаёт в защищённом `settings.toml` список
     `registry.private` = `{host, realms[], redirects[]}` (точные host/path,
     без wildcard);
   - guest dockerd получает `HTTPS_PROXY=http://127.0.0.1:<port>`; proxy
     принимает только CONNECT к authority из allowlist, завершает TLS
     клиента per-sandbox CA и повторно устанавливает TLS к upstream с
     проверкой hostname/цепочки;
   - внутри туннеля разрешены только registry-операции `/v2/*`
     (manifest/blob/token), method/URL валидируются как в forward proxy;
   - токен-реалмы и blob-redirect — только из allowlist; Authorization не
     пересылается на другой origin; cross-origin redirect без allowlist
     запрещён;
   - credential выбирается по host+scope из host vault; guest
     `Authorization` вырезается.
3. **Push** — тот же CONNECT-путь, методы PUT/POST/PATCH/DELETE только для
   `/v2/`; streaming с bounded buffers, backpressure, deadlines; resumable
   upload по официальному протоколу.
4. **Identity**: proxy слушает только per-sandbox listener, выданный
   lifecycle; токен канала (как у service proxy) обязателен; guest не может
   выбрать registry, realm, service или scope.
5. **Fail closed**: нет allowlist/credential/CA/политики — CONNECT
   отклоняется; неизвестный host/realm/redirect — deny.

## Модель угроз

- Guest не должен использовать proxy как открытый CONNECT-релей: authority
  allowlist, TLS termination только для разрешённых host, запрет
  произвольных портов/схем.
- Подмена DNS: upstream dial по проверенному resolved IP, TLS hostname
  проверяется; mixed private/public answer → deny.
- Утечка креда: guest Authorization удаляется; токены не логируются; CA
  ключ только на host.
- Path traversal/encoded `/v2/../` — канонизация до проверки.
- Push не должен позволять перезапись чужих repository scope: scope
  выводится из URL и сверяется с credential scope.

## Поэтапная реализация

1. **Settings schema** `registry.private` + daemon config + validation
   (exact host/path, HTTPS only, no wildcard, no userinfo/query).
2. **CONNECT MITM** в PullProxy: per-sandbox CA, TLS termination, dispatch
   по authority, policy check, audit.
3. **Registry operations over CONNECT**: pull manifest/blob, token exchange,
   redirect allowlist; push streaming.
4. **CLI** `rsbx secret set --registry HOST` уже есть; добавить
   `rsbx login --registry` UX и документацию allowlist.
5. **Live acceptance**: controlled TLS registry с Bearer challenge на
   owned VM: private pull/push, wrong host/realm/scope, redirect deny,
   cross-VM deny, revoke, large/interrupted transfer, no credential leak.

## Критерии приёмки

- Guest `docker pull registry.example/private` проходит через host-vault
  broker, guest не видит credential.
- Неверный host/realm/scope, redirect на неразрешённый origin, отсутствие
  allowlist — deny.
- Вторая VM без grant — deny; revoke закрывает будущие обмены.
- Push (manifest+blob) проходит; ошибки/обрывы не оставляют данных.
- Audit: host, method, path (без query), decision, rule ID; без токенов.

## Что это меняет

Снимает формулировку «authenticated registry broker отсутствует»: до
реализации — Docker Hub only и явный fail-closed для остальных; после —
конфигурируемые приватные registry с host-vault.
