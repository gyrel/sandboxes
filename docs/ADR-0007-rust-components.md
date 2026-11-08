# ADR-0007: извлечение компонентов Rheic в Rust и интеграция через bindings

Статус: **proposed** (research/design; product code не меняется).
Дата: 2026-11-08. Владелец: architecture + network policy. Связано: ADR-0001,
ADR-0002, ADR-0003, ADR-0004, ADR-0005, ADR-0006, P-02/P-04, M7.

## 1. Контекст

Rheic — alpha-продукт небольшой команды с высокими требованиями к
безопасности: host trust boundary проходит через VM, gateway/proxy, keychain,
MCP и lifecycle hooks; сетевой путь обязан быть fail closed, а каждое
утверждение о поведении требует evidence. Восемь Go-модулей (Go 1.27.3)
собираются как отдельные репозитории; релизные binary сейчас статические:

- `modules/sandboxes-api`, `sandboxes-core`, `sandboxes-gateway`,
  `sandboxes-runtime`, `sandboxes-go-sdk`, `sandboxes-daemon`,
  `sandboxes-cli`, `sandboxes-guest`;
- release-матрица CLI/daemon: `darwin/arm64`, `darwin/amd64`,
  `linux/arm64`, `linux/amd64`, `CGO_ENABLED=0`, `-trimpath`
  (`modules/sandboxes-cli/.github/workflows/release.yml`,
  `modules/sandboxes-daemon/.github/workflows/release.yml`);
- Windows собирается и тестируется в CI (`windows-2022` jobs в daemon и
  gateway), но в текущую release-матрицу Windows-бинарники не входят;
- в product-коде нет cgo: `import "C"` отсутствует, `CGO_ENABLED=0`
  используется в release, reproducible-check (`scripts/repro-check.sh`) и
  cross-build helper-а.

Где Rust уже присутствует:

- **libkrun 1.19.6** — Rust-библиотека с C ABI (`krun_*`), которую запускает
  nerdbox shim; Go-код Rheic её напрямую не линкует и не вызывает.
  Pin: `modules/sandboxes-runtime/build/manifest.yaml`.
- **nerdbox 0.2.5**, **containerd 2.4.2**, **gvproxy**
  (`0b0819c174331f5b86d96db3ab7aad7dd126078e`), **daemon**, **guest**,
  **CLI** — Go.
- **QEMU 11.1.3** (C) — экспериментальный Windows WHPX backend,
  `modules/sandboxes-runtime/build/patches/qemu-windows-private-pipe-v1.patch`.

Фактический guest-модуль в plan-репозитории пока минимален
(`modules/sandboxes-guest/guest/guest.go`, 26 строк): полноценный guest agent
ещё не реализован, поэтому «переписать guest на Rust» означало бы не
извлечение, а новую разработку.

Причины поставить вопрос:

1. Rust-экосистема закрывает часть задач лучше Go: готовый QUIC/TLS-стек
   (`quinn-proto 0.11.19`, `rustls 0.23.46`), Cedar (`cedar-policy 4.14.1`),
   `zeroize 1.9.1`, UniFFI (`uniffi 0.32.2`).
2. Возникает соблазн объяснить производительность парсеров «Go медленный» и
   переписать горячий путь.
3. Появляется запрос на org policy на Cedar и на переиспользование
   компонентов в будущих native SDK.

Контекст ограничений: alpha, маленькая команда, security-sensitive
поверхность, обязательная сборка под macOS и Windows, отсутствие Apple
Developer ID/нотаризации, незакрытый независимый security review, Windows
WHP отложен владельцем. Любое решение должно уменьшать риск, а не добавлять
второй toolchain ради нескольких микросекунд.

## 2. Кандидаты и конкретные границы

Ниже — не «языки», а конкретные компоненты с путями, частотой вызовов,
объёмом данных, стоимостью FFI, чувствительностью и зрелостью Go-кода.

### 2.1 QUIC Initial + TLS ClientHello parsing

**Граница.** В pinned gvproxy patch: `pkg/services/forwarder/quic`
(`initial.go`, `clienthello.go`). В plan-репозитории патч лежит как
`modules/sandboxes-runtime/build/patches/gvproxy-egress-policy-v2.patch`;
в checkout `modules/sandboxes-runtime` — версия v0.0.25 с SHA-256
`4c20e583410b9b4b8c79893d616ed52434a29739c3ede1961224d25b987e2671`
(без QUIC). Релизный tag `v0.0.28` в том же локальном module-репозитории
содержит QUIC-парсер; SHA-256 патча `2c9bd341f4d11008ea198a29832557c93c0ed8e4a3555688af6415cc3c894d0b`.
В PLAN также зафиксированы runtime `v0.0.26` (патч
`ee5a9d8675864d936596ca5fbcc554fb761e19031ed7ffb97dad8a58559c4157`) и последующие
`v0.0.27`/`v0.0.28` (host-services IPv6 NAT и test hardening).

**Вход/выход.** Один UDP datagram ≤16 KiB; CRYPTO-поток ≤64 KiB; результат —
SNI и решение allow/deny. Пакет реплеится без изменений. Парсер не
авторизует Retry, 0-RTT, short-header, coalesced packets и ECH.

**Частота.** Один вызов на новый QUIC-поток (не на каждый пакет), только
когда включена QUIC-capability и есть domain-UDP-правило. При 1 000 новых
потоков/с и 12 µs/вызов это ~1,2 % одного ядра.

