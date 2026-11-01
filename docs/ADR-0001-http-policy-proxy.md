# ADR-0001: HTTP policy proxy (MITM) for method/path/query rules

Статус: **design approved для проектирования, implementation gated**.
Дата: 2026-11-02. Владелец: network policy. Связано: P-02/P-03/P-21, этап 1.

## Контекст

Сейчас domain-правило разрешает TLS-поток только если SNI совпадает с DNS-привязкой.
HTTP Host/method/path/query не проверяются: plaintext HTTP на domain-правиле
отклоняется (`tls-hello-invalid`), а HTTPS внутри туннеля непрозрачен.
Docker `sbx` в help описывает `policy check network` с URL, но поведение
method/path enforcement не подтверждено side-by-side. Требование этапа 1 —
allow/deny методов и путей — без MITM невозможно.

Решение владельца: спроектировать HTTP-прокси с MITM как отдельный
security-проект, не имитировать parity флагом.

## Решение

Ввести **явно включаемый** per-sandbox HTTP/HTTPS policy proxy:

1. Прокси слушает loopback внутри guest (или vsock, см. ADR-0002) и
   перехватывает HTTP/1.1 и HTTPS (TLS termination) только для доменов,
   у которых есть HTTP-правила.
2. Для HTTPS прокси предъявляет клиенту leaf-сертификат, подписанный
   **per-daemon CA**, и проверяет upstream TLS с системным trust store,
   hostname verification и без отключения проверок.
3. Decision принимается на нормализованных `host`, `method`, `path`,
   `query` по compiled snapshot; deny приоритетен; на любой ошибке —
   deny (fail closed).
4. Прокси не переиспользует guest credentials, не логирует query/body/
   заголовки, не кэширует ответы и не следует redirect автоматически
   (redirect возвращается клиенту как есть).
5. По умолчанию MITM **выключен**: без явного `http_policy.enabled=true`
   и подтверждённого trust-injection домены с HTTP-правилами получают
   `unsupported` (fail closed), а не обычный туннель.

## Модель угроз и инварианты

- CA private key никогда не попадает в guest, snapshot, SQLite, log или
  argv; хранится в host keychain/файле с 0600 и owner-check.
- Leaf-сертификаты короткоживущие (≤24h), SAN = запрошенный host, key
  генерируется на лету; cross-sandbox повторное использование исключено.
- Guest может отказаться от CA (cert pinning) — это его право; прокси
  обязан вернуть ошибку, а не подменять проверку.
- HTTP/2 и HTTP/3: HTTP/2 разрешён после ALPN-согласования с клиентом
  (h2 termination), HTTP/3/QUIC не перехватывается и должен быть
  заблокирован policy (UDP/443 deny) при включённом MITM.
- Upgrade/WebSocket: только явно разрешённые правила, иначе 403.
- Path нормализация: percent-decoding один раз, запрет `..`, `//`,
  backslash, NUL; query matching — точное сравнение декодированных
  значений, без логирования.
- Заголовки hop-by-hop удаляются; `Authorization` из guest удаляется для
  доменов с сервисными credentials (этап 2 broker), иначе пробрасывается
  как есть.
- Audit: request id, sandbox, host, method, нормализованный path (без
  query), decision, rule id; без тел и токенов.

## Trust injection

Инъекция CA в произвольный образ — главный риск. Поддерживаемые каналы:

- системный store (`/usr/local/share/ca-certificates` + `update-ca-certificates`)
  для Debian/Ubuntu/Alpine;
- `SSL_CERT_FILE`/`SSL_CERT_DIR` для OpenSSL-клиентов;
- `NODE_EXTRA_CA_CERTS`, `REQUESTS_CA_BUNDLE`, `CURL_CA_BUNDLE`,
  `JAVA_HOME`/`keytool` — только через явный adapter на agent image;
- для образов без поддержки — `unsupported` с понятной ошибкой, без
  отключения проверки сертификата.

## Почему не альтернативы

- Прозрачный SNI-прокси без MITM: не даёт method/path/query.
- Доверять `Host`-заголовку в plaintext без прокси: клиент может
  отправить любой Host к разрешённому IP; это не policy enforcement.
- Отключение проверки сертификатов в guest: запрещено security-инвариантами.

## Поэтапная реализация (каждый шаг — отдельный PR + evidence)

1. **Policy model**: аддитивные поля `HTTPMatch{Host, Methods, PathPrefixes,
   Query}` в API/gateway/daemon/CLI, `CompileRules`/`MatchHTTP`, fuzz.
   Без enforcement; `policy check http` возвращает decision.
2. **Proxy core (plaintext HTTP)**: отдельный listener, request parsing,
   decision, streaming, limits; live fixture с allow/deny метода и пути.
3. **TLS termination**: per-daemon CA, leaf issuance, upstream verify,
   trust injection adapters; negative tests: wrong SNI, expired leaf,
   upstream hostname mismatch, pinned client.
4. **Guest wiring**: запуск прокси в sandbox (через ADR-0002 канал),
   env contract, opt-in settings, cleanup.
5. **Hardening**: H2, upgrade, slowloris, huge headers, CONNECT, audit,
   fault injection (kill proxy/daemon), независимый security review.

## Критерии приёмки

- Plaintext и HTTPS allow/deny по методу и path префиксу на controlled
  fixture; positive control для каждого deny.
- Wrong host/SNI, redirect на другой origin, query mismatch, `..` path —
  deny; ни один запрос не уходит upstream после deny.
- CA/key отсутствуют в guest rootfs/snapshot/log/SQLite/evidence.
- Proxy down/daemon restart → fail closed, без direct fallback.
- Side-by-side с `sbx` на общей fixture, где поведение sbx подтверждено.

## Открытые вопросы (до кода)

- Точная семантика method/path в `sbx` (case, trailing slash, query) —
  нужен controlled side-by-side.
- Допустимо ли MITM для доменов без явного согласия владельца sandbox?
  Предлагается: только opt-in settings + org policy.
- Нужен ли HTTP/2 termination в первом релизе или достаточно H1 с
  ALPN `http/1.1`.
