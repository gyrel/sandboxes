# ADR-0005: QUIC classification and policy

Статус: **accepted, validated behind the capability gate** (2026-11-08). Pinned gvproxy patch содержит QUIC v1/v2 Initial parsing, SNI и domain UDP policy с отказом Retry/0-RTT/ECH; gateway/daemon принимают UDP domain-правила только при явной `QUICEnabled` capability (`--quic-experimental`, acceptance only). Live owned-VM матрица пройдена: настоящий guest HTTP/3 handshake с allow по SNI, wrong/absent SNI deny без контакта host, synthetic Retry/0-RTT deny, QUIC v2 allow, no-allow DNS refuse, IPv4/IPv6 UDP default deny, отказ создания правила без флага. По умолчанию capability выключена и действует port-level deny; literal UDP/443, полные Retry/0-RTT handshakes, live ECH и two-VM matrix не заявляются.
Дата: 2026-11-07. Владелец: network policy. Связано: P-02, DoH/DoT bypass.

## Контекст

Сейчас QUIC блокируется только потому, что UDP/443 по умолчанию deny.
Если политика разрешает UDP на 443 (или широкий UDP CIDR), QUIC проходит
без привязки к домену/SNI, то есть становится обходом domain-правил.
Определять QUIC по порту недостаточно: QUIC может быть на любом UDP-порту,
а DoH/DoT используют 443/853.

## Решение

1. **Классификатор QUIC** в gvproxy: для UDP-потока читается первый
   datagram; long-header Initial (version 1/2, DCID≥8) распознаётся,
   Initial-ключи выводятся из DCID (RFC 9001), header protection снимается,
   из CRYPTO-фрейма извлекается TLS ClientHello и SNI. Пакет реплеится
   без изменений.
2. **Policy**: domain-правило для UDP допускается; поток авторизуется по
   SNI, привязанному к DNS-ответу (как TCP TLS). CIDR-правило продолжает
   работать по адресу/порту. Deny приоритетен. Если SNI нет/не совпал —
   deny.
3. **Non-QUIC UDP** на domain-правиле отклоняется (fail closed), на
   CIDR-правиле — разрешается как раньше.
4. **QUIC 0-RTT / Retry / Version Negotiation**: Initial с Retry не
   содержит ClientHello — поток denied, пока клиент не начнёт новый
   Initial; 0-RTT без Initial — denied.
5. **DoH/DoT**: DoT (TCP/853) классифицируется как TLS/SNI; DoH
   (HTTPS/443) — TLS/SNI. Отдельного «DoH-detection» не требуется, если
   policy применяется к SNI и destination. HTTP/3 к произвольному
   origin без SNI — denied.

## Инварианты и ограничения

- Классификатор не ослабляет policy: ошибка парсинга → deny.
- Не логируются payload/SNI сверх уже разрешённого audit-поля; audit
  получает protocol=quic и rule ID.
- Initial keys — публичная производная DCID, не секрет; ключи не хранятся.
- Фрагментированные/coalesced пакеты: обрабатывается первый Initial;
  несколько Initial в одном datagram — только первый, остальное deny при
  несоответствии.
- ECH в QUIC ClientHello → deny (как TLS).
- Производительность: bounded buffer (≤16 KiB), deadline, без блокировки
  других потоков.

## Поэтапная реализация

1. **Parser package** `pkg/services/forwarder/quic` с fuzz/табличными
   тестами: Initial, Retry, short header, truncated, wrong version.
2. **UDP forwarder**: candidate-поток читает первый datagram, классифицирует,
   вызывает policy; replay; audit.
3. **Policy model**: UDP domain rules в API/gateway/daemon/CLI, snapshot
   matching, deny-wins, `policy check` для UDP/QUIC.
4. **Live**: controlled HTTP/3 fixture (quic-go) с allow/deny по SNI,
   wrong SNI, Retry, 0-RTT; две VM.
5. **Fallback**: если классификатор выключен настройкой, domain UDP
   отклоняется (текущее поведение).

## Критерии приёмки

- QUIC Initial с разрешённым SNI проходит к контролируемому HTTP/3 серверу.
- Wrong/absent SNI, ECH, Retry-only, 0-RTT без Initial — deny с audit.
- Broad UDP CIDR allow не даёт domain-обход; deny приоритетен.
- Порт 443/853 и нестандартные UDP-порты классифицируются одинаково.
- Fuzz 30s без паник; live owned VM положительный/отрицательный контроль.

## Что это меняет

Вместо «QUIC блокируется только портом» появляется классификация и
domain-policy для UDP; до реализации поведение остаётся fail-closed.