**FFI.** Тривиальный вызов C ABI измерен как ~19,5 ns; полный parse через
cgo — 3,16 µs против 2,97 µs direct (см. §4). Граница не является
бутылочным горлом.

**Безопасность.** Высокая: парсер недоверенного ввода стоит на пути
авторизации SNI; ошибка должна давать deny. Go-реализация уже имеет
табличные тесты, Retry/0-RTT/ECH-контроли и fuzz 19 955 640 исполнений
(PLAN, runtime v0.0.26).

**Зрелость Go.** Кандидатный datapath, capability по умолчанию выключена;
live-матрица QUIC через control plane пройдена (HTTP/3 allow, wrong/absent
SNI, synthetic Retry/0-RTT, QUIC v2; evidence в PLAN), но literal UDP/443,
полные Retry/0-RTT handshakes и live ECH не заявляются.

**Ожидаемая выгода.** 3,9× против текущего Go-кода, но только 1,2× против
оптимизированного Go fast path (§4). Абсолютная экономия ~9 µs на поток;
при 1 000 потоков/с это ~0,9 % ядра. Не материал для второго toolchain.

**Вердикт: не извлекать.** Сначала убрать аллокации в Go (§6).

### 2.2 Network policy engine

**Граница.** Реальный enforcement — в gvproxy patch:
`pkg/types/egress_policy.go` (deny-wins, CIDR/domain, DNS binding с TTL и
CNAME, flow tracking, audit, revoke). В plan-репозитории
`modules/sandboxes-gateway/policy/policy.go` — только модель и валидация;
`Evaluate` явно возвращает `policy engine unavailable`, поэтому это не
кандидат на «перенос»: переносить пришлось бы код из upstream-патча.

**Частота.** Проверка на каждый новый flow и на packet path; данные — IP,
порт, protocol, domain; решение ~сотни наносекунд.

**FFI.** Если вызывать Rust на каждое решение, 20 ns на вызов — это
заметная доля от ~100 ns решения (десятки процентов). Батчить решения
можно, но выгоды нет: логика — это сравнения и regex, а не CPU-bound
криптография.

**Безопасность.** Критическая: deny precedence, DNS rebinding, SNI binding,
revocation. Ошибка в boundary или в семантике deny опаснее, чем выигрыш.

**Зрелость Go.** Высокая: табличные тесты, upstream race-тесты, live
owned-VM матрица (v4/v6 allow/deny, wrong SNI, revoke).

**Вердикт: не извлекать.** Никогда не делать per-packet FFI.

### 2.3 Org policy engine (Cedar)

**Граница.** `modules/sandboxes-daemon/internal/policysync/sync.go`,
`internal/orgpolicy/` и `internal/controlplane/policy_encoding.go`:
Ed25519-подписанный canonical bundle, schema v2, fail-closed проверка
подписи/срока и deny-only применение network-правил (tcp+udp, орг-allow
advisory; filesystem/mcp/secret ещё не применяются). Cedar-движок —
**новая функциональность**, а не извлечение существующего Go-кода.

**Частота.** Компиляция/применение bundle — минуты/секунды, не пакеты;
данные — policy + entities, килобайты-мегабайты.

**FFI.** На такой частоте 20 ns не имеют значения. Вопрос не в скорости,
а в том, нужен ли вообще Cedar как язык org policy и кто владеет
семантикой.

**Безопасность.** Критическая: авторизационные решения, org deny
приоритетен. Новый движок требует отдельного threat model, а не
«библиотека проверена».

**Стоимость Rust-варианта (измерено).** `cedar-policy 4.14.1`:
157 пакетов в `cargo metadata` (включая build/target-specific), 138 строк
normal-tree (67 уникальных имён),
cold release build 27,78 s (173,44 s user), бинарник 421 KiB. Лицензии в
основном permissive, но есть `UNKNOWN` (требует review), Zlib и
Unicode-3.0.

**Вердикт: не линковать Cedar в daemon через cgo.** Если org policy
выберет Cedar, сначала отдельное решение: offline compiler/validator
(sidecar/CLI) или Go-реализация; runtime-интеграция — только после
появления применения policy и независимого review.

### 2.4 Registry client / OCI layer handling

**Граница.** `modules/sandboxes-gateway/registryauth/` (разбор Bearer
challenge, token exchange, restricted transport) и
`modules/sandboxes-daemon/internal/registrycredentials/` (~4,8 тыс. строк
включая тесты: pull/forward proxy, CONNECT MITM, per-sandbox CA, scopes,
redirect allowlist, keychain), плюс `internal/service/registry_proxy.go` и
`private_registry.go`. Сам OCI pull выполняет containerd/dockerd, а не
Rheic.

**Частота.** Каждый HTTP-запрос при pull/push; поток данных — мегабайты,
стриминг с bounded buffers. FFI на буфер технически возможен, но
бессмысленен: сеть и TLS доминируют, а Go `net/http`/`crypto/tls` —
зрелый и уже прошедший live acceptance.

**Безопасность.** Высокая: credential scopes, MITM CA, redirect/realm,
отсутствие утечки токенов. Любая замена TLS/HTTP-стека увеличивает
поверхность.

**Зрелость Go.** Высокая: synthetic fixtures + owned-VM private pull/push,
revoke, redirect/realm deny (ADR-0006).

**Вердикт: не извлекать.**

### 2.5 Image layer diff/apply

**Граница.** В Rheic такого кода нет: слои и EROFS/overlay обрабатывают
containerd 2.4.2, nerdbox shim и guest dockerd/containerd. Реализация
diff/apply на Rust была бы новой подсистемой, а не извлечением.

