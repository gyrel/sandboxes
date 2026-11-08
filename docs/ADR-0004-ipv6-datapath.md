# ADR-0004: IPv6 datapath

Статус: **accepted, phase 1–3 candidate, phase 4 partially validated** (2026-11-08). Схема/CLI/daemon принимают v6 CIDR только при capability; pinned gvproxy содержит ULA/RA, AAAA, v6 matching, SNI-binding, `guest-ipv6:` publish и явный host-services NAT `fd72:6865:6963:1::2 → ::1`. Live owned-VM матрица прошла: v6 CIDR allow/deny, v6 domain allow, wrong SNI, v4/v6 isolation, no-allow deny. Default NAT66 и global IPv6 egress не реализованы; two-VM матрица открыта; capability по умолчанию выключена.
Дата: 2026-11-07. Владелец: network policy. Связано: P-02/P-03, этап 1.

## Контекст

Сейчас guest IPv4-only: gvproxy patch отклоняет IPv6 CIDR-правила, дропает
IPv6 destination до allow, policy-path AAAA возвращает SERVFAIL. Это
безопасный fail-closed, но не parity: Docker Sandboxes поддерживает IPv6
для policy/публикации портов, а guest-приложения могут ожидать AAAA.

## Решение

1. **Guest IPv6 только ULA + explicit policy**: gvproxy поднимает
   `fd00:rheic::/64` на gateway, раздаёт адрес через SLAAC/RA; глобальный
   IPv6 не маршрутизируется без правила. Никакого NAT66 по умолчанию —
   policy применяется до forwarding.
2. **Policy model**: IPv6 CIDR (`2001:db8::/32`, `fc00::/7`) и домены
   поддерживаются наравне с IPv4; deny-wins; порт/протокол как сейчас.
   IPv4-mapped IPv6 нормализуется в IPv4 и не обходит правила.
3. **DNS**: policy-path AAAA резолвится через настроенный upstream,
   записывает v6 binding с TTL, SNI привязывается к v6-адресу так же, как
   к v4. Query без allow → REFUSED; ECH отклоняется.
4. **Capability**: daemon возвращает `IPv6: true` только когда все слои
   включены; иначе `false` и v6-правила отклоняются на схеме (как сейчас).
5. **Порты**: publish `[::1]:host` и guest v6 listener — отдельный
   loopback-путь; гостевые сервисы на v6 не публикуются наружу без явного
   правила.

## Модель угроз и инварианты

- IPv6 не должен становиться обходом IPv4-deny: destination проверяется в
  том же snapshot, deny приоритетен; mixed v4/v6 ответ не создаёт grant.
- AAAA с приватными/loopback адресами не авторизует поток вне policy.
- RA/SLAAC не должен давать гостю маршрут в обход gateway.
- Fragment/extension headers: policy смотрит финальный destination;
  fragmented first packet дропается, если заголовки не разобраны.
- Audit: protocol, destination (v6), port, rule ID; без payload.

## Поэтапная реализация

1. **API/CLI schema**: IPv6 CIDR в правилах, `policy check` v6, capability
   flag, fuzz парсеров; v6-правила пока отклоняются runtime, если
   capability false.
2. **gvproxy datapath**: IPv6 stack, ULA/RA, policy match v6, DNS AAAA,
   SNI binding v6, audit; upstream тесты на v6 allow/deny.
3. **Guest**: проверка адреса/маршрута, `ss`/`getent ahostsv6`, приложение
   слушает v6; publish loopback v6.
4. **Матрица**: v4-only, v6-only, dual-stack, wrong SNI/Host, deny-wins,
   rebinding v6, fragmented/extension headers, IPv4-mapped.
5. **Live owned VM**: положительный v6 allow к контролируемому endpoint,
   deny на v6, отсутствие bypass через v4, audit, cleanup.

## Критерии приёмки

- `rsbx policy allow network [2001:db8::/32]:443` применяется и матчится.
- AAAA резолвится через policy upstream; deny даёт REFUSED.
- v6 allow/deny positive/negative controls на owned VM.
- v6 не обходит v4-deny (и наоборот) в mixed-матрице.
- Capability `IPv6=false` пока фича выключена; никаких permissive fallback.

## Что это меняет

Снимает формулировку «IPv6 отсутствует»: до реализации поведение остаётся
явным fail-closed, после — полноценный datapath. Windows/Linux KVM
проверяются отдельно.