**Вердикт: нет.** Это не кандидат до появления собственного storage-слоя;
тогда решение принимается отдельно.

### 2.6 Crypto / key handling

**Граница.** Go stdlib: `crypto/ed25519` (bundle signing, OIDC/JWKS),
`crypto/ecdsa` P-256 (per-sandbox registry CA,
`modules/sandboxes-daemon/internal/registrycredentials/authority.go`),
`crypto/tls`, `crypto/x509`; OS vault через
`github.com/zalando/go-keyring v0.2.6`
(`modules/sandboxes-daemon/internal/servicesecrets/store.go`).

**Частота.** Логин, выпуск CA, проверка подписи, TLS handshake — низкая.

**Безопасность.** Критическая. Rust `zeroize 1.9.1` действительно решает
проблему зануления секретов в памяти лучше Go (GC может копировать), но
это узкая проблема, и FFI-передача секретов через границу добавляет новые
риски: копии в Go heap, логи, panic, allocator ownership. Выигрыш не
оправдывает перемещение ключей через C ABI.

**Вердикт: не извлекать.** Отдельно оценить Go-способы уменьшить время
жизни секретов в памяти и не логировать их; это дешевле и безопаснее.

### 2.7 CLI / TUI

**Граница.** `modules/sandboxes-cli` (Cobra + `github.com/gdamore/tcell/v3
v3.4.1`, `internal/command/tui.go`). Частота — действия пользователя;
данные — небольшие; FFI не нужен; безопасность — низкая (кроме работы с
секретами, которая идёт через daemon).

**Вердикт: не извлекать.**

### 2.8 Sandbox runtime

**Граница.** `modules/sandboxes-runtime/ctr` + nerdbox/libkrun/containerd.
libkrun уже Rust; shim, containerd и VM lifecycle — Go/внешние компоненты.
«Извлечь runtime в Rust» означало бы переписать containerd shim и
VM-lifecycle, то есть самую рискованную часть, без пользовательской
выгоды. Windows-путь — QEMU (C), а не libkrun.

**Вердикт: нет.** Явный non-goal.

### 2.9 Сводная таблица

| Кандидат | Частота | Данные/вызов | FFI-стоимость | Безопасность | Зрелость Go | Ожидаемая выгода | Решение |
|---|---|---|---|---|---|---|---|
| QUIC/TLS Initial+SNI (`pkg/services/forwarder/quic`) | 1 на новый flow | ≤16 KiB datagram, ≤64 KiB CRYPTO | 19,5 ns trivial; parse 3,16 µs vs 2,97 µs direct | высокая | кандидат, fuzz 19,9M | 3,9× vs current; 1,2× vs optimized Go | **no**, optimize Go |
| Network policy (`pkg/types/egress_policy.go`) | per flow/packet | десятки байт | 20 ns на решение (десятки % решения) | критическая | высокая, live VM | отрицательная | **no** |
| Org policy Cedar (`internal/policysync`) | минуты/секунды | KB–MB | несущественна | критическая | применения нет | новая функциональность, не perf | **no cgo**; offline/sidecar отдельно |
| Registry/OCI (`registryauth`, `registrycredentials`) | per HTTP request | MB streaming | несущественна | высокая | высокая, live acceptance | нет | **no** |
| Image layers | — | — | — | высокая | кода нет (containerd/dockerd) | новая подсистема | **no** |
| Crypto/keys (stdlib, go-keyring) | низкая | ключи/подписи | риск утечки копий | критическая | высокая | только zeroize-нюанс | **no** |
| CLI/TUI (Cobra/tcell) | действия пользователя | малые | не нужна | низкая | высокая | нет | **no** |
| Sandbox runtime (containerd/nerdbox/libkrun) | lifecycle | VM | — | критическая | pinned, live macOS | отрицательная | **no** (non-goal) |

## 3. Варианты интеграции

| Вариант | Латентность | Сборка/релиз | Cross-compile | Риски | Когда уместен |
|---|---|---|---|---|---|
| cgo | ~20 ns на вызов (измерено) | нужен C toolchain, `CGO_ENABLED=1` | ломает текущий static/cross pipeline | panic/unwind, allocator ownership, race/ASan не покрывают Rust | только горячий путь с доказанным SLO |
| C ABI cdylib | ~20 ns + dynamic load | `.dylib`/`.so`/`.dll`, rpath, signing | per-target Rust + C toolchain | ABI drift, поставка/нотаризация библиотеки | компонент для нескольких потребителей (не только Go) |
| UniFFI 0.32.2 | генерируемый слой + runtime | дополнительный scaffolding, UDL/proc-macro | Kotlin/Swift/Python/Ruby; **нет официального Go-backend** | лишняя сложность для одного Go-потребителя | будущий native SDK, не текущие Go-модули |
| Sidecar/JSON-RPC | ~0,1–10 ms (IPC) | отдельный процесс/бинарь | проще: Rust-бинарь под каждую ОС | supervision, auth сокета, упаковка | offline tooling, policy compiler, тяжёлые редкие операции |

### 3.1 cgo

Плюс: прямой вызов, минимум кода, знакомо Go-разработчикам. Минусы:
`CGO_ENABLED=0` — текущая основа reproducible/static release; cgo требует
C-компилятор для каждого target (macOS clang, Linux gcc/musl, Windows
MSVC), усложняет `-trimpath`/детерминизм и SBOM. Go race detector не
инструментирует Rust; ASan/UBSan нужно запускать отдельно. Паника не должна
пересекать границу: либо `panic=abort`, либо `catch_unwind` + коды ошибок.
Указатели Go нельзя сохранять в Rust после возврата; Rust-память нельзя
отдавать Go GC без явного `free`.

### 3.2 C ABI cdylib

Плюс: стабильная граница, компонент можно переиспользовать вне Go,
UniFFI/другие языки подключаются позже. Минусы: ручной ABI (версии
символов, layout структур), поставка динамической библиотеки, rpath,
подпись/нотаризация каждого Mach-O, обработка missing library. Для
единственного Go-потребителя это лишняя операционная сложность. Если
когда-то понадобится несколько потребителей — это лучший вариант, но не
сейчас.

### 3.3 UniFFI

UniFFI 0.32.2 генерирует bindings для Kotlin/Swift/Python/Ruby и др., но
не даёт официального Go-backend. Для текущих восьми Go-модулей он не
применим без community-генератора; добавляет runtime и слой сериализации.
Имеет смысл только при появлении native SDK (Swift/Kotlin), чего сейчас
нет в требованиях.

### 3.4 Sidecar / JSON-RPC

Плюс: изоляция (panic/OOM/утечки не роняют daemon), независимый релиз,
легко сделать offline. Минусы: IPC-латентность, lifecycle/supervision,
аутентификация сокета/pipe, версионирование протокола, упаковка. Для
per-packet datapath не подходит; для policy compiler/validator, SBOM,
offline-анализа — хороший вариант.

### 3.5 Build/release implications

- **Toolchain.** Нужен pinned `rustc`/`cargo` (в эксперименте —
  1.99.1), `rust-toolchain.toml`, `--locked`, `cargo vendor` для offline и
  воспроизводимости. Текущий CI вообще не содержит Rust.
- **Reproducible builds.** `-trimpath`/`-buildvcs=false`/`-ldflags` для Go
  придётся дополнить `--remap-path-prefix`, фиксацией `Cargo.lock`,
  `SOURCE_DATE_EPOCH` и проверкой, что `ring`/`cc` не подмешивают
  абсолютные пути и timestamp-ы. `panic=abort` уменьшает вариативность.
- **SBOM/licensing.** Сейчас `cyclonedx-gomod`; для Rust нужен
  `cargo-cyclonedx`/`cargo metadata` и merge. `cedar-policy` тянет 157
  пакетов; проверить `UNKNOWN`, Zlib, Unicode-3.0, build-dependencies.
  `cargo deny`/`cargo audit` + allowlist лицензий.
- **macOS notarization.** Нотаризация уже недоступна (нет Developer ID,
  PLAN); добавление Rust не помогает. Каждый `.dylib`/бинарник нужно
  подписывать; hardened runtime и entitlements (libkrun требует
  hypervisor entitlement) усложняют упаковку.
- **Windows/MSVC и ARM64.** Нужны `x86_64-pc-windows-msvc` и
  `aarch64-pc-windows-msvc`, `cl.exe`/`link.exe`, CRT (`/MT` vs `/MD`),
  perl/nasm для ассемблера `ring` на x86_64. Текущий Windows CI —
  Go-only; добавить Rust jobs и проверить, что MSVC ABI совместим с
  Go-вызовами.
- **Linux/static.** glibc vs musl, статическая линковка `ring`/libc,
  cross-toolchain; текущие Go-бинарники статические «из коробки».
- **panic/unwind.** Никогда не разворачивать Rust panic через C ABI:
  `panic=abort` проще; если нужен `catch_unwind`, он должен быть внутри
  `extern "C"` и возвращать код ошибки. Go panic в Rust тоже недопустим.
- **Allocator ownership.** Предпочтителен caller-owned буфер (как в PoC:
  `rheic_quic_sni(data, len, out, out_cap)`), тогда Rust ничего не отдаёт
  наружу. Если Rust возвращает owned memory — обязателен экспорт
  `rheic_free` и явный контракт; Go GC не видит Rust-память.

### 3.6 Testing и fuzzing через границу

- Go fuzz не видит покрытие Rust; нужны `cargo-fuzz` (libFuzzer) и общий
  corpus, а также **дифференциальный** fuzz Go↔Rust на одних входах с
  сравнением вердикта/SNI.
- Нужны boundary-тесты: null/нулевая длина/максимальная длина/panic/
  переполнение `out_cap`/неверный ABI/повторные вызовы.
- `-race` не инструментирует Rust; для Rust-кода нужны ASan/UBSan
  (Linux), Miri для `unsafe`, leak-check (valgrind/leaks) на macOS.
- CI должен собирать обе реализации на всех целевых ОС и гонять
  differential-тесты, иначе «Rust быстрее» не проверяемо.

### 3.7 Supply chain: crates.io и vendoring

- crates.io — внешний mutable registry; yanked-версии, typosquatting,
  `build.rs` и proc-macro исполняют код на этапе сборки.
- Митигации: точные версии (`=x.y.z`), committed `Cargo.lock`,
  `cargo vendor` + `--offline`, checksum в lock, `cargo audit`/`cargo deny`,
  review новых crates и их build scripts, запрет `*`/`@latest`.
- `ring` содержит C/asm и `cc`-сборку — это не «чистый Rust»; его
  безопасность подтверждена репутацией, но SBOM должен включать
  native-часть.

## 4. Эмпирические данные

### 4.1 Toolchain

`command -v rustc cargo` в начале работы не дал результата (Rust не был
установлен). Network доступен; rustup установлен без sudo в `~/.cargo`:

```sh
curl -sSf https://sh.rustup.rs -o /tmp/rheic-rust-adr/rustup-init.sh
sh /tmp/rheic-rust-adr/rustup-init.sh -y --no-modify-path \
  --profile minimal --default-toolchain stable
```

Получено: `rustc 1.99.1 (58cf8f9c3 2026-10-13)`, LLVM 23.1.1,
`cargo 1.99.1 (5f94df478 2026-08-27)`, host `aarch64-apple-darwin`;
macOS 27.0 (build 26A428), Apple M3 Max, Go 1.27.3 darwin/arm64.

### 4.2 PoC

Выбран самый частый и самый security-sensitive кандидат — QUIC Initial SNI
parser. Go-базой взята **существующая** реализация из runtime `v0.0.28`:
`pkg/services/forwarder/quic/initial.go` (извлечена из патча, файл
`/tmp/rheic-rust-adr/gobench/quic/initial.go`, SHA-256
`1a22030a7369faff92ad6652dd418183a154a6bdbd621d1a9cd89f2b70dc20f3`).
Патч: `/tmp/gvproxy-v28.patch`, SHA-256
`2c9bd341f4d11008ea198a29832557c93c0ed8e4a3555688af6415cc3c894d0b`.
Пакет использует только stdlib, поэтому извлечён без сборки всего gvproxy;
поведение идентично коду из патча.

Rust-PoC (`/tmp/rheic-rust-adr/rust/quicparse`) повторяет семантику:
long header v1/v2, DCID 8..20, HKDF-SHA256 initial keys, header protection,
AES-128-GCM, разбор CRYPTO-фреймов, ClientHello SNI, отказ ECH/неполных/
coalesced. Зависимость — только `ring 0.17.14` (Cargo.lock фиксирует 19
пакетов). C ABI:

```c
intptr_t rheic_quic_sni(const uint8_t *data, size_t len,
                        uint8_t *out, size_t out_cap);
uint32_t rheic_abi_ping(uint32_t x);
```

Буфер `out` — caller-owned; Rust не возвращает owned memory. В release
включён `panic=abort`: panic не разворачивается через C ABI, а аварийно
завершает процесс. Для production это неприемлемо без отдельного решения
(коды ошибок/`catch_unwind`); PoC этого не реализует.

Fixtures сгенерированы upstream-генератором `makeTestInitial` (RFC 9001
initial keys) — 1 238 байт, v1/v2, SNI `a.example.test` и длинный hostname;
tampered-вариант испорчен в AEAD tag.

### 4.3 Корректность

- Go-пакет: 10 PASS, из них 8 upstream-тестов (v1/v2 key derivation,
  round-trip, reassembler, Retry/0-RTT/ECH, tamper) и 2 harness-теста
  (fixtures, fast-path equivalence).
- Rust: RFC 9001 v1 key test PASS.
- Differential Go↔Rust через cgo: 3 валидных fixture дают одинаковый SNI;
  tampered отклоняется с обеих сторон (`/tmp/rheic-rust-adr/results/cgo-tests.log`).
- Ограничение: Rust-PoC не реализует stateful reassembler для
  фрагментированного ClientHello (Go-реализация реализует); этот путь не
  бенчмаркался.

### 4.4 Числа

Методика: один процесс за раз, машина idle, `go test -bench` с
`-benchtime=2s -count=5`; Rust — 300 000 итераций × 7 раундов,
`std::hint::black_box`, медиана; cgo — Go benchmark, тот же fixture.
Указаны медианы; в скобках — диапазон наблюдений.

| Реализация | v1 short | v1 long | v2 short | B/op | allocs/op | MB/s |
|---|---:|---:|---:|---:|---:|---:|
| Go текущий (`ParseClientInitial`) | 12,28 µs (11,50–12,45) | 12,14 µs (11,52–13,08) | 12,60 µs (12,40–12,72) | 137 216 | 57 | ~100 |
| Go fast path (bench-only, без 64 KiB reassembler) | 3,76 µs (3,65–4,17) | 3,76 µs (3,73–3,86) | 3,70 µs (3,63–4,17) | 6 203 | 54 | ~330 |
| Rust direct (`parse_client_initial`) | 2,97 µs | 2,98 µs | 3,04 µs | 2 009 | 30 | ~407–417 (расчёт) |
| Rust через cgo (`rheic_quic_sni`) | 3,16 µs (3,14–3,18) | 3,19 µs (3,18–3,20) | 3,19 µs (3,18–3,20) | 272 (Go-side) | 2 | ~387–394 |
| Тривиальный cgo-вызов (`rheic_abi_ping`) | 19,5 ns | — | — | — | — | — |

Интерпретация:

- Текущий Go-парсер тратит ~128 KiB на `InitialReassembler` (64 KiB stream
  + 64 KiB present) на каждый вызов; это доминирует над криптографией.
- После устранения этой аллокации Go fast path достигает 3,7–3,8 µs;
  Rust — ~3,0 µs; через cgo — 3,16–3,19 µs.
- Итог: Rust через границу **~1,2×** быстрее оптимизированного Go и
  **~3,9×** быстрее текущего Go. Тривиальный FFI — ~0,6 % времени
  вызова; полная граница вместе с конверсией строки — ~0,19 µs (~6 %).
- Абсолютный выигрыш на поток — единицы микросекунд; при типичной частоте
  новых QUIC-потоков это доли процента CPU. Память — 137 KiB → 6 KiB (Go
  fast) → 2 KiB (Rust), но это исправляется в Go.

### 4.5 Стоимость сборки/артефактов

- Rust QUIC PoC: cold `cargo build --release` — 11,93 s, 19 внешних
  пакетов в lock-резолюции;
  `libquicparse.a` — 20 389 000 B (20,4 MiB), `libquicparse.dylib` —
  479 856 B; linked Go test binary вырос с 6 359 426 B до 8 030 066 B
  (+1,67 MiB).
- Cedar (`cedar-policy 4.14.1`): 157 пакетов в `cargo metadata` (включая
  build/target-specific), 138 строк normal dependency tree (67 уникальных
  имён); cold release build —
  27,78 s real / 173,44 s user; пустой бинарник — 421 KiB. Лицензии:
  преимущественно MIT/Apache-2.0; есть 1 `UNKNOWN`, Zlib,
  Unicode-3.0 — требуют review.

### 4.6 Что не измерено

Явно **unmeasured**: фрагментированный/многопакетный ClientHello
reassembly в Rust; TLS-over-TCP ClientHello путь; пропускная способность и
p99 под реальной нагрузкой gvproxy с тысячами конкурентных flow; сборка
под Windows/MSVC и Linux ARM64; macOS notarization/hardened runtime;
Cedar evaluation (latency/throughput) и end-to-end org policy; registry
path; memory safety под fuzz/ASan/Miri; поведение при OOM/panic на границе.
Эти пункты обязательны до любого production-решения.

## 5. Рекомендация

### 5.1 Решение по кандидатам

| Кандидат | Решение | Обоснование |
|---|---|---|
| QUIC/TLS Initial+SNI | **Нет** извлечения сейчас | 1,2× против оптимизированного Go; выигрыш не окупает второй toolchain. Сначала Go fast path. |
| Network policy engine | **Нет** | Per-packet FFI добавляет десятки процентов к решению; риск семантики deny. |
| Org policy (Cedar) | **Нет** cgo в runtime | Применения policy ещё нет; Cedar — новая подсистема. Рассмотреть offline compiler/validator или sidecar отдельно. |
| Registry/OCI | **Нет** | Go TLS/HTTP зрелый, live acceptance; выгоды нет. |
| Image layers | **Нет** | Кода нет; containerd/dockerd уже делают это. |
| Crypto/keys | **Нет** | stdlib + OS vault; FFI увеличивает риск утечки. Отдельно — zeroization в Go. |
| CLI/TUI | **Нет** | Нет perf/security-причины. |
| Sandbox runtime | **Нет** (non-goal) | libkrun уже Rust; переписывание shim/lifecycle — максимальный риск. |

### 5.2 Фазированный путь (если критерии изменятся)

- **Phase 0 (сейчас).** Rust в runtime не добавляем. Делаем Go-оптимизацию
  QUIC-парсера: fast path для одного contiguous datagram без 64 KiB
  reassembler, buffer pooling, budget-тест по аллокациям, сохранение
  fuzz/regression corpus. Ожидаемо ~3,7 µs без изменения поведения.
  Это дешевле и безопаснее (см. §6).
- **Phase 1 (опционально, offline).** Если org policy выбирает Cedar —
  отдельный Rust CLI/sidecar для компиляции/валидации policy, без cgo и без
  линковки в daemon. Плюсы: изоляция, независимый релиз, нет влияния на
  static Go builds. Минусы: второй формат/протокол, упаковка.
- **Phase 2 (условно).** Rust QUIC parser как staticlib через C ABI —
  только если Go fast path не укладывается в измеренный SLO под реальной
  нагрузкой (например, p99/CPU при 10k+ flow/s), и одновременно готовы:
  differential fuzz, ASan/Miri, Windows/MSVC + Linux ARM64 CI, vendored
  crates, SBOM, signing/notarization, fallback на Go. Фича — за
  capability-флагом, не default.
- **Phase 3.** Пересмотр после 1.0 и независимого security review; не
  раньше.

### 5.3 Non-goals

Явно **не делать**:

- не переписывать gvproxy datapath (policy, DNS, forwarder) на Rust;
- не переписывать daemon, guest agent, containerd/nerdbox shim, CLI/TUI;
- не линковать Rust в daemon для registry/credential/policy path;
- не вводить cgo в release-бинарники до 1.0 без отдельного ADR по
  сборке/безопасности;
- не использовать Rust как «серебряную пулю» от logic-багов: Go уже
  memory-safe, а SNI/policy-ошибки — это семантика, не memory safety;
- не добавлять Rust-зависимость ради бенчмарка без production-потребителя.

### 5.4 Стоимость и риск

- **Go-оптимизация QUIC:** ~2–5 дней, низкий риск, измеримый эффект
  (3,9× к текущему коду). Предпочтительный путь.
- **Rust QUIC component:** ~2–4 недели на production (reassembler, fuzz,
  differential, CI-матрица, SBOM, signing/notarization, Windows), плюс
  постоянное владение вторым toolchain. Риск: средний-высокий.
- **Cedar runtime:** ~1–2 недели PoC + 3–4 недели production (модель,
  entities, apply path, тесты), плюс 157-пакетный supply chain и новый
  security-critical движок. Риск: высокий.
- **Registry/runtime rewrite:** месяцы, неприемлемо для alpha.

### 5.5 Критерии, которые изменят рекомендацию

1. Измеренный SLO: Go fast path не держит целевой flow rate/p99 на
   реальном gvproxy (нужен воспроизводимый load test, а не microbenchmark).
2. Появление non-Go потребителя парсера (native SDK, Swift/Kotlin) —
   тогда C ABI/UniFFI становится оправданным.
3. Org policy официально выбирает Cedar, и поддерживаемой Go-реализации
   нет; при этом нужна online-оценка (не только offline compile).
4. Найден класс дефектов, который Rust реально предотвращает (например,
   сложная работа с `unsafe`/ffi в существующем коде) — но это не текущий
   Go-код.
5. Команда выросла и может владеть Rust-сборкой, vendoring, SBOM,
   notarization и Windows/MSVC CI без ущерба M7.
6. Появляется требование распространять компонент как отдельную
   библиотеку/бинарь (тогда sidecar/cdylib, а не cgo).

## 6. Альтернативы

### 6.1 Остаться в Go + точечные оптимизации (рекомендуется)

- Убрать безусловные 64 KiB+64 KiB аллокации в `InitialReassembler`:
  single-datagram fast path, reassembler только при fragmentation.
- Переиспользовать буферы через `sync.Pool`; не копировать CRYPTO-фрагменты
  без необходимости; парсить ClientHello прямо из contiguous fragment.
- Добавить `testing.AllocsPerRun`-бюджет и benchmark в CI, чтобы регрессия
  аллокаций была видна.
- Оставить upstream-патч и fuzz; отправить улучшение в upstream PR #765.
- Ожидаемо: ~3,7 µs, 6 KiB/op, без нового toolchain и без изменения
  security-контракта.

### 6.2 Go-библиотеки вместо своего парсера

`quic-go` не предоставляет стабильный exported API для разбора Initial;
вендорить внутренние пакеты — хрупко. Можно использовать `quinn-proto`/
`rustls` только если появится non-Go потребитель. Для текущего Go-кода
свой маленький парсер с fuzz — меньшая зависимость, чем новый QUIC-стек.

### 6.3 Rust только для offline tooling

SBOM/license scanner, policy compiler/validator, benchmark harness,
симулятор policy — отдельные binary/sidecar, без cgo и без линковки в
product. Это безопасный способ получить пользу Rust без влияния на
release/CI/notarization. Кандидат — только если появится реальная задача
(например, Cedar compile/validate).

### 6.4 Sidecar для тяжёлых редких операций

Если появится online-компонент с высокой стоимостью (например, Cedar
evaluation), sidecar over Unix socket/named pipe с аутентификацией,
deadline и bounded request — лучше cgo: изоляция panic/OOM, независимый
язык, проще тестировать. Но IPC-латентность (0,1–10 ms) исключает
datapath.

### 6.5 Не извлекать, а инвестировать в upstream

gvproxy patch уже несёт policy/QUIC; upstream PR #765 открыт. Вложение в
upstream review/тесты уменьшает maintenance burden сильнее, чем переписывание
на Rust.

## 7. Последствия

- Product code не меняется; ADR фиксирует решение и критерии пересмотра.
- Появляется конкретная задача: Go-оптимизация QUIC-парсера с benchmark и
  allocation budget (требует отдельного PR/требования).
- Org policy остаётся открытой (ADR-0003); Cedar-решение принимается
  отдельно и не блокируется этим ADR.
- Любая будущая Rust-интеграция обязана пройти: отдельный ADR, threat
  model, differential fuzz, SBOM/license review, Windows/macOS/Linux CI,
  reproducible build, signing/notarization и независимый review.

## Appendix A. Протокол бенчмарка и артефакты

Все артефакты — временные, в `/tmp/rheic-rust-adr`, в репозиторий не
коммитятся. Команды:

```sh
# Go baseline (existing runtime v0.0.28 parser)
cd /tmp/rheic-rust-adr/gobench
go test ./quic -run TestGenerateFixtures -v
go test ./quic -run '^$' -bench 'BenchmarkParseClientInitial' \
  -benchtime=2s -count=5

# Rust direct
cd /tmp/rheic-rust-adr/rust/quicparse
cargo build --release
cargo test --release --lib
./target/release/bench /tmp/rheic-rust-adr/fixtures/valid_v1_short.bin 300000 7

# Rust via cgo
cd /tmp/rheic-rust-adr/gobench
go test ./rustffi -run TestRustMatchesGoVerdicts -v
go test ./rustffi -run '^$' -bench 'BenchmarkRustParseViaCGO' \
  -benchtime=2s -count=5
```

| Артефакт | Путь | SHA-256 |
|---|---|---|
| gvproxy v0.0.28 patch | `/tmp/gvproxy-v28.patch` | `2c9bd341f4d11008ea198a29832557c93c0ed8e4a3555688af6415cc3c894d0b` |
| Go parser (extracted) | `/tmp/rheic-rust-adr/gobench/quic/initial.go` | `1a22030a7369faff92ad6652dd418183a154a6bdbd621d1a9cd89f2b70dc20f3` |
| Go fast path (bench-only) | `/tmp/rheic-rust-adr/gobench/quic/fast.go` | `b29927d8a2423dfd71fcdeb538672126e73f4280ccb2d44e7814be78a3f05852` |
| Go fixtures/bench | `/tmp/rheic-rust-adr/gobench/quic/fixtures_test.go` | `4192262f030571a914bbfba9ebeb6efd8e537219e51acc042d4c87263798884c` |
| cgo harness | `/tmp/rheic-rust-adr/gobench/rustffi/ffi.go` | `81e91f5c54be0a69fa657658264607d4a5bb84a6f12ce0cc2cbb726ca981bfe5` |
| Rust parser | `/tmp/rheic-rust-adr/rust/quicparse/src/lib.rs` | `6e5ef8349192b7b438a6ca438ee677c9c03ab5b69e9bcfc39d0b4c4c9f9c1b61` |
| Rust Cargo.toml | `/tmp/rheic-rust-adr/rust/quicparse/Cargo.toml` | `4dc93f86f1cf5aba6834a1460f60c93decbfc3a19e64f6cbfa897b662fbbf314` |
| Rust Cargo.lock | `/tmp/rheic-rust-adr/rust/quicparse/Cargo.lock` | `ef30f7074918e06938ce137bdeac1ca2b6af877ab7c6e8b67be67e46bffc7e67` |
| Rust bench | `/tmp/rheic-rust-adr/rust/quicparse/src/bin/bench.rs` | `bb3bbb5afa91ddbaeecf69991c48cbaa22e83887e0c56d7d78b8e0ea07b0ca29` |
| fixture v1 short | `/tmp/rheic-rust-adr/fixtures/valid_v1_short.bin` | `98a27c0e7a7f11b9a6ae223c90b43a7d2a43a79b11bdde4fecffc1aa170679e6` |
| fixture v1 long | `/tmp/rheic-rust-adr/fixtures/valid_v1_long.bin` | `f45b616c706412fc96934ecd575dc8a2ead9c25c8a2f5a78301e2449f646be42` |
| fixture v2 short | `/tmp/rheic-rust-adr/fixtures/valid_v2_short.bin` | `2bc615738059f21d441b1ce65c8a35ee210d4d6898c204f74009b9123e237047` |
| fixture tampered | `/tmp/rheic-rust-adr/fixtures/tampered.bin` | `4f6ee9f5b7cfd4ed27c6596a3aaedd472f3b7585807e02f232060f2351ded8c1` |
| Go bench log | `/tmp/rheic-rust-adr/results/go-parsers.txt` | `e5bcfa9a46e377b0a4a6cbf07aa430eb4a1de69db8e37d44b0eeeadbbcfa62a9` |
| Rust direct log | `/tmp/rheic-rust-adr/results/rust-direct.txt` | `e07204b183b7d50d153877e07bc3c7e10eb6b7e4f4753ca3b515e0ccf8db5e02` |
| cgo log | `/tmp/rheic-rust-adr/results/cgo.txt` | `467e46a384147ef7675b687052715f079f0c27b3bfffd70f3fcc412d482a02a6` |
| cargo build log | `/tmp/rheic-rust-adr/results/cargo-build.log` | `47aeb12a79f74cfc246af34925ad92330eb087a939061808a85f5b44d716cb8b` |
| cargo test log | `/tmp/rheic-rust-adr/results/cargo-test.log` | `7ff9b0c36ba1899ae2ac0bf838f833cc749c9b14f6b7c68e6acc18b770f209d5` |
| Cedar build log | `/tmp/rheic-rust-adr/results/cedar-build.log` | `99274cc7574d6498736cf8dc2e38cd9f3643031fdb0e135a0e7358646cd91e8d` |
| Cedar tree | `/tmp/rheic-rust-adr/results/cedar-tree.txt` | `6cbef63fbdd3af5c7c3a153d58eedb4b2e5cbfd6dd8f076bfdbc600d92b90514` |
| Go tests log | `/tmp/rheic-rust-adr/results/go-tests.log` | `7b7c37b6596e130e884b3aa0849a7fd2653b7e0dd3c0746478a3053f4ff22521` |
| cgo tests log | `/tmp/rheic-rust-adr/results/cgo-tests.log` | `ab61aecec642fe8ab5b34c97bdee5d5d752d8daf8cae30582125934b12fed208` |

Ограничения методики: microbenchmark не моделирует реальную нагрузку
gvproxy (сеть, DNS, конкурентность, GC под давлением); числа относятся к
macOS 27.0/Apple M3 Max и не переносятся на Windows/Linux без перепрогона;
Rust-PoC — исследовательский, не production-ready; Go fast path — harness,
а не product-код.

## Appendix B. Версии crate'ов (crates.io, max stable на 2026-11-08)

| Crate | Версия | Использование |
|---|---|---|
| `ring` | 0.17.14 | PoC: HKDF/HMAC, AES-128-GCM, QUIC header protection |
| `cedar-policy` | 4.14.1 | оценка стоимости org policy |
| `uniffi` | 0.32.2 | рассмотренный вариант bindings |
| `quinn-proto` | 0.11.19 | возможная замена QUIC-парсера (не использована) |
| `rustls` | 0.23.46 | возможный TLS-стек (не использован) |
| `zeroize` | 1.9.1 | возможное решение zeroization (не использовано) |
| `sha2` | 0.11.1 | не использован |
| `aes-gcm` | 0.11.1 | не использован |

Версии Go-зависимостей, упомянутых в ADR: `github.com/gdamore/tcell/v3
v3.4.1`, `github.com/zalando/go-keyring v0.2.6`.

## Appendix C. Что это меняет в плане

Формулировка «Rust-компоненты не рассматривались» заменяется на
«Rust-компоненты рассмотрены; runtime-извлечение отклонено, Go-оптимизация
QUIC-парсера принята как следующий шаг; offline Rust tooling и Cedar
остаются отдельными решениями». Продукт, CI и релизы не меняются этим ADR.
