# Rheic: финальный план и Go-реализация

**IPv6 RA/default-route fix — 2026-11-08.** Двух-VM матрица выявила, а расследование подтвердило дефект датапата: gVisor NIC отвечал на NS для `fe80::1` с `R=0`, Linux воспринимал это как demotion и удалял RA-маршрут по умолчанию; вдобавок raw ICMPv6 listener был привязан к `fe80::1`, поэтому RS на `ff02::2` не получал, а RA не содержал SLLA-опцию. Исправлено в runtime PR [#36](https://github.com/rheic/sandboxes-runtime/pull/36) (`v0.0.29`, патч SHA-256 `2e1ffe65819230451b0c0ad89adbe1f33ec1d8d96606d91cc111f6d2120e0b48`): включён IPv6 forwarding на единственном NIC (NA теперь `R=1`), listener привязан к NIC, добавлена SLLA-опция, интервал 10 с при router lifetime 30 с, транзиентные ошибки чтения больше не останавливают рекламу. Live owned VM без статических маршрутов: 43/43 сэмплов за 3,5 минуты имели `::/0 via fe80::1`, 43/43 TCP-коннектов к host-services NAT успешны (HTTP 200 `ra-ok`), RA каждые 10 с с lifetime 30 и SLLA, NA `R=1`; negative control без allow — deny без контакта host. Evidence `/private/tmp/rheic-ra-refresh-20261108-evidence`, `SHA256SUMS` `4ffa2430d998d3061c115ed55a709e5bba24f81e5290b5bf39699c221ad40a5a`, README `806eb659584fe9b4e2645ad21261e06b6af1aa5334c798eaadebf21f9ee1f028`. Осталось: two-VM matrix с новым патчем не перезапускалась, multi-NIC gateway потребует пересмотра forwarding, global/routed IPv6 и literal UDP/443 не заявляются.

**macOS distribution без Apple Developer Program — 2026-11-08.** Принято решение не покупать Apple Developer Program и не делать notarization: проект распространяется как open source. Доверие строится на `SHA256SUMS`, SLSA provenance/SBOM-attestation и Go module sum; macOS-бинарники подписываются ad-hoc (Go делает это для darwin/arm64, install-скрипт дополнительно вызывает `codesign --sign -`), а `install.sh` проверяет checksum/provenance и снимает quarantine. Поддерживаемые каналы: официальный install-скрипт, сборка из исходников, проверяемое ручное скачивание из Terminal, в перспективе Homebrew tap. Остаточные ограничения: Finder/LaunchServices-запуск скачанного бинарника блокируется Gatekeeper, `.pkg`/`.dmg`/автообновление/MDM не поддерживаются, Apple-идентичность издателя не подтверждается. Пересмотр — при появлении packaged installer/GUI/автообновления/MDM-требований. Детали и чек-лист: [docs/DISTRIBUTION.md](docs/DISTRIBUTION.md).

## Production readiness — 2026-11-08 (refreshed 2026-11-11)

| Гейт | Статус | Evidence / блокер |
|---|---|---|
| Release artifacts: checksums, SBOM, SLSA provenance | module tags current; selected binaries independently verified | API `.24`, core `.11`, SDK `.22`, runtime `.30`, gateway `.17`, daemon `.51`, CLI `.44`, guest `.5`. CLI `.44` and daemon `.51` ARM64 binaries passed upstream checksum checks, GitHub provenance verification, and byte-for-byte rebuild from tag sources. The aggregate alpha bundle remains unsigned/local; runtime payload is a separate local build. |
| Upgrade/rollback released binaries | closed | v0.0.43 schema v1 → v0.0.46 schema v2: data preserved, backup created, old binary refused newer schema |
| Install without manual approval | closed | CLI `scripts/install.sh` (SHA256 + provenance + ad-hoc codesign), not notarization |
| IPv6 datapath (opt-in) | candidate, live-validated | ULA/RA, AAAA, v6 CIDR/domain/SNI allow/deny, host-services NAT, two-VM isolation, RA refresh fixed (v0.0.29); no global/routed v6, no literal UDP/443 |
| QUIC policy (opt-in) | candidate, live-validated | HTTP/3 allow by SNI, wrong/absent SNI, Retry/0-RTT synthetic, QUIC v2, default deny; ECH and full Retry/0-RTT handshakes open |
| Private registry broker | partial | live private pull/push, second realm, host-side redirects; custom ports/IP literals open |
| Self-hosted governance | partial | RBAC, audit export, OIDC, policy sync wired, org network-deny enforcement; filesystem/mcp/secret org rules, offline last-known-good, CLI/API visibility, multi-tenancy open |
| Cross-VM isolation | closed | two-VM policy/IPv6/QUIC matrix, per-sandbox gateway/audit/ULA |
| Windows WHP runtime | blocked | owner deferred to a separate run; not implemented/validated |
| macOS notarization | out of scope by decision (2026-11-08) | open-source distribution without Apple Developer Program: install script (SHA256 + SLSA provenance + ad-hoc codesign + quarantine removal) и сборка из исходников; Finder-запуск скачанного бинарника не поддерживается; см. [docs/DISTRIBUTION.md](docs/DISTRIBUTION.md) |
| Independent external security review | blocked/pending | All eight protected M7 environments require `zloymelnik`, prevent self-review, disallow admin bypass, and have no temporary approval variable. All eight `v*` tag-creation rules are active with zero bypass actors. The daemon `.51` M7 gate used a temporary owner-authorized exact-SHA waiver; this is not an independent review. |
| Linux KVM qualification, full sbx parity | partial | Latest package smoke ran in rootful Ubuntu 24.04.5 ARM64 Lima on macOS: CLI-to-daemon task execution, shim SIGKILL mount/bundle cleanup, and 24-session proxy-reaper/reconnect passed. Native Linux host, rootless access, abrupt host disconnect churn, and the version-matched full `sbx v0.50.1` parity matrix remain open. Evidence and limits are in the 2026-11-11 local alpha bundle entry below. |

**Repository-wide validation — 2026-11-08 (macOS/arm64, Go 1.27.3).** Проверены актуальные `origin/main` восьми модулей: API `d4f047c`, CLI `ea243c4`, core `4155a6d`, daemon `d6566c9`, gateway `c869909`, SDK `c961a81`, guest `a245604`, runtime `cd773e9`. Для каждого модуля прошли `gofmt -l .` (пустой вывод), `GOWORK=off go test -race ./...`, `go vet ./...`, `golangci-lint config verify`, `GOWORK=off golangci-lint run ./...` (0 issues), `GOWORK=off govulncheck ./...` (no vulnerabilities found) и `GOWORK=off go mod tidy -diff` (пустой diff). Все 12 fuzz targets в CLI, daemon, gateway и runtime прошли отдельные 30-секундные прогоны; всего 9,085,510 executions. Raw logs и manifest: `/private/tmp/rheic-full-review-20261108.cYpxkP`, `SHA256SUMS` — финальный manifest release prep.

Предварительная проверка package comment `internal/policysync/sync.go` была сделана на локальном daemon `v0.0.46` и ошибочно принята за состояние main. Сверка с актуальным `origin/main v0.0.48` подтвердила, что комментарий там уже исправлен; лишняя локальная ветка удалена, старый checkout восстановлен в исходное detached-состояние. Временные validation worktree удалены. Локальные незапушенные ветки API/core/gateway/guest и прочие уже существовавшие worktree не переключались и не изменялись.

**Release preparation — 2026-11-09 (updated).** Подготовлены локальные кандидаты: API `release/v0.0.23` (`c185bd8`, typed `secret_headers` field 7; proto hash/version обновлены; README logo `b95683b`); SDK `release/v0.0.21` (duplicate-header fix `cde3d39`, typed secret-header support `ddbf667`, API dependency refresh `73f239c`); daemon `release/v0.0.49` (duplicate-header fix `caf9e45`, host-vault secret-header support `609d6a2`, API checksum refresh `ecae5a1`, startup policy-sync test synchronization `881b445`, release-note gate `c6dc497`; static credential headers are rejected, refs only are stored, host resolves them per request); CLI `release/v0.0.42` (`385f440`, `--secret-header`, updated dependency versions, logo rendered in TUI with block symbols; tidy'd `go.sum` committed as `441c257`, release-note gate `6514389`, MCP parse-error redaction/test `aef1920`, changelog update `1a7108f`; M7 release and container-image gates `9f125c4`, `f43cd2b`; CI pin commit `d6a00da`). SDK, daemon, CLI, and API all include README logo assets; remaining module README assets are on `docs/logo-readme-2026-11-08` branches. All eight repository README trees were checked for a valid relative shark-logo image reference and asset. The PNG SHA-256 is `713dab64b20019a1a171600ee177e337d283743200d2db2d134ba2548fcda21c`; it was supplied by the project owner and the owner explicitly requested its use across product READMEs and the TUI. Candidate dependency tags are not yet published; local checks used a temporary file proxy containing the exact API v0.0.23 and SDK v0.0.21 candidate sources. `GOWORK=off go list -u -m -json all` found no newer direct Go dependencies across the four API/SDK/daemon/CLI release candidates; some transitive updates are available and remain untouched. Fresh module validation passed race tests, vet, strict lint (0 issues), govulncheck, tidy, verify, and Linux/amd64, macOS/arm64, Windows/amd64 builds for API/SDK/daemon/CLI; protobuf lint/generation is clean. Windows cross-lint daemon still has 14 findings in the deferred Windows-only flow. Read-only `git ls-remote` verification on 2026-11-09 confirmed all eight module `main` heads still match their local `origin/main`; all candidate branches are based on that snapshot. No tags, push, or PR were created.

**Candidate security review — 2026-11-08 (updated).** Проведён self-review кандидатов API/SDK/CLI/daemon. Подтверждённые case-insensitive дубликаты заголовков отклоняются SDK и daemon до RPC/сохранения. Ранее найденный риск хранения custom credential headers закрыт явным контрактом: API `secret_headers` field 7, SDK `SecretHeaders`, CLI `--secret-header`, daemon-side reference persistence and host-side resolution per request. Секретоподобные стандартные имена нельзя передать через static path; дубликаты между картами отклоняются; недопустимые ссылки fail closed; секретные значения не сериализуются в registry. Регрессия подтверждает, что placeholder-подобные символы внутри разрешённого значения не раскрывают другие секреты. Остаточная граница: произвольное имя заголовка не позволяет надёжно классифицировать его значение; callers обязаны использовать secret path для любого credential, static values считаются несекретной конфигурацией. Полный race suite, strict lint, vet и govulncheck кандидатов прошли на macOS/arm64. Review авторский, не независимый; M7 требует независимого внешнего reviewer. См. [docs/SECURITY-REVIEW-2026-11-07.md](docs/SECURITY-REVIEW-2026-11-07.md).

**Candidate SBOM/license evidence — 2026-11-08.** CycloneDX SBOMs сформированы по текущим API/SDK/daemon/CLI candidate source trees (не по опубликованным тегам), с license evidence у всех компонентов: 6/8/67/16. SHA-256: API `e2297a45986f6cade5aac5d9960cd62496c6176645b90fc8cb73013b038a23fc`, SDK `4fba6a05da8e0df6fa496e2de448d6e1dea54a3b176d7b6e52163cd0141d1da8`, daemon `b45153fd325a388f92bc2290dde4d4543450244c622c2e8e438ad5d26514722c`, CLI `46582f485aeb33fba46c08730e6beb1c6f1a87a2795e3d16848af915b5ad0686`; files в `/tmp/rheic-{api,sdk,daemon,cli}-v0.0-candidate.cdx.json`. `go-licenses check ./...` не смог автоматически определить license для `modernc.org/mathutil` и `github.com/segmentio/asm/*`. Их pinned upstream sources проверены вручную: mathutil v1.7.1 — BSD-3-Clause ([tagged LICENSE](https://gitlab.com/cznic/mathutil/-/blob/v1.7.1/LICENSE), [pkg.go.dev metadata](https://pkg.go.dev/modernc.org/mathutil@v1.7.1)); segmentio/asm v1.2.1 — MIT-0 ([tagged LICENSE](https://github.com/segmentio/asm/blob/v1.2.1/LICENSE)). CycloneDX license evidence присутствует у каждого компонента. Повторить SBOM по фактическим tagged sources до публикации; автоотчёт go-licenses следует сохранить как limitation, не как выявленный license conflict.

**Fresh candidate race validation — 2026-11-09 (macOS/arm64, Go 1.27.3).** `GOWORK=off go test -race -count=1 -json ./...` прошёл на точных candidate heads: API `b95683b`, 5 test-run events; SDK `73f239c`, 67; daemon `881b445`, 581; CLI `441c257`, 467. Fail events: 0 во всех модулях. В ходе прогона выявлен flaky `TestRunWiresPolicySync`: параллельный reader открывал SQLite-файл до завершения daemon migration. Исправление `881b445` ждёт первый controlled HTTP request, после которого открывает reader; daemon и reader теперь закрываются и при ошибке теста. `go test -race -count=20 -run '^TestRunWiresPolicySync$' .` прошёл, 20/20. После изменения также прошли gofmt, tidy diff, module verify, vet, golangci-lint config verify/run (0 issues), govulncheck (no vulnerabilities). Raw JSONL и identity: `/private/tmp/rheic-candidate-races-final-20261109.hojyxc`; `SHA256SUMS` SHA-256 `42dbd3293517618edf4bf0636b8a248be35d6a409712e1007a4aa2d41bf44367`. Это macOS unit/race evidence, не Linux/KVM или live-VM acceptance.

**Linux ARM64 candidate qualification — 2026-11-09.** Установлен Lima 2.3.0 и создан изолированный Ubuntu 24.04.5 ARM64 guest на macOS/M3 Max; nested KVM boot подтверждён. Для восьми source candidates прошли uncached `go test -race -count=1 -json ./...` (1,332 passing Test events), `go build ./...`, gofmt, vet, strict golangci-lint (0 issues), govulncheck, `go mod tidy -diff`, `go mod verify` и `go list -m all`. Двенадцать CLI/daemon/gateway/runtime fuzz targets прошли по 30 секунд, всего 27,001,452 executions без crash. Runtime `feature/linux-shim-build` commit `c4e5d49` добавляет Linux shim build path и условный skip macOS-only `krun_get_shutdown_eventfd`; собранный shim (`cada96b3…`) создал и запустил task в containerd `2.4.2` с nerdbox `v0.2.5`, libkrun `1.19.6`, libkrunfw `5.6.2` и manifest-pinned Alpine `sha256:2e0b81d…`. Guest сообщил kernel `6.12.109 aarch64` и `RHEIC_NERDBOX_PINNED_TASK_OK`; task завершился с code 0, контейнер/task list после cleanup пуст, containerd остановлен. Hash manifest и raw logs: `/private/tmp/rheic-linux-evidence-20261109/final/SHA256SUMS` (`90b2957…`). Это macOS-hosted Lima/nested-KVM smoke, не native Linux host qualification или полная `sbx` parity. Linux manifest пока не закрепляет/verifies libkrun source identity и libkrunfw; скрипт принимает `LIBKRUN_PREFIX`, поэтому runtime branch не является воспроизводимым release recipe. Открыты также независимый security review и MCP blockers; теги/PR не создавались.

Фактический release всё ещё заблокирован M7: независимый security review не проведён. Linux/KVM qualification и полная parity также не пройдены. Поэтому ветки — локальные подготовленные кандидаты, а не разрешение на tag/publish. Raw preflight/evidence добавлены в каталог `/private/tmp/rheic-full-review-20261108.cYpxkP`; aggregate `SHA256SUMS` SHA-256 `eb76a220cc79e1e8968fab18a41c450fcd9b9e495cf3c777693a9b70bdd855a9`.

Этот прогон подтверждает статическое и тестовое состояние на macOS/arm64, но не является независимым security review или Linux/Windows/live-VM acceptance. Открытыми остаются независимый reviewer, Linux KVM и полная `sbx` parity, повтор двух-VM матрицы после RA fix, custom registry ports/IP literals, расширение org-policy beyond network deny (включая filesystem/MCP/secrets и multi-tenancy), Windows ACL для policy-sync token-файла, custom CA и QUIC ECH/full Retry/0-RTT controls. Глобальный/routed IPv6, literal UDP/443 и новые live probes без соответствующей инфраструктуры не считаются закрытыми.

Итог: для macOS/arm64 линия релизов, provenance, upgrade/rollback, IPv6/QUIC opt-in, registry broker, self-hosted governance и cross-VM изоляция доведены до проверяемого состояния; production-блокерами остаются Windows WHP, независимый review и полная cross-platform/parity матрица. macOS notarization — вне scope по решению: проект open source и Apple Developer Program не планируется, поддерживаемые каналы и остаточные UX-ограничения зафиксированы в [docs/DISTRIBUTION.md](docs/DISTRIBUTION.md).

**Org policy enforcement и policy sync wiring — 2026-11-08.** Два завершающих среза ADR-0003 влиты в daemon. PR [#84](https://github.com/rheic/sandboxes-daemon/pull/84) (`v0.0.47`): deny-only применение подписанного org bundle к network policy на create/start/мутациях; `internal/orgpolicy` читает только локальный SQLite, перепроверяет canonical payload/org/revision/lifetime/expiry, маппит `network:<domain-or-cidr>:<port>`, разворачивает каждый deny в tcp+udp, орг-allow игнорируется (advisory), malformed deny и неисполнимые комбинации дают fail-closed `ErrPolicyConflict`; настройки `org_policy.enforce`/`org_policy.org` (default off, enforce без org — ошибка загрузки); доменные deny требуют QUIC-capability, IPv6-правила — IPv6-capability, иначе отказ. PR [#85](https://github.com/rheic/sandboxes-daemon/pull/85) (`v0.0.48`): background policy sync в daemon по защищённым настройкам `policy_sync.url/org/public_key_file/token_file/interval` (all-or-none, default off, интервал 30s..24h, default 5m); token только из 0600-файла, не из флага и не в логах; один startup-синк + jittered periodic loop (single-flight, cancellation при shutdown), ошибки redacted и не трогают сохранённый bundle; TLS-only, redirects refused, system trust store. Тесты: 17 top-level в #84, 22 функции/30 подтестов в #85, оба PR — полный зелёный CI. Остаётся: filesystem/mcp/secret org-правила, org-allow, offline last-known-good за пределами expiry, CLI/API-видимость и on-demand trigger, token в host vault, Windows ACL для token-файла, custom CA, multi-tenancy.

**Two-VM isolation matrix — 2026-11-08.** Пройдена изоляция на одном daemon: sandbox A с `allow udp:h3.example.test:18443` и `fd72:6865:6963:1::2/128:18444`, sandbox B без правил. A: HTTP/3 200 `quic-h3-ok` и IPv6 HTTP 200 `v6-http-ok`, audit allow в A; B: DNS refused / connection refused, audit deny в B, host-счётчики не изменились (13/2/2). Обратный контроль (правило у B): A deny без контакта host, B получает 200, счётчики 17/3/3. Изоляция подтверждена: отдельные gateway socket/config/audit inode и по одному gvproxy на sandbox, rule ID A отсутствуют в B и инвертируются после reverse, audit sandboxId не пересекается (A 16/0, B 0/4), разные ULA и neighbor-таблицы, на host нет fd72-состояния. Evidence `/private/tmp/rheic-two-vm-20261108-evidence` (70 файлов), `SHA256SUMS` `6f08582e25df7cf475a3775ca4eb1eed63aa1e5a235512033b26daeacb704b32`, README `3889ea8e842eb31e32399164a2119f65c11067bd166789f9cd369ddcc0ad6671`. Registry cross-VM в этой матрице не перезапускался; цитируется прежнее owned-VM P-04/P-05 vsock evidence (`/tmp/rheic-p05-owned-vm-vsock-final-20261106.log`, SHA-256 `1e3ee33c40a35b10d5fe1cfb66df1c1c9a278ca4ac5ec5b92e3622efd34f8414`). Наблюдение (не изоляция): после свежего RA default route гостя исчезал примерно через 20 с и не обновлялся; в owned-лабе это обходилось статическим маршрутом. Запущено отдельное investigation/fix (RA lifetime/refresh) — до результата это known issue IPv6-capability, не влияющий на default (capability off).

**Rust/bindings evaluation — 2026-11-08.** Зафиксирован [ADR-0007](docs/ADR-0007-rust-components.md) (proposed) с измеренной оценкой: извлечение runtime-компонентов в Rust сейчас не рекомендуется. Ключевые числа (macOS 27.0, M3 Max, Go 1.27.3, rustc 1.99.1): Go `ParseClientInitial` 12,1–12,6 µs/op (137 KB, 57 allocs), оптимизированный Go fast path 3,7 µs/op (6 KB, 54 allocs), Rust direct 3,0 µs/op, Rust через cgo 3,2 µs/op (272 B, 2 allocs), тривиальный cgo-вызов 19,5 ns. Rust быстрее текущего Go в ~3,9×, но лишь в ~1,2× быстрее оптимизированного Go, а доминирующая стоимость — 128 KiB аллокации реассемблера, устранимые в Go. По кандидатам: QUIC/TLS parsing — не извлекать (оптимизировать Go), network policy engine — не извлекать (per-packet FFI), Cedar/org policy — не линковать в daemon через cgo (offline/sidecar — отдельное решение), registry/OCI, image layers, crypto/keys, CLI/TUI, sandbox runtime — не извлекать. Фазы при изменении критериев: Phase 0 Go-оптимизация, Phase 1 offline Rust tooling, Phase 2 условный Rust QUIC staticlib только после провала измеренного SLO и полных cross-platform/SBOM/fuzz гейтов, Phase 3 после 1.0 и независимого review. Риски: второй toolchain, Windows MSVC/ARM64 cross-build, `panic=abort`/unwind через C ABI, crates.io/build.rs supply chain; не измерены p99 под реальной нагрузкой, Windows/Linux сборки, notarization, Miri/ASan и Cedar evaluation. Артефакты PoC: `/tmp/rheic-rust-adr`, хэши в Appendix A ADR.

**M7 upgrade/rollback на released binaries и guest provenance — 2026-11-08 (вторая волна).** Закрыт upgrade/rollback-гейт реальными релизными бинарями (не только unit-тестом миграции): daemon `v0.0.43` создал schema v1 в изолированном state, затем `v0.0.46` мигрировал БД до v2 (`org_policy_bundles`), сохранил синтетическую строку sandbox и сделал backup `sandboxes.db.pre-v1-20261108T143346Z.bak`; после миграции `v0.0.43` отказался открывать БД с явной ошибкой «database schema is newer than this daemon: database version 2, daemon supports 1; restore the backup created before the upgrade». Логи `/private/tmp/upgr-test/{old1,new1,old2b}.log` SHA-256 `0adaa5a1b2a5476205265e97c2eaf18b0f6b2d1efc3df302a0fae2d3446ac83b` / `b39cb346a3c60e1656d563ecb4928ec644a36baafcb0fa34934183db31066bd3` / `7c9a8112df9b98c4cd5ed397c4067bfc8f7e642156810959b4ea19386b7c4f3b`. Для guest добавлен tag-triggered release-workflow (PR [#10](https://github.com/rheic/sandboxes-guest/pull/10)) и выпущен `v0.0.5`: pinned container, ancestry check, linux/amd64+arm64, SBOM, checksums, SLSA provenance и SBOM-attestation; версия стала `var` для `-ldflags -X`. Проверено на этом Mac: 6 assets, `SHA256SUMS` совпал, `gh attestation verify` подтвердил SLSA provenance (2 subject). Это закрывает последний неподписанный module artifact (libraries закрываются Go module sum + SBOM).

**IPv6 routed egress, QUIC gate, self-hosted MVP и registry live matrix — 2026-11-08 (вторая волна, macOS/arm64).** Закрыты четыре пункта из предыдущего остатка; публичные capability по-прежнему выключены, parity не заявляется.

- **IPv6 routed egress, runtime PR [#34](https://github.com/rheic/sandboxes-runtime/pull/34) → `v0.0.27`, test-hardening PR [#35](https://github.com/rheic/sandboxes-runtime/pull/35) → `v0.0.28` (production-identical patch, финальный SHA-256 `2c9bd341f4d11008ea198a29832557c93c0ed8e4a3555688af6415cc3c894d0b`), gateway PR [#23](https://github.com/rheic/sandboxes-gateway/pull/23) → `v0.0.17`.** `parseNATTable` принимает IPv4/IPv6 пары (IPv4-mapped нормализуется, битые строки игнорируются, а не превращаются в zero address); gateway рендерит явное host-services отображение `fd72:6865:6963:1::2 → ::1` только при `IPv6Enabled` — это не default NAT66. TCP forwarder для direct-правил дозванивается до NAT-цели до завершения guest handshake, поэтому отсутствующее отображение даёт reset, а не пустое соединение. Live owned VM: v6 domain allow + AAAA → HTTP 200 `v6-egress-ok`, wrong SNI → `tls-name-denied`, no-allow → deny, v4/v6 isolation; evidence `/private/tmp/rheic-ipv6-live-20261108/evidence-20261108` (SHA-256 `9e28de11a4f88b11d583680c2bbdc6a095edcc8143b135611b3807e57e9c370f`). Не заявляется: default NAT66, global IPv6 egress, two-VM matrix.
- **IPv6 CIDR admission, daemon PR [#83](https://github.com/rheic/sandboxes-daemon/pull/83) → `v0.0.46`.** `Service.IPv6Enabled` (default false) включается только при `--ipv6-experimental` и настроенном патченном gvproxy; `normalizeRules`/`validateRuleCIDR` принимают v6 CIDR только при capability, иначе прежняя fail-closed ошибка. Live owned VM: `fd72:6865:6963:1::2/128:18443` allow через create и через policy mutation → HTTP 200 `v6-cidr-ok` + audit allow; v6 deny → `denied-by-rule` без контакта fixture; v6 allow не авторизует v4 и наоборот; no-allow deny. Evidence SHA-256 `01067ba3a9eaac27aa6130441b154c09e6d6fb581c3bb2cf34de720f0d1490c4`.
- **QUIC capability gate, gateway PR [#22](https://github.com/rheic/sandboxes-gateway/pull/22) → `v0.0.16`, daemon PR [#76](https://github.com/rheic/sandboxes-daemon/pull/76) → `v0.0.44+`.** `policy.Capabilities`/`ValidateEnforcementWith` (zero value fail-closed), `Config.QUICEnabled`/`SetQUICEnabled`, daemon `--quic-experimental` (acceptance only; старый gateway → fail-closed ошибка). **Live QUIC-матрица пройдена** на owned VM сборками из тегов (runtime `v0.0.28`, daemon `v0.0.46`, CLI `v0.0.41`): guest HTTP/3 handshake через control plane с `allow udp:h3.example.test:18443` → HTTP/3 200 `quic-h3-ok`, host fixture получил Initial и SNI, audit `protocol=quic action=allow`; wrong SNI/absent SNI → deny `unmatched-domain`/`classification-failed` без контакта host; synthetic Retry/0-RTT → `no-response`; QUIC v2 → HTTP/3 200; no-allow → DNS refused; IPv4/IPv6 UDP default deny; без `--quic-experimental` daemon отклоняет правило. Evidence `/private/tmp/rheic-quic-live-20261108-evidence`, `SHA256SUMS` `e58b0442443d6df42f8263032308b30324245713298c33d8026244ddf9bd678f` (44 файла). Не заявляется: literal UDP/443 (macOS bind privilege), полные Retry/0-RTT handshakes, live ECH, two-VM matrix, routed global IPv6.
- **ADR-0003 self-hosted MVP, api PR [#20](https://github.com/rheic/sandboxes-api/pull/20) → `v0.0.22`, daemon PR [#75](https://github.com/rheic/sandboxes-daemon/pull/75), [#79](https://github.com/rheic/sandboxes-daemon/pull/79), [#80](https://github.com/rheic/sandboxes-daemon/pull/80), [#81](https://github.com/rheic/sandboxes-daemon/pull/81) → `v0.0.44`/`v0.0.45`.** RBAC: protected strict-JSON credentials file (0600, regular file, без symlink), роли `admin`/`reader`, SHA-256 + constant-time сравнение по всем записям, 401/403, startup-отказ на пустые/битые/дублирующиеся/короткие токены. Audit export: `GET /v1/orgs/{org}/audit?limit=&after=`, bounded JSON (`events`, `nextCursor`), default 100/max 500, org isolation. OIDC: опциональные all-or-none флаги, allowlist RS256/EdDSA, `iss`/`aud`/`exp`/`nbf`, HTTPS JWKS с bounded cache, `org`/`role` claims, cross-org 403, токены не логируются. Policy sync: `internal/policysync` + store schema v2 (`org_policy_bundles`, forward-only migration + backup), TLS fetch, локальная canonical Ed25519 проверка по pinned ключу, expired/cross-org/bad-signature отказ, strictly-newer (equal — идемпотентный no-op, older — отказ и в клиенте, и в SQL). Остаётся: multi-tenancy, применение synced policy к sandbox (org deny пока не enforced в runtime), offline last-known-good, SIEM export, interactive OIDC login/revocation, policy-sync operation/retry.
- **Registry live redirect/multi-realm, daemon PR [#82](https://github.com/rheic/sandboxes-daemon/pull/82) → `v0.0.46`.** Live matrix нашёл реальные дефекты: challenge использовал `realms[0]` вместо realm из upstream, а guest helper авторизовал CONNECT только к registry host, поэтому второй realm/CDN был недоступен. Исправлено host-side: broker probe-ит trusted upstream, парсит challenge по allowlist, кеширует realm per repository (5 мин, ≤256), меняет Basic→Bearer на хосте, выдаёт гостю synthetic token endpoint `/__rheic/registry-token`, следит за allowlisted redirect (≤5, loop-check, CA) на хосте. Live owned VM: private pull и push с новым layer — PASS, realm1 = 0 обращений, 307 follow, evil redirect/realm → guest 502 без контакта, unconfigured host → 403, revoked → 401, guest credential scan чистый. Evidence `/private/tmp/rheic-registry-matrix-20261108-evidence` (SHA-256 `c8ac83250732f984f8ef3f80fd3363d6e02c17710abd893c47ea8bc3dab0ebe0`, 37 файлов). Ограничения: только exact DNS host + upstream 443 (нет IP literals/кастомных портов), одна VM без cross-VM deny.

Не закрыто и не заявляется: live QUIC-матрица через control plane, routed global IPv6 (нужен реальный upstream v6), two-VM IPv6/registry isolation, registry custom ports/IP literals, применение org policy к sandbox, multi-tenancy, Windows WHP (отложен), macOS notarization (нет Developer ID), независимый внешний security review.

**IPv6/QUIC candidate datapath + self-hosted preview — 2026-11-08 (macOS/arm64).** Влит и выпущен релизный поезд ADR-0003/0004/0005; публичные capability по-прежнему выключены, parity не заявляется.

- **gateway PR [#20](https://github.com/rheic/sandboxes-gateway/pull/20) → `v0.0.15`.** Добавлены `Config.IPv6Enabled`/`SetIPv6Enabled`, рендер `stack.ipv6Enabled`, цели `guest-ipv6:` для `[::1]`-публикации, гейт IPv6 CIDR-правил и IPv6 host-forward (без capability — явная ошибка), отказ неоднозначных IPv4-mapped префиксов (`::ffff:0:0/95`, `::ffff:192.0.2.0/120`), UDP domain-policy остаётся fail-closed до появления проверенной QUIC-capability. Тег `v0.0.14` не опубликовал assets: release-job падал на `git fetch` с `dubious ownership` в контейнере; исправлено PR [#21](https://github.com/rheic/sandboxes-gateway/pull/21) (`safe.directory`), `v0.0.14` остаётся без assets, релиз переиздан как `v0.0.15` (7 assets). Проверено на этом Mac: `sandboxes-gateway-darwin-arm64` SHA-256 `c3a3bbef8f928324a997db9fb311a2de556cdf9e69bbed2cef9e1e129f5139d6`, `SHA256SUMS` `50170f72a2eaccfc80aae056991b557477ccb05ed23db04fefb4bf78c33075eb`, `gh attestation verify` подтвердил SLSA provenance для тега `v0.0.15` (run `42455805352`, commit `0fd2ac9`). Логи и артефакты: `/private/tmp/gw-rel-verify`.
- **runtime PR [#33](https://github.com/rheic/sandboxes-runtime/pull/33) → `v0.0.26`.** Pinned gvproxy patch теперь содержит candidate-код: guest ULA/RA, policy DNS/AAAA, IPv6 CIDR matching, SNI-binding для v6, `guest-ipv6:` publish, QUIC v1/v2 Initial parsing с domain UDP policy и отказом Retry/0-RTT/coalesced/ECH. Прежний патч не применялся к pinned `0b0819c174331f5b86d96db3ab7aad7dd126078e`: в нём были export-subst `pkg/types/version.go` и `tools/vendor/**`. Патч пересобран из чистого pinned-clone; проверено `git apply` на свежем clone, `go build ./cmd/... ./pkg/...` и race-тесты `./pkg/types ./pkg/services/dns ./pkg/services/forwarder/... ./pkg/virtualnetwork`; manifest SHA-256 патча `ee5a9d8675864d936596ca5fbcc554fb761e19031ed7ffb97dad8a58559c4157`. QUIC fuzz 30s: 19,955,640 executions, `/private/tmp/rheic-quic-fuzz-20261108.log` SHA-256 `e04c0bf07d8188e495f2cc297782c51e1929ceca57e217bde70f6826cc472cbc`; Retry/0-RTT live probes дали `no-response` (fail-closed), хэши `396aee9b36c2bbd3fac05ac2cb7ed735442fe7c0a60550b0673d1348c8679788` / `edf2e1a49ef3cbf147c702cac69a7503d99bda9eccde83eddc573524df25c31c`. IPv6/QUIC остаются кандидатным datapath: gateway не рендерит `ipv6Enabled` без capability, control plane отклоняет UDP domain-правила.
- **api PR [#19](https://github.com/rheic/sandboxes-api/pull/19) → `v0.0.21`.** OpenAPI-preview self-hosted control plane: подписанный policy bundle, NDJSON audit ingest, healthz; без OIDC/RBAC, sync и multi-tenancy.
- **daemon PR [#70](https://github.com/rheic/sandboxes-daemon/pull/70), [#71](https://github.com/rheic/sandboxes-daemon/pull/71), [#72](https://github.com/rheic/sandboxes-daemon/pull/72), [#74](https://github.com/rheic/sandboxes-daemon/pull/74) → `v0.0.43`.** #70 добавляет acceptance-only `--ipv6-experimental`, который через тип-ассерт включает gateway-capability и fail-closed падает на старом gateway; #71 добавляет synthetic-контроли redirect allowlist, второго realm host/path, cross-origin bearer stripping и фиксит выбор realm при token exchange; #72 добавляет `rheic-server` (TLS-only, SQLite, Ed25519, bounded bodies, backup перед миграцией) с каноническим форматом подписи (домен-сепаратор, length-prefixed, строгий порядок ruleId, UTC; duplicate JSON members/сюррогаты/non-canonical Base64 отклоняются) и pinned test vector; #74 поднимает api `v0.0.21`/gateway `v0.0.15`/runtime `v0.0.26`, собирает `rheic-server` в release assets и чинит `safe.directory`. Все PR прошли полный зелёный CI (12 jobs, включая Windows build/test), merged squash. Тег `v0.0.43` опубликован tag-workflow `42456547093`: 17 assets, включая `sandboxesd-*` и `rheic-server-{darwin,linux}-{amd64,arm64}`; `SHA256SUMS` (`bdc9495a65614b4a3de5d84557d8d6a7c1a887ac78bc0c3ac1298886d7bf16f3`) и SLSA provenance (`gh attestation verify` для 8 subjects) проверены на этом Mac, `rheic-server-darwin-arm64` SHA-256 `f6c3cb4dd58fbe57227db3b3120f7799387796dcfcc2e6ba5cd885cd8c2b6a8f`. Артефакты: `/private/tmp/daemon-rel-verify`.
- **Live IPv6 (owned VM, экспериментальный флаг).** Гость получил ULA `fd72:6865:6963::/64` через RA/SLAAC, default-deny v6 подтверждён, host `[::1]` publish вернул тело контролируемого fixture после neighbor learning. Логи: `/private/tmp/rheic-ipv6-ra-publish-20261108.log` SHA-256 `2638ba44211bcc43216b7308f5244e80fb5f3685fea07bb51dfb7a07665c77de`, `/private/tmp/rheic-ipv6-live-20261108/final-publish-body.txt` `83f46881f643c538bb30e7b69937ba4405da3d04f60e8e6f8e413a2e5f368ee5`, headers `198332c4a1725a4fe0fe3cdbd4cd3a762f6944ca75edd749fe71f5af5408c3fc`, default-deny `621eb43978a2aece82fe9edc8d06391dabb02e2a90091ab0a10831724565e75c`, neighbor-prime `b7604bf4b9d655d6cf8fbccc279dc7015ab1d1f79f5a56de6f1e7e87cbccd4eb`. Это не routed v6 egress: AAAA/SNI allow/deny, mixed-family bypass и two-VM матрица не проверены; первая публикация до neighbor learning может не отвечать.

Не закрыто и не заявляется: routed IPv6 AAAA/SNI allow/deny и двух-VM матрица, QUIC live classification через control plane (UDP domain rules отклоняются), registry live redirect/multi-realm матрица, self-hosted policy sync/OIDC/RBAC/audit export, Windows WHP (отдельный прогон, отложен владельцем), macOS notarization (нет Developer ID), независимый внешний security review. `v0.0.14` gateway остаётся тегом без release assets; используйте `v0.0.15`.

**Registry + IPv6 phase 1 — 2026-11-07.** ADR-0006 закрыт live acceptance: private pull/push через broker, unconfigured host deny, sandbox без allow → fail-closed, revoked credential → 401, guest без credential; релизы runtime `v0.0.25`, daemon `v0.0.37–v0.0.41`. Начата ADR-0004: CLI `v0.0.41` принимает IPv6 CIDR, bare IPv6, `[v6]:port` и IPv6 `policy check`; daemon `v0.0.42` оставляет capability-гейт fail-closed с явной ошибкой «IPv6 network rules require an IPv6-capable runtime». Datapath (ULA/RA, policy v6, AAAA, SNI binding), QUIC и self-hosted MVP ещё не реализованы. Решение владельца: Windows WHP — отдельный прогон, сейчас не делаем.

**Release checkpoint — 2026-11-07 (после security checkpoint).** Закрыты два последних открытых PR и выпущены релизы:

- **runtime PR [#31](https://github.com/rheic/sandboxes-runtime/pull/31) → `v0.0.24`.** Fail-closed IPv6 egress: IPv6 CIDR-правила отклоняются, IPv6 destination дропается до policy allow, policy-path AAAA возвращает SERVFAIL без binding; deny-all UDP/443 сохранён. Все 12 CI jobs зелёные; live owned VM подтвердил TCP allow positive control, deny TCP/443 и UDP/443 с audit, IPv6 `Network unreachable`.
- **CLI PR [#54](https://github.com/rheic/sandboxes-cli/pull/54) → `v0.0.40`.** Remote MCP host-vault заголовки: `rsbx mcp add` принимает placeholder-ссылки, `rsbx secret service` выдаёт ключ `mcp:SERVER:PLACEHOLDER`; значения секретов не уходят в SDK RPC. Зависимость — опубликованный SDK `v0.0.20` (`c961a81`, валидация host-vault ссылок), поэтому прежняя запись о блокировке на неопубликованный SDK больше не действует. Версия CLI поднята до `0.0.40`, diagnose-фикстура выводится из версии сборки.
- Оба PR rebased на актуальный main и merged после зелёного CI; post-merge main CI зелёный (runtime и CLI). Открытых PR ни в одном модуле не осталось.
- **HTTP L7:** pinned `sbx v0.50.1` документирует только host/port, явно игнорирует URL path и не имеет `policy check http`; HTTP method/path не входит в подтверждённый контракт. Зафиксировано в PLAN и RE; runtime HTTP-path поведение не проверялось и не заявляется.

Остающиеся release-гейты: M7 signing/provenance/attestation для всех таргетов, upgrade/rollback, независимый внешний security review, Windows WHP runtime, authenticated registry broker (realms/redirects), QUIC classification, полная IPv6-поддержка. Cloud/governance по-прежнему blocked на выделенном tenant.

**M7 upgrade/rollback и signing — 2026-11-07 (macOS/arm64).** Закрыты два гейта, которые можно проверить на этом Mac:

- **Upgrade/rollback, daemon `v0.0.36` (PR [#55](https://github.com/rheic/sandboxes-daemon/pull/55)).** Store теперь ведёт `PRAGMA user_version`, отказывается открывать БД, записанную более новым daemon (`ErrSchemaNewer`), и перед миграцией делает `VACUUM INTO` backup с правами `0600`. Тесты: миграция legacy-схемы с backup, отказ для новой схемы, восстановление backup поверх БД (rollback). Release: daemon `v0.0.36`.
- **Signing/provenance, daemon `v0.0.36` и CLI `v0.0.40`.** Добавлены dispatch-workflow `release.yml`: сборка darwin/linux amd64+arm64, `SHA256SUMS`, CycloneDX SBOM, загрузка в существующий release, `actions/attest-build-provenance` и SBOM-attestation. Проверено на Mac: `gh attestation verify` подтвердил `https://slsa.dev/provenance/v1` для `sandboxesd-darwin-arm64` и `rsbx-darwin-arm64`, скачанные checksums совпали с assets. Workflow daemon — PR [#56](https://github.com/rheic/sandboxes-daemon/pull/56), CLI — PR [#55](https://github.com/rheic/sandboxes-cli/pull/55) (merged after the tag, assets attached to `v0.0.40`).

Остающиеся release-гейты: signing/attestation для gateway/guest (libraries api/core/sdk закрываются Go module sum + SBOM), **macOS notarization невозможна на этой машине — нет Apple Developer ID identity** (`security find-identity` = 0), независимый внешний security review, Windows WHP runtime, authenticated registry broker (realms/redirects), QUIC classification, полная IPv6-поддержка. Cloud/governance по-прежнему blocked на выделенном tenant. Ни один из этих пунктов не заявляется закрытым.

**ADR-гейты и установка — 2026-11-07 (macOS/arm64).** Для крупных блокеров зафиксированы проектные решения и снят один практический:

- **Self-hosted governance, ADR-0003.** Cloud/governance больше не формулируются как «blocked on tenant»: целевая модель — self-hosted `rheic-server` (OIDC, подписанный policy bundle, audit sink, SQLite/PostgreSQL), публичный SaaS опционален. Это снимает внешнюю зависимость; остаётся реализация MVP.
- **IPv6 datapath, ADR-0004.** Зафиксирован дизайн: guest ULA + policy v6, AAAA через policy upstream, SNI-binding для v6, capability flag, deny-wins, матрица v4/v6/dual-stack. До реализации — прежний fail-closed.
- **QUIC classification, ADR-0005.** Зафиксирован дизайн: разбор Initial (RFC 9001), SNI из ClientHello, UDP domain-policy, deny для Retry/0-RTT/ECH, audit protocol=quic. До реализации порт-level deny сохраняется.
- **Установка без ручного подтверждения.** CLI `scripts/install.sh` (PR [#56](https://github.com/rheic/sandboxes-cli/pull/56), merged): проверка `SHA256SUMS` + SLSA provenance через `gh attestation verify`, ad-hoc codesign, удаление `com.apple.quarantine`, атомарная установка в `~/.local/bin`. Проверено на этом Mac с релизом `v0.0.40`: checksum и provenance подтверждены, установленный `rsbx` печатает `v0.0.40`, Gatekeeper не вмешивается. Это не notarization (Apple Developer ID на машине нет), но путь установки не требует ручного approval.
- **Registry.** ADR-0006 закрыт по live acceptance 2026-11-07 (macOS ARM64, controlled TLS registry: Bearer challenge, Basic token endpoint, registry и token на одном host, self-signed CA через `registry_private_ca`). Подтверждено: private `docker pull` и `docker push` через host-vault broker; unconfigured host → Forbidden; sandbox без allow-правила → fail-closed 502; удалённый credential → 401; в guest нет credential-строк; CA bundle установлен helper'ом. Для этого выпущены runtime `v0.0.25` (helper запускается root'ом ради vsock; агентские exec сохраняют image user) и daemon `v0.0.41` (CA setting, same-host realm dispatch, repeated scope для push, non-fatal CA bootstrap). Открытым остаётся только live-матрица redirect/multi-realm и independent security review; parity не заявляется. Evidence: `/private/tmp/rheic-registry-live-20261107`, fixture `/private/tmp/rheic-registry-fixture`.

Не закрыто и не заявляется: независимый внешний security review, Windows WHP runtime, live authenticated registry (нужен ADR-0006), реализация ADR-0003/0004/0005/0006, macOS notarization (нет сертификата). Следующий порядок: ADR-0006 live acceptance с controlled registry → IPv6 implementation → QUIC parser+policy → self-hosted control plane MVP.

**Security completion checkpoint — 2026-11-07.** Daemon #51 identity transport and gateway #16 stale-socket recovery are merged. MCP remote API/SDK/CLI and daemon #52 are merged (daemon squash commit `aae378f`, CLI allowlist setting PR #53 squash commit `132f34c`). Daemon #52 resolves each fresh dial, rejects any DNS answer set containing non-public addresses, and dials a checked IP while retaining URL hostname TLS verification; the exact host allowlist is wired from protected `settings.toml` through daemon config and `rsbx settings set mcp.remote.allowedHosts`, with empty configuration fail closed. Focused live TLS fixture, mixed-address deny control, configured/revoked host tests, and CI run `42358411365` passed all daemon jobs; CLI run `42358446200` passed all jobs. The preceding Windows cleanup failure was fixed by daemon PR #53, merged as `e1e6d2e` after its green 12-job CI run `42357646182`. The stderr flake root cause was the `exec.Cmd.Wait`/pipe-reader ordering race; bounded synchronized writers and waiting for Windows resolver Job Object descendants are merged in daemon `e1e6d2e`; the regression test passed `-race -count=500` (10,000 paired checks) on macOS and all daemon CI jobs are green. Raw test log `/tmp/rheic-secret-source-flake-500-20261107.log`, SHA-256 `5d04223d8165c259049e210cd3861c532f6834fbffa3336f666eb5dc14e1e065`. Host-vault-backed remote MCP header references are merged in SDK #19 (`c961a81`) and daemon #54 (`f0d1f76`); PR CI and post-merge main CI passed (`42360108269`, `42360107994`, `42360529972`, `42360542852`). Daemon main CI now attests its Linux arm64 proxy helper and SBOM, but release artifacts for all modules/targets are not yet signed or attested. CLI #54 is green but remains open because standalone CLI builds use tagged SDK dependencies and the needed SDK tag is prohibited until M7 release gates pass. A local macOS/arm64 owned Linux VM is now bootable with pinned nerdbox v0.2.5 artifacts. Fresh Linux guest `uname -m` reported aarch64 and `rsbx exec` passed. On the same guest, a controlled host HTTP endpoint passed an explicit TCP allow positive control; deny-all rejected external TCP/443 and UDP/443, with matching gateway audit records; IPv6 egress failed `Network unreachable`. This proves the tested fail-closed IPv4-only path, not full IPv6, QUIC protocol identification, authenticated registry brokering, or Windows WHP. Docker Hub guest pull and unauthenticated controlled-registry cross-VM push/pull have now passed; host-vault credentials, private-registry authentication and redirect/realm enforcement remain unverified. The earlier UTM Debian VM limitation remains relevant to that UTM image only; the new Linux VM uses local containerd/libkrun on macOS. macOS race suites pass for all eight modules; fresh Linux CI `Test` passed for the current source heads of all eight modules (API `42348484524`, core `41673177389`, gateway `42350293143`, runtime `42244961386`, guest `41700705848`, CLI `42360107757`, SDK `42360529972`, daemon `42360542852`). Clean-room Go builds and deterministic CLI/daemon binary hashes were verified on macOS and recorded in `/tmp/rheic-m7-cleanroom-20261107/manifest.txt` (SHA-256 `ea187fe4a3b55c749b907267aafa575a64c2862040118e54cac256635b979c33`). M7 upgrade/rollback and release signing/provenance remain open. The external security-review package is prepared for handoff; independent external review remains open and cannot be self-closed. See [docs/SECURITY-REVIEW-2026-11-07.md](docs/SECURITY-REVIEW-2026-11-07.md).

**Local Linux VM + egress acceptance — 2026-11-07.** Built pinned nerdbox v0.2.5 kernel/rootfs on macOS/arm64 and booted uniquely named owned sandboxes through the isolated containerd 2.4.2 + libkrun 1.19.6 daemon. Guest kernel `6.12.44`, `aarch64`; marker `VM_BOOT_OK`. GVProxy pinned commit `0b0819c174331f5b86d96db3ab7aad7dd126078e`, binary SHA-256 `be4760888571eaf73483620a6e460bd04d83ebe646572b78f28f3647295bcda4`; runtime policy patch SHA-256 `4c20e583410b9b4b8c79893d616ed52434a29739c3ede1961224d25b987e2671`. The change is in runtime PR [#31](https://github.com/rheic/sandboxes-runtime/pull/31), head `a2abd2f`; all 12 required CI jobs passed in run `42384550670`, review/merge remain pending. Kernel/rootfs hashes `689128e1d1ed14e7d04a8d1155f4a30a69f5324580376034bf1e81eb74c74c81` / `bb7b4ba4df5047d67d0af0ffc9c92b891d8553d4c78a30c14219d079dd003cc3`. Controlled TCP positive audit `/private/tmp/rheic-vm-acceptance-20261107/run/gateway/positive-vm-20261107-01.audit.jsonl` SHA-256 `47e4b5e6ca6b27bd013e84a670a0397ad04e868e452300c3fbdf35436efcc0d0`; deny-all TCP/UDP audit `/private/tmp/rheic-vm-acceptance-20261107/run/gateway/policy-vm-20261107-01.audit.jsonl` SHA-256 `084890dd487a9944efd8855f2552b8a128ce58a2baabfb37e885d246e519ba90`. The v2 gateway patch now explicitly rejects IPv6 CIDR rules, drops IPv6 destinations before policy allow matching, returns SERVFAIL for policy-path AAAA queries, and preserves default-deny UDP/443; targeted upstream race suites passed. This blocks the standard QUIC UDP/443 path but is not QUIC classification. Pinned `/opt/homebrew/bin/sbx` v0.50.1 (`ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`) help exposes only network host/port checks, explicitly ignores URL paths, and has no `policy check http` command; captured output `/private/tmp/rheic-vm-acceptance-20261107/sbx-policy-help.log`, SHA-256 `88ba261b196823b59c713d123ed5f70300e9cfbc916934587f114bb35a62cbb4`. HTTP method/path filtering is not part of its documented policy contract. Runtime HTTP-path behavior was not probed and is not claimed. Public Alpine ARM64 was pulled from Docker Hub into isolated host containerd, and Docker Hub guest pull plus unauthenticated controlled-registry push from VM A and same-digest pull from VM B passed. The controlled image digest was `sha256:f4b19df7be257c50f5e10d3b0b4e263e88334b5bf35e900ecd749e834db2de7b`; raw push/pull logs SHA-256 `701c6ef4a27ed21ce22bce3178629714fc60cfb908486d2477cf2c35cbf976c9` / `0be317afd7ead8c0021043cd16d1fa7f23a020590a75cf7a8b7a9ecb28e5205a`; gateway audit hashes `f06f7c5e1ed65c730fac3dfb45a4c2a01e588bebc3bbb28da40a3b5808898187` / `f37a1a306859c9e72562e3d2c15278a2c559645c6fa36c998b86ee9dced73558`. This is unauthenticated controlled-registry and cross-VM image-transfer evidence only. Authenticated host-vault broker/realm behavior, Windows, and M7 signatures/upgrade/rollback/external review remain open. Reproduction assets and logs are under the listed `/private/tmp/rheic-vm-acceptance-20261107/` directory; only owned sandboxes and the temporary host endpoint were used.

**P-13 environment lifecycle merge — 2026-11-07.** CLI PR [#49](https://github.com/rheic/sandboxes-cli/pull/49) was rebased on current main (`0790ea4d4884ccaffd4d6654e4a708f247e547d6`) and merged as `cc74301b9fc00f3d0de652f2b1195615627df2dc`. Post-merge CI run `42377058033` passed all 11 jobs, including Windows build/test, race, lint, vulnerability scan, and SBOM. Fresh standalone macOS race tests, vet, tidy, strict lint (0 issues), govulncheck (no findings), formatting, and three 30-second fuzz targets passed. Evidence logs and hashes are in `/tmp/rheic-env-lifecycle-20261107/`. This closes the CLI implementation slice for `env create/run/exec/rm`; it does not establish owned-VM behavior or complete P-13. Credential bindings, prune, full schema/kit/host-command integration, reconciliation, live VM acceptance and same-version Docker runtime parity remain open. Docker `sbx v0.50.1` has no `env apply` or `env ls`; we retain the observed command set. CLI PR #54 for MCP vault headers remains open: CI is green, but standalone CLI resolution still points to SDK `v0.0.20`, which predates the merged SDK implementation. Publishing the needed SDK tag is still behind M7 release gates; merging this dependency-incompatible CLI change would break standalone builds.

**UTM owned-VM access probe — 2026-11-07.** Started and stopped only the project Windows ARM64 VM `DDA9995F-B755-4C79-9C42-B818B383FB2B` (`Quoiner-Prod-Windows-ARM64-20261103`). UTM reported it started, but IP discovery failed with OSStatus `-2700` because the QEMU guest agent is absent; guest command execution therefore could not run. The VM was stopped after the probe. This is an environment/tooling blocker, not Windows WHP acceptance evidence. Prior Linux UTM attempts have the same missing-agent limitation; live registry and cross-VM acceptance remain unverified.

**M7 follow-up — 2026-11-07.** The daemon legacy-schema migration test passes freshly on macOS/arm64 under `GOWORK=off go test -race -count=1 ./internal/store` (raw `/tmp/rheic-m7-store-upgrade-20261107.log`, SHA-256 `d7f85877f0516db2bffce2d7ecd765d7521300a08ee9f6c48ce0253dbb5dfec2`). This covers old-schema data preservation during forward migration only; it does not cover old/new daemon binary upgrade and rollback. The CLI README also confirms `make dev-bundle` is state-only unless a containerd socket and runtime assets are explicitly configured. No product guest runtime artifacts are currently wired through that default bundle, so this build path cannot produce live VM evidence.

**MCP + OAuth refresh metadata — 2026-11-07.** Смержено и протегировано с письменным approval владельца: локальные MCP stdio контракты и вызовы — API `v0.0.18` (PR #16), SDK `v0.0.18` (PR #16), daemon #49 (fail-closed stdio manager, trusted approval), CLI #50 (`rsbx mcp`, approval terminal проверяется до резолва host-команды; fix Windows Test). Presence-only refresh metadata для `AccountService.Status` — API `v0.0.19` (PR #17, `refresh_present`/`refresh_coordinated`), SDK `v0.0.19` (PR #17, `AccountCredentialStatus`/`StatusDetail`), daemon #50 (`VaultSink.HasRefreshToken` с clear полезной нагрузки, `Service.AccountRefreshMetadata`; локально race/vet/strict lint, в CI один flaky `TestCommandSourceHidesProviderErrorsUnlessRequested` в servicesecrets на ubuntu, воспроизвелся только в первом прогоне и зелёный при rerun — не связан с изменением, требует отдельного разбора), CLI #51 (`rsbx diagnose` показывает координацию refresh). Все merge-only через зелёный CI. Остаются открытыми: MCP remote/OCI transports, VM identity transport для broker (требует решения владельца по security-контракту), gateway stale-socket/run-dir adversarial races, независимый security review и M7 gates.

**P-13 аргументные ресурсы — 2026-11-06.** CLI PR [#43](https://github.com/rheic/sandboxes-cli/pull/43), commit `7e5d168`, теперь ограничивает суммарный объём `--env-args-file` и `--env-arg` восемью MiB и количество значений — 20 000. Это закрывает неограниченное накопление множества небольших входных файлов внутри статического preview; regression tests проверяют оба лимита. `GOWORK=off make check test lint vuln`, `go mod tidy -diff`, Windows/amd64 build и test-package compile прошли. 30-секундный `FuzzParseArgumentValues` завершился после 12 929 649 executions; лог `/tmp/rheic-p13-env-args-bounds-fuzz-20261106.log`, SHA-256 `a379a7dd800ce2130d2cfc4d5150d2856683feb4fd6bed2ccbf565e7113b8b95`. CI run `42233593858` прошёл все 11 jobs, включая Windows Test/Build, vuln/SBOM и lint. PR открыт без ревью. Это ограничение входов, не runtime parity; весь P-13 остаётся частичным.

> Текущее имя организации и бренда — **Rheic**, canonical CLI — **`rsbx`**. Переименование восьми Go-модулей завершено и опубликовано под `github.com/rheic/*`; исторические записи ниже сохраняют исходные имена и evidence без переписывания.

> Текущее состояние на 2026-11-06: последние опубликованные module tags по GitHub — API `v0.0.15`, core `v0.0.11`, gateway `v0.0.13`, runtime `v0.0.22`, SDK `v0.0.15`, daemon `v0.0.32`, CLI `v0.0.34`, guest `v0.0.4`. Это inventory тегов, не повторный standalone test matrix. Свежая проверка всех восьми `origin/main` выполнена 2026-11-06; два найденных `govulncheck` findings в runtime/daemon воспроизведены на текущих `main` и устранены только в PR branches обновлением `klauspost/compress` до `v1.20.2`. PRs runtime #30 / daemon #46 CI-green, но ожидают review; опубликованные main/tags остаются затронуты до merge и выпуска новых tags. Другие открытые PR без review: API #14 (dynamic secret source contract, API `v0.0.16` не опубликован), runtime #29, daemon #45 (security-sensitive), CLI #42 и CLI #43. CLI #43 (`aa9bfdd`) также проверяет объявленные `args` (`default`/`required`, enum, RE2 pattern), поддерживает precedence `--env-args-file`/`--env-arg`, однократную `${{ env.args.NAME }}` подстановку и `${{ env.projectDir }}`/`${{ env.fileDir }}` по любым YAML-значениям, YAML-типизацию unquoted scalar, redaction preview и bounded two-pass parsing с SHA-256 change check. Совокупный объём аргументных файлов и CLI значений ограничен 8 MiB, число значений — 20 000; preview отслеживает интерполяцию args и скрывает затронутые metadata-поля. CI run `42236268906` прошёл все 11 jobs для актуального head `aa9bfdd`, включая Windows, lint, vuln и SBOM; предыдущие checkpoints также зелёные. PR review ожидается. Apply/lifecycle, kits, state reconciliation и runtime parity остаются открыты. Upstream gvproxy PR [#765](https://github.com/containers/gvisor-tap-vsock/pull/765) остаётся открытым и требует upstream review. Windows runtime не подключён к production `runtime.Backend`, Linux KVM не квалифицирован; независимый security review, signatures/provenance, clean-room rebuild, upgrade/rollback и полный platform parity остаются открытыми. Детальный план остатка: [docs/EXECUTION-PLAN.md](docs/EXECUTION-PLAN.md).

> Security review follow-up: host-to-guest copies whose source is identified inside a workspace now use an `os.Root`-anchored traversal; hard-linked files and absolute symlinks in this path are rejected. A local concurrent symlink-swap test, CLI command race tests, vet and strict lint passed; cross-platform and broader adversarial validation remain open. Live policy changes persist desired rules and unknown state before reload; a reported reload failure attempts to stop the VM and gateway. The gateway supervisor watches an owner lease; the patched gvproxy independently watches a supervisor lease. Local macOS live tests passed for normal lifecycle/reload, owner kill, supervisor kill while the owner remained alive, and rejection of the older gvproxy binary. Runtime, gateway and daemon race tests, vet and strict lint passed in the local workspace. The previously failing upstream DNS tests now use a controlled resolver and ephemeral port; 39/39 Ginkgo cases and three additional DNS tests passed under `-race`. This validates fixture-based forwarding, not external system DNS. `GOWORK=off` gateway tests passed, but daemon compilation failed: its tagged core/runtime/API dependencies do not contain the uncommitted workspace changes and go.sum is incomplete. Full VM fault injection, cross-platform behavior, tagged module releases and independent security review remain open. Do not treat either security gate as closed.

> Raw evidence: `/tmp/klorq-lease-review.Z9bO8N/live-tests.log` SHA-256 `4d24d14bf04b559b6c3bc47a2c7d8e4347a3200e74ef529744af839f8588bc5f`; `upstream-tests.log` SHA-256 `aaa3cbcdc793433079d107654336d2ae71092207a3fcd2c9b1bc9642a4db2e3a`; `daemon-independent-tests.log` SHA-256 `1e767010c95d3de15301b19d4a0805c7c0f48a8b3e01bf10e0bce4393daf0ea7`. The experiment used owned short-lived gateway processes, not a VM.

> DNS recheck: `/tmp/klorq-dns-review.w8aQBn/dns-verbose.log` SHA-256 `37785883ab88e3630364587b2c19ad9565daa35e3734fea2d8d19237d4ef0e62`; combined upstream race output `upstream-race.log` SHA-256 `579dde12eb06b3b91ee2796d1fe8d08494b1d41bacd4add08844f225aca80cb4`. The source patch and manifest hash were updated; the DNS fixture uses documentation addresses and no external lookup.

> Review follow-up: `cp` uses nonblocking source opens on supported Unix platforms and rejects special files, including a FIFO reached through a followed symlink. Fresh CLI race suite, vet and strict lint passed; Linux ARM64 cross-build passed. Selected test count 1, raw `/tmp/ksbx-review-fifo-20261031.log`, SHA-256 `1ea0ae966960fa248dfb3be23b6c7eeba459910a588ccc5f6ec2d5f1a38e919d`. Policy mutations use a new atomic RPC under the sandbox lifecycle gate; the legacy full-replacement RPC is rejected. One concurrent revoke/add race test passed; raw `/tmp/ksbx-atomic-policy-review.log`, SHA-256 `84fd299fcebc4a1319eafe761f9a8f38410e0260fe9d578d3fd899dacfb0f2ce`. API, daemon, CLI and SDK race, vet and strict lint passed. SDK conversion rejects invalid network fields instead of truncating or dropping a deny rule; selected test output `/tmp/ksbx-sdk-conversion-review.log`, SHA-256 `5b208fccd6c9bbab962d92a7509a1a92a830f69e799681bbbf8dcda7ac4791e4`. Atomic policy migration is a breaking contract change requiring major-version release and independent security review. Enforcement/diagnostic conformance remains open.

> The unused gateway `policy.Evaluate` placeholder now always denies when no engine is configured; it is not an authoritative policy-check implementation. CLI `policy check` still simulates stored rules locally and must not be described as a gateway decision. A gateway-backed check and shared enforcement conformance are still required before closing the review finding.

> Release train, 2026-10-31: the nine module PRs were marked ready, merged, and tagged in dependency order. Published releases: API `v0.0.3`, core `v0.0.4`, gateway `v0.0.3`, runtime `v0.0.6`, SDK `v0.0.4`, daemon `v0.0.7`, CLI `v0.0.6`. Each merge produced a green independent `main` CI run; SDK/daemon/CLI were validated against published API/SDK tags with `GOWORK=off`, no `replace` in module manifests. `policy check` was corrected to evaluate a single IPv4 destination and to default an empty rule protocol to TCP, matching gateway enforcement; daemon tests now isolate account logout from host keychain availability, and invalid deny rules are rejected rather than silently dropped. M7 product gates (macOS+Linux suite, SBOM/NOTICE, signatures, upgrade/rollback, independent security review) remain open; module releases are not a full Docker Sandboxes parity claim. Review cleanup 2026-10-31: локальные незакоммиченные снапшоты в `sandboxes-runtime`, `sandboxes-gateway` и `sandboxes-cli` проверены против `origin/main` и сброшены как полностью перекрытые merge-ами release train (единственное уникальное содержимое — README-заметка TUI — восстановлена в `quoiner/sandboxes-cli#2`); локальные `main` приведены к `origin/main`; уникальные изменения остались только в `sandboxes-guest` (CI pin, PR `quoiner/sandboxes-guest#1`). Локальный `modules/go.work` development replacement сохранён.

Дата: 2026-10-30. Статус: **единый исполнимый план**, не отчёт о готовности. Объект исследования: Docker Sandboxes `sbx v0.50.1` на macOS 27.0 ARM64. Консолидированные результаты реверс-инжиниринга: [docs/REVERSE-ENGINEERING.md](docs/REVERSE-ENGINEERING.md). Правила проекта и агентов: [AGENTS.md](AGENTS.md).

Рабочие практики coding-агента, адаптированные из изученного `agentic-playbook` (2026-11-02), зафиксированы в [docs/AGENTIC-WORKFLOW.md](docs/AGENTIC-WORKFLOW.md). Единым долговременным источником статуса и следующей работы остаются этот план и [docs/EXECUTION-PLAN.md](docs/EXECUTION-PLAN.md); отдельный kanban не заводится.

Разрешение владельца задачи на изучение установленной версии, использование результатов в Rheic и распространение Rheic зафиксировано в этом плане. Ограничения: не извлекать и не публиковать чужие секреты/персональные данные, не копировать проприетарный код или брендинг, использовать synthetic credentials и контролируемые endpoints.

**Цель продукта: Rheic — функциональный клон Docker Sandboxes без запланированных различий в пользовательском поведении.** Сценарии, грамматика, значения по умолчанию, ограничения, ошибки, состояния и lifecycle должны совпадать с документированным и проверенным `sbx` на соответствующей платформе и версии. Текущее имя CLI — `rsbx`; `sbx` остаётся именем Docker Sandboxes. Проприетарный код и брендинг не копируем; внутреннюю архитектуру реализуем самостоятельно. Совместимость заявляем только после одинаковых проверок на одной платформе. Все текущие расхождения — незавершённые требования, а не целевые особенности Rheic.

## 1. Что считается готовым

«Полный перенос» — покрытие **всех документированных пользовательских возможностей и наблюдаемого поведения** Docker Sandboxes в local, cloud и governance scopes. Проприетарные внутренности не копируются; подтверждённые дефекты baseline документируются и сравниваются отдельно, без автоматического исключения из оценки совместимости. Для каждого требования ведутся три независимых статуса:

Требования `AGENTS.md` к изоляции и approval остаются обязательными: если доказанное поведение `sbx` с ними конфликтует, фиксируем блокирующее противоречие и получаем решение по security-контракту; расхождение остаётся открытым и не становится принятой особенностью. Исторические PoC и прежние проектные предпочтения не подтверждают совместимость нового модульного продукта.

- `research`: `documented` | `observed` | `unknown` | `documented-defect`
- `implementation`: `absent` | `partial` | `implemented`
- `validation`: `not-run` | `pass` | `fail` | `blocked`

`verified-parity` — не статус строки, а результат общего fixture на Docker baseline и Rheic на одной платформе с сохранённым evidence. Отсутствие runner/tenant/credentials = `blocked`, не `pass`.

## 2. Текущая правда

| Блок | Состояние | Доказательство |
|---|---|---|
| Rheic CLI + containerd/nerdbox VM | implemented | `rheic/`, historical E2E |
| Mountless/direct workspace + cp | implemented subset | E2E; fresh Docker baseline mountless recheck |
| IPv4 TCP/UDP egress policy, revision, audit, revoke | implemented (PoC gateway) | gateway v2 evidence |
| TCP publish create-time | implemented | manual/E2E |
| Docker Engine в Rheic guest | implemented (opt-in `--docker` profile); security validation open | Opt-in privileged profile (CAP_SYS_ADMIN/NET_ADMIN/NET_RAW), ext4 `/var/lib/docker` volume, image-label auto-detect, dockerd restart on start and volume-link validation are on `main` (daemon/runtime PRs #11/#12/#14/#33; verified in source). Live E2E on historical released tags passed (`docker info`, `docker run hello-world`, stop/start, cleanup). The former broad rootfs cgroup/capability patch is removed and must not be reintroduced without ADR. Guest-only cgroups/least-privilege analysis, isolation negative tests, 27+-layer images (этап 8), broader image matrix and independent security review remain required; nested Docker is not the default profile. |
| Registry pulls/auth в microVM | partial; Docker Hub scoped pull and push protocol implementation on feature branch | synthetic TLS forward broker covers private pull, manifest push, blob upload/finalize/cancel, pinned authorities, scope checks and deny controls; standalone daemon gates pass. Owned-VM acceptance, other registries, live domain-policy and same-platform `sbx` comparison, independent review and M7 remain open; do not claim production parity |
| Docker baseline | observed pass | 29.7.2 overlayfs; pull/run/build/compose; no host socket |
| Secrets | partial; P-04 backend, daemon service and CLI acceptance passed on feature branches | released daemon remains fail-closed; isolated owned-VM tests passed controlled request, cross-VM denial, broker loss/restart, token rotation, daemon Create/Stop/Start/Exec/revoke/Delete and CLI secret/run/exec/stop/start/revoke/rm and owned-daemon SIGKILL/recovery; host OS/power crash cleanup, OAuth account token expiry/refresh lifecycle, independent security review, formal PR review and release remain pending; owned runtime process-group loss/recovery is covered by new acceptance below |
| Install and account sign-in | partial | Docker distributes an installable macOS package; `qsbx login` supports Docker device OAuth and validated `--username`/`--password-stdin` PAT login, with `qsbx logout` handling owned local credentials. Rheic has a local workspace dev bundle, but no released installer; live Docker authorization/browser parity is unverified. |
| TUI dashboard | partial | `rsbx tui` is a read-only SDK client with Rheic terminal mark; interactive parity, accessibility and cross-platform terminal behavior remain unverified |
| OAuth/MCP/clone/templates/kits/env/agents | partial | Env CLI PR #49 merged (`cc74301`), post-merge CI green; P-13 live parity remains open. MCP remote + host-vault API/SDK/daemon changes are merged and released (SDK `v0.0.20`, CLI `v0.0.40`). Production trusted approval provider and MCP policy enforcement remain blockers. Details below. |
| Windows WHPX runtime | partial scaffold | protected QEMU pipe/process owner exists on a feature branch; backend, guest services, workspaces, disk lifecycle and native Windows VM validation remain open |
| L7/IPv6/DNS/TLS/QUIC bypass | partial: IPv6 routed egress and QUIC policy validated behind disabled capabilities | runtime v0.0.27/v0.0.28 (ULA/RA, AAAA, v6 matching, SNI, host-services v6 NAT) with live v6 CIDR/domain matrix; live QUIC HTTP/3 allow + wrong/absent SNI + Retry/0-RTT + v2 controls; no HTTP L7/CONNECT, no global IPv6, literal UDP/443 not claimed |
| Cloud/governance/audit/RBAC | partial: self-hosted single-node preview | `rheic-server` (TLS-only SQLite, canonical Ed25519 bundles, RBAC admin/reader, bounded audit export, optional OIDC/JWKS) and fail-closed policy sync storage (schema v2); synced policy not applied to runtime, no multi-tenancy or SIEM export |

Ключевое различие: Docker baseline в cached `docker/sandbox-templates:codex-docker` полностью прошёл `docker info`, `pull`, `run`, `build`, `compose version`; это **не** доказывает, что Rheic guest engine это умеет. В Rheic остаются cgroup/capabilities/unshare, registry DNS/policy и credential broker.

## 3. Пробелы, которые план обязан закрыть

1. Rheic nested Docker: capabilities/crun, `unshare`, storage/network profile и registry через policy. Целевой пользовательский default — как у проверенного `sbx`; unsafe patch удалён. Guest-scoped profile, доказательство минимальных capabilities и negative isolation tests необходимы до включения совместимого поведения.
2. Durable control plane: daemon, SQLite, operation journal, reconcile, idempotency, crash recovery; текущий JSON+flock этого не даёт.
3. Credentials: keychain, sentinel proxy, TLS/redirect/DNS binding, OAuth/PKCE/refresh/revoke, registry auth; host-only guarantee только для поддерживаемых механизмов.
4. MCP: remote/local stdio/OCI, static/dynamic, OAuth/headers, policy/revoke, host process lifecycle, SSRF.
5. Clone/Git: RO source, private clone, git-daemon, remote/refs, host config/hooks safety.
6. Templates/kits/env: v1/v2/v3, sets, signatures/provenance, persistent volumes, sbxenv plan/approval/stale plan.
7. Network: domain/wildcard/TTL/CNAME/rebinding, HTTP L7, CONNECT/TLS, IPv6, UDP/QUIC/DoH bypass, upstream proxy/PAC/SOCKS, dynamic ports.
8. Agents/UX: 11 adapters, models/GPU, skills, settings, TUI, SSH/editor integrations.
9. Governance/audit: org policy distribution, Cedar/effective policy, approvals, audit search/export/SIEM, sign-in enforcement.
10. Cloud: API/SDK, auth/RBAC, tenant isolation, TTL/autoResume, volumes/snapshots/images, streams/files/ports/SSH, move, quotas/billing/DR.
11. Cross-platform/release: Linux KVM, Windows WHP, packaging/signing, SBOM/license/provenance, independent security review.
12. Evidence: нет полного fault matrix, IPv6 positive control, L7/TLS tests, cross-platform suite, cloud tenant tests.

## 4. Целевая архитектура

```text
CLI/TUI (Cobra + tcell v3; dashboard is a separate client view)
  │ local gRPC over Unix socket / named pipe
  ▼
rheicd (control plane)
  ├─ operation journal + SQLite + reconciler
  ├─ runtime adapter (containerd Go client → nerdbox/libkrun)
  ├─ network supervisor (gateway, policy, DNS, proxy, ports)
  ├─ credential broker (keychain, OAuth, injection)
  ├─ MCP gateway
  ├─ OCI/templates/kits/env resolver
  └─ audit/telemetry
       │ vsock/TTRPC or guest RPC
       ▼
guest init/agent (Go, Linux)
  ├─ private Docker Engine/containerd
  ├─ exec/PTY/files
  └─ workspace mounts
```

Host trust boundary: VM, host gateway/proxy, keychain, MCP stdio, lifecycle hooks. Guest root недоверенный; host Docker socket не монтируется. Все network paths проходят через host-controlled datapath; TSI не используется как production default.

## 5. Модульная структура Go 1.27

Требование: **один модуль = один отдельный git-репозиторий**. В продукте нет `replace`; локальная разработка нескольких репозиториев использует `go.work` в отдельном workspace-каталоге (не в релизном корне), CI собирает по semver-тегам. Каждый модуль имеет `go 1.27` и pinned toolchain; зависимости фиксируются в `go.mod/go.sum`, лицензии — в SBOM.

### 5.1 Базовые модули

Восемь модулей на старте. Всё остальное — пакеты внутри них, пока не появится отдельная граница деплоя, trust boundary или релизного цикла.

| Репозиторий/модуль | Ответственность | Зависит от |
|---|---|---|
| `github.com/rheic/sandboxes-api` | protobuf, OpenAPI, generated Go, version/capability, typed errors. Только контракт, без бизнес-логики. | protobuf/runtime |
| `github.com/rheic/sandboxes-go-sdk` | официальный Go SDK: typed sub-clients, auth, retries, idempotency, operations/wait, streams, pagination, fake client. | api |
| `github.com/rheic/sandboxes-core` | домен и сценарии: lifecycle, state machine, operation journal, workspace rules, policy model, порты. Без SQLite/containerd/HTTP/os/exec. | api |
| `github.com/rheic/sandboxes-runtime` | containerd/nerdbox, VM lifecycle, workspace mounts, OCI images, templates, kits. Реализует порты core. | api, core |
| `github.com/rheic/sandboxes-gateway` | policy enforcement, DNS, TCP/UDP, HTTP/CONNECT/TLS, audit, revoke; отдельный процесс. На старте здесь же credential injection. | api, core |
| `github.com/rheic/sandboxes-daemon` | composition root: локальный gRPC API, SQLite/migrations, operation journal, reconciler, супервизор, MCP. Секретов в открытом виде не хранит. | api, core, runtime, gateway |
| `github.com/rheic/sandboxes-cli` | binary `rsbx`: CLI + TUI, `rsbx run`, completion, JSON/YAML, diagnostics. Только через Go SDK. | go-sdk |
| `github.com/rheic/sandboxes-guest` | guest init/agent, exec/PTY, files, Docker bootstrap. | api (guest subset) |

Правила зависимостей:

- `api` не зависит от SDK/core/daemon/runtime.
- `go-sdk` зависит только от `api`; не импортирует `core`, `runtime`, `daemon` и не содержит бизнес-логики.
- `core` определяет порты; `runtime` и `gateway` их реализуют. `core` не импортирует адаптеры.
- `daemon` — единственная точка сборки доменных сервисов; циклы запрещены.
- `cli`/TUI используют только `sandboxes-go-sdk`, не внутренние пакеты daemon.
- `guest` не импортирует host-only keychain/cloud.
- TUI runtime: **`github.com/gdamore/tcell/v3`**, фиксировать стабильный release tag. Не использовать Bubble Tea. Виджеты/dashboard реализовать в `sandboxes-cli` как тонкий rendering/input слой над SDK; не добавлять второй control plane. Проверить Linux/macOS/Windows terminal behavior и accessibility в conformance. `github.com/rivo/tview` не выбран: его release page отмечает v0.42 как alpha; `tcell` даёт прямой зрелый terminal runtime и не навязывает framework/event model.
- Один модуль не «знает» о другом через `internal`; публичные контракты только в `api` или явно версионированных пакетах.
- SQLite store, credentials/keychain, MCP и OCI/templates/kits на старте — пакеты внутри `daemon`/`gateway`/`runtime`, а не отдельные репозитории.
- Ломающие изменения = major tag; совместимость проверяется generated API и contract tests.

### 5.2 SDK family: правила и границы

SDK — отдельный продукт, а не «тонкая обёртка над gRPC». Ориентиры: Docker публикует OpenAPI и один официальный TypeScript SDK для cloud, остальные языки используют REST; NVIDIA OpenShell генерирует несколько SDK из protobuf, добавляет curated-слой и testkit. Rheic использует гибрид: **local — Go SDK, cloud — OpenAPI + TypeScript SDK, остальные языки — по спросу**.

Обязательные правила:

1. **Один source of truth.** `sandboxes-api` содержит `proto/local/v1`, `proto/guest/v1`, `openapi/cloud/v1.yaml` и generated Go. Generated-код не редактируется руками; CI проверяет отсутствие drift.
2. **Два слоя.** Generated raw client + идиоматичный curated SDK. Публичный API SDK не светит protobuf-типы; для необёрнутых RPC есть явный `Raw()`/`raw` escape hatch.
3. **Только клиент.** SDK делает auth/token refresh, retries, idempotency, operation wait/watch, stream reconnect, pagination, typed errors, fake client. Он не принимает решений о policy, не ходит в SQLite/containerd/keychain и не дублирует домен.
4. **Dogfooding.** CLI/TUI и future native UI обязаны использовать `sandboxes-go-sdk`; если SDK неудобен CLI, он неудобен внешнему пользователю.
5. **Local и cloud раздельно.** `sandboxes-go-sdk` — local daemon (gRPC/Unix socket). Cloud SDK — отдельный контур (HTTPS/OpenAPI); не тащить tenant/quota/billing в локальный клиент.
6. **Версионирование.** SDK semver, проверка API version/capabilities, совместимость с daemon/cloud, migration note при breaking change, отдельный release workflow.
7. **Уровни поддержки.** Tier 1: Go сейчас, TypeScript для cloud позже. Tier 2: Python/другие generated-клиенты по спросу. Tier 3: community. Официальный SDK = codegen + tests + docs + release + поддержка.
8. **Новый SDK только по trigger.** Реальный потребитель + стабильный spec + conformance suite. Не создавать язык «на всякий случай».
9. **Именование.** `sandboxes-go-sdk`, `sandboxes-cloud-ts-sdk`, `sandboxes-python-sdk`. Общий `sandboxes-sdk` без языка запрещён, иначе непонятно, local это или cloud.
10. **Conformance.** При появлении второго SDK — `sandboxes-conformance` с общими fixtures: create, exec stream, errors, pagination, auth, files, policy. Каждый SDK проходит один и тот же набор против fake gateway.

Позже, по явному trigger:

| Репозиторий | Trigger |
|---|---|
| `sandboxes-cloud-ts-sdk` | web UI / editor integrations / M8 |
| `sandboxes-cloud-go-sdk` | публичный Go-клиент к cloud, автоматизация |
| `sandboxes-python-sdk` | реальный Python-потребитель, Tier 2 |
| `sandboxes-conformance` | появился второй официальный SDK |
| `sandboxes-cloud` | M8, отдельный control plane |
| `sandboxes-governance` | M9, org policy/audit |
| `sandboxes-credentials` | credential broker стал отдельным процессом/релизом |
| `sandboxes-mcp` | MCP gateway стал отдельным сервисом |
| `sandboxes-store` | появился второй потребитель SQLite |
| `sandboxes-testkit` | fixtures нужны трём и более репозиториям |

### 5.3 Локальный `go.work` (`modules/`)

Локальные checkout-ы модулей лежат в `modules/<repo>`; каждый подкаталог — отдельный git-репозиторий. Каталог `modules/` исключён из план-репозитория через `.git/info/exclude`.

На 2026-10-30 `modules/go.work` связывает восемь checkout-ов: `sandboxes-api`, `sandboxes-go-sdk`, `sandboxes-core`, `sandboxes-runtime`, `sandboxes-gateway`, `sandboxes-daemon`, `sandboxes-cli`, `sandboxes-guest`. Это подтверждает только наличие module manifest, не полноту реализации. Ранее подготовленная README-заметка о TUI-runtime (commit `c7ea1a3`) была потеряна при squash-merge CLI-PR и восстановлена отдельным docs-PR `quoiner/sandboxes-cli#2` (ветка `docs/L21-tui-runtime-note`). TUI dependency и реализация ещё отсутствуют.

```go
go 1.27

use (
    ./sandboxes-api
    ./sandboxes-go-sdk
    ./sandboxes-core
    ./sandboxes-runtime
    ./sandboxes-gateway
    ./sandboxes-daemon
    ./sandboxes-cli
    ./sandboxes-guest
)
```

### 5.4 Публичная поверхность Go SDK

```go
package sandboxes

type Client interface {
    Sandboxes() SandboxInterface
    Operations() OperationInterface
    Exec() ExecInterface
    Files() FileInterface
    Policy() PolicyInterface
    Raw() RawClient // escape hatch для RPC без curated-обёртки
    Close() error
}

type SandboxInterface interface {
    Create(ctx context.Context, req CreateRequest, opts ...RequestOption) (*Operation, error)
    Get(ctx context.Context, id string) (*Sandbox, error)
    List(ctx context.Context, opts ListOptions) *Pager[Sandbox]
    Watch(ctx context.Context, opts WatchOptions) (Watch[Sandbox], error)
    Delete(ctx context.Context, id string) (*Operation, error)
}

// Использование:
// sdk, err := sandboxes.New(sandboxes.Config{Socket: path})
// op, err := sdk.Sandboxes().Create(ctx, sandboxes.CreateRequest{Name: "dev"})
// sb, err := sdk.Operations().Wait(ctx, op.ID)
```

Требования к поверхности: доменные типы SDK не являются protobuf-типами; `Pager` и `Watch` не делают скрытых запросов; `Raw()` явно помечен как менее стабильный; fake-реализация `Client` доступна для тестов CLI/TUI без daemon.

### 5.5 Состояние репозиториев (2026-10-29, обновлено 2026-10-31)

Все восемь репозиториев созданы в `https://github.com/QUOINER`, **public**, ветка `main`, стартовый тег `v0.0.1`. Release train 2026-10-31: девять модульных PR смержены и протегированы в порядке зависимостей; каждый merge дал зелёный независимый CI на `main`; SDK/daemon/CLI проверены против опубликованных тегов API/SDK с `GOWORK=off`, без `replace`.

| Репозиторий | Опубликованный тег | Содержание |
|---|---|---|
| `quoiner/sandboxes-api` | `v0.0.3` | protobuf/OpenAPI, generated Go, registry credential RPC, buf drift check |
| `quoiner/sandboxes-go-sdk` | `v0.0.4` | gRPC client, events, typed errors, registry credential service, sessions, policy/ports services |
| `quoiner/sandboxes-core` | `v0.0.4` | lifecycle, journal ports, reconciliation port, workspace/network metadata |
| `quoiner/sandboxes-runtime` | `v0.0.6` | M0 pins/patches + containerd lifecycle + network attach + exec adapters |
| `quoiner/sandboxes-gateway` | `v0.0.3` | per-sandbox gvproxy manager, policy config, verified reload ACK, supervisor lease, registryauth primitives |
| `quoiner/sandboxes-daemon` | `v0.0.7` | SQLite, journal, reconcile, watch, gRPC, runtime + gateway wiring, exec streams, OAuth/PAT account flow |
| `quoiner/sandboxes-cli` | `v0.0.6` | binary `ksbx`: run/create/ls/get/start/stop/rm/wait/exec/cp/ports/policy/prune/diagnose/login/logout/secret/completion |
| `quoiner/sandboxes-guest` | `v0.0.1` | command, guest info types |

Во всех репозиториях есть Apache-2.0 `LICENSE`, `.gitignore`, `.golangci.yml`, `Makefile` и CI workflow (`gofmt`, `go vet`, `golangci-lint config verify`, strict `golangci-lint`, `go test -race`, `govulncheck`). Локальный `go.work` живёт в отдельном workspace-каталоге и не коммитится.

Состояние на 2026-10-30:

- Все восемь репозиториев public; commit author email переписан на GitHub noreply.
- GitHub Actions зелёный для всех восьми модулей; CI проверяет `gofmt`, `go vet`, `go test -race`, strict `golangci-lint`, `govulncheck`, buf contract drift.
- Branch rulesets активны: PR required, status check `go`, запрещены force-push и deletion. Required approvals пока `0`, пока нет второго maintainer.
- `govulncheck` закреплён на `v1.9.0`; `buf`/protoc plugins закреплены в API workflow.
- Local module checkouts лежат в `modules/` и не коммитятся в план-репозиторий.

### 5.5.1 Локальная проверка восьми модулей (2026-10-30)

Среда: Go 1.27.0 darwin/arm64, golangci-lint 2.14.0 и govulncheck 1.9.0 (CI-pinned); Go/tool caches перенесены в `/private/tmp`, dependencies использовались из локального proxy cache; доступ к vulnerability DB заблокирован DNS.

| Проверка | Результат |
|---|---|
| `gofmt -l .`, `go vet ./...` | pass для всех 8 модулей; vet перепроверен с `GOWORK=off` |
| `golangci-lint config verify`, `golangci-lint run ./...` | pass для всех 8 на pinned v2.14.0 с `GOWORK=off`: 0 issues |
| `go test -race -count=1 ./...` | актуальное состояние всех 8 модулей, `GOWORK=off`: 51 test pass, 1 daemon test blocked окружением: `TestRunStartsAndStops` не получил Unix socket; retry с `TMPDIR=/private/tmp` также не прошёл, probe подтвердил `bind: operation not permitted`; остальные daemon packages pass |
| `go mod tidy -diff`, `go list -m all`, `go build ./...` | pass для всех 8, включая повторный tagged dependency path с `GOWORK=off`; после tidy correction в `sandboxes-daemon`, которая находится локально в ветке `fix/M1-daemon-module-tidy`, без commit |
| `go mod verify` | all modules verified для всех 8 с `GOWORK=off` |
| `buf lint`, `buf generate`, `git diff --exit-code -- gen/go` в `sandboxes-api` | pass, generated drift отсутствует |
| CLI smoke | `ksbx help` и `ksbx version` pass (`0.0.5`), daemon не требуется |
| `make runtime-verify` | pass: pinned runtime manifest и patch hashes проверены |
| SBOM/license audit | не запускался: `syft`, `go-licenses`, `cyclonedx-gomod` не установлены; release gate остаётся открытым |
| `govulncheck ./...` | CI-pinned v1.9.0 blocked во всех 8 модулях: DNS не разрешает `vuln.go.dev`; уязвимости не оценены этим запуском |
| Fuzz smoke | добавлены `sandboxes-runtime/internal/manifest.FuzzParseManifest` (ветка `feature/M0-fuzz-runtime-manifest`) и `sandboxes-api.FuzzCreateRequestWire` (ветка `feature/API-fuzz-protobuf-framing`); CI запускает каждый fuzz target в одном package; 30 s runs pass (273,371 и 2,709,587 executions), без crash; остальные запланированные parser/fuzz targets отсутствуют |

CI follow-up (закрыт 2026-10-31): все восемь модульных CI теперь пинят Go 1.27.3 с `GOTOOLCHAIN=local` (см. «Toolchain follow-up» ниже; для `sandboxes-guest` — PR `quoiner/sandboxes-guest#1`). Остаётся открытым: фиксация digest build image согласно AGENTS.md.

Raw check outputs: `/private/tmp/klorq-module-validation-20261030.log`, SHA-256 `802c49771fff794a1dba9aa59b4958294743be097a798f0d6dbe4400b3c278f8`; pinned golangci v2.14.0, tagged mode `/private/tmp/klorq-golangci-2.14-gowork-off-20261030.log`, SHA-256 `5ef685018efd047f3c32c674d6cc8416fc8149db8e99773dfe1cae35853c11ca`; tagged vet `/private/tmp/klorq-vet-gowork-off-20261030.log`, SHA-256 `6e0db55014d6fd1a4ae657cbb69baa4e40cd0d35852f90993fa1e8346415cca9`; govulncheck v1.9.0 `/private/tmp/klorq-govulncheck-1.9-20261030.log`, SHA-256 `098786cec66786295f008f4200408b16bf89c8e82440326e059a436327679337`; final tagged race JSON `/private/tmp/klorq-race-final-20261030.log`, SHA-256 `c918efe5fe4250b672cae4334189592c1c84a18af14511a50c203adbc3f38fa2`; Unix socket probe `/private/tmp/klorq-daemon-socket-probe-20261030.log`, SHA-256 `17ec353fbcfa1357116d0f3d18351855b348638fbc94fd46560e5817375ad4b7`; runtime CI fuzz `/private/tmp/klorq-runtime-ci-fuzz-20261030.log`, SHA-256 `065ac51cc540636caa370c4861605dca3757f11c6743439bfb94efaaaf7f79ee`; API CI fuzz `/private/tmp/klorq-api-ci-fuzz-20261030.log`, SHA-256 `a8fdcab3e5b8e6285168b16ed16c10c8e520ddbce7d4e09ba070110ebb892cdf`; API lint/race/vet/tidy `/private/tmp/klorq-api-checks-20261030.log`, SHA-256 `a41ce1b69d054e4c42dd3963e34c79757ecfb9c9216b16016a2e7a03629c4aa5`. Полный release gate не закрыт: требуется повторить vulnerability scan при доступе к DB, SBOM/license audit и daemon lifecycle/race suite на runner, разрешающем Unix sockets; остальные parser/fuzz targets ещё предстоит добавить по backlog.

Tagged `go mod verify` raw output: `/private/tmp/klorq-mod-verify-gowork-off-20261030.log`, SHA-256 `4361867ffcaa52eefaccd5b36965a45e09425aeecdfb234fd394f394dc6feec6`.

### 5.6 M1 vertical slice (2026-10-29)

Сделано в пяти репозиториях через feature-ветки и PR:

| Репозиторий | Что добавлено |
|---|---|
| `sandboxes-api` | local/guest protobuf, generated Go, buf lint/generate drift check, gRPC/protobuf pins |
| `sandboxes-core` | sandbox/operation persistence ports, operation invariants, journal transitions, unfinished-operation query |
| `sandboxes-go-sdk` | gRPC Unix-socket client, domain mapping, pagination, typed errors, operation wait, event stream, bufconn tests |
| `sandboxes-daemon` | SQLite migrations/store, atomic sandbox+operation writes, service, gRPC server, Unix socket lifecycle, startup reconcile, watch stream |
| `sandboxes-cli` | create/ls/get/start/stop/rm/wait commands via SDK |

Local end-to-end scenario прошёл на macOS ARM64:

```text
create dev           -> operation done, sandbox stopped
ls                   -> one sandbox
start <id>           -> sandbox running, generation 2
stop <id>            -> sandbox stopped
rm <id>              -> sandbox deleted
get <deleted id>     -> not_found, exit 1
```

Это **не** M1 complete: reconcile и watch добавлены, но ещё нет exec/PTY, runtime adapter, полной crash-matrix и recovery на каждом checkpoint. Runtime/gateway/guest пока остаются скелетами.

Pre-release проверки на 2026-10-29 прошли для всех восьми модулей с `GOWORK=off`: `gofmt`, `go mod tidy` без diff, `go vet`, `go test -race`, `go build`, `golangci-lint`, `govulncheck`. E2E: create/start → kill -9 daemon → restart → state `unknown`, затем force delete. GitHub Actions для всех восьми модулей прошёл успешно.

M2.1: в `sandboxes-runtime/ctr` добавлен первый lifecycle adapter — pinned `ctr`, image pull, detached nerdbox run, task start/stop/delete, workspace bind mount. `Capabilities.Network=false`, exec/PTY/snapshots/GPU пока отсутствуют; это осознанный bridge до gateway/Go-client этапов. Команда сборки покрыта unit-тестами, live VM test ещё не добавлен.

M2.2: `sandboxes-daemon` принимает optional `runtime.Backend`; с `--containerd` create/start/stop/delete вызывают runtime adapter, без него остаётся state-only control plane. Добавлены флаги `--ctr`, `--runtime`, `--snapshotter`, `--image`, `--fifo-dir`; lifecycle с fake backend покрыт тестом. Gateway/NIC, exec/PTY и live VM E2E ещё не подключены; state-only E2E продолжает проходить.

M2.3: `sandboxes-gateway` получил `Manager` на один sandbox: default-deny YAML, audit path, revision reload через SIGHUP, TCP forwards, deterministic MAC и nerdbox network annotations. `runtime.Network` пробрасывает gateway attachment в `ctr` adapter; `Capabilities.Network=true` только при наличии gateway. `sandboxes-daemon` принимает `--gvproxy`, `--run-dir`, `--dns-upstream` и использует default-deny adapter. Config/adapter tests проходят; live gvproxy/VM E2E ещё не запускался, потому что в среде нет patched `gvproxy`.

M2.3.1 lifecycle fault handling: runtime creation no longer treats a failed container listing as absence. Stop checks task state and propagates inspection, signal and delete errors; delete checks whether the task exists before deleting the container, so a task already removed by stop does not prevent container cleanup. Daemon force-delete retains the sandbox record on runtime deletion failure and allows a later retry. Local fake-runtime/ctr tests, race, vet and strict lint pass; live containerd/VM validation and concurrency/crash recovery remain open. The legacy exported boolean inspection helpers still cannot represent errors and must not be used for lifecycle decisions.

M2.3.2 cleanup: a failed persistence step after runtime creation now runs bounded cleanup independently of request cancellation and returns any cleanup error. Runtime network rollback after failed create/start likewise uses a bounded non-cancelled context and returns cleanup failures. A fresh isolated macOS state-only CLI/daemon smoke test passed create/list/start/get/stop/remove and verified that its own daemon socket was removed. It did not start a VM or exercise containerd; crash-safe orphan recovery is still absent.

M2.3.3: `ksbx stop --grace` now reaches the runtime through the existing API field instead of being ignored. Zero selects five seconds; SDK rounds positive fractional seconds up, and SDK/daemon reject durations outside 0–3600 seconds. SDK and daemon race, vet and strict lint pass with fake gRPC/runtime controls; this does not establish actual guest termination timing.

M2.3.4: the task-list parser was checked against containerd v2.4.2 source (`cmd/ctr/commands/tasks/list.go`, module sum `h1:p6Qg+xbEz8lvwdhHDx0U469xENvp4LgGBx+E7djXkGw=`): `ctr tasks ls` emits `TASK PID STATUS`. This is a source compatibility check, not a live VM test. Bearer challenge fuzzing passed 30 seconds on Go 1.27.3 (5,667,043 executions); it does not prove registry or gateway parity.

M1 idempotency increment: within one daemon process, concurrent create requests with the same name or non-empty key are serialized without holding a SQLite transaction across VM I/O. Repeating the same effective name/image/workspace returns the original operation; a different request or reuse after sandbox deletion is a conflict. An existing name is rejected before runtime creation. Fixed stripes bound memory but may serialize unrelated requests. Startup holds a nonblocking OS lock on a regular non-symlink `daemon.lock` in the state directory before opening SQLite; a two-process macOS smoke test verified exclusion and reacquisition after shutdown. This coordinates cooperating daemons using the same lock file, but is not protection against adversarial lock-file or directory replacement, and it does not make create crash-safe: runtime creation still precedes the persisted operation. Tests use fake runtime and SQLite; full journal/reconcile work remains open.

M1 lifecycle increment: start/stop/delete for the same sandbox are serialized within a daemon using bounded stripes, and canceled waiters do not reach runtime. If a runtime operation or subsequent persistence fails, daemon attempts to persist `unknown` with a generic error using a bounded independent context; if that write fails both errors are returned. Deleting a potentially running/unknown sandbox requires force. Fake-runtime race tests cover stop/delete ordering and cancellation. Abrupt process loss between runtime changes and state persistence still needs a durable operation journal and full recovery matrix.

M1 shutdown increment: on cancellation the gRPC server attempts graceful shutdown, then forcibly closes active connections after two seconds. A local macOS race test kept a watch stream open, verified shutdown completed and checked removal of the owned socket. This does not prove cleanup of a non-cooperative runtime or guest process.

M1 cleanup increment: gateway-manager cleanup is bounded, occurs before the daemon releases its state lock, and failures are returned instead of silently discarded. A synthetic cleanup failure test confirms both error propagation and lock ordering. Cleanup remains best effort if the operating system refuses to stop a managed process; a durable recovery journal is not yet implemented.

### Docker blockers — security hardening in progress

**M2.4 Docker workload profile:** безопасность: небезопасный nerdbox cgroup/capability patch удалён из manifest. Nested Docker пока blocked; профиль потребует guest-only cgroup namespace/subtree и доказанного минимального набора capabilities. После security review профиль должен обеспечивать тот же пользовательский default, что проверенный `sbx`; временное ручное включение при разработке не считается parity. Acceptance: default как baseline, `unshare`, nested `docker load/run/build/compose`, negative test доступа к чужим cgroups, store persistence, no host socket.

**M3.1 registry path and credentials:** gateway fail-closed отклоняет `Domain` policy (текущий gvproxy patch поддерживает только CIDR), пустой/невалидный CIDR и неподдерживаемый protocol. В `sandboxes-gateway/registryauth` добавлен и протестирован parser Bearer challenge: HTTPS-only realm, exact host/path allowlist, запрет userinfo/query/fragment, duplicate parameter rejection. Добавлены `ksbx login/logout`: пароль идёт через скрытый TTY prompt либо stdin, daemon кладёт scoped запись в OS keychain и не пишет secret в SQLite/log/response; login пока не проверяет учётку и не включает guest pulls. Для контракта требуются последовательные публикации `sandboxes-api v0.0.3` → `sandboxes-go-sdk v0.0.4` → daemon/CLI tags; локально workspace tests используют текущие checkout-ы. Следующий этап: enforcement доменов с защитой прямых-IP/TLS-host обходов; затем controlled Registry v2 verification и host-only broker. Docker Hub contract — отдельная `ksbx login` запись; другие registries — host-only/all-sandboxes/sandbox scope. Секреты не монтировать и не передавать через guest env/argv. Acceptance: controlled fake Registry v2 + HTTPS challenge, public/private pull positive controls, unconfigured registry/realm negative controls, cross-sandbox isolation and revoke, audit without credentials.

M3.1.1 verification: API buf lint/generate/source-hash test, SDK/CLI registry RPC tests, daemon vault + gRPC tests, race and strict golangci/vet/gofmt all pass in the local workspace. Daemon root `TestRunStartsAndStops` remains blocked by this sandbox's denied Unix-socket bind; daemon internal packages pass race. `govulncheck` is blocked because `vuln.go.dev` DNS is unavailable. Native OS-keychain live roundtrip and registry credential verification are not claimed.

M3.1.2 macOS recheck after execution permissions changed: Unix socket bind and daemon lifecycle now pass; `go test -race -count=1 ./...`, `go vet ./...` and strict golangci-lint pass in daemon workspace. Live `ksbx login --password-stdin` with a unique synthetic registry stored a host-only entry; logout removed it, a second logout reported absence, and macOS `security` confirmed the entry was absent. The isolated daemon and temporary state were removed. Registry verification and guest pulls remain unimplemented; this is not a Docker parity test.

M3.1.3: `registryauth.Exchange` adds an isolated bearer token exchange primitive with exact trusted realm and caller-authorized service/scope, no redirects, deadline and bounded response. Local TLS fixture verifies success, scope rejection and redirect denial; gateway race/vet/strict lint pass. It is not wired to guest traffic or keychain, and its caller must provide a TLS-verifying transport and enforce registry/identity policy. No private pull parity claimed.

M3.1.4: daemon credential store can read an exact scoped keychain entry and pass it to the gateway token exchange; a local TLS fixture checks success and denial for another sandbox. Daemon race/vet/strict lint pass in the workspace. This internal method has no runtime or guest caller yet: authorization of caller, verified transport, domain enforcement and proxy integration remain required. Release builds require a new gateway tag and a corresponding daemon dependency update; the current workspace resolves the untagged implementation locally.

M3.1.5: bearer challenge parsing rejects empty query/fragment delimiters, unescaped quotes and control characters. Gateway race tests, vet and strict lint pass. This hardening does not connect the broker to guest traffic.

M3.1.6: gateway derives a pull-only repository scope from a constrained HTTPS manifest/blob GET/HEAD URL and configured authority; invalid paths, authorities and methods fail closed. This is a standalone primitive, not an authorization decision or guest integration. Gateway also validates sandbox IDs before constructing paths and refuses an already existing socket path rather than deleting an unknown resource. Crash recovery and concurrent process ownership still need a race-safe design; stale sockets are not removed automatically. Gateway CI pins Go 1.27.3 after govulncheck identified reachable standard-library advisories in Go 1.27.0; scans with 1.27.3 reported no vulnerabilities. Other modules and their CI toolchains remain to be assessed separately.

M3.1.6 verification: on macOS ARM64, gateway race tests, vet, strict golangci-lint v2.14.0 compiled with Go 1.27.3, govulncheck and a 30-second `FuzzPullScope` run passed. Daemon workspace race/lint also passed with Go 1.27.3; govulncheck found no reachable vulnerabilities but reported GO-2026-6866 and GO-2026-6860 in the required `golang.org/x/net` module (fixed in v0.62.0), outside imported packages. These checks do not establish VM registry pull, gateway process recovery, or released-build security.

M3.1.7: the internal daemon broker derives a pull-only scope from the request URL and configured registry before credential lookup, then validates the trusted realm and challenge. A controlled TLS fixture covers a successful exchange, wrong method/registry/scope/realm, a different sandbox and a subsequent exchange after logout. Bearer tokens remain host secrets; logout prevents future exchanges but does not revoke already-issued tokens. The broker still requires trusted caller identity, network policy and verified transport and is not connected to VM traffic.

M3.1.15 initial implementation snapshot, 2026-11-04: daemon feature branch `feat/P-04-registry-guest-integration` wired Docker Hub pulls into the guest Docker profile through the per-sandbox service channel and a pull-only `dockerd --registry-mirror`. Host-only credentials were excluded; exact sandbox and all-sandboxes grants were selected by trusted lifecycle code. Registry, auth realm, and the single official blob redirect authority `production.cloudfront.docker.com` used HTTPS transports pinned to freshly resolved public IPs and checked against effective sandbox egress policy; bearer authorization was removed on cross-origin redirect. Logout deleted the host credential, so subsequent broker token exchanges failed closed; an already in-flight authorized transfer could finish. Synthetic lifecycle tests covered sandbox-scoped credential selection, mirror startup, host-only exclusion, route persistence and domain-allow/CIDR-deny precedence. Redirect tests covered cross-origin bearer stripping, 304 preservation and unsafe target rejection. Full daemon race suite, vet, strict lint, govulncheck, module tidy and standalone compile passed on Go 1.27.3 darwin/arm64. Raw race output `/tmp/rheic-registry-integration-daemon-race.log`, SHA-256 `0a02fbc9eb9ca9da742b64cf6dbb7a3385095487a05d46d26f7ab174f5878a62`. No owned VM private-image pull was run. The pull-only scope in this snapshot is superseded by the later **Docker Hub auth-forward and registry writes** entry, which adds synthetic-tested push protocol handling; live pull/push acceptance, independent review/release and M7 security review remain open. Pushed as draft daemon PR #42, based on P-04 service-secret PR #41; all CI jobs passed. No release tag or parity claim.

M3.1.8: daemon startup no longer removes an unrecognized existing socket path after a failed liveness probe. It rejects existing files, sockets and dangling symlinks; ordinary shutdown removes the listener's own socket. Stale socket recovery, including adversarial replacement races during shutdown, remains unimplemented and needs an ownership-safe design. This change does not connect guest traffic or change registry access.

M3.1.9: gateway has an opt-in host token transport pinned to an exact HTTPS realm and explicit host-configured IP prefixes. It verifies TLS hostname and certificates, ignores proxy environment, re-resolves on each connection, and dials only a checked resolved IP. Controlled local TLS tests include positive control, disallowed IP, wrong TLS hostname, untrusted certificate, wrong endpoint/Host and changed DNS answer; daemon broker fixture uses this transport. Race, vet, strict lint and govulncheck pass on Go 1.27.3. No production caller selects this transport yet; guest identity, guest network enforcement, revocation, policy distribution and live VM pull remain unimplemented. Prefix configuration must itself be authorized; an overly broad prefix weakens its destination restriction.

M3.1.9 evidence (macOS ARM64, synthetic fixtures): `/private/tmp/ksbx-evidence-pvslwhvi/` holds fresh race output with selected counts gateway=3, broker=2, runtime=5, service=4; SHA-256 respectively `6694eae5808f713fab6e4211f230895bc653004f4e8f2ca533ac4a6de741879e`, `66839241adaec1f410ca25f54a5d4b7c4d120ae52e2cbbec367324a006356d04`, `4bb886214cdc8c5e7476e692fff8eb546e4e7471eb37557ad2e140a0038088ca`, `6731bf4786f72faadd6888b94a47aaf154ee156c2153458c0734d784864c5452`. Daemon's internal pull exchange now accepts the restricted transport type rather than an arbitrary RoundTripper; trusted identity and policy remain the caller's responsibility.

M3.1.10: an internal read-only pull handler now joins the restricted registry transport, scoped host vault and token transport. Synthetic local TLS fixtures cover public and private manifests, dropping guest authorization, cross-sandbox denial, logout, wrong realm/scope, rejected writes and redirects, oversized and truncated responses. The handler is not registered or reachable from a VM: a trusted per-sandbox listener binding and guest Docker configuration are still missing. Its current buffered implementation limits each response to 32 MiB, requires a known content length and allows four concurrent requests per handler, so large or chunked image layers are unsupported. Redirected object storage, production streaming, token revocation and VM isolation remain open; no Docker pull parity is claimed.

M3.1.10 fresh race evidence: `/private/tmp/ksbx-evidence-pvslwhvi/pull-proxy-final.txt` (one selected test, SHA-256 `61c94a4fa2ea96308b61c5513a39f3e0b661dc9455d83763775d9e907d51fb0c`), `idempotency-final.txt` (four, `3759a253ed062724f5986c81643bf38d144bd645f2d6f59da2903d2e76dbd47c`) and `registry-transport-final.txt` (four, `37f9560bd489df46e67f9ce20ed9026376c93c3c3921a38797cbf80f793e0ae6`). `/v2/` probe checks the upstream response and trusted challenge without reading credentials; it does not authorize the guest.

M3.1.11: gateway process ownership now retains `exec.Cmd`, waits/reaps the child, survives cancellation of the completed start request, rejects duplicate starts, and retains tracking when stop or startup cleanup fails. It does not delete a remaining socket of unverified ownership. A fresh macOS ARM64 live process test used patched gvproxy SHA-256 `2d15b9e84aaf854b4a6a04f498636ed88e81748bcfd010731a64dc81192787dc`; one selected test passed, raw output `/private/tmp/ksbx-evidence-pvslwhvi/live-gateway.txt` SHA-256 `b308ae22d9617664c29bfa672a2a3dddba6ab6f5fadba500c2e93d855d47e6c4`. This tests process/socket lifecycle only, not network policy enforcement, VM connectivity, or races with an adversarial actor in the run directory.

M3.1.12: the manager no longer reports policy reload success merely after sending SIGHUP. The pinned gvproxy has no revision ACK and can retain the old policy after a rejected reload, so a reload request now stops the managed gateway and returns `ErrReloadUnverified`; verified reload/revocation remains unimplemented. A live process test verifies the gateway exits and its socket disappears: one selected test, `/private/tmp/ksbx-evidence-pvslwhvi/live-reload.txt`, SHA-256 `70d4fb4f819abb288e58f7b8859fc098d0209291d6ffcdbb608095cda97fbb02`. In-progress startup is waited for within a bounded timeout; adversarial filesystem races and independent enforcement review remain open.

M3.1.13: gateway config and process-log files are opened without following final-component symlinks and checked through their descriptors for regular-file type, private permissions and a single hardlink before writing. Tests verify symlink and hardlink targets stay unchanged, with a regular-file positive control; the live gvproxy lifecycle still passes. This does not establish race-safe resolution of parent directories, resistance to hardlinks added after the check, or safe opening of gvproxy's separate audit file.

**M2.4/M3.1 registry security contract — user selected Docker-compatible behavior on 2026-10-30:** target documented Docker user-visible behavior on local macOS, without claiming identical internal design. Each sandbox has its own persistent Docker Engine and no host Docker socket. A sandbox may use only registry credentials bound to its host-established sandbox identity; guest headers, source addresses, sentinel values and a guest-supplied sandbox name do not establish that identity. Host-only credentials are usable by host template/kit pulls, never by guests; all-sandboxes and named-sandbox grants permit guest registry access according to their scope. The Docker documentation describes both pull and push: a grant to push permits an agent to modify an authorized remote registry. Docker Hub's Docker-account login session is distinct from `docker login`; a Rheic account/provider integration and migration away from the current registry-only `ksbx login` remain unimplemented.

Credential resolution and upstream auth stay on the host, and guest traffic cannot select arbitrary registry, identity, token realm, service or repository scope. The registry host must also pass network policy; upstream TLS certificates and hostname are verified. External auth endpoints require exact explicit HTTPS host/path authorization, with no userinfo/query/fragment; built-in Docker Hub relationships and same-host rules require explicit implementation and tests. All-sandboxes grant timing, named-sandbox updates, logout, already-issued tokens and in-flight transfer behavior must be version-bound against Docker before declaring behavioral parity. In particular, no assertion that Docker never exposes derived tokens follows solely from its statement that stored credentials remain on the host.

Candidate implementation: a host-owned per-VM gateway channel associates requests with the VM through an unforgeable, lifecycle-bound transport identity, then invokes a scoped broker. The transport (dedicated gateway connection, vsock or another mechanism) is **not selected or validated yet**; a listener reachable by the host or another sandbox is insufficient without proven identity and isolation. Registry uploads, resumable transfers, large/chunked layers and allowed object-storage redirects require bounded streaming, backpressure, deadlines, integrity/error propagation and strict redirect destination policy. A pull-only 32 MiB buffered prototype does not satisfy this contract. End-to-end acceptance requires controlled private registry fixtures and two real owned VMs: public/private pull and push positive controls; host-only, cross-sandbox, wrong realm/host/scope and policy-deny negative controls; no credential or token leakage checks; DNS rebinding/redirect tests; large/interrupted/concurrent transfers; lifecycle, restart, revoke and cleanup checks. Independent security review remains required before opening any guest-facing broker.

M3.1.14: gateway has an isolated manifest PUT scope parser producing repository push-only scope and rejecting blob uploads, other methods, unsafe URLs and invalid repository paths. It is not wired to token exchange or transport; the existing transport still rejects all writes. Pull URL validation also rejects opaque URLs and inconsistent raw fragments. Go 1.27.3 race, vet, strict lint and govulncheck pass. Two selected tests: `/private/tmp/ksbx-evidence-pvslwhvi/registry-push-scope.txt` SHA-256 `34b37b069c035927793f04bd339924967442c322d8ea73275b75dc78288c1b12`; 30-second manifest-scope fuzz run, 5,221,617 executions, `/private/tmp/ksbx-evidence-pvslwhvi/fuzz-manifest-push.txt` SHA-256 `f46c0348cbc15a2452ec1c79639e7c2486c777ef96584a018007f4489e494046`. OCI Distribution 1.1.1 specifies upload sessions with registry-provided `Location`, optional query parameters and potentially separate host; safe session tracking and destination authorization remain unimplemented: https://github.com/opencontainers/distribution-spec/blob/v1.1.1/spec.md#pushing-blobs.

**Registry push transport gap — 2026-11-04 (historical, superseded).** Code inspection found that the then-current guest helper rejected HTTP `CONNECT` with 405 (`modules/sandboxes-daemon/cmd/rheic-proxy-helper/main.go`) and the general secret proxy stripped guest `Authorization` before forwarding (`internal/secretproxy/proxy.go`). Docker Hub pull used a loopback Docker registry mirror; this did not establish a host-side HTTPS interception path for `dockerd` push auth. Docker documents push through a host proxy but does not publicly specify its TLS/auth interception boundary. The separate host-side HTTPS credential-injection implementation and synthetic upload tests are recorded below under **Docker Hub auth-forward and registry writes**. The old pull-only scope remains relevant for previously released binaries; it is not the current feature-branch implementation. Push still lacks owned-VM acceptance and independent security review.

M4 OAuth foundation: daemon has internal provider-independent S256 PKCE/state helpers with random transaction values, HTTPS authorization endpoint validation, loopback IP/port redirect validation, duplicate callback rejection and atomic single-use successful callbacks. An isolated code exchange and refresh client sends requests to a host-configured HTTPS endpoint, rejects redirects, bounds response size and checks bearer token type; a successful callback is bound to the client ID, redirect and one code exchange. Tests use a synthetic local TLS provider; daemon race, vet, strict lint and govulncheck pass (two previously reported module-only advisories remain). Fresh five selected tests: `/private/tmp/ksbx-evidence-pvslwhvi/oauth-exchange-refresh.txt`, SHA-256 `a8d4a871fd38e45a34acda2a665dfc01798725be1ce6a0cd4ed547df893d5457`; concurrent replay test also passed 25 race repetitions. This is not an integrated OAuth flow: browser launch, automatic refresh and secure storage, issuer/token-endpoint binding, provider registration and CLI/RPC wiring remain absent; the later L14-OA-04 step adds an internal IPv4 callback listener only. The exchange helper requires the caller to supply an authorized endpoint and TLS-verifying transport; it must not be exposed to untrusted configuration. No Docker OAuth client registration or interoperable Docker account session has been established. Native app guidance: https://www.rfc-editor.org/rfc/rfc8252 and https://www.rfc-editor.org/rfc/rfc9700.

### 5.6.1 OAuth parity plan — L14 / AG / API

**Baseline and scope.** On macOS arm64, original `sbx v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4` help distinguishes Docker account `sbx login`/`logout` from provider `sbx secret set openai --oauth`; the latter is global-only locally. `sbx logout` help says it stops running local sandboxes and offers `--force` to skip confirmation; actual binary runtime ordering is still unprobed. Docker Hub login is a Device Authorization Grant that obtains a Hub PAT, not the loopback PKCE flow used by some providers. Docker CLI source at commit `8c8a77521af82b08bf3499cafb4c0e2e7b024936` confirms its public client ID, Auth0 device/token/revoke endpoints, `openid offline_access`, Docker Hub audience, and Hub `desktop-generate` PAT endpoint. The same public client ID is present in the installed `sbx v0.50.1` binary. This is Docker's client registration, not a Rheic client registration; no Rheic OAuth app is needed for Docker account login. Docker documentation also describes host-side OpenAI OAuth, in-guest Claude login mediated by the host proxy, host keychain and proxy-managed credentials. Cloud account credentials remain a separate product flow. The source of these observations, hashes and caveats are in `docs/REVERSE-ENGINEERING.md` §8. Documentation: https://docs.docker.com/ai/sandboxes/install/, https://docs.docker.com/reference/cli/sbx/login/, https://docs.docker.com/ai/sandboxes/configuration/credentials/, https://docs.docker.com/ai/sandboxes/agents/codex/, https://docs.docker.com/ai/sandboxes/agents/claude-code/.

**Research gates.** Before selecting a Docker account implementation, determine through documented provider registration or authorized controlled probes the permitted public-client registration, exact grant, issuer/endpoints, scopes, callback, renewal and Docker Hub credential exchange. Treat public device-login SDK, `docker login`, and `sbx login` as separate flows until proven equivalent; do not reuse a third-party confidential client secret or assert Docker account support from generic PKCE. For agent providers separately establish permitted client integration, scopes, token semantics and proxy interception; version-pin agents and sandbox images. Without a dedicated test account and isolated own state, do not perform real sign-in/logout or inspect existing keychain entries. No implementation may depend on copying Docker-owned code or branding.

| ID | Requirement and module ownership | Research | Implementation | Validation |
|---|---|---|---|---|
| L14-OA-01 | `sandboxes-cli`: canonical `rsbx login` Docker-account device flow and `rsbx logout`; keep registry credentials under the separately documented registry command with migration and no silent overwrites. Match browser and `--username`/`--password-stdin` modes documented by `sbx`; `--help` exits 0. | partial | partial: Docker public client, browser device OAuth, confirmed logout and validated PAT stdin are wired; one-time-code/Enter handoff is implemented, while live provider parity remains open | synthetic provider/Hub auth and CLI fakes; no real provider |
| L14-OA-02 | `sandboxes-cli` + SDK: provider `rsbx secret set <service> --oauth`, scope/precedence, headless errors; account and provider commands never silently substitute each other. | partial | partial: host OpenAI login/storage, fixed `api.openai.com` OAuth broker, built-in Codex API-key-before-OAuth selection, and interactive secret provider picker work on feature branches; global `secret rm openai` also clears OAuth while sandbox scope remains API-key-only. Docker Kits v2 envelope and nested OAuth declaration subset parse and cross API/SDK, but daemon rejects generic declarations until CONNECT/TLS interception, resource routing, credential-file injection, and scoped vault lifecycle are wired | original `sbx v0.50.1` synthetic kit passes `kit validate --offline`; selector/credentials unit and race tests pass; no generic OAuth runtime parity; independent security review open |
| API-OA-01 | `sandboxes-api`: versioned begin/status/cancel/logout/refresh metadata RPCs, typed machine errors and operation lifecycle; no token/verifier/code in RPC responses or logs. Contract/source-hash tests, compatibility migration and tagged dependency order. | partial | partial: device Login stream, credential-presence Status, blocking Login and Logout; refresh metadata absent | SDK bufconn + daemon fail-closed RPC tests; status exposes presence only, not validity |
| L14-OA-03 | daemon OAuth provider adapters: trusted immutable issuer, authorization/token endpoints, client registration and scope mapping; native auth code + S256 PKCE where provider supports it, device grant only for providers that document it; defend mix-up and downgrade; no guest-provided endpoints or credentials. | partial | partial: PKCE plus bounded Docker device grant, built-in Docker public client, Hub PAT exchange; only trusted daemon config | synthetic local TLS flow; real provider E2E not run |
| L14-OA-04 | Browser handoff and loopback: bind exclusive ephemeral IP loopback before opening browser; exact callback host/path/method, random state, one-shot code, timeout/cancellation, bounded requests, cleanup on every exit; manual URL fallback. | researched | partial: PKCE loopback + macOS browser; device login displays a copy/paste URL and verification code, while PKCE manual fallback remains absent | synthetic callback/device tests; browser not opened |
| L14-OA-05 | Host vault: account/provider/scope namespace, OS keychain, token expiry metadata, rotation and deletion; no secret in SQLite, VM, argv, logs, artifacts or snapshots; fail closed on vault errors. Docker's documented headless Linux fallback is a parity requirement; reconcile any conflict with the host-broker/keychain rules in `AGENTS.md` through an explicit security decision before implementation. | Docker docs partial | partial: OAuth tokens, ownership fingerprint and PAT use native vault; opt-in macOS roundtrip | fake vault pass; earlier macOS synthetic keychain pass; Linux/Windows unverified |
| L14-OA-06 | Token lifecycle: expiry-aware bounded refresh, per-credential single-flight, atomic refresh-token rotation, restart recovery, invalid_grant/revoked handling, no duplicate refresh or secret-bearing errors; distinguish provider revocation from local deletion. | partial | partial: expiry-aware refresh persists rotated tokens and expiry; shared in-process coordinator serializes managers; invalid_grant deletes unusable local tokens while transient failures retain retryable state; account flow is not wired and crash-safe provider rotation is unresolved | synthetic expired/fresh token, rotation/reinit, invalid_grant and transient-failure tests; real provider and process-crash behavior unknown |
| L14-OA-07 | `sandboxes-gateway` + daemon broker: host-established VM identity, allowed service/domain/method/phase and org/local policy, sentinel injection, upstream TLS/DNS/redirect controls, prevent wrong-host/cross-sandbox leakage. Passthrough is separate explicit opt-in with a different guarantee. | partial | Docker Hub pull/push now uses a sandbox-scoped TLS forward broker; general agent OAuth broker and live VM policy still open | synthetic pull/push contract and negative controls pass; owned VM and same-platform `sbx` comparison remain open |
| L14-OA-08 | Agent adapters: Codex host-first login; Claude/other supported agents' guest initiation and callback relay where documented; support multiple sessions without exposing refresh/access tokens, explicitly track exceptions. | docs partial | absent | pinned agent contract fixtures needed |
| L14-OA-09 | Docker Hub integration: use the authorized Docker account session for host template and scoped guest pulls/pushes with registry/network policy, without host Docker socket; map revocation and logout behavior. | docs/source partial | partial: PAT host/all-sandboxes scopes; Docker Hub guest TLS broker implements scoped pull and push methods on the feature branch | synthetic PAT and registry pull/push contract controls pass; no owned VM private-image pull/push or same-platform `sbx` runtime comparison; PR review open |
| L14-OA-10 | Logout/revoke: inspect effective behavior safely; stop only owned affected sandboxes when required by accepted UX, close active streams where enforceable, erase exact owned vault entry, cancel refresh and audit without secrets; report partial cleanup. | help/source partial, runtime unknown | partial: account logout asks confirmation/`--force`; service/OAuth/registry `secret rm` supports tested aliases, target metadata preflight, exact scope invalidation, confirmation and `--force`; no-name `secret rm` has an interactive selector; `--all` inventories supported Rheic credentials; custom-secret removal remains open | CLI fakes + synthetic route-revocation tests + non-mutating target-existence probes; no live credential removal/revocation comparison |
| L14-OA-11 | `sandboxes-go-sdk`: curated typed auth/status API, context deadlines/cancel, fake client and reconnect; no token return by default, no internal daemon imports. | planned | partial: typed blocking Login/Logout, device handoff and credential-presence status; no refresh/watch | bufconn + stream cancellation/status tests; reconnect not applicable to current contract |
| C09-OA-01 | Cloud auth/storage/token scope, billing/test tenant and cloud SDK: independent from local implementation; no claim based on local tests. | docs partial | absent | budgeted test tenant only |

L14-OA-01 local step: `ksbx secret set/rm --registry` now accesses existing scoped registry entries; `ksbx login/logout` and help are separate account commands but return an explicit unimplemented error for actual use. No migration of keychain contents is needed. This does not implement general secret management or Docker's full removal semantics. CLI race, vet, strict lint and govulncheck pass (two module-only advisories); four selected race tests `/private/tmp/ksbx-evidence-pvslwhvi/cli-clone-grammar.txt` SHA-256 `eab6dc3f16e05a382cb22fbd5fa8369ac3482d0558fd3ee0b05b88dd77b977f4`. Fresh local `ksbx login --help` exits 0.

L14 CLI follow-up: `ksbx secret --help` and `ksbx secrets --help` now exit 0, and `secrets` is an alias as in the observed `sbx` help. The help explicitly reports the current registry-only subset; other secret operations remain unimplemented. CLI race, vet, strict lint and govulncheck pass, with the previously recorded module-only advisories. One selected race test: `/private/tmp/ksbx-evidence-pvslwhvi/cli-secret-help.txt` SHA-256 `4309ddf93d0ec1b75c6a3af0f9debd5cd1fd9799d48832b75fde5ec0ecfbb77d`.

L14-OA-04 local step: an internal callback listener binds an ephemeral IPv4 loopback address, checks method, Host, path, transaction-bound redirect and state, accepts one successful response, requires a caller deadline and closes on completion/cancellation. Two local race tests cover a valid callback, wrong Host/state, deadline requirement and closure; `/private/tmp/ksbx-evidence-pvslwhvi/oauth-loopback.txt` SHA-256 `b834bd65fc3d989aa89d850c6d7be88419ba7aa8f4bb932ae7f27455ea108b0f`. Daemon race/vet/strict lint/govulncheck pass, with two previously reported module-only advisories. IPv6 loopback fallback, explicit denial handling, provider integration, browser, storage and complete CLI/API flow remain unimplemented. Original `sbx` comparison in this step was limited to version and login help; no live account flow or parity is claimed.

L14-OA-03/04 additional local step: internal `Authorize` composes PKCE, loopback callback, code exchange and an injected host token sink. A synthetic local TLS provider verifies that the exchanged verifier matches the challenge; one fresh race test `/private/tmp/ksbx-evidence-pvslwhvi/oauth-flow.txt` SHA-256 `e78439e7fe490f4180fda3a8adb525240e3b38cfbbb9342bc205f9923812a02e`. Daemon race/vet/strict lint and govulncheck pass with two existing module-only advisories. The opener and sink are interfaces, not a real browser or keychain integration; issuer binding, registered provider, refresh lifecycle, cancellation of a blocked opener and API/CLI wiring remain unimplemented. This internal test does not establish Docker login or parity.

L14-OA-05/06 local step: OAuth vault sink stores one record per host-selected provider and records expiry; token string formatting and vault errors are redacted. A single `TokenManager` serializes concurrent refreshes, stores rotated refresh tokens and fails closed when expiry is unknown; state-validated authorization denial terminates the callback. Four fresh race tests, including a synthetic TLS flow through a fake vault and 20 concurrent refresh callers, passed: `/private/tmp/ksbx-evidence-pvslwhvi/oauth-vault-refresh.txt` SHA-256 `a01f872ee1e130820a0ac022c72bf923e434346210e9ae3b9b2846b9a86eacb9`. Daemon race/vet/strict lint/govulncheck pass; two module-only advisories remain. Managers coordinate only when they share the injected coordinator; separate processes and crash-safe refresh-token rotation are not coordinated. The later native follow-up covers keychain roundtrip, but no user-facing OAuth or Docker account flow is enabled.

L14-OA-03/06 follow-up: authorization and token endpoints are now bound to the transaction; managers sharing an explicitly injected bounded coordinator serialize refresh and local logout for the same provider. Seven fresh selected race tests passed, including two managers, concurrent refresh, logout during refresh, unbound endpoint, denial and fake-vault flow: `/private/tmp/ksbx-evidence-pvslwhvi/oauth-coordinated-refresh.txt` SHA-256 `72080aebd34196aef11f36293e6a9520537c28962bfadef10f2b855ae8f7e929`; refresh/logout race tests also passed 20 repetitions. Daemon race/vet/strict lint/govulncheck pass; the module-only advisories remain. Coordination requires all managers to share the same coordinator and does not protect separate processes; provider issuer binding, upstream revocation, keychain integration into a user-facing flow, actual browser, API/CLI, crash-safe refresh rotation and Docker provider registration remain open. No real account access or Docker OAuth parity is claimed.

L14-OA-05 native follow-up: OAuth vault sink can use the existing OS keychain adapter. On macOS, an opt-in race test created a uniquely named synthetic entry, loaded it, deleted it and verified absence; one selected test `/private/tmp/ksbx-evidence-pvslwhvi/oauth-native-vault.txt` SHA-256 `aa5c87ca6cdccd524d3f1dc43e57d95eb4c36e7926398407cc9a24908bde35a5`. Default daemon race/vet/strict lint pass. This tests keychain roundtrip and cleanup only: no OAuth command is wired to it, no real provider token was used, and crash-safe rotation remains unverified.

L14-OA-04 browser/loopback follow-up: a macOS browser opener passes a validated HTTPS URL via osascript stdin, not process argv; other OSes explicitly report unsupported. The loopback binder falls back from IPv4 to IPv6, with failure-path selection verified by a test. Five selected race tests covering browser URL validation, fallback selection, endpoint binding and coordinated refresh/logout passed: `/private/tmp/ksbx-evidence-pvslwhvi/oauth-final-components.txt` SHA-256 `41c6e41553a8655e6cc2bc9098da0b0d69cd5a5b3422ff61048239ee6bcb88d9`. Daemon race/vet/strict lint/govulncheck pass, with two module-only advisories. Actual browser launch, IPv6 socket operation, provider-specific issuer trust and end-to-end CLI invocation remain unverified; opener is not connected to user commands.

L14-OA-06 expiry/error follow-up, 2026-11-02: synthetic TLS provider tests prove a fresh token skips refresh, an actually expired token refreshes, rotated access/refresh tokens and expiry persist across `TokenManager` reconstruction, `invalid_grant` returns a typed sign-in-required error and removes only the locally unusable credential, while transient provider failure retains retryable local state. Provider response details are redacted. The daemon full suite passed under race, gofmt, vet, strict lint and govulncheck; raw output `/private/tmp/ksbx-P04-evidence-20261102-0146/daemon-security-followup-final.log`, SHA-256 `8d9b33642e80a8ae0e6adc8eaf99acef1a72d75f2f92d1484c52d6133e96826d`. CI for daemon commit `367b0044c44ef3613724f53354c4e2d46997802a` passed run [41441148651](https://github.com/quoiner/sandboxes-daemon/actions/runs/41441148651). This is synthetic manager/vault evidence: no real provider flow, process crash during refresh-token rotation or user-facing account lifecycle is established.

L14-OA-01/03/05/06/09/10/11 implementation step: added account Login/Logout RPCs, optional typed SDK account service without changing the root `Client` interface, and `ksbx login/logout` calls. The daemon supports trusted PKCE and Docker's Device Authorization Grant using the same embedded public client ID as Docker CLI and the installed `sbx`; it opens Docker's verified completion URL, handles rate limiting, and exchanges the access token for a Hub PAT. PAT creation requires HTTP 201 as in Docker CLI. The JWT username is used only as keychain metadata; the PAT endpoint remains the authorization check. OAuth tokens, PAT, and a non-authenticating PAT fingerprint stay in the native host vault. Login rejects existing OAuth or registry credentials before opening a browser or minting a PAT. Logout revokes the upstream refresh token before deleting local state; a failed revoke retains retryable credentials, while an unconfigured revoke endpoint is reported after local cleanup. Partial PAT storage failures preserve the refresh token/fingerprint for `ksbx logout`; if the provider creates a PAT but the local vault cannot store its fingerprint, remote PAT cleanup is not established. CLI logout confirms, and `--force` stops only running sandboxes listed by the connected local daemon before logout. Docker CLI source recheck at commit `8c8a77521af82b08bf3499cafb4c0e2e7b024936` confirms the client ID, device grant, Hub audience, PAT exchange endpoint and source logout help contract; exact references and file hashes are in `docs/REVERSE-ENGINEERING.md` §8. Synthetic service coverage includes device grant → PAT → both keychain scopes → no-overwrite/no-extra-PAT → failed-revoke retry → local cleanup → successful upstream revoke; API/SDK tests cover account RPC, and CLI tests cover confirmation/force stop. Fresh `go test -race -count=1 ./...` passed before this provider-default correction in API, SDK, CLI and daemon; rerun checks on the final tree. Docker docs also specify `--username/--password-stdin`; that noninteractive path remains open. Rheic does not need a separate Docker OAuth registration; cloud auth remains separate. Remaining gates: exact one-time-code/Enter/cancel UX, Docker PAT stdin, API status/cancel lifecycle, process-crash refresh-token rotation recovery, `secret --oauth` provider adapters, platform vault/browser tests, actual provider comparison, and connected registry/guest broker. No full Docker Sandboxes parity claim.

**Execution order and acceptance.** (1) Reproduce original CLI help/errors and obtain version-bound, controlled provider behavior; record output/hash and all cleanup. (2) Design API and split login vs registry commands; implement fake-provider vertical slice from CLI through SDK/API/daemon. (3) Harden provider config, callback, issuer binding, TLS/redirects, keychain and refresh rotation; verify restart and concurrent cancellation. (4) Implement trusted VM-channel + policy broker before agent integration; reject cross-sandbox, mismatched host/port, DNS rebind, redirect, IPv6/QUIC/DoH and replay, each with a positive control. (5) Implement named provider adapters only after permitted registration and pinned behavior; integrate Docker Hub and guest Docker separately. (6) Run owned macOS live comparison, then platform-specific runners. A passing fake test is not OAuth parity; independent security review, contract/fuzz/race/fault checks, canary absence in guest/log/snapshot, actual browser completion and cleanup are release gates.

Docker account OAuth correction and final local verification: the public client ID and device flow are built into Docker CLI and present in the installed `sbx` binary, so no Rheic registration is required. PAT endpoint now requires the observed HTTP 201 response; OAuth pending/denied fixtures use Auth0's observed 403. Final daemon `go test -race -count=1 ./...`, `go vet ./...`, strict golangci-lint and config verification pass. Race output: `/private/tmp/ksbx-oauth-round-20261030-r1/sandboxes-daemon-race-final4.txt`, SHA-256 `70667f61a350a799b0a55c12fe4a398ec820711d42ad0334e81d61a96a497eae`; lint output: `/private/tmp/ksbx-oauth-round-20261030-r1/daemon-lint-final4.txt`, SHA-256 `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`. OAuth browser handoff opens automatically; it still lacks Docker's one-time code/Enter/cancel prompt. Private-image pulls remain disconnected from the guest broker.

**Comparison fixture.** Use unique owned sandbox names, temporary workspace/state and synthetic provider plus controlled TLS endpoints; normalise only random IDs, ports and time. Capture CLI exit/status and process lifecycle, not secrets, callback URLs, codes, tokens, personal IDs or browser history. Scenarios: no session, valid/expired/revoked session, cancellation, bad state/replay, duplicate response, port collision, untrusted CA, wrong issuer/token endpoint, denied consent, concurrent login/refresh/logout, daemon/gateway crash, network outage, vault failure, restart and isolated cleanup. Browser login with a real Docker/OpenAI account requires a dedicated test account and explicitly confirmed isolated keychain/state; `sbx logout` is not a safe diagnostic against the user's current session. Record unsupported/unknown scenarios instead of manufacturing parity.

Fuzz recheck (macOS ARM64, Go 1.27.3): 30-second runs of `FuzzPullScope`, `FuzzParseBearerChallenge`, and `FuzzManifest` passed, with respectively 1,963,596, 1,845,853, and 446,358 executions. Raw outputs are in `/private/tmp/ksbx-evidence-pvslwhvi/fuzz-{pull,challenge,manifest}-final.txt`, with SHA-256 `d43ca2119cb8d883cd0b7e053c2a6b71542bf456d495f2379566641870073349`, `642d29d91faa7764bc455366a69a640a34ff7014772cd7e6f2520d5e9e5bebe6`, and `bcb358197db86b4f81267a3e2bcaf366d03b237a15adfbb85cbf0b2830ec3b76`. The manifest run stopped reporting new executions after approximately 18 seconds, so the count is not evidence of continuous fuzzing for the entire interval. Temporary evidence is not a durable CI artifact.

Toolchain follow-up: all eight module CI configurations now pin Go 1.27.3 with `GOTOOLCHAIN=local` in their local feature/chore branches; local tests and checks use that version. Workspace dependency resolution is local only; tagged independent release builds and fixed build-image digests remain separate gates. API codegen was checked in an isolated copy with `buf` 1.66.0, `protoc-gen-go` 1.36.11 and `protoc-gen-go-grpc` 1.6.0: four generated files matched; CI uses its separately pinned buf version.

Local module check: `GOWORK=off go mod tidy -diff` is clean for API, core, guest, gateway, runtime, SDK and CLI. It cannot complete for daemon because the published gateway v0.0.2 does not contain the new `registryauth` package; the development workspace resolves it from the local checkout. This is a tagged-release gate, not a reason to add `replace` or publish before review.

M1 SDK/CLI reliability: closing a Go SDK watch now cancels its gRPC context, unblocking a pending receive and terminating the server handler; terminal receive errors also release that context. `ksbx ls` follows pagination tokens, rejects cycles and caps page traversal at 10,000, while `ksbx wait` returns a nonzero status for a failed operation. Fresh race tests, vet and strict lint passed on Go 1.27.3. Selected race output: SDK watch tests (2) `/private/tmp/ksbx-evidence-pvslwhvi/sdk-watch-selected.txt`, SHA-256 `23b5fbb5bf43de68297996cd9d044853c0e5ecb93550659411b1f7157ccb04de`; CLI list/wait tests (3) `/private/tmp/ksbx-evidence-pvslwhvi/cli-pagination-selected.txt`, SHA-256 `6be1a60fb758c366dafa067fbf40c375e924ffb3b3f9b52f10c6cac68a177363`. These tests do not establish watch reconnect or stable pagination under concurrent data changes.

M0 baseline частично закрыт: `sandboxes-runtime/build/manifest.yaml` фиксирует containerd 2.4.2, nerdbox v0.2.5 (commit), libkrun 1.19.6, gvisor-tap-vsock commit, SHA-256 патчей и digest default image; `make runtime-verify` проверяет pins. Clean-room сборка runtime из этих pins ещё не выполнена.

### 5.7 CLI contract: `ksbx`

`ksbx` — единственный canonical user-facing prefix для команд Rheic (Rheic SandBoxes). В примерах и пользовательской документации Rheic команды всегда начинаются с `ksbx`; `sbx` пишется только для оригинального Docker Sandboxes CLI или в отдельно обозначенном разделе compatibility alias. Репозиторий остаётся `sandboxes-cli`.

Основная грамматика:

```text
ksbx run [agent|kit] [path...] [-- agent-args...] # create or reuse + start + attach
ksbx run --detach ...       # create or reuse + start, print sandbox ID, без attach
ksbx ls | get | start | stop | rm | wait
ksbx exec [-it] <sandbox> -- <command>
```

Правила:

- `path` по умолчанию — текущий каталог; без path — mountless.
- `--name` задаёт имя sandbox; без него имя генерируется (`<agent>-<8 hex>` в текущей реализации).
- `--image` выбирает image нового sandbox. `--template`/`--kit` ещё не реализованы и должны отклоняться явно, а не игнорироваться.
- аргументы агента идут после `--`.
- `ksbx` без подкоманды открывает TUI (позже); сейчас печатает usage.
- Реализовано: `ksbx run [shell] [path] [-- args]`, `--name` reuse/re-attach, `--detach` (печатает только sandbox ID), auto-start остановленного sandbox, attach через interactive `ExecSession`. Один PATH; дополнительные workspace и `:ro` отклоняются. Agent images (claude/codex/...), kit/template, prompt выбора существующего sandbox и `--rm` отсутствуют. Original `sbx v0.50.1 run --help` описывает эти нереализованные части; текущий subset не является полным parity. Cloud reuse/prompting/detach — отдельный контракт.
- Повторный путь для существующего `--name` с другим workspace отклоняется fail-closed, чтобы не игнорировать mount.
- `ksbx run` не монтирует host Docker socket и не обходит policy.

Compatibility:

- `sbx` alias создаётся только если Docker `sbx` не найден и пользователь согласился; docs показывают его отдельно, не как основной путь.
- Docker plugin, если нужен, называется `docker-rheic` и вызывается `docker rheic`; `docker sbx` не перехватываем.

В M1 реализованы `create/ls/get/start/stop/rm/wait`; `run` реализован для shell (create/reuse + start + attach/detach), `exec` — non-interactive и interactive PTY. Agent images, kits/templates и дополнительные workspace остаются в M2/M6.

## 6. Примеры реализации на Go

### 6.1 CLI entrypoint (Cobra)

```go
package main

import (
    "context"
    "os"

    "github.com/quoiner/sandboxes-cli/internal/commands"
)

func main() {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    root := commands.NewRoot()
    if err := root.ExecuteContext(ctx); err != nil {
        os.Exit(commands.ExitCode(err))
    }
}
```

### 6.2 Local API (protobuf/gRPC)

```proto
syntax = "proto3";
package rheic.v1;

service SandboxService {
  rpc Create(CreateRequest) returns (Operation);
  rpc Get(GetRequest) returns (Sandbox);
  rpc List(ListRequest) returns (ListResponse);
  rpc Start(StartRequest) returns (Operation);
  rpc Stop(StopRequest) returns (Operation);
  rpc Delete(DeleteRequest) returns (Operation);
  rpc Exec(stream ExecFrame) returns (stream ExecFrame);
  rpc Copy(stream CopyFrame) returns (stream CopyFrame);
  rpc Watch(WatchRequest) returns (stream Event);
}
```

```go
type Server struct {
    op   *control.Operations
    auth PeerAuthorizer
}

func (s *Server) Create(ctx context.Context, req *pb.CreateRequest) (*pb.Operation, error) {
    if err := s.auth.Check(ctx); err != nil {
        return nil, status.Error(codes.PermissionDenied, err.Error())
    }
    op, err := s.op.Create(ctx, control.CreateSpec{
        IdempotencyKey: req.IdempotencyKey,
        Name:           req.Name,
        Image:          req.Image,
        Workspace:      req.Workspace,
    })
    if err != nil {
        return nil, control.ToStatus(err)
    }
    return control.ToProto(op), nil
}
```

Unix socket: `0600`, peer UID check; named pipe ACL на Windows. RPC недоступен guest. Каждый запрос имеет deadline/cancellation; ошибки — typed code + retryable.

### 6.3 SQLite store and operation journal

```go
package store

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
    db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
    if err != nil {
        return nil, err
    }
    return &Store{db: db}, nil
}

func (s *Store) BeginOperation(ctx context.Context, op Operation) error {
    tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
    if err != nil {
        return err
    }
    defer tx.Rollback()
    if _, err := tx.ExecContext(ctx, `
        INSERT INTO operations(id, sandbox_id, kind, state, generation, idempotency_key, spec_digest)
        VALUES(?,?,?,?,?,?,?)`,
        op.ID, op.SandboxID, op.Kind, op.State, op.Generation, op.IdempotencyKey, op.SpecDigest); err != nil {
        return err
    }
    return tx.Commit()
}
```

Migrations — только вперёд, backup перед upgrade, отказ от downgrade при несовместимой schema. SQL transaction не удерживается во время VM boot/network IO.

### 6.4 Reconciler state machine

```go
type State string

const (
    Pending   State = "pending"
    Creating  State = "creating"
    Running   State = "running"
    Stopping  State = "stopping"
    Stopped   State = "stopped"
    Deleting  State = "deleting"
    Deleted   State = "deleted"
    Failed    State = "failed"
    Unknown   State = "unknown"
)

func (r *Reconciler) Reconcile(ctx context.Context, id string) error {
    sb, err := r.store.Get(ctx, id)
    if err != nil { return err }
    switch sb.Observed {
    case Unknown, Failed:
        return r.recover(ctx, sb)
    case Creating:
        return r.finishCreate(ctx, sb)
    case Deleting:
        return r.finishDelete(ctx, sb)
    }
    return nil
}
```

Правила: desired vs observed; generation/fencing token; идемпотентные шаги; orphan удаляется только при подтверждённом ownership; PID не identity; Unknown при недоступном runtime, не «not found».

### 6.5 Runtime backend

```go
package runtime

type Capabilities struct {
    RWXWorkspace bool
    Network      bool
    Snapshots    bool
    GPU          bool
    IPv6         bool
}

type Backend interface {
    Capabilities(ctx context.Context) (Capabilities, error)
    Create(ctx context.Context, spec VMConfig, stateDir string) (Handle, error)
    Start(ctx context.Context, h Handle) error
    Stop(ctx context.Context, h Handle, grace time.Duration) error
    Delete(ctx context.Context, h Handle) error
}
```

nerdbox adapter использует containerd Go client, отдельный namespace `rheic`, runtime `io.containerd.nerdbox.v1`, EROFS rootfs, virtiofs, vsock TTRPC, policy gateway; не shell-out на `ctr` в production.

### 6.6 Network policy compiler and dialer

```go
type Rule struct {
    Scope    string // org|global|sandbox|kit
    Action   string // allow|deny
    Protocol string // tcp|udp
    Domain   string
    CIDR     *netip.Prefix
    Port     uint16
    Method   string
    Path     string
}

type Decision struct {
    Allow    bool
    RuleID   string
    Revision string
    Reason   string
}

func (e *Engine) Evaluate(ctx context.Context, req Request) Decision {
    // deny precedence; normalize IDNA/case/trailing dot; resolve and check every A/AAAA;
    // reject private/loopback/link-local/metadata unless explicit; account for redirect/SNI.
}
```

Policy update: compile immutable snapshot, verify gateway ACK for revision, close denied active flows, audit decision. Failure to load policy = VM does not start.

### 6.7 Credential broker

```go
type Broker interface {
    Resolve(ctx context.Context, ref string) (Secret, error)
    Inject(ctx context.Context, dst Destination, h http.Header) error
    Revoke(ctx context.Context, id string) error
}

type SecretStore interface {
    Get(ctx context.Context, id string) ([]byte, error)
    Set(ctx context.Context, id string, value []byte) error
    Delete(ctx context.Context, id string) error
}
```

macOS Keychain/Linux Secret Service/Windows Credential Manager; headless — encrypted store с явным master key. Значения не пишутся в SQLite/logs. Sentinel injection только для разрешённого домена/заголовка; redirect/DNS rebind/TLS hostname проверяются. Passthrough — отдельный capability, не host-only guarantee.

### 6.8 MCP gateway

```go
type Gateway interface {
    Register(ctx context.Context, reg Registration) error
    Load(ctx context.Context, sandboxID string, names []string) error
    Unload(ctx context.Context, sandboxID string, names []string) error
    Authorize(ctx context.Context, principal Principal, call Call) (Decision, error)
}
```

Remote HTTP, local stdio, OCI host execution; static/dynamic; OAuth/DCR/custom headers; SSRF checks; server/tool/resource/prompt policy. Local stdio runs on host — документировать как trusted integration, не VM-isolated.

Checkpoint 2026-11-07 (supersedes earlier checkpoints below): API PR
[#16](https://github.com/rheic/sandboxes-api/pull/16) is at `c1d5a8c`; the
corrected MCP policy contract passed all 10 CI jobs in run `42315885239`, and
review remains pending. The previous head `b12e910` also passed all 10 CI
jobs (run `42312624488`). Candidate API
`v0.0.18` contains `MCPCall`, redacted listing, local stdio registration and
removal, bounded payloads, and approval RPCs that accept only a one-use
challenge ID; that ID is not proof of consent. SDK commit `7a340de` adds
`Call/List/Register/Remove` and approval wrappers without a caller-supplied
approval boolean. Daemon commits `839f10e`, `d6a56c3`, `e749d5d`, and `dde995c`
implement registry and process lifecycle, bounded frames, and a trusted
approval-provider interface. No production OS-backed provider is configured,
so registration and calls fail closed. CLI commits `732455e`, `be06548`,
`e2010d9`, and `5ac97d2` (based on CLI `origin/main` `749df78`) add
`mcp ls/add/call/rm` through the existing command parser and completion tree; the
terminal prompt is a preflight, not consent evidence. Workspace checks are
green, but standalone downstream checks/CI wait for reviewed and tagged API
`v0.0.18`, then SDK `v0.0.18`. No runtime parity is established.

Docker `sbx v0.50.1` MCP help separately lists
`add/auth/inspect/load/ls/rm/unload`; it has no `mcp call` command. The
requested Rheic `mcp call` is therefore an explicit CLI extension backed by
`MCPCall`, not a claimed command-line parity feature. API, SDK, daemon and CLI
implementation slices now exist on local branches. Production execution
remains unavailable until a trusted OS-backed provider is wired into the
daemon; same-version MCP tool invocation and stdio lifecycle have not been
runtime-probed.
The proposed inventory omits the signed-in identity that Docker's v0.50.1
help says it displays. Treat this parity/security difference as a release
blocker until a safe display contract is decided and runtime behavior is
compared.

**P-13 environment lifecycle checkpoint — updated 2026-11-07.** CLI PR
[#49](https://github.com/rheic/sandboxes-cli/pull/49) was rebased, merged as
`cc74301b9fc00f3d0de652f2b1195615627df2dc`, and passed all 11 post-merge CI
jobs in run `42377058033`. `env create/run/exec/rm` are implemented for the
validated schema subset. `env run` checks name/agent/workspace and reuses an
existing match without re-provisioning; `env exec` supports default
current-directory config, optional `--`, and exec flags; `env rm` confirms
interactively and supports explicit force. It leaves global credential
bindings untouched. Standalone race/static/vulnerability checks and three
30-second fuzz targets passed on macOS; raw logs and hashes are in
`/tmp/rheic-env-lifecycle-20261107/`. Environment-scoped credentials,
prune-bindings, full schema (kits/host-commands/MCP/cloud), state
reconciliation, live VM and same-version runtime fixture remain open. No tag
was created; this is not full P-13 or Docker runtime parity.

**MCP dependency checkpoint — updated 2026-11-07.** Docker `sbx v0.50.1` exposes
`mcp add/auth/inspect/load/ls/rm/unload`; it has no `mcp call`. Rheic has local
API/SDK/daemon/CLI implementation commits, but only API PR #16 is pushed. The
daemon process manager uses Unix process groups and Windows Job Objects; its
trusted approval-provider interface has no production OS implementation and
therefore denies execution by default. Host stdio servers have full host
permissions and are not VM-isolated. No server was registered or invoked
outside synthetic test fixtures. Hashes and scope are in
`docs/REVERSE-ENGINEERING.md`; no same-version runtime comparison or parity
claim has been made.

MCP dependency order from the verified baseline:

1. Obtain review for API PR #16, merge it, and publish `sandboxes-api v0.0.18`
   only after release gates. CI is green, but review is absent; do not merge or
   tag it yet.
2. After the API tag exists, run standalone checks for SDK commit `7a340de`,
   push and open the SDK PR, then merge/tag SDK `v0.0.18` only after green CI
   and review.
3. Implement a production OS-backed trusted approval provider. RPC booleans
   and challenge IDs alone are forbidden as consent evidence; keep execution
   fail-closed while no provider exists.
4. After SDK `v0.0.18` is tagged, submit daemon and CLI branches in dependency
   order. Include standalone checks, CI, review, and release notes before any
   tags. Docker remote/OCI, auth, inspect, load/unload, gateway integration,
   OAuth and identity display remain separate parity work.
5. Run positive/negative MCP contract fixtures, cleanup/fault cases, supported
   OS process-tree runtime tests, same-version baseline comparison, and
   independent security review before marking P-39 or any M7 gate complete.

### 6.9 Cloud client

```go
type Client struct {
    http  *http.Client
    base  *url.URL
    token TokenSource
}

func (c *Client) CreateSandbox(ctx context.Context, req CreateRequest) (*Operation, error) {
    // stable idempotency key; 202 + operation poll; ETag/If-Match; bounded retry.
}
```

Management token и sandbox endpoint token — разные audience/scopes. Pagination — opaque cursor; process output — sequence cursor; reconnect не перезапускает команду и не replay stdin.

### 6.10 Tests and static analysis

```go
func TestPolicyDenyPrecedence(t *testing.T) {
    p := mustPolicy(t, `allow: tcp 10.0.0.0/8:443; deny: tcp 10.1.0.0/16:443`)
    if got := p.Evaluate(ctx, Request{Protocol: "tcp", IP: netip.MustParseAddr("10.1.2.3"), Port: 443}); got.Allow {
        t.Fatal("deny must win")
    }
}
```

CI: `gofmt -l`, `go vet`, `golangci-lint config verify`, strict `golangci-lint run`, `govulncheck`, `go test -race`, fuzz targets, contract/fake fixtures. Static analysis не заменяет runtime positive controls.

## 7. Полный функциональный backlog

Ниже — закрытая матрица; каждая строка обязана получить implementation/validation evidence. `status` — текущее состояние Rheic, не Docker.

### 7.1 Local L01–L23

| ID | Требование | Текущий статус |
|---|---|---|
| L01 | install/version/login/logout/account/image auth | partial (version only) |
| L02 | run/create/attach/reuse/detach/`--rm`/confirm | partial: shell run/create/reuse/start/attach/detach, create AGENT PATH... grammar with `--name` and extra/RO workspaces, `-e/--env-file`, `--cpus/--memory`, `--rm` and sizing warning live-tested; non-shell agents/kits/templates/reuse prompt absent |
| L03 | ls/inspect/start/stop/rm/prune/reset/filters/force/TTL ownership | partial: Docker-like table (SANDBOX/AGENT/STATUS/PORTS/WORKSPACE/CREATED), json/yaml with agent/last_used_at/detached, `-q`, get-by-name, multi start/stop/rm, prune `until` and structured output live-tested; reset/TTL and other filters absent |
| L04 | exec env/env-file/workdir/user/streams/PTY/signals/125/127 | partial: explicit env/env-file, numeric and guest-resolved user/group names, workdir, streams, interactive PTY/resize, 125/126/127 and signal exit codes implemented; host-to-guest interactive signal forwarding and detach keys absent |
| L05 | mountless WORKDIR/direct/RO/extra/persistence/cache/hardlink safety | partial: multiple RW/RO workspaces, mountless/direct, stop/start persistence live-tested; cache modes, hardlink/symlink boundary and quota absent |
| L06 | clone, RO source, in-VM clone, git-daemon, remote/refs | absent |
| L07 | cp absolute/traversal/symlink/hardlink/UID/quota | partial: files/dir trees, existing destination dirs, nested --follow-link and workspace escape rejection live-tested with strict host extraction, traversal/link rejection and 4 GiB/100k bounds; UID/quota/xattrs absent |
| L08 | ports TCP/UDP v4/v6 loopback/public/random/dynamic/conflict/restart | partial: TCP/UDP explicit and ephemeral host ports at create/live publish/unpublish, list, persistence/restart, occupied-port rejection live-tested; IPv6/public binding absent |
| L09 | 11 agents + shell, image/auth/args/update | absent |
| L10 | autonomy/permissions/settings/diagnose/integrations | absent |
| L11 | private Docker load/pull/run/build/compose/store | partial/blocked |
| L12 | presets/domain/wildcard/CIDR/port/deny/approval/profiles/check/log | partial: create-time and live IPv4 CIDR allow/deny for tcp/udp, revoke, ls/check live-tested with default-deny negative controls; domains/wildcards/approval/profiles/log/reset absent |
| L13 | HTTP L7/CONNECT/TLS/DNS/TTL/rebind/UDP/QUIC/DoH/IPv6/proxy | partial: experimental IPv6 CIDR/domain egress with SNI binding (live matrix passed), QUIC Initial parsing behind disabled capability; HTTP L7/CONNECT and DoH/DoT/ECH live matrix absent |
| L14 | keychain/service/custom/registry/import/ref/command/revoke/OAuth/bindings | absent |
| L15 | MCP remote/stdio/OCI/static/dynamic/OAuth/headers/policy/revoke/meta | absent |
| L16 | templates save/ls/rm/export/load/cache/mirror/exclusions | absent |
| L17 | kits v1/v2/v3/sets/capabilities/signatures/provenance/volumes | absent |
| L18 | sbxenv schema/plan/apply/update/exec/rm/approval/stale/cleanup | absent |
| L19 | skills off/readonly/readwrite/import/list/rm/update | absent; exact v0.50.1 host and isolated Linux guest behavior probed 2026-11-09; see the skills baseline entry below |
| L20 | models/providers/GPU/upstream proxy/registry mirror | absent |
| L21 | TUI/dashboard/setup/diagnose/events/logs/stats | absent |
| L22 | clipboard/browser/display/USB/audio/remote-control | absent/blocked |
| L23 | macOS/Linux/Windows packaging/signing/upgrade/recovery | partial macOS |

### 7.2 Cloud C01–C12

| ID | Требование | Статус |
|---|---|---|
| C01 | login/token exchange/control vs endpoint bearer/refresh | absent |
| C02 | create/list/filter/inspect/attach/start/stop/delete/async/pagination/idempotency | absent |
| C03 | cloud sizes/platform/images/registry auth | absent |
| C04 | exec/stdin/stdout/stderr/events/reconnect/process discovery | absent |
| C05 | file upload/download/clone/snapshot/fork/move | absent |
| C06 | ports/SSH cert/upstream proxy | absent |
| C07 | TTL/onTimeout/autoResume/idle/always-on | absent |
| C08 | persistent volumes/attach/detach/snapshots/hibernation | absent |
| C09 | cloud secrets/OAuth/registry/MCP | absent |
| C10 | cloud network policy/approval/revoke | absent |
| C11 | quotas/limits/project/account/usage/billing/retention/diagnostics | absent |
| C12 | cloud sbxenv/templates/agents/volumes/MCP | absent |

### 7.3 Governance/audit, API, agents, kits

| Группа | IDs | Требование | Статус |
|---|---|---|---|
| Governance | GOV-01–GOV-09 | presets/approvals/domain/HTTP/org policy/filesystem/monitoring/sign-in/MCP/Cedar | absent |
| Audit | AUD-01–AUD-06 | delivery/local JSONL/schema/search/audit API/SIEM | absent |
| Cloud CLI | CLD-01–CLD-06 | local-vs-cloud/usage/move/policy/credentials/env | absent |
| API | API-01–API-20 | auth/concepts/errors/limits/pagination/lifecycle/kits/processes/reconnect/files/ports/TTL/volumes/snapshots/images/secrets/policy/MCP/env/SDK | absent/blocked |
| Agents | AG01–AG11 | Claude/Codex/Copilot/Cursor/Devin/Docker Agent/Droid/Gemini/Kiro/OpenCode/Shell | absent (shell label only) |
| Kits | KIT01–KIT09 | v1/v2/v3/sets/signatures/base/workload/mixins/volumes/capabilities | absent |
| Cross-cutting | X01–X10 | CLI matrix/supply chain/resources/observability/daemon/TTY/install/support/security/ledger | partial/absent |

Детали каждого ID и acceptance — в разделах ниже и в [docs/REVERSE-ENGINEERING.md](docs/REVERSE-ENGINEERING.md). Никакая строка не становится `verified-parity` без общего fixture.

## 8. Milestones M0–M9

| ID | Результат | Критерий выхода |
|---|---|---|
| M0 | pinned toolchain/runtime/images/patches, requirements ledger, reproducible build | clean environment собирает patched runtime; все IDs имеют owner/status |
| M1 | daemon/RPC, SQLite, operation journal, reconcile, exec streams | kill на каждом create/delete checkpoint; restart не теряет snapshot и не удаляет чужое |
| M2 | Docker engine/storage/cp/ports | offline load/run/build/compose; stop/start сохраняет store; no host socket; disk-full predictable |
| M3 | network foundation: DNS/dialer/HTTP/CONNECT/TLS/revoke/audit/IPv6 capability | positive controls + crash/rebind/redirect/bypass matrix; unsupported IPv6 explicitly false |
| M4 | credentials/OAuth/MCP | canary не в guest/log/snapshot для brokered mode; wrong-host injection blocked; MCP revoke/SSRF/host-process |
| M5 | clone/templates/kits/env | deterministic plan digest, stale approval rejection, interrupted apply recovery, v1/v2/v3 TCK |
| M6 | agents/skills/settings/TUI/integrations | каждый adapter: pinned image/auth/args/PTY/error; SSH default как у `sbx` для соответствующей версии, согласовать security-контракт и проверить cleanup; fake clients |
| M7 | release/cross-platform/supply chain | macOS+Linux suite, SBOM/NOTICE, signatures, upgrade/rollback, independent review |
| M8 | cloud API/service + TypeScript SDK | OpenAPI drift, SDK conformance, auth/tenant/quota/stream/recovery/budget suite |
| M9 | governance/audit/org control | effective-policy precedence, offline/stale, emergency revoke, audit delivery/SIEM, RBAC |

### 8.1 TUI library decision

Пользовательское требование: не использовать Bubble Tea. Выбран стабильный [`tcell/v3`](https://github.com/gdamore/tcell) как terminal event/screen runtime; по официальным GitHub release notes v3.6.0 — latest stable release на дату решения. Dashboard, sandbox list, network panel, layout и key bindings остаются в `sandboxes-cli` тонким слоем над Go SDK. `tview` не выбран: официальная release page обозначает v0.42.0 alpha. Версию закрепить в `sandboxes-cli/go.mod`, лицензию включить в SBOM.

Интерактивный TUI открывать только при TTY; non-TTY сохраняет стабильный stdout/stderr/exit и JSON/YAML. Первая поставка после CLI MVP: list/status, attach, shell, start/stop/rm. Network panel подключить после соответствующего API. Acceptance: resize, Ctrl-C/ESC cancellation, terminal restore при сигнале/ошибке, plain-text fallback, macOS/Linux/Windows VT matrix. Выбор зависимости не означает, что dashboard уже реализован.

Зависимости: M0 → M1 → M2/M3 → M4/M5 → M6 → M7; M8/M9 после M1/M3/M4 и отдельных ADR. M2 offline можно делать параллельно M3; online registry ждёт M3. Cloud/governance не блокируют core alpha, но блокируют full transfer.

## 9. Security invariants

1. Default deny egress; отсутствие policy/gateway запрещает старт; audit failure не отключает enforcement.
2. Все outbound paths (TCP/UDP/DNS/HTTP/HTTPS/QUIC/DoH/IPv6) проходят контролируемую границу; unsupported путь явно отключён, не «не тестировали».
3. Positive control для каждого запрета; deny без него inconclusive.
4. Host Docker socket не монтируется; guest root не получает host keychain/credentials.
5. Credential injection только host broker; sentinel не является полномочием; redirect/DNS rebind/TLS hostname проверяются.
6. Workspace direct — явное доверие host inode/hardlink; safe profile — private copy/clone.
7. Host hooks/MCP stdio — явные approvals, ограниченный env/cwd, process-group cleanup; guest policy их не ограничивает.
8. `stop/rm` удаляют только owned resources; partial failure не сообщает успех.
9. Secrets не попадают в logs/SQLite/snapshots/archives; redaction tests.
10. Independent adversarial review до production security claims.

## 10. Ветки, PR и качество

- `main` защищён; разработка только в `feature/<id>-<slug>`, `fix/<id>-<slug>`, `chore/<slug>`.
- PR обязателен: минимум 1 review, green CI, no force-push в main, squash merge; PR body содержит ID требований, evidence, риски, cleanup.
- CI: `gofmt -l`, `go vet ./...`, `golangci-lint config verify`, strict `golangci-lint run`, `govulncheck`, `go test -race ./...`, fuzz regression, generated API check, license/SBOM.
- Каждый модуль проходит свои checks; integration job собирает `go.work`/tagged modules без `replace`.
- Не коммитить секреты, бинарники, raw credentials, чужие sandbox IDs.
- Любое изменение security-контракта требует ADR/PLAN update и evidence.

Подробные правила — [AGENTS.md](AGENTS.md).

## 11. Ближайшие PR

1. **M0:** перенести runtime recipes/pins/patches в `build/runtime` отдельного репозитория, manifest с hashes, clean build; requirements ledger.
2. **M1:** `sandboxes-api` protobuf, `sandboxes-go-sdk`, SQLite/migrations в `sandboxes-daemon`, journal/reconcile, thin CLI на SDK; JSON migration.
3. **M2:** containerd Go client adapter, guest-scoped cgroup/capability profile, offline `docker load/run`, store persistence, safe cp. The current ctr adapter does not pass registry credentials, and must not add credentials to argv/env.
4. **M3:** policy compiler/dialer/gateway revision ACK/revoke/audit, fake DNS/HTTP/TLS fixtures, explicit IPv6 capability.
5. **M4:** keychain + sentinel broker + fake OAuth/PKCE + MCP remote/stdio policy.

## 12. Definition of Done

- [ ] Все L01–L23, C01–C12, GOV/AUD/CLD/API/AG/KIT IDs имеют implementation и validation status.
- [ ] Docker baseline и Rheic проходят общий contract corpus на macOS ARM64 и Linux; Windows — отдельно.
- [ ] Rheic nested Docker: load/pull/run/build/compose, no host socket, store persistence.
- [ ] Credential canary не попадает в VM/log/snapshot; OAuth fake provider; revoke.
- [ ] MCP policy/revoke/host stdio; clone; v1/v2/v3 kits; sbxenv TCK.
- [ ] Network positive controls для TCP/UDP/DNS/HTTP/HTTPS/IPv6; no tested bypass; independent review.
- [ ] SBOM/license/NOTICE/provenance; signing/upgrade/rollback; backup/restore.
- [ ] Governance/audit/cloud tenant suites; tenant isolation и budget.
- [ ] Ни одного `verified-parity` без общего fixture и evidence.

## 13. Оценка

До M0/M2 оценка недостоверна. Ориентир после spike: M0–M1 3–4 недели, M2–M3 4–6, M4–M5 4–6, M6 3–4, M7 3–5, M8 5–8, M9 3–5. Это не обязательство; внешние runner/tenant/audit зависят от доступных сред.


L14-OA-01 headless login step: added Docker's documented `ksbx login --username USER --password-stdin` path. CLI bounds input to 2048 bytes, accepts one line, clears the full input buffer and does not print credentials. An optional SDK capability and `LoginWithPAT` RPC pass bytes to the daemon; daemon validates against the fixed HTTPS Docker Hub `/v2/auth/token` endpoint using a direct TLS transport with redirects disabled, discards the short-lived bearer, refuses existing account/registry credentials, and stores PAT only in registry keychain scopes plus a non-authenticating ownership fingerprint. Synthetic transport tests cover request binding, rejected credentials, malformed responses, both scopes, no-overwrite and CLI stdin parsing. Focused race tests passed in API/SDK/CLI/daemon using temporary compatibility dependency versions because API `v0.0.3` and SDK `v0.0.4` tags are not yet published; all `go.mod` files were restored afterward. Raw race outputs: API `api-race-final.txt` SHA-256 `193ee83beb655119951de29fe15100daa497d0f9ec4796ed886064e172788b52`; SDK `sdk-race-final.txt` `91d8eed41a6a8d6d522227e994393ddf658687e40d68f95758300eb556dcd8a6`; CLI `cli-race-final.txt` `d98c31fb2583b9f38f498092bcd1b885084c78ed136b4f38f801c1985eacf608`; daemon `daemon-race-final.txt` `2126d5b690566b8d45d3c2b6bdf97403da2402647256b718241fe723854982e7` under `/private/tmp/ksbx-pat-auth-check/`. No real Docker credentials or provider account used. Remaining: one-time-code/Enter UX, API status/cancel lifecycle, process-crash refresh-token rotation recovery, `secret --oauth` adapters, platform vault/browser tests, actual provider comparison, and guest broker integration. All four affected module race suites, `go vet`, and strict `golangci-lint` passed. `govulncheck` remains red on the installed Go 1.27.0 toolchain: standard-library findings are fixed upstream in Go 1.27.2/1.27.3; it also reports imported-package/module advisories without reachable code paths. CI toolchain/build-image pin must be advanced to a patched Go 1.27 release before the vulnerability gate can pass.


**Первая стадия: local Docker Sandboxes clone.** Приёмка: `ksbx login` авторизует Docker account через браузер Docker; `ksbx run [agent] [path]` создаёт или повторно использует sandbox, подключает workspace и интерактивно запускает агента; отдельный Docker daemon внутри microVM выполняет pull/run/build без host Docker socket; sandbox сохраняется между остановками. Авторизация model provider выполняется отдельно согласно выбранному агенту. Существующие реализации login и гостевого Docker частичны: обязательны живой изолированный provider E2E, агент/attach и исправление guest cgroup/unshare, registry broker и network policy до заявления о готовности стадии. Baseline: https://docs.docker.com/ai/sandboxes/get-started/ и https://docs.docker.com/ai/sandboxes/usage/.

**M2 lifecycle recovery, 2026-10-30:** runtime проверяет состояние containerd task перед запуском, удаляет завершённую task перед новым стартом и не продолжает при ошибке проверки/удаления или неизвестном состоянии; работающая task повторно не запускается. Research: original `sbx v0.50.1` сообщает, что stopped sandbox автоматически запускается при `exec`; implementation: partial; validation: fake containerd tests pass, live VM recovery not run. Свежий `go test -race -count=1 -v ./ctr`: 15 тестов, artifact `/private/tmp/ksbx-runtime-start-race.txt`, SHA-256 `5132ca0fd11bc6efa26737413c196d90824fe6ad5911ae788b2169d3e2617e95`; весь runtime также прошёл race, vet и golangci-lint. `govulncheck` не обнаружил достижимых уязвимостей. Это не закрывает agent attach, guest Docker или registry broker.

**M2 guest exec, 2026-10-30:** research: установленный `sbx v0.50.1 exec --help` описывает автоматический старт остановленного sandbox, интерактивный ввод/TTY и передачу exit status. Implementation: partial — необязательный runtime `Executor` передаёт аргументы `ctr tasks exec` без shell и направляет stdout/stderr раздельно; stdin/TTY, daemon/SDK/CLI и точное различение guest exit от ошибки `ctr` отсутствуют. Validation: fake executable tests, включая literal metacharacters, отказ от некорректных аргументов и cancellation; live VM не проверена. Свежий `go test -race -count=1 -v ./ctr`: 18 тестов, artifact `/private/tmp/ksbx-runtime-exec-race.txt`, SHA-256 `6c040ff0e8720b9a7fbbb274a58e5a9c69a485f9af2e6c2575feac96dd080753`; весь runtime прошёл race/vet/strict lint и `govulncheck` без достижимых уязвимостей. Exec пока не является пользовательской функцией и не закрывает стадию.

**Account SDK robustness:** optional account provider, возвращающий nil, теперь даёт typed unsupported error для login/logout вместо panic. Проверены отсутствие provider и nil provider; SDK прошёл fresh race, vet и strict lint в локальном workspace с временной совместимостью зависимостей и восстановлением manifests. Live Docker account E2E не проводился.

**L-exec comparison, 2026-10-30:** macOS arm64, установленный `sbx v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`, binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`. Для уникального заведомо отсутствующего имени `sbx exec <name> true` вернул 125 и `sandbox ... not found`; свежесобранный `ksbx` вернул 2 и `unknown command: exec`. Raw baseline `/private/tmp/ksbx-sbx-exec-missing.txt`, SHA-256 `284a103a5ccde305a4a737b49b934fb959d766d8ad5ef2849bb4981c06a6871b`. Исследование: observed; implementation: absent на уровне CLI; validation: fail для этого fixture. Реальная VM не создавалась; поведение активной сессии при stop/rm и тестирование Docker остаются неизвестными для данного запуска и требуют отдельного VM-теста.

**Local Mac execution authorized, 2026-10-30:** пользователь разрешил запуск VM на своём Mac с изолированными временными каталогами; правило integration tests в AGENTS.md обновлено. `sbx create --no-progress --cpus 2 --memory 2g --pull missing shell` с уникальным собственным именем не завершился за 150 секунд; причина неизвестна, реальный guest exec и Docker info не выполнены. Проверка по собственному имени до и после теста, включая `sbx ls`, подтвердила отсутствие sandbox; попытка cleanup вернула not found. Sanitized raw `/private/tmp/klorq-probe-7b32067a570158be.log`, SHA-256 `4f684b4c9b8dca3b6d4cbaec8085e5724af16fd590c60451cd8f3bd6d3f607bf`. Свежие ksbx и daemon отдельно запускались в временном state-only режиме: `run` и `exec` отсутствуют, оба exit 2; собственный daemon завершён, сокет удалён. Это не проверка Rheic VM. Для неё требуется настроить собственные containerd socket и nerdbox bundle; host Docker socket не используется.

**Local Mac baseline recheck, 2026-10-30:** по просьбе пользователя повторили создание оригинального `sbx v0.50.1` с более длительным ожиданием: уникальный собственный mountless `shell` sandbox создан успешно после скачивания `docker/sandbox-templates:shell-docker` (2 CPU, 2 GiB). Guest shell сохранил exit 7; `docker info` подтвердил Docker Engine 29.9.2; `docker run --rm hello-world` успешно скачал arm64 image и выполнил контейнер; после `sbx stop` команда `sbx exec` автоматически запустила sandbox и завершилась успешно. Удалён только созданный экспериментом sandbox; повторный exec вернул not found. Raw `/private/tmp/klorq-probe-e7c68ef138ad5b1c.log`, SHA-256 `5d7e8f518aafc416249102e6940697430d3dda5126dff908a47afd4084896517`. Это baseline оригинала, не свидетельство работоспособности Rheic VM и не подтверждение авторизации приватных registry.

**Local Rheic VM probe, 2026-10-30:** собраны shim и vminitd из чистого зафиксированного nerdbox `28c86e8e16c62a08079531ebe99e24a7bdad3d62`; kernel и другие компоненты rootfs взяты из существующего локального bundle, поэтому полная воспроизводимая сборка ещё не доказана. Отдельный временный containerd и текущие ksbx/daemon успешно создали mountless Alpine VM; `ctr tasks exec` внутри неё вернул 7, `ksbx stop`/`start` прошли, повторный guest exec вернул 0. Тестовые container/task и процессы удалены; временное runtime state очищено. Raw `/private/tmp/ksbx-vm-build.nF07oa/runtime-lifecycle.log`, SHA-256 `479ba60ede7cbfc2b31203c5fa4dd6940a4b2e936940ddb464eda68f5e18e6e4`. Первая попытка boot выявила несовместимость macOS `mkfs.erofs` default 16 KiB с guest kernel; явный `-b4096` исправил временный image, рецепт добавлен в runtime build README. Изолированная проба с `ksbx exec` вернула 2, поскольку CLI-команды нет. Live test не проверяет network policy, агент, guest Docker или registry broker; после неуспешного runtime create обнаружен оставшийся container, удалённый по точному собственному ID в ходе cleanup — автоматический безопасный rollback остаётся открытым.

**Live runtime Executor, 2026-10-30:** добавлен opt-in `TestLiveExec`, требующий явно указанную уже созданную собственную VM. В отдельном временном containerd на macOS ARM64 тест непосредственно вызвал `ctr.Backend.Exec`, проверил отдельные stdout/stderr и код 7; `go test -race -count=1 -run ^TestLiveExec$ -v ./ctr` прошёл, одна выбранная проверка. Временные task/container/containerd удалены и отсутствие проверено. Raw `/private/tmp/ksbx-exec-live.kLJoCb/evidence.log`, SHA-256 `ff9bf05174c725768fabce97b863addd2d5b82770d766c7afca0172de7fcda98`. Полный runtime race, vet, strict lint и govulncheck также прошли; их стандартный запуск пропускает opt-in live test. CLI/API/SDK, интерактивный ввод/TTY, Docker в guest и безопасный ownership-aware rollback по-прежнему не реализованы. Существование контейнера по одному имени не доказывает владение: конкурентное создание/замена между проверкой и удалением запрещает безусловный rollback.

**Non-interactive exec vertical slice, 2026-10-30:** local protobuf server stream → daemon → optional SDK executor → `ksbx exec SANDBOX COMMAND [ARG...]`. Отдельные stdout/stderr передаются ограниченными кадрами; daemon отслеживает активные exec и отменяет их перед stop/delete, прекращая lifecycle при неуспешном ожидании. Остановленная VM запускается автоматически; workspace используется как default cwd. На Mac в отдельном containerd реальный `ksbx exec` вернул stdout/stderr и автоматически запустил остановленную VM; тестовые ресурсы удалены. Ненулевой guest exit 7 пока возвращает CLI 125 из-за неоднозначности ошибки `ctr`; stdin, PTY, resize и run/agent отсутствуют. Raw `/private/tmp/ksbx-exec-e2e.2VpLog/evidence.log`, SHA-256 `42130a411488df729742f350746b1bf5f220e6164cedc9a05ec7b493d2c5e9ce`; cwd default добавлен после live probe и проверен unit-тестом. Race/vet/strict lint выполняются с временно пониженными module requirements в go.work и восстановлением manifests, поскольку локальные новые теги ещё не опубликованы. Security review и проверка lifecycle races на реальной VM остаются обязательными; sandbox Docker и безопасный rollback не закрыты.

**Toolchain and exec workdir, 2026-10-31:** по запросу пользователя Homebrew обновил Go с 1.27.0 до 1.27.3 и golangci-lint с 2.13.2 до 2.15.0 (старый линтер не читал export data нового Go). На Go 1.27.3 `govulncheck` для API/SDK/daemon/CLI не обнаружил достижимых уязвимостей; в каждом скане остаются две уязвимости модулей без обнаруженного достижимого кода. Добавлены `ksbx exec -w DIR` и `--workdir DIR`, передающие guest cwd через SDK; CLI прошёл fresh race/vet/strict lint, unit test проверяет передачу cwd. Live проверка нового флага не проводилась. Изученный containerd 2.4.2 API предоставляет `Process.Wait().Result()` отдельно от ошибок транспорта; переход с `ctr` на Go client и проверка cleanup/cancellation необходимы для корректного guest exit status и пока не реализованы.

**Exec cancellation, 2026-10-31:** после отмены запущенного `ctr` runtime посылает `SIGKILL` только конкретному случайному exec ID в выбранном sandbox и возвращает ошибку, если эта очистка не удалась. Положительный и отрицательный unit controls проходят под race; на собственной macOS ARM64 VM opt-in `TestLiveExecCancellationStopsGuest` проверил, что работающая команда после отмены не выполняет отложенную запись, и отдельно проверил возможность записи позитивным контролем. Одна выбранная проверка прошла `go test -race -count=1`; raw `/private/tmp/ksbx-cancel-live.RX25Lk/evidence.log`, SHA-256 `ba638d56858b7cbfc048306e98a9ce6cf67d296a65019883ad600f215e8a7dd9`. Собственные task/container/containerd удалены, отсутствие проверено. Это не доказывает завершение дочерних процессов или удаление записи exec после аварии; точный гостевой exit status, Go client, интерактивный ввод и отдельный security review остаются открытыми. Runtime race/vet/strict lint прошли на Go 1.27.3.

**Experimental native exec, 2026-10-31:** добавлен `Backend.ExecNative` на containerd Go client v2.4.2 и исправлен транзитивный `golang.org/x/net` до v0.60.0. На двух собственных macOS ARM64 VM тесты с race подтвердили stdout/stderr и guest exit 7, а также отмену с позитивным контролем; test resources очищены. Raw exit-status `/private/tmp/ksbx-native-live.BCLO1O/evidence.log` SHA-256 `b7873056a65b851e1cc6a341af62735c968b38a67e70be23c5c3fff9f610bedf`; cancellation `/private/tmp/ksbx-native-live.BCLO1O/cancellation.log` SHA-256 `12b3caf2665f2c551a657c5d6934dbf6d108f6e419125576133d79d6dd557240`. Unit tests проверяют очистку running task, живой cleanup context и отказ удаления после ошибки kill; runtime race/vet/strict lint/govulncheck прошли, с двумя advisories в модулях без обнаруженных достижимых вызовов. Research: direct status observed; implementation: partial, метод экспериментальный; validation: partial. `Backend.Exec` и `ksbx` ещё используют `ctr`: `cio.IO.Wait`/`Process.Delete` могут ждать заблокированного writer вне deadline, поэтому требуется bounded backpressure/cancellation и fault/security review до переключения. Корректный nonzero exit через ksbx, stdin/TTY и cleanup дочерних процессов остаются открыты.


L14-OA-10 logout follow-up: if the registry credential store is unavailable, Docker account logout now reports incomplete cleanup and retains the ownership fingerprint for a retry; a synthetic PAT login test verifies successful retry and removal of both scoped credentials. Daemon service/OAuth/server race tests, `go vet` and strict golangci-lint passed using workspace checkouts with temporary published dependency versions; manifests were restored. Raw race output `/private/tmp/ksbx-pat-auth-check/stage1-logout-race.txt`, SHA-256 `51870cc9819ad9bb18cd3a66062999c7f17d400b1cb201f8427d175e94d05dab`. No live Docker account was used.

**Exec backpressure, 2026-10-31:** daemon передаёт stdout/stderr через очередь из четырёх кадров размером до 32 KiB; запись привязана к контексту tracked exec session, поэтому остановка sandbox отменяет заблокированного производителя даже при не читающем gRPC-клиенте. Два выбранных теста под race проверили обычную доставку и остановку при полностью заполненной очереди и заблокированном Send; raw `/private/tmp/ksbx-exec-backpressure-evidence.log`, SHA-256 `41455c4fd8182bb953e740ec458954cb6e91086708977ea653f78e1ba34fdbc7`. Daemon: fresh race/vet/strict lint pass; govulncheck до последнего небольшого изменения writer binding не обнаружил достижимых уязвимостей, две advisories остаются в зависимостях. Проверка использует fake runtime/stream, не live VM и не доказывает отсутствие блокировки при произвольных runtime `io.Writer`. Research: partial; implementation: partial; validation: partial. Native containerd executor остаётся opt-in до bounded cleanup для произвольного writer и live проверки через ksbx; сравнение exit status с Docker, TTY, run и guest Docker остаются открыты.

**Native exec output errors, 2026-10-31:** containerd `cio` копирует output в пользовательский writer, но не возвращает ошибки `io.Copy`; экспериментальный executor теперь сохраняет ошибки записи и short write и возвращает их вместо ложного успеха. Закрытый канал exit status тоже считается ошибкой; позитивный контроль сохраняет exit 7. Два выбранных теста (включая два сценария ошибочной записи) прошли с race, raw `/private/tmp/ksbx-native-output-errors-evidence.log`, SHA-256 `50b089709a0228e12ebc4b0d6f1a2940136827f412dcfb223b8cb5a44637b00a`. Полные runtime race/vet/strict lint/govulncheck прошли; две advisories в модулях без обнаруженных достижимых вызовов. Research: partial; implementation: partial; validation: unit only. Новая проверка не устраняет зависание произвольного writer и не включает native executor в `ksbx`; live повтор для этой правки и fault/security review остаются открыты.

**Exec stream failure cancellation, 2026-10-31:** сервер создаёт отдельный дочерний контекст RPC и явно отменяет его при любой ошибке отправки либо завершении handler; во время ожидания кадров он также реагирует на отмену. Тест с synthetic stream, который возвращает ошибку Send и не отменяет собственный контекст, проверяет завершение производителя; обычный поток и stop с заполненной очередью служат контролями. Три выбранных теста прошли с race: `/private/tmp/ksbx-exec-send-failure-evidence.log`, SHA-256 `cbce8f5e661a8663268b6e22e2aa76b559e3eddb31a6b824d0d51d05457c0005`. Полные daemon race/vet/strict lint/govulncheck прошли; в модулях остаются две advisories без найденных достижимых вызовов. Research: partial; implementation: partial; validation: fake runtime/stream only. Это не ограничивает время произвольного `io.Writer` и не доказывает native containerd/VM end-to-end; переключение и guest Docker остаются открыты.

**Native exec FIFO drain cancellation, 2026-10-31:** после получения exit status ожидание `cio.IO.Wait` теперь отслеживает контекст сессии; при отмене вызывается `cio.IO.Cancel`, закрывающий FIFO containerd, и завершение copy goroutines ожидается до очистки процесса. Unit fault test проверяет отмену после guest exit; положительный контроль проверяет exit 7, отдельно проверены ошибки writer. Три выбранных теста с race: `/private/tmp/ksbx-native-drain-evidence.log`, SHA-256 `a2e2d7c5cc92722999156e61f738ff4d6b8bc6fdf180e7ea7d62fca132c90a2d`. Полные runtime race/vet/strict lint/govulncheck прошли; две advisories в модулях без найденных достижимых вызовов. Research: partial; implementation: partial; validation: fake IO, не VM. Закрытие FIFO не прерывает произвольный заблокированный `io.Writer`, поэтому bounded cleanup и переключение `ksbx` на native executor всё ещё не доказаны.

**Native exec through ksbx, 2026-10-31:** daemon выбирает containerd Go client для потоков с контрактом `ContextWriter`; произвольный writer явно отклоняется `ExecCancelable` до запуска процесса, а внутренний вызов service с обычным writer сохраняет существующий ctr path. После отмены native executor продолжает считывать и отбрасывать output до завершения гостевого процесса: первые две live попытки с не читающим клиентом достигли timeout, поскольку остановка чтения блокировала transport nerdbox; собственные застрявшие shim были идентифицированы по полному пути и ID и завершены. Третья попытка прошла на macOS ARM64: собственная отдельная Alpine VM, stdout/stderr, guest exit 7, stop при заблокированном output, автоматический start и удаление; отсутствие собственных task/container и процессов проверено. Raw `/private/tmp/ksbx-native-e2e.86IG9B/evidence.log`, SHA-256 `cb112cc3a0148d293f8368ed09ac742b0938e8157bc02e97cc1be0666380b19b`. Shim/vminitd собраны из чистого pinned nerdbox, kernel и части rootfs из локального bundle; network/Docker/agent не тестировались. Поведение exit 7 и auto-start совпадает с ранее записанным sbx v0.50.1 baseline. Runtime и daemon: fresh race/vet/strict lint/govulncheck pass; CLI race pass; две advisories в зависимостях без обнаруженных достижимых вызовов. Тестирование daemon/CLI использовало временные требования module versions в локальном go.work, затем файлы восстановлены; релизные теги отсутствуют. Research: partial; implementation: noninteractive exec partial; validation: single live success plus negative fault attempts. Нужны отдельный security review, длительная нагрузка, crash recovery, гарантии для descendants, TTY/stdin, агенты и Docker Engine; первая стадия не завершена.

**Interactive exec protocol, 2026-10-31:** additive local protobuf RPC `ExecSession` задаёт open/stdin/resize/EOF и stdout/stderr/exit frames; существующий неинтерактивный RPC не изменён. Source SHA-256 `e0d348fef4a06736b68b86bfb52496b9a3399405ea59c6d78f6419db4f8a8100`, bindings generated with protoc-gen-go 1.36.11 and protoc-gen-go-grpc 1.6.0. Daemon валидирует порядок кадров, размер stdin до 32 KiB и размеры терминала; после валидного открытия пока возвращает `Unimplemented`. Восемь positive/negative сценариев protocol test прошли под race: `/private/tmp/ksbx-interactive-protocol-evidence.log`, SHA-256 `e373541c575b2aa673c68675c8ab44cfc931df81fee2695d758701e12156f12f`. API и daemon: race/vet/strict lint/govulncheck pass; две advisories в модулях без найденных достижимых вызовов. `buf lint` и повторная генерация без изменения hashes прошли; API version не опубликована, daemon checks использовали временные требования go.work с восстановлением manifests. Research: sbx v0.50.1 help отдельно описывает `exec -i/-t` и `run --name` reattach; implementation: protocol only; validation: unit only. stdin/TTY/resize в VM, SDK/CLI, агентские образы, guest Docker и независимый security review всё ещё не реализованы.

**Run and interactive exec end-to-end, 2026-10-31:** `ksbx run` is now implemented for the shell agent: it creates a sandbox (or reuses `--name`), starts a stopped sandbox, attaches through the interactive exec session, and prints only the sandbox ID for `--detach`. The workspace defaults to the current directory; one explicit PATH is supported, and a reused sandbox whose stored workspace differs from an explicitly requested path is rejected rather than silently mounted differently. `--image` overrides the new-sandbox image. Agent images (`claude`, `codex`, …), kits/templates, additional/read-only workspaces, the Docker reuse prompt and `--rm` are still absent and are rejected or omitted explicitly. Auto-generated names use `<agent>-<8 hex>`; the original `sbx` prints a UUID and a different progress format, so output parity is not claimed. The command is documented in `sandboxes-cli` and routed through the public SDK only.

Interactive exec is wired from the additive `ExecSession` RPC through daemon service/runtime native containerd executor to typed SDK `Sessions` and CLI `exec -i/-t/-it`. Live macOS ARM64 evidence on an owned Alpine VM: `exec -t` reported a TTY (`stdin-tty`); `exec -it` started at 25×90, propagated a SIGWINCH resize to 41×101, read `hello-tty`, and returned guest output; `run --detach`/`run --name` reused the sandbox, and a PTY `run --name` attach printed `run-attach-ok` at 30×100 and exited 0. Cleanup removed only the owned sandbox and verified resources were gone; this final run used the rebuilt final source; the runtime shim/kernel/EROFS were reused from the existing local patched bundle rather than a clean-room build, and no network policy, registry auth or guest Docker was exercised. Raw log: `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-final-e2e.log` SHA-256 `8e052a34459c0d277b50648f3a1b75a2c7e8b1c8dbb42464c30c7af04030959c` (script `ksbx-final-e2e.py` SHA-256 `f71446f1c1c57d575b8b7f5bf2dac4b7cc940e82890480388abb78c21662b648`). An earlier pass on the immediately preceding build is `ksbx-run-e2e.log` SHA-256 `bb45f111dc58ee704c14461d4db0e00c73cdef7dbcbcb0ac98f386b74f493387`; the `ksbx-run-e2e-first.log` SHA-256 `ba863978121b07eb36e09f541d2af76a597939802c7c2fcd1c081bf5e8762cc0` additionally records a harness-induced PTY timeout (an unscripted guest `read`, not a product assertion). A controlled original `sbx v0.50.1` (binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`) comparison created its own uniquely named shell sandbox: `exec -t` was `stdin-tty`, `exec -it` matched the 25×90 → 41×101 resize and `hello-tty` input, and `sbx run --name NAME -- -c 'printf reattach-ok'` reattached and printed `reattach-ok` (with its own terminal-title escapes). In this non-TTY probe `sbx run --name NAME` without `--detach` failed with `inspect exec: context deadline exceeded`; Rheic closes stdin and exits instead, an observed difference rather than a parity claim. Raw: `sbx-compare.log` SHA-256 `00d1ea227533d28192f8a05d35931e29ffc536914046dc3a25d1783b543e5d57`; the owned sandbox was removed and `sbx ls` confirmed only the pre-existing unrelated sandbox remained.

Fresh selected race tests: CLI 11 tests (`cli-selected.txt` SHA-256 `0b0c921918c62775e04ffc0903761ed9871c8a5714bb89418b7a011b275a9abe`), SDK 3 (`sdk-selected.txt` `df499bd94518494d24f25185a32c84cabe0968d6586aef4febdbd8701db4a60a`), daemon 2 top-level (11 including subtests, `daemon-selected.txt` `64165eb8798afc78cc8b921497f539996eb7f66da7573822f4a8bc2fc8b3810c`), runtime 7 (`runtime-selected.txt` `07bda6d4c604503749e12400fb9fb6eb51b5e0cb454d2f6f874504ef0c52e8bb`). Full `go test -race -count=1 ./...` passed for all eight modules; CLI and SDK `go vet` and strict `golangci-lint` reported 0 issues. `ksbx` binary (final source) SHA-256 `b840b9c997636b062ed6355dedf400dc3c38b561cddb2f38a6830e89edb82477`, daemon SHA-256 `7f27880276b5f9e676df203c33945c9abc4d78ea852dda96dc3fdbc3f1231b92`; Go 1.27.3, containerd 2.4.2, nerdbox shim `8f4013541ebf8d9b1eabf037f1878786868aadc9463b64dfd53da0c2630dcd01`, kernel `1c7099d62034c59fbc037aa57f66f4e24c406c65da946bfa5894bb471953f243`, EROFS `4cf6b84bbc8d0635a24a354942c36e3711226ad588675b5772a279c670a37a8f`. These checks used local workspace checkouts with temporary versioned replacements because API `v0.0.3` and SDK `v0.0.4` tags are still unpublished; module manifests were not modified. Remaining gaps: agent images and registry auth for them, `ksbx run` prompt/reuse parity, `--rm`, extra/RO workspaces, kit/template, env/user/signal and 127 semantics, crash/signal terminal restore, and guest Docker. No full Docker Sandboxes parity claim.

**Exec env/env-file/user and ls formats, 2026-10-31:** the local protobuf contract is extended additively: `ExecRequest` and `ExecSessionOpen` now carry `repeated string env` and `string user`. The daemon forwards them to the runtime, SDK passes them for both unary exec and interactive sessions, and CLI adds `-e/--env KEY=VALUE`, repeated `--env-file FILE`, and `-u/--user uid[:gid]`. Environment is fail-closed: `KEY=VALUE` is used verbatim, an explicit bare `KEY` copies that one host variable (an unset key is skipped), and invalid names, NUL, oversized entries, invalid env-file lines and more than 256 entries are rejected. No other host variables are read. Env-file input is bounded to 1 MiB and supports blank lines and `#` comments; values are never included in errors. The runtime merges overrides with the image/process environment in place, with the last duplicate winning. User overrides are applied to the OCI process spec; numeric `uid[:gid]` is supported, and a later step adds guest-resolved user/group names while a bare uid keeps the process specification GID. The `ctr` CLI fallback explicitly rejects env/user instead of silently dropping them. API source SHA-256 is `c62ba3daf9684f117877d3d810a747a691ff43482d8d772826d0823e7e0051a0`; bindings were regenerated with buf 1.66.0, protoc-gen-go 1.36.11 and protoc-gen-go-grpc 1.6.0.

`ksbx ls` now supports `--format table|json|yaml`, `--json` and `-q/--quiet` (names only), with pagination collected before structured output and cycles rejected. JSON/YAML fields are `name`, `id`, `agent`, `status`, `image`, `workspaces`, `generation`, `created_at`, `updated_at`; `agent` is currently empty because the local sandbox record does not store it, and Docker's `last_used_at`/`detached` fields are absent. Table output is unchanged. `--quiet` cannot be combined with a structured format, and invalid formats/pages fail closed.

Live macOS ARM64 E2E on an owned Alpine VM: `exec --env-file … -e FOO=bar -e FROM_FILE=override -u 1000:1001` printed `FOO=bar FROM=override UID=1000 GID=1001`; duplicate `-e DUP` used the last value; `exec -t -u 0:0 id -u` printed `0`; `ls --format json`, `--format yaml` and `-q` returned the owned sandbox; the sandbox was removed and no processes remained. Raw: `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-env-list-final.log` SHA-256 `d631b89fb6b63e0af9b3015b971f52de3399a9d184b3baed7de9a6878d7a3f53` (script `ksbx-env-list-final.py` SHA-256 `df1fae1397796f62db414dc4b5fb55edb464cd5b6661fdb00ac8511661115b87`). Owned original `sbx v0.50.1` comparison produced the identical `FOO=bar UID=1000 GID=1001` for `exec -e FOO=bar -u 1000:1001`, `0` for `-u 0:0`, and its `ls --format json|yaml|-q` reference shape included `agent`, `last_used_at` and `detached`; raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/sbx-env-ls-compare.log` SHA-256 `b1986a3d9423c4cc96d4b91e00e391843c6f9e84e9b0d982e82f8c2a8def051e`. Its owned sandbox was removed and the unrelated pre-existing sandbox was untouched.

Fresh selected race tests: CLI 21 tests (`cli-exec-list-selected.txt` SHA-256 `0e5f5684fa7061e8606c5cb2b8586d24d6cf9d922cfe8fd0b33a3670fda71cee`), SDK 5 (`sdk-exec-env-selected.txt` `fd067011914f640f67281b7386de3046706faa6fe5bf5b3c0a8840a21852a5f9`), daemon 12 including subtests (`daemon-exec-env-selected.txt` `8a3e6ded73519b8bf3c4e51caabf1b17a9486c8c67a620fc4be6663648afee2b`), runtime 9 (`runtime-exec-env-selected.txt` `fbbccf3f63ab4ad611752ddba52f73a2b1f2ac242ad746ae7d16f3915c12289d`), API source hash test 1 (`api-source-selected.txt` `eab5b2fb8dea4a8ac0090bbc15c530948334890710bb8bff7754b8b19ea1b70e`). Full `go test -race -count=1 ./...` passed for the affected API/SDK/CLI/daemon/runtime modules; `go vet` and strict `golangci-lint` reported 0 issues for those modules. Final `ksbx` binary SHA-256 `f15482ba6fcd6d342200dbe0fb4423f118aecf1febb0b79d15cd0c84cf0a36f9`, daemon `044190b7549b0b7829ffca4d223c616a498c86c74a4c4f6f45eb885e21775c2c`; runtime shim `8f4013541ebf8d9b1eabf037f1878786868aadc9463b64dfd53da0c2630dcd01`, kernel `1c7099d62034c59fbc037aa57f66f4e24c406c65da946bfa5894bb471953f243`, EROFS `4cf6b84bbc8d0635a24a354942c36e3711226ad588675b5772a279c670a37a8f` (existing local patched bundle, not a clean-room build).

Local workspace testing now works directly through `modules/go.work`: version-scoped development replacements map the unpublished `sandboxes-api v0.0.3` and `sandboxes-go-sdk v0.0.4` requirements to the sibling checkouts; module `go.mod`/`go.sum` files remain pinned for CI. Remaining gaps: user-name resolution, signal/127 semantics, `ls` filters/prune, exact Docker JSON (`last_used_at`, `detached`, real agent), agent images, guest Docker and registry/network policy. No full Docker Sandboxes parity claim.

**Create sizing, multi-target lifecycle, prune and run env/rm, 2026-10-31:** `CreateRequest` now carries optional `cpus` and `memory_mib`; `Sandbox` returns them. The daemon validates CPU 1–64 and memory 128–65536 MiB (zero selects 2 CPU / 1024 MiB defaults), passes the values to `runtime.Config`, persists them, and includes them in idempotency comparison. SQLite migrates existing databases forward by adding `cpus`/`memory_mib` columns with the previous defaults; a test creates a legacy schema, reopens it and verifies defaults plus a new roundtrip. API source SHA-256 is `4008322f5f0159cc5ee76176630a6cbd70175979a4bcecc9ee48fd30def8eadc`.

CLI parity added: `create --cpus/--memory` (binary units such as `512m`, `2g`), `run --cpus/--memory` for new sandboxes with an explicit warning when reusing an existing sandbox (sizing is not retroactive), `run -e/--env` and `--env-file` for the agent session, `run --rm` (rejected with `--detach`), `get` name resolution, `stop`/`start` with multiple names, `rm` with multiple names plus confirmation (non-TTY requires `-f/--force`; confirmed removal is allowed to force-delete a running sandbox), and `prune --dry-run/-f` for stopped sandboxes only. `ls` JSON/YAML now also exposes `cpus` and `memory_mib`. `prune --filter until=...`, rm/prune JSON output and stopped_at tracking are implemented.

Live macOS ARM64 E2E with two owned sandboxes: `run --detach --cpus 1 --memory 512m` and a default sandbox returned/got `cpus: 1, memory_mib: 512` and `cpus: 2, memory_mib: 1024`; `ls --format json` matched; `stop A B` and `start A B` changed both statuses; `run --name B -e FOO=bar -- -c …` printed `bar`; `run --name A --rm -- -c 'printf rm-ok'` printed `rm-ok` and removed only A; `rm -f B` removed the other; a third stopped sandbox was shown by `prune --dry-run` and removed by `prune -f`, leaving `[]`. Cleanup removed all owned containers and no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-res-lifecycle-final.log` SHA-256 `817366eac6f0a8e580713698d2672f19bd4331f1948ef285716d98d227169b4a` (script `ksbx-res-lifecycle-final.py` SHA-256 `7b8115e8c24dfb994d8df8226881d313b4393ce64f73684ef7a2737c0c94dbb2`). Read-only original `sbx v0.50.1` help baseline confirms `run --cpus/--memory/--rm/-e/--env-file`, `rm SANDBOX... --all/-f`, `prune --dry-run/-f` and `stop SANDBOX...`; captured in `sbx-lifecycle-help.log` SHA-256 `fd9c31201dcf992d06f152b213c14a952582754d2f2c8a64e4b2817f9e616a81`. This is help/semantics alignment, not a live Docker sizing comparison.

Fresh selected race tests: CLI 27 (`cli-lifecycle-selected.txt` SHA-256 `51b7ff80226efbce0f7fe7cc79755f560c1eec631af94f61ecf3dfdef3571fdb`), daemon service/store 3 top-level (`daemon-resources-selected.txt` `7cc978cd84cc62000142ea883a2a4e06ac223ed19b9b08e350649c43bb10ec26`), SDK 1 (`sdk-resources-selected.txt` `947e23f11e46ff0d0f20e240734f0a405a76281b87509df5331ae78bee478916`). Final `ksbx` binary SHA-256 `c89a7a301b5135cfadba64c33ab6a6a195297311ec6bd5082cd1fbb3e1ece391`, daemon `f22a9461c163e7e480eb486a21352ba9d68fabb370fcfcaf810c2c72739004f6`; runtime assets were the same existing local patched bundle. Remaining gaps: agents/kits/templates, exact Docker JSON (`agent`, `last_used_at`, `detached`), user-name resolution, signals/127, cp/ports, guest Docker and registry/network policy. No full Docker Sandboxes parity claim.

**`ksbx cp` files/directories, 2026-10-31:** added a host↔sandbox copy command using the existing interactive exec transport, with no new RPC. Exactly one side is `SANDBOX:PATH` (absolute guest path); sessions are non-TTY. Host→guest builds a USTAR stream (GNU atime/ctime fields are misread by the pinned Alpine BusyBox tar as a path prefix) and extracts it in the sandbox under the target parent; guest→host runs guest `tar -cf -` and parses the stream on the host. Host extraction uses `os.Root` and rejects absolute/`..` paths, symlinks, hard links and special entries; it bounds the archive to 100000 entries and 4 GiB, sanitizes modes, replaces existing targets only after a safe unlink, and treats an existing host directory as a container. Host source symlinks/special files are rejected; `--follow-link` is not implemented.

Live macOS ARM64 E2E with owned sandboxes: host file → guest read `hello-cp`; host directory tree → guest read `nested-cp`; guest file → host exact path; guest directory → existing host directory; file → existing host directory. All cp calls exited 0, the sandbox was removed, and two additional owned sandboxes were removed by `rm --all --force`; no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-cp-final.log` SHA-256 `a44f1f0e5e965d54d8e835629d18e30c31e7ec19ee418a4316f15794a8560984` (script `ksbx-cp-final.py` SHA-256 `75febe28c4561c799190f7de2631ffa79d8b8ab09bf982cd670de9e057aa1716`). Read-only original `sbx cp --help` baseline confirms `SRC DST`, one `SANDBOX:PATH`, directory-into-existing-directory semantics and `-L/--follow-link`; captured in `sbx-cp-help.log` SHA-256 `3b04521c61038b7239f39f7ec634109595043bbcaac63e3c432ebcf3f87fa2a1`. Rheic now detects an existing guest directory and places the source inside it, and supports top-level `-L/--follow-link` in both directions; nested followed links and the Docker workspace-symlink boundary are still absent, as are ownership/xattrs/sparse files.

Fresh selected race tests: 8 cp-helper tests (`cli-cp-selected.txt` SHA-256 `52d682b9d8ec9b0e30afe38da221608502a788e5e065b2499f3f531fa0d37293`). Final `ksbx` binary SHA-256 `502b03c518614210520d8722a75cd1ae8b4c7cc54ac714e035a1fe523a1b3bab`, daemon `62882a1adb46749b3521ac79cf6fe150caf3ca322574193c70c8d7f0bfea21e3`; the daemon binary hash changed from the previous run only because it was rebuilt from the same source. The copy path was tested with the existing local patched runtime bundle; no network policy or guest Docker was exercised. Remaining cp gaps: `--follow-link`, exact Docker destination/workspace boundary parity, guest-to-guest, ownership/xattrs/sparse files, and platform-specific path rules. No full Docker Sandboxes parity claim.

**Diagnostics, output polish and explicit host-env copy, 2026-10-31:** added `ksbx diagnose [--json]`, which checks the configured socket path, calls `List` under a five-second deadline, reports sandbox/running/stopped counts and exits nonzero on daemon failure. It intentionally does not diagnose containerd, image, gateway or credential state yet. `ksbx stop`/`start` now accept `--format table|json|yaml` and `--json` with operation records (`id`, sandbox_id, kind, state, generation, error, created_at, updated_at). `-e NAME` now copies exactly that one explicitly named host environment variable, matching Docker's documented behavior; an unset name is skipped, no other host variables are read, and values are not logged. Host→guest `cp` now treats a guest destination ending in `/` as a directory container.

Live state-only daemon E2E: `ksbx diagnose` reported `socket: … (present)`, `daemon: ok`, `sandboxes: 1 (running 0, stopped 1)`; `--json` returned the same fields and exited 0. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-diagnose-final.log` SHA-256 `5f25d568e34794e3e81977d6c6a9278af22df32817b75b1b52f5c393a0306ae6` (script `ksbx-diagnose-final.py` SHA-256 `ed4c6997b2c3d105fa028dc5edda75cc446cd0f85d53c9dec5907c45a4d10b64`). Fresh selected race tests: 6 (`cli-diagnose-formats-selected.txt` SHA-256 `b0db97f7e4b1cb110135dc71379c8b4e28690107bf2ed35f269d76b8bb5b5f09`). Final `ksbx` binary SHA-256 `5b54155db98501575ad6fda30e02ee233aa2afd387e20aa288dd26b67623097d`, daemon `62882a1adb46749b3521ac79cf6fe150caf3ca322574193c70c8d7f0bfea21e3`. Remaining gaps are unchanged: agents/kits/templates, ports, exact Docker JSON/agent fields, user-name resolution, signals/127, guest Docker and registry/network policy. No full Docker Sandboxes parity claim.

**Structured lifecycle output, 2026-10-31:** `rm`, `prune` and `stop`/`start` now support `--format table|json|yaml` and `--json`. `rm`/`prune` emit operation records after successful deletes; `prune --dry-run` emits sandbox candidates; `--all` with JSON emits an empty array. `diagnose` remains text/JSON. Live state-only daemon E2E: created two sandboxes, `diagnose --json` reported two stopped, `prune --dry-run --json` listed both, `rm --all -f --json` emitted two delete operations, and `ls --json` ended `[]`. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-json-formats-final.log` SHA-256 `611af7ce2d52178dfef722942f699bef2c4de734285a30365ce68a3376d8a816` (script `ksbx-json-formats-final.py` SHA-256 `ccfd4d5b09b02cd3cfec3a9221eeb93fdce564c4d39ebf31ff96fc85fce3599d`). Final `ksbx` binary SHA-256 `3584a9b3662e7dc48194cb3414221f878108ccb13071bdcc21ece2726e076ad4`, daemon `62882a1adb46749b3521ac79cf6fe150caf3ca322574193c70c8d7f0bfea21e3`. Remaining gaps: agents/kits/templates, ports, exact Docker JSON/agent fields, user-name resolution, signals/127, guest Docker and registry/network policy. No full Docker Sandboxes parity claim.

**Stopped-at tracking and prune `until`, 2026-10-31:** `Sandbox` now carries `StoppedAt`; the daemon sets it on transitions to stopped, clears it on start, persists it in a migrated `stopped_at` SQLite column, and exposes `stopped_at_unix` in the local API. SDK and `ksbx ls --json`/`get` expose the timestamp. `ksbx prune` accepts `--filter until=RFC3339|UNIX_SECONDS|DURATION`; selection keeps only stopped sandboxes with a known stop time strictly before the cutoff, so an unknown stop time is never pruned. Negative/invalid filters fail closed. API source SHA-256 is `61aa521ca03c8dbcf421b0955c7184c03f4f2cd9a2904fede46e67ebc648e4b7`.

Live state-only daemon E2E: `ls --json` and `get` exposed `stopped_at`; `prune --dry-run --filter until=2030-01-01T00:00:00Z` selected both owned sandboxes; `until=2000-…` and `until=1h` selected none; `prune -f --filter until=2030-… --json` deleted both and `ls --json` ended `[]`. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-prune-until-final.log` SHA-256 `eab7a2f9f4022df7ed90b3e724ae93dc40aabd48145c2b7bc37d0e40ab250911` (script `ksbx-prune-until-final.py` SHA-256 `c63f4b2b993c26285677724f063d820255f2b0bf34b3452c7a64f5a1a87ac5e5`). Selected race tests: CLI 6 (`cli-prune-until-selected.txt` SHA-256 `23f78a68915e9156f3a9cfa490cf707051c4d8296238d563264bc01ef5b91f1c`), daemon service/store 3 top-level (`daemon-stopped-at-selected.txt` `42c1f996d3cb5a1e95c9765de4a4624ffcc11e13572d79eaf8833f7322e7bbbf`), SDK 1 (`sdk-stopped-at-selected.txt` `66f83c7982655c8cdc2d064147c95a5aad7ad8794f5fd43726da01a3c361a717`). The E2E binaries were `ksbx` SHA-256 `167ce253c82b32469e7807b494eb975a97b66b8c6ba5035f21ebe960b0a5b88f` and daemon `cbc932605cce457798b04ae1edffd64cb4f54a4882a7423e165afa78596dc357`; an equivalent switch refactor for a staticcheck cleanup rebuilt the current daemon as SHA-256 `24362c48e71cf6065f6011b124f39939632daa5e9f29bf6e358d5b113998cfaf`. Remaining gaps: agents/kits/templates, ports, exact Docker JSON/agent fields, user-name resolution, signals/127, guest Docker and registry/network policy. No full Docker Sandboxes parity claim.

**Multiple and read-only workspaces, 2026-10-31:** the local API now has `Workspace{path, read_only}`, `CreateRequest.workspaces` and `Sandbox.workspaces`; the SDK/daemon propagate them, SQLite persists a migrated JSON `workspaces` column (falling back to the legacy single `workspace` for old rows), and the runtime mounts every workspace at the same absolute guest path with `rbind:rw` or `rbind:ro`. The service accepts up to 16 absolute, unique paths, rejects relative/duplicate/empty paths, and idempotency compares the full workspace set. CLI `create` supports repeated `--workspace PATH[:ro]`; `run` accepts multiple positional workspaces after the agent (`run shell . /docs:ro`), defaults to the current directory, and refuses to reattach when an explicitly requested workspace set/mode differs. `ls`/`get` render the full set; the legacy `workspace` field remains the first path. API source SHA-256 is `dbeb657677d00c4fa1e074c7c4d66f1a9441df5c8e3e494172086bc4d5f829f4`.

Live macOS ARM64 E2E: created an owned sandbox with a RW and a RO workspace; `get` showed both `(rw)`/`(ro)`; guest could read both; writing to the RO mount failed with `Read-only file system` while the RW write succeeded on the host; the RO mount was still readable after stop/start; sandbox removed and no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-workspaces-final.log` SHA-256 `dda8f39657a7f659be71dfd0df81a7667875b4e4dab45587f039de2bfa0589c8` (script `ksbx-workspaces-final.py` SHA-256 `4d06a9bc05942caffd2f491b0d16c0810fd522304915f8e3fc07c4cfc044c023`). Selected race tests: CLI 4 (`cli-workspaces-selected.txt` SHA-256 `35f2afc364d3220a7129fdedd0a8fe27eebe0b540a34f058c3530c05fad1c588`), daemon service/store 4 top-level (`daemon-workspaces-selected.txt` `162c493d3c6c9f84370f6f58c869005446dcdac67523b91519f859b43b86f418`), SDK 1 (`sdk-workspaces-selected.txt` `f799ec1210867fea3778757fe48db50f43ce6d26347d3f6053c50f2d334e22b9`). E2E binaries were `ksbx` `5fb5da8d92532728d54e27f304ce349ecbdc1856104f54552145ed1fd8bfbb31` and daemon `7578254652ef1c81ef334762efbd651b530088737ee69dac3ff9de68065dfdf4`; lint-only refactors rebuilt the current binaries as `ksbx` `e2e578e897b4bacf27df898eb596cfe31ed293eae79b8ebfd6d239d0a7665d46` and daemon `67719603588ff3a449475ba458d460dd66973f2d4770b5a7d864acc82a15656a`. Remaining: hardlink/symlink workspace boundary, per-mount cache mode, quota/disk-full behavior, extra workspace path rules on Windows, agents/kits/templates, ports, exact Docker JSON, user names, signals/127, guest Docker and registry/network policy. No full Docker Sandboxes parity claim.

**TCP port publishing and listing, 2026-10-31:** the local API now has `Port{host, guest, protocol}`, `CreateRequest.ports` and `Sandbox.ports`; SQLite persists a migrated `ports` JSON column. The service accepts up to 32 unique host ports with non-zero host/guest and only `tcp`, passes them through `runtime.Config`/`Handle`, and the gateway adapter renders them as gvproxy `forwards`. Ports are reapplied on `Start` and on exec auto-start. CLI `create`/`run` accept repeated `--publish HOST:GUEST[/tcp]`; `ksbx ports SANDBOX` lists table/json/yaml; `ls`/`get` include ports. API source SHA-256 is `073217a8024463135b38052e64c2503e0e37a4b16fc23ee8abc368eacbe04b1e`.

Live macOS ARM64 E2E with the patched gvproxy, real owned VM and two owned ports: created a sandbox with `--publish 18080:8080`; `ports` showed `18080 8080 tcp` and JSON matched; a guest one-shot `nc` server was reachable from the host at `127.0.0.1:18080` returning `port-ok`; after `stop`/`start` the same forward worked again; sandbox removed and no containerd/daemon/shim/gvproxy processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-ports-final.log` SHA-256 `1274c507d2943974e1b3cf4369dd074dc0d0bb700322372b1f8b3b77a1647d6a` (script `ksbx-ports-final.py` SHA-256 `c58f217fd2152ae6d643e2f36b628708a4512e25e9606684fe3dfa8775e27c91`). Read-only `sbx ports --help` baseline documents dynamic publish/unpublish, ephemeral host ports, tcp/udp/tcp4/tcp6/udp4/udp6 and IPv4/IPv6 loopback; captured in `sbx-ports-help.log` SHA-256 `7034ad2953713787e75a344275646cdd04df88208f7abe523372e5c4f8f673d8`. Rheic implements only create-time TCP `HOST:GUEST`, explicit host port and list; dynamic `ports --publish/--unpublish`, UDP, IPv6, ephemeral/public bindings and revoke are absent.

Selected race tests: CLI 5 (`cli-ports-selected.txt` SHA-256 `d9237c5c3fe5e9a2a444eb2ee2c0cb4736843e83f0220588d7a6c678afc04aef`), daemon service/network/store 5 top-level (`daemon-ports-selected.txt` `343a4231eca040992eac4e6ffc8747169f29a81445bdc3e580da4b68977fca6f`), runtime 1 (`runtime-ports-selected.txt` `7f27bd893c8916e6ec28abd47c8bd7b570701aa330062201a1fa1df2c203d15e`), SDK 1 (`sdk-ports-selected.txt` `c252ed8e0d58802ba1619e36c52fe5d054f30e983effd8fa57d2b41b1afb961f`). E2E binaries were `ksbx` `c18237d0b064d5b60ef2ef4fc04fc57e0a7c435765f0b4255939a225853ae63c` and daemon `d999066d4d9d548ba0a77120f46961c24107e4c2e367ab9162a57117bfc30d5c`; lint-only refactors rebuilt the current binaries as `ksbx` `fa0c6071d34f08b02de8a580be323acc77e95ca9d9877dad9e55ebf0a1f074f0` and daemon `3118243348bbd24fc5695890772cf46f2d4d2c64ea744f34f286ac31277d277b`. Remaining: dynamic publish/unpublish, UDP/IPv6/public/ephemeral host bindings, conflict detection beyond duplicate create-time host ports, revocation, agents/kits/templates, exact Docker JSON, user names, signals/127, guest Docker and registry/network policy. No full Docker Sandboxes parity claim.

**`cp` destination and follow-link parity, 2026-10-31:** host→guest now probes an existing guest directory with a non-interactive `test -d` exec and places the source inside it, matching Docker's documented destination rule; guest→host keeps exact-target or existing-host-directory behavior. `-L/--follow-link` follows a top-level source symlink for host→guest and passes `-h` to guest tar for guest→host; nested followed links remain rejected. Live macOS ARM64 E2E: `cp file ws:/tmp` landed at `/tmp/file` and was readable; symlink source failed without `-L`, succeeded with `-L`; guest symlink failed default and succeeded with `-L`; sandbox removed, no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-cp-follow-final.log` SHA-256 `00f0536987751378fb0231bcd6bbecb47abb648b70ae21385014ac8d1cfba170` (script `ksbx-cp-follow-final.py` SHA-256 `32d80bec6055e1d16760a9882e8fc2cd763de8f64a5b02a75980eed4d18db3e0`). Selected race tests: 9 cp helpers (`cli-cp-follow-selected.txt` SHA-256 `0ea4fd6593767813b33dcf3e1ebfc40ed1dcfd0b6c68f24cbee1bae388d41f80`). E2E binaries: `ksbx` `0cfc2651dd5df2ebf150f079c612de8538e73478abf7fcdfb929b6bcf573aeb1`, daemon `3118243348bbd24fc5695890772cf46f2d4d2c64ea744f34f286ac31277d277b`. Remaining: nested followed links, workspace-symlink boundary, ownership/xattrs/sparse files, agents/kits/templates, exact Docker JSON, user names, signals/127, guest Docker and registry/network policy. No full Docker Sandboxes parity claim.

**Create-time IPv4 egress policy, 2026-10-31:** the API now carries `NetworkRule{protocol, cidr, port}` allow/deny lists on `CreateRequest` and `Sandbox`; SQLite persists migrated `allow_rules`/`deny_rules` JSON; the service validates at most 64 IPv4 CIDR rules per list with tcp/udp and non-domain CIDRs, includes them in idempotency, and passes them through runtime `Config`/`Handle` to the gateway adapter, which maps them to gvproxy policy rules. `Start` and exec auto-start reapply them. CLI `create`/`run` accept repeated `--allow-network CIDR[:PORT]` and `--deny-network CIDR[:PORT]` (optional `udp:` prefix); `ls`/`get` expose rules. API source SHA-256 is `d01a1c2cbe57bd2d1cb7e3f6ee37963123a554d5a44f2acc73cd8402b38e9775`.

Live macOS ARM64 E2E with patched gvproxy, real VM and a controlled host HTTP fixture: a sandbox created with `--allow-network 0.0.0.0/0:18081` reached the fixture through `192.168.127.254:18081` and returned `egress-ok`; a sibling sandbox with no allow rule failed with `Connection refused`; the allowed sandbox still reached the fixture after `stop`/`start`; both sandboxes removed and no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-egress-final.log` SHA-256 `a7e67e95603c8eb7e7581eab99e0c2a4803171c400ea482162611128932db1e3` (script `ksbx-egress-final.py` SHA-256 `b8f974511abcb536b4dbd672143fcecc9f561cf059a4c376ccea31e5632a9ead`). Read-only `sbx policy --help` baseline shows global/sandbox allow/deny/list/remove, approvals, profiles, check, log and refresh; captured in `sbx-policy-help.log` SHA-256 `1db73eb8fdddb66fb8100ea2028b348ddb86575443989ba796153c6d52fa0956`. Rheic implements only create-time IPv4 CIDR allow/deny plus inspection; domains/wildcards, dynamic policy commands, approvals, profiles, check/log/refresh, policy change/revoke and IPv6 are absent.

Selected race tests: CLI 3 (`cli-egress-selected.txt` SHA-256 `40b49373d994c4d46c54fb7a53567bc5d2489a916eeaaa556926d7dd2cb0fa0a`), daemon service/store/network 4 top-level (`daemon-egress-selected.txt` `39d3f4232c9009fe20488494974dac4a98f67c13dad1018430015a9e30ae9f9d`), runtime 1 (`runtime-egress-selected.txt` `4b8c268139ea74df844472521c2c9966c493b07f2e489e6c8e23bf3ec15f7682`), SDK 1 (`sdk-egress-selected.txt` `dbc46fa5794807b3e758c90c626d9d2c872281b04fd0f2ca031db52892e22c6d`). E2E binaries were `ksbx` `2d1e70682636bb2509b4288cf37fe86e0b22b9497e90a2663ba0d17bb91375c5` and daemon `cd6a0c9731828b15a4f92a579b1042b25db6c748fb941411e96cbb539448738d`; lint-only refactors rebuilt the current binaries as `ksbx` `70c43b610ab10e19fa55b597dda25965845673eb89f2a02022897543b049997f` and daemon `7428fc9ad715db5481c487c66815e98b30c3b14d6701a9cabb4488fb621ecda1`. Remaining: dynamic policy/approval/profile/log, domain/DNS-policy enforcement, IPv6, user names, signals/127, agents/kits/templates, exact Docker JSON, guest Docker and registry/network broker. No full Docker Sandboxes parity claim.

**Policy inspection and check, 2026-10-31:** `ksbx policy ls SANDBOX` renders stored allow/deny rules as table/json/yaml, `ksbx policy inspect` is an alias, and `ksbx policy check SANDBOX IP|CIDR PORT [PROTOCOL]` evaluates them with the same semantics as the gateway (deny wins, protocol match, port 0 means any, IPv4 CIDR, default deny). It exits 0 for allowed and 1 for denied; dynamic allow/deny/rm/reset/approval/profile/log subcommands fail closed with a recreate-with-flags message. Live state-only daemon E2E (no VM): created a stopped sandbox with `--allow-network 10.0.0.0/8:443 --deny-network 10.9.0.0/16:443`; `policy ls`/`--json` showed both rules; `check 10.1.2.3 443` allowed, `check 10.9.1.2 443` denied by the deny rule, `check 192.0.2.1 443` and `check 10.1.2.3 80` hit default deny; `policy allow` exited 1 with the unsupported message; sandbox removed and daemon stopped. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-policy-final.log` SHA-256 `eaa6c1e76cae59e80403eaeb0c87a088d0f0fce8333a80c8e0fb240d249a0f04` (script `ksbx-policy-final.py` SHA-256 `ec9f891463a7e935ed9f2625e0784436b5bdfa55b54caf75479f3819a2225231`). Selected race tests: 2 (`cli-policy-selected.txt` SHA-256 `5f8718e3602672021fa67c2707063fdeeb132484ad9ec5c77261ae4e2c57f192`). E2E binaries: `ksbx` `6968a7b84eb37f9474dc197781895a17a372b347384d5f6d870673ccd38c29c9`, daemon `7428fc9ad715db5481c487c66815e98b30c3b14d6701a9cabb4488fb621ecda1`. Remaining: dynamic policy add/remove/revoke, approvals/profiles/log/refresh, domains/wildcards, IPv6, agents/kits/templates, exact Docker JSON, user names, signals/127, guest Docker and registry broker. No full Docker Sandboxes parity claim.

**Guest user/group name resolution, 2026-10-31:** the native runtime now accepts `uid[:gid]`, `name` or `name:group`. Non-numeric users are resolved inside the running guest with a short root probe `/bin/sh -c 'id -u "$1" && id -g "$1"'`; group names use a bounded `awk` lookup over `/etc/group`. The user string is passed as an argument, never interpolated into shell code, and names are restricted to a conservative token set. Validation and CLI `-u/--user` help were updated; numeric behavior is unchanged. Live macOS ARM64 E2E on an owned Alpine VM: `-u root id -u` → 0, `-u root id -g` → 0, `-u nobody id -u` → 65534, `-u nobody:nogroup id -g` → 65533, `-u 0:0 id -u` → 0; `-u missing-user` failed with `resolve user "missing-user": guest user does not exist` and exit 125; sandbox removed and no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-user-final.log` SHA-256 `37c51c2f9fa9eeb7e1193ca73a6cfe7d41c3b8553700713a16bd5ebceda52cb0` (script `ksbx-user-final.py` SHA-256 `1f4042629eae85f8e4fb3ec995394818846210394956077bee80b14ee2591c07`). Selected race tests: CLI 3 (`cli-user-selected.txt` SHA-256 `8b15e297047cfbdad85763291159001d503d3ea384ba580b7da32e64d136c341`), runtime 2 (`runtime-user-selected.txt` `2d92b5d182f0e0832fa601f058dc2623ae0f21321730ca7ed2cd81f730cc3871`). E2E binaries were `ksbx` `0984d8fc96b05ad9b743b37f3eb8eb3de3c9fb78c7c5529931856133519ecda5` and daemon `a06d2c94c0c9ce6f8623baab60bfae704753f8fd0f5c274cf22cadb8590bf915`; a lint-only refactor rebuilt the current daemon as `ba2a543dc042d9eb6187b5dd121840f5ea07fd2c0e2f40c94b36e0f061dce1cd` (ksbx unchanged). Limits: probe requires `/bin/sh`, `id` and `awk` in the image; NSS/LDAP and non-`/etc` identity sources are not consulted; name syntax is restricted; signals/127 remain absent. No full Docker Sandboxes parity claim.

**Exec exit codes and signals, 2026-10-31:** native exec now classifies containerd start failures: an executable missing from `$PATH` returns 127, an existing non-executable path returns 126, and other start failures remain sandbox/runtime errors (125). The original message is written to stderr. Guest signal exits already propagated as 128+signal. Live macOS ARM64 E2E on an owned Alpine VM: `sh -c 'exit 42'` → 42, missing command → 127, `/etc/passwd` → 126, `kill -TERM $$` → 143, `kill -KILL $$` → 137; sandbox removed and no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-exit-signal-final.log` SHA-256 `98fc0060dcbb67d030c970c22f5f5186e370d9fc94a24142e0c307769bf8251f` (script `ksbx-exit-signal-final.py` SHA-256 `879f4cb8be7c102a306a26c4f1a81f0d0d48c13640dc873646f0f3041e62d2e6`). Selected race tests: runtime 2 (`runtime-exit-signal-selected.txt` SHA-256 `501c2ca61ed250f48757e46c49b4520d3616f7bdcfc7aa43c7f9c3489a46ad99`). E2E binaries were `ksbx` `0984d8fc96b05ad9b743b37f3eb8eb3de3c9fb78c7c5529931856133519ecda5` and daemon `7cf0180ac126d4e59202d0cf3c6fcfaa0adbc11b21ca247ab44225b6b9cfab81`; lint-only refactors rebuilt the current daemon as `f2472f5d40443ed0c8fcf887a8e12340aca9989cada8bb8fd6dc163f42160956` (ksbx unchanged). Limits: host-to-guest interactive signal forwarding, detach keys, and PTY signal semantics remain absent; start-error classification is text-based against the containerd/nerdbox error surface. No full Docker Sandboxes parity claim.

**`ls` metadata parity, 2026-10-31:** sandboxes now persist `agent`, `detached` and `last_used_at` (nanosecond precision in SQLite and an additive API nanosecond field). `run` records the agent and `--detach`; create/start set `last_used_at`; each exec refreshes it without losing state/generation. `ls --json` now emits the observed Docker fields `agent`, `status`, `last_used_at`, `workspaces`, `created_at` and `detached` (omitempty), plus the existing image/ports/policy/resource fields. The table is now Docker-like: `SANDBOX AGENT STATUS PORTS WORKSPACE CREATED` with relative age; `get` prints agent/detached/last_used_at. Live macOS ARM64 E2E on an owned Alpine VM: `run --detach --name … shell …` produced JSON with `agent:"shell"`, `detached:true`, a populated `last_used_at`; the table showed the new columns; `exec` succeeded and `get` still reported shell/detached; sandbox removed and no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-meta-final.log` SHA-256 `237c7839b0e4c7e959ab5a5acc15a46630b22f42895cb7a9c4fc1833da2b304f` (script `ksbx-meta-final.py` SHA-256 `c9b0e1625779aff9a528e331c60b3f3c173ca36ebd4404c47956445fdab97c2e`). Selected race tests: CLI 2 (`cli-meta-selected.txt` SHA-256 `af3f8cc0ce39d05adcf6c12b40bdca70cf6f4bb06fa8d2ecf5676b56ca3a977f`), daemon service/store 3 top-level (`daemon-meta-selected.txt` `a55d9b5838316ae6492a5bbe82aa2089bdc16fdf9ab6a22dbd57924dfb41a2f8`), SDK 1 (`sdk-meta-selected.txt` `2d85dbbb9fddaadf9bdd400edc5f7985c85254bb22192097699635aadfcb921d`). E2E binaries: `ksbx` `6223e1d5d19864f9d361e46e500e6dcc4e16c0ee8b23b1250ae3ed9ff8fc15f3`, daemon `340ee9741a36dcdc1b562538e0c9f8c4bfb2aeb9aca0a302d5fedc9efd041fae`. Limits: `agent` is only recorded by `run` (plain `create` leaves it empty); exact Docker agent-image metadata and `last_used_at` semantics for non-exec operations are not established; extra JSON fields (image/ports/policy/resources) remain. No full Docker Sandboxes parity claim.

**Docker-like create grammar, 2026-10-31:** `ksbx create` now accepts `create AGENT [PATH...]` with optional `--name NAME`, matching the observed Docker usage. A missing PATH creates a mountless sandbox; PATH arguments support `:ro` and are combined with the legacy repeated `--workspace` flags. Auto-generated names use `<agent>-<8 hex>`. The legacy `create NAME` and name-first forms still work; non-shell agents are rejected before connecting. The agent is persisted and appears in `ls`. Live state-only daemon E2E (no VM): `create --name dev shell work /tmp:ro` produced an owned stopped sandbox with `agent:"shell"` and two workspaces; `create shell work` auto-named `shell-<hex>`; both were removed and `ls --json` ended `[]`. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-create-final.log` SHA-256 `ae363514c63d873d3a7d5f287a99c4004aeba5bb9913cf5fbf24676c11407278` (script `ksbx-create-final.py` SHA-256 `c98b4c1c8a4d52ca7a58c658b1dfb17878e75fbd22b86ec7e571d73f5adc5963`). Selected race tests: 3 (`cli-create-selected.txt` SHA-256 `30339cc6556e73e13115e817bc4fb3e8f4e7875e165210da4120069973b95370`). E2E binaries were `ksbx` `519859ec7f75c2e0b2820d80889dbb98c2838be3587b174b67f3ab3e96fe7714` and daemon `1f01de7fe9b3d652d5943f470116e86d75b0d462d2e68d2ed942ccd7c4889999`; a lint-only refactor rebuilt the current ksbx as `b1b294549e28ba2bdace9a1d2944e8f23a24f25a7ca1e0bc8bcd5d9994ec36ad` (daemon unchanged). Limits: only `shell` is implemented; kits/templates, reuse prompt and agent images remain absent.

**Verified gateway policy reload, 2026-10-31:** `gateway.Manager.Reload` no longer stops the gateway on every request. It rewrites the managed config, records the gateway log offset, sends SIGHUP, and waits for the patched gvproxy's appended `egress policy reloaded revision=N` acknowledgement; it also rejects non-advancing revisions. A missing/rejected acknowledgement stops the gateway and fails closed with `ErrReloadUnverified`. The live host-side test with the supplied patched gvproxy passed: start default-deny, reload revision 2, reject duplicate revision 2, then stop with socket cleanup. Raw manual ACK log `/private/tmp/ksbx-stage1-evidence.LNFzt5/gvproxy-reload-ack.log` SHA-256 `4fdd00ea417680607587963de177761c447e9d7f6e2602930dfd0059dd90f373`; live test output `gateway-reload-live.txt` SHA-256 `dcf98ca2e7ba8c451be1f987d55e2515a3719b3cd04661ff23ad5d936d6d8c8c`. Limits: this validates the gateway primitive only; daemon/API/CLI dynamic policy commands and live VM policy swap are not wired yet; forwards still cannot be reloaded.

**Live dynamic egress policy, 2026-10-31:** added an additive `SandboxService.UpdatePolicy` RPC, an optional SDK `PolicyService`, and CLI `policy allow|deny|rm SANDBOX CIDR[:PORT]`. The daemon validates rules, invokes the runtime `PolicyUpdater` for running sandboxes, and only persists after a verified gateway reload; reload failure marks the sandbox `unknown` and fails closed. Stopped sandboxes store the policy for the next start. API source SHA-256 is `ccc7b3474754873ebf3a15494d338edac71e68483bb8f99d1b250e1106471d85`.

Live macOS ARM64 E2E with patched gvproxy, real VM and a controlled host fixture: default-deny blocked `192.168.127.254:18084`; `policy allow …:18084` returned success and the **same running sandbox** immediately fetched `dynamic-ok` without restart; `policy ls` and `policy check` reflected the rule; `policy rm` immediately restored denial. Sandbox removed and no containerd/daemon/shim/gvproxy/http.server processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-dynpol-final.log` SHA-256 `642b786bbea0be950dc10590f7f2c59b78511896f48fcb5ef96fdef2831d2030` (script `ksbx-dynpol-final.py` SHA-256 `7a9acfb3028a334424be8d716e673ba685afa98dd03c0adb8a176dcfabd17370`). Selected race tests: CLI 2 (`cli-dynpol-selected.txt` SHA-256 `923d462e13b5caf7e41e4205d318027f72806ca260e7b4cbb450f91dbafe06c2`), daemon service/network 3 top-level (`daemon-dynpol-selected.txt` `f56587c5e1b79542db7d98fe4154560f987581c957401da1e6b78eff6c2a0771`). E2E binaries: `ksbx` `55ede1d5173872dcb2ab999fa782bc94f0af188101b17bef2566a295354c6d1c`, daemon `6598f96b77b741521f1125fc268e04374ffa7e041346f3129a7fcd986398b028`. Limits: no domain/wildcard rules, approvals/profiles/log/reset/init/refresh, IPv6, or policy changes for forwarding; gateway reload ACK is log-based; API/SDK/CLI remain local-only. No full Docker Sandboxes parity claim.

**`cp` workspace symlink boundary, 2026-10-31:** host→guest `cp -L` now resolves the sandbox workspace list and refuses a followed top-level symlink whose target escapes the workspace containing the source. The check canonicalizes both the source location (following parent symlinks but not the final link) and the workspace, so a workspace reached through a symlink is handled. Unit tests cover inside/outside links and symlinked workspaces. Live macOS ARM64 E2E on an owned Alpine VM: a workspace symlink to an outside file was refused with `symbolic link target … escapes sandbox workspace …`, a link to an inside file copied and read `inside-ok`; sandbox removed and no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-cpws-final.log` SHA-256 `e52c060a14ee3024e3d0eaeab19b29825573dc7c632d15fb54e3ec42ae6213fc` (script `ksbx-cpws-final.py` SHA-256 `0aecc80a7a52ec9c8b691318c5b3bdf022c2947bb7a0a8863ee3a84f66b77406`). Selected race tests: 3 (`cli-cpws-selected.txt` SHA-256 `2b458c8d131829ef1b91108432bfd15092b358b201c74a5052fb7ddea4a02140`). E2E binaries: `ksbx` `0c02634a3ab57f13dd57e3e8d09eec4cf77b08576196e11607b63b5763fb592d`, daemon `6598f96b77b741521f1125fc268e04374ffa7e041346f3129a7fcd986398b028`. Limits: nested followed links remain rejected; ownership/xattrs/sparse files and guest-to-guest copies remain absent. No full Docker Sandboxes parity claim.

**Create-time host port conflict rejection, 2026-10-31:** before creating a sandbox with published ports, the service probes each host loopback port by binding `127.0.0.1:port` and fails with a conflict if it is occupied. This is fail-closed and best-effort (a race remains between probe and gvproxy bind). Live state-only daemon E2E: an occupied port produced `exit 1` and `host port … is already in use`, with no sandbox created; the listener and daemon were cleaned up. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-portconf-final.log` SHA-256 `9c87ff9ce23084121c98ba45e64fb26c7c4642a932895adc0f25c9609cc770bd` (script `ksbx-portconf-final.py` SHA-256 `d1841c2583e4621441d0cda30e7a5c0ac72c1fa4ac14b289865b1dc48e7700f9`). Selected race test: 1 (`daemon-portconf-selected.txt` SHA-256 `351de957b9014190511ae74043afbf8321549454e47cc13ea847c6188e6f7351`). Current binaries: `ksbx` `0c02634a3ab57f13dd57e3e8d09eec4cf77b08576196e11607b63b5763fb592d`, daemon `bc5739e23d501d05ffc0f5a28e551fd74239d8a033ccf65e88101bf6e9e2e755`. Dynamic publish/unpublish remains absent; a gateway-restart experiment showed the VM does not reattach to a restarted gvproxy, so forwarding changes cannot use that shortcut. No full Docker Sandboxes parity claim.

**Nested `cp -L` follow, 2026-10-31:** host→guest tar streaming now follows nested file and directory symlinks, preserves the symlink name in the archive, detects directory cycles, rejects special files, and applies the workspace escape check to every followed link. Live macOS ARM64 E2E on an owned Alpine VM: `cp -L workspace/src ws:/tmp/src` copied a nested file link (`inside`) and directory link (`dirlink/sub.txt` = `sub`); a symlink to an outside file was refused with `escapes sandbox workspace`; sandbox removed and no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-cpnested-final.log` SHA-256 `a7c48425d2c1dcbc146e82aff9e5b1996518a7d83281ce0b69acc91cd2688082` (script `ksbx-cpnested-final.py` SHA-256 `1b53c63b63954307be5fd5f04c7e816ec9cfbc68c4571bc7bc0f71cb2967ce88`). Selected race tests: 3 (`cli-cpnested-selected.txt` SHA-256 `e0d857985d22233a2e2be2cc6a94aa3f492017e62d45d25dd772825f02c91917`). E2E binaries were `ksbx` `42c8ffa2d403d0b93fa26a43fe9762576de6a033b6b918c60386045332eabd33` and daemon `bc5739e23d501d05ffc0f5a28e551fd74239d8a033ccf65e88101bf6e9e2e755`; a lint-only refactor rebuilt the current ksbx as `69fc46309cec996a50b27dc63e7f403ea928f273e1d3e783095987497ece1dd2` (daemon unchanged). Limits: ownership/xattrs/sparse files and guest-to-guest copies remain absent; followed links outside any workspace are allowed by explicit `-L`. No full Docker Sandboxes parity claim.

**Live dynamic port publish/unpublish, 2026-10-31:** added an additive `SandboxService.UpdatePorts` RPC, optional SDK `PortService`, and CLI `ports --publish HOST:GUEST` / `--unpublish HOST:GUEST`. The gateway launches gvproxy with a private Unix services API and `Manager.SetPorts` reconciles `/services/forwarder/all` against the desired TCP forwards via expose/unexpose; the daemon persists the new list and applies it live to running sandboxes without restarting the VM. Occupied ports are checked only for newly added hosts. API source SHA-256 is `bd5f73cde16766983432cee2938a3e8b9bde5a1962e8578fdd4b9a69fb835e81`.

Live macOS ARM64 E2E with patched gvproxy, real VM and a guest `nc` listener: before publish the host port was unreachable; `ports --publish 18092:8080` succeeded and the same running sandbox immediately served `dynports!` from the host; `ports --unpublish 18092:8080` immediately restored unreachability; sandbox removed and no containerd/daemon/shim/gvproxy processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-dynports-final.log` SHA-256 `d22b458fc7265385dd1201c85d257f6cf1e1388ffb454d54615a59eb9decb795` (script `ksbx-dynports-final.py` SHA-256 `2e48f475e3316288429877e640e8b3fd47715e894006dd9e07c52800b3746242`). Selected race tests: CLI 1 (`cli-dynports-selected.txt` SHA-256 `b881b23df4d80a12dc85af9d135dadd27b91a47bcefe3952a56df7383d9be72d`), daemon service/network 2 top-level (`daemon-dynports-selected.txt` `3f0a1edb22d586ff96dd77bdbbdd10901ffec9005b6f5d1e1c52bca167fbbd73`). E2E binaries were `ksbx` `5b8bb2ced28da892188ce7886e04e66a3062b72b371fcd89802049c88131b6ca` and daemon `ba8e18ff816a1f822471f4139a520d35702bf44d9ae21306aecab2ea44cfbccb`; lint-only refactors rebuilt the current binaries as `ksbx` `3e5035f0ffcf3bc635a6a4fa1ad7a8d186ca999b6baff05514316b114bba7787` and daemon `f09a905eb7d902048c48399ec0e4146e6ddc8e01c6b830a185eeae7446bec736`. Limits: TCP only, explicit host ports, no UDP/IPv6/ephemeral/public binding; gvproxy services API is private to the run dir; port conflict is checked only at create/add. No full Docker Sandboxes parity claim.

**Ephemeral host ports, 2026-10-31:** `create/run --publish GUEST[/tcp]` and live `ports --publish GUEST[/tcp]` now allocate a free loopback TCP port by binding `127.0.0.1:0`, use the resulting host port for gvproxy, and expose it through `ports`/`ls`. `--unpublish` still requires an explicit `HOST:GUEST` because an ephemeral mapping cannot be named uniquely by guest port alone. Live macOS ARM64 E2E on an owned Alpine VM: `ports --publish 8080` allocated host port 55327, `ports --json` reported `55327 -> 8080/tcp`, and the host fetched `ephemeral` from a guest `nc` listener without restart; sandbox removed and no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-ephports-final.log` SHA-256 `3032a0ff2b665a0e6348f6ed4fec466086dd6d2d47b38e19314530e4cdd926e9` (script `ksbx-ephports-final.py` SHA-256 `963189ef9fbfc7257cd5ea7a445efe253e57f558ce836bc745a2b57c8e06abf4`). Selected race tests: 2 (`cli-ephports-selected.txt` SHA-256 `b8c88bd213e13f4201a8fa702a74d1d74edef00274cce692c80082d389d8c9e6`). E2E binaries were `ksbx` `f102578329433ac34c80daec2638937c94dea1839e8bbe4a020d5a0537386eb0` and daemon `f09a905eb7d902048c48399ec0e4146e6ddc8e01c6b830a185eeae7446bec736`; a lint-only cleanup rebuilt the current ksbx as `547da77dcdfe17239e20d16955c8e701f1a02d34767e42a0056340869504745d` (daemon unchanged). Limits: allocation is best-effort (a race remains before gvproxy binds), TCP only, loopback only; no UDP/IPv6/public binding. No full Docker Sandboxes parity claim.

**Shell completion, 2026-10-31:** added `ksbx completion bash|zsh|fish|powershell`, emitting static command-name completions for the current command set. Unknown shells fail with exit 2. Selected race tests: 2 (`cli-completion-selected.txt` SHA-256 `0962db3c7eaaca5e469c98e366a3400b8038eeb7aaa6c0a32d62d135968fe573`). Current binaries: `ksbx` `3806360441fa405c5a932f6a8650e76a4e9bba567874ccc4cceac201f20c0374`, daemon `f09a905eb7d902048c48399ec0e4146e6ddc8e01c6b830a185eeae7446bec736`. Limit: completions are static (no sandbox names/flag-aware completion). No full Docker Sandboxes parity claim.

**UDP port publishing, 2026-10-31:** ports now accept `tcp` or `udp` (`/udp`) across create, live publish/unpublish, persistence and conflict probing. gvproxy config renders `udp:127.0.0.1:PORT` forwards, and the dynamic services reconciler keys forwards by `protocol+local` so TCP and UDP may share a host port. Live macOS ARM64 E2E on an owned Alpine VM: `ports --publish 18094:8081/udp` succeeded, a host UDP datagram `udp-ok` reached a guest BusyBox `nc -u -l` listener, and the guest read the payload; sandbox removed and no processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-udpports-final.log` SHA-256 `f3761e6d6500e942862f39f4db0c5e24488da83f86fe48de92427de07a2a238a` (script `ksbx-udpports-final.py` SHA-256 `f1d0d6287b609c0eab08fa93dd7025e743f020680a52d59672b4da075c4eca9f`). Selected race tests: 2 (`cli-udpports-selected.txt` SHA-256 `2ef5bfc9158ecfb48c2875e989f21ab22a0240899c53b1e04a5adb56b796ed57`). E2E binaries were `ksbx` `27fbf9e6358334c1b1bcbdfe8078440a45e8545fea3ae43235f531a4acbeb27b` and daemon `83acf530043df9fc45298f20d037e27cb7e71c47f6f1e5553e9aecf7acad9829`; lint-only refactors rebuilt the current binaries as `ksbx` `8af57a7f278b4955dc017cee4b59ed1976cac7eadbb18891c8bcdcfb637acda7` and daemon `0923a17233fdff65d4fcced35f0c9adf5d701f7fce39e3a82102ea5f2da39783`. Limits: IPv6 and public/non-loopback binding remain absent; UDP health/conflict race remains best-effort. No full Docker Sandboxes parity claim.

**Integrated cross-feature smoke, 2026-10-31:** a single owned macOS ARM64 VM run exercised create/run with agent, workspace, policy and TCP publish; `ls --json` agent/detached/last_used/ports/allow; exit 42 and missing-command 127; `-u nobody` → 65534; `cp -L` nested link copy and workspace escape rejection; allow-policy egress to a controlled host fixture, live revoke and re-allow; dynamic TCP unpublish/republish; stop/start and exec after restart; final removal. All steps passed and no containerd/daemon/shim/gvproxy/http.server processes remained. Raw `/private/tmp/ksbx-stage1-evidence.LNFzt5/ksbx-integrated-smoke-final.log` SHA-256 `5c498b3b771f247ab788746218de1f443b03b89e1e69ae15c2e65a3cb3505187` (script `ksbx-integrated-smoke-final.py` SHA-256 `15bdb8f3f31a9b1d45d0513626a86d2a9c9d4a929dc6fa9818496fa2d8771dc3`). E2E binaries: `ksbx` `8af57a7f278b4955dc017cee4b59ed1976cac7eadbb18891c8bcdcfb637acda7`, daemon `0923a17233fdff65d4fcced35f0c9adf5d701f7fce39e3a82102ea5f2da39783`. This is integration evidence, not full Docker Sandboxes parity; agents/kits/templates, domains/wildcards, approvals/profiles, guest Docker and registry broker remain out of scope.

**Registry credential listing and scoped cleanup, 2026-10-31:** added a non-secret SQLite `registry_credential_index` (registry, scope, sandbox, username) updated on registry login/logout, an additive `RegistryCredentialService.List` RPC, optional SDK lister, and `ksbx secret ls [--format table|json|yaml]`. No password is stored in or returned from the index. Sandbox deletion now removes sandbox-scoped registry credentials and their index rows; all-sandboxes/host-only entries are untouched. API source SHA-256 is `4492cccfd4c55f490741af5c41b48f96c4d80aeb57808f182f33569f22df4840`. Selected race tests: CLI 2 (`cli-secretls-selected.txt` SHA-256 `1e83ba150e91cb78769183b6364c15f7e569a05824001d043ad490f01de8d9e7`), daemon service/store 2 top-level (`daemon-secretls-selected.txt` `7dbadb625c6d535e125c5d490c5b10242c37d18fad7d54657b6d63dcba55b997`). Current binaries: `ksbx` `4c3c13846509b73391408544bcde7b0d4a25fa21021eda4aca9ed9b12da37ece`, daemon `e99e7a631ca8139f8811f655a36106b6546d82de34e1e336cd604d18b5a7f36e`. Limits: index is metadata only; credentials saved before this change are absent until re-saved; if index update fails after keychain save, login is rolled back; external keychain deletion can leave a stale listing; registry auth is not verified and sandbox pulls remain disabled. No full Docker Sandboxes parity claim.

**Security scan and SBOM audit, 2026-10-31:** govulncheck v1.9.0 (CI-pinned) на Go 1.27.3 против `origin/main` всех восьми модулей с `GOWORK=off`: 0 достижимых уязвимостей в каждом модуле; api/sdk/runtime/daemon/cli дополнительно сообщают 2 advisory в обязательном модуле `golang.org/x/net` без достижимых вызовов (согласуется с ранее зафиксированными GO-2026-6866/GO-2026-6860). License audit (`go-licenses` v1.6.0): все зависимости Apache-2.0/MIT/BSD-3-Clause; у `modernc.org/mathutil` инструмент не обнаружил файл лицензии в module cache (upstream BSD-3-Clause — требуется ручная проверка для NOTICE). SBOM (cyclonedx-gomod v1.9.0) сгенерирован для каждого модуля: api 6, sdk 7, core 0, runtime 46, gateway 0, daemon 61, cli 10, guest 0 компонентов. Raw: `/tmp/klorq-govulncheck-main-20261031.log` SHA-256 `5efbf8fa9572339003a308d9c5edfd83f6f1e7156335388dfbd4e3c2b964cda3`; `/tmp/klorq-licenses-main-20261031.log` SHA-256 `383898d5f69aa7e6ea938f060a72a0d24f31d33a0a2d41b6b6dfe9e80dd6c69b`; SBOM в `/tmp/klorq-sbom/*.bom.json` с хэшами в review-заметке агента. Сканируется опубликованный `main`; feature-ветки sdk/daemon против опубликованных тегов не резолвятся — ожидаемо, они целятся в следующий release train. Это закрывает ручной gate «SBOM/license audit не запускался», но не M7-гейты продукта.

**License confirmation, 2026-10-31:** все 9 LICENSE (8 модулей + `rheic/`) — канонический полный текст Apache-2.0 (Version 2.0, January 2004, 191 строка). License audit зависимостей: только Apache-2.0/MIT/BSD-3-Clause; `modernc.org/mathutil` — сторонняя зависимость с upstream BSD-3-Clause (файл лицензии не обнаружен инструментом в module cache, требуется ручная проверка для NOTICE). Корень план-репозитория намеренно без LICENSE по правилу §1 AGENTS.md. NOTICE-файлы добавлены во все восемь модульных репозиториев через PR: api #2, sdk #2, core #2, runtime #6, gateway #4, daemon #4, cli #3, guest #2 (ветки `chore/notice`).

**Release train 2, 2026-10-31:** после review cleanup и license confirmation смержены 10 PR (8× NOTICE в `chore/notice`, guest CI pin, cli TUI docs) и опубликованы patch-релизы всех восьми модулей: API `v0.0.4`, SDK `v0.0.5`, core `v0.0.5`, runtime `v0.0.7`, gateway `v0.0.4`, daemon `v0.0.8`, CLI `v0.0.7`, guest `v0.0.2`. В gateway/daemon/cli/guest подняты version-константы до тега. Pre-flight: gofmt/build/vet/test зелёные на всех восьми; CI зелёный на каждом PR; squash-коммиты и тексты релизов не содержат AI-упоминаний (единственный co-author trailer — собственный аккаунт владельца). M7-гейты продукта (SBOM в CI, подписи, upgrade/rollback, independent security review) остаются открытыми; это модульные релизы, не parity claim.

**Released ksbx vs original sbx parity audit, 2026-10-31:** tested released `ksbx` v0.0.6 / `sandboxesd` v0.0.7 against `sbx` v0.50.1 on macOS ARM64, with owned sandboxes and temporary workspaces. Full behavioral matrix (31 findings, evidence, matched behaviors, untested surface) is in `docs/REVERSE-ENGINEERING.md` §“ksbx v0.0.6 vs Docker sbx v0.50.1”. Highest-impact discrepancies: opposite default network policy (sbx allow-all network/filesystem vs ksbx deny-all network-only), missing service-secret broker, agents/kits/templates/Docker Engine, 2 CPU/1 GiB Alpine defaults vs 14 CPU/18 GiB Ubuntu template, non-persistent `run -e`, single-file RO workspaces rejected, divergent policy/ports/help/version/JSON contracts, and exec 126 vs 127 for a non-executable path. Raw evidence: `/private/tmp/ksbx-parity-audit.LMdiIC/evidence/` manifest SHA-256 `5db875a028ef6e95031020384a5501467320820f79009279fd55b91ecf671a81`; all owned sandboxes removed, `my-sandbox` untouched, runtime processes stopped. This audit supersedes earlier partial parity claims; no full Docker Sandboxes parity claim.

**Parity report/checklist:** [docs/PARITY.md](docs/PARITY.md) contains the full seven-module release baseline comparison and the prioritized fix checklist.

**Parity fix batch 1, 2026-10-31:** merged CLI PR #4 (P-12 single-file RO workspaces, live VM verified), CLI PR #5 (P-30 non-empty help), and runtime PR #7 (P-15/P-16 exec 127/stdout start-error semantics, later live verified); `main` CI is green for CLI and runtime. Checklist/status is in [docs/PARITY.md](docs/PARITY.md). Next candidate is P-10 `run -e` persistence; P-01/P-02 default network policy is blocked on an explicit security decision. Patch tags are not yet published.

**Parity fix batch 2, 2026-10-31:** released P-10 create-time environment across API v0.0.5, SDK v0.0.6, runtime v0.0.8, daemon v0.0.9, CLI v0.0.8. Env is baked into the runtime spec (not SQLite), visible to exec, survives stop/start, and exec overrides win. Released-tag E2E rechecked P-12 (read-only file workspaces), P-30 (help), and P-15/P-16 (`/etc/passwd` exit 127 with the OCI message on stdout). Evidence `/private/tmp/ksbx-release-env-evidence.8KTKls` manifest `e65c1b90b0a280e1b476c87a2588a5a6d4405021991934dccee1ad3f27d8157f`. Checklist updated in `docs/PARITY.md`.

**Parity fix batch 3, 2026-10-31:** released CLI v0.0.9 with P-17/P-19 ports alignment and partial P-18 (sbx JSON/table fields, `tcp4`/`udp4`, guest-only unpublish). Live E2E: explicit/ephemeral publish, table/JSON, bare-guest unpublish; evidence `/private/tmp/ksbx-ports-evidence.D28gQ5` manifest `ae33617d2fbd2702f381212d193b0f16dfc15aab2153ef0ba0a70b969ba7dfd7`. Host-IP/tcp6/udp6 publishing remains open. Checklist updated in `docs/PARITY.md`.

## 14. План закрытия оставшихся parity-расхождений

Дата: 2026-10-31. Основание: [docs/PARITY.md](docs/PARITY.md) и released baseline API
v0.0.5 / core v0.0.5 / gateway v0.0.4 / runtime v0.0.8 / SDK v0.0.6 /
daemon v0.0.9 / CLI v0.0.9. Уже закрыты P-10, P-12, P-15, P-16, P-17, P-19,
P-30; P-18 закрыт частично.

### 14.1 Принципы

1. **Сначала решение, потом код.** Пункты P-01…P-07 меняют security/resource
   contract; без ADR и явного approval их не реализуем.
2. **Fail closed.** Любая сетевая/секретная функция либо enforced, либо
   `unsupported` с понятной ошибкой; permissive fallback запрещён.
3. **Contract first.** Изменение API/protobuf идёт отдельным PR, затем
   SDK → daemon → CLI по release train; workspace-подмены не коммитятся.
4. **Один пункт — один проверяемый результат.** Unit/race/vet/lint + live
   fixture + raw evidence; без evidence пункт остаётся `planned`.
5. **Не имитировать parity заглушками.** Команда либо работает и проверена,
   либо явно возвращает `unsupported` и остаётся в списке.

### 14.2 Решения, которые нужно принять до работ

| ID | Вопрос | Варианты | Рекомендация | Что блокирует |
|---|---|---|---|---|
| D1 | Default network policy | A. parity allow-all; B. keep deny-all; C. profiles (`deny-all` default, `balanced`, `sbx-compat` opt-in) | **C** | P-01, P-02, live egress |
| D2 | Policy scope | network-only v1; network + filesystem; + HTTP methods/paths | **network v1 + filesystem v1**, HTTP отдельной фазой | P-03, P-21 |
| D3 | Default resources | fixed 2 CPU/1 GiB; host-derived как sbx; профили | host-derived с clamp и явным source в ответе | P-07 |
| D4 | Secrets scope | registry-only; service secrets + broker; оба | **оба**, одним контуром scopes/approval | P-04, P-38 |
| D5 | Agent images | shell-only; pinned agent images; kits | pinned images + kits, сначала shell/один агент | P-05, P-39 |
| D6 | Guest Docker Engine | no-go; dedicated privileged profile; host socket (запрещён) | **go: guest dockerd как у sbx, dedicated profile; host socket запрещён** | P-06 |
| D7 | Ports | loopback IPv4 only; + host IP; + IPv6 | loopback v1, host-IP/IPv6 отдельным ADR | P-18 |
| D8 | cp metadata | sanitize; preserve mode/owner/xattrs; partial allowlist | partial allowlist после security review | P-37 |
| D9 | Command families | local only; local + cloud; full TUI | local first, cloud/TUI отдельно | P-39 |

D1 — главный блокер: текущий Rheic default-deny сознательно отличается от
`sbx` allow-all. Вариант C даёт совместимость по явному выбору, не ослабляя
дефолт; вариант A требует отдельного security acceptance.

### 14.3 Workstreams и acceptance

#### A. M0: self-built rootfs, netns и живой network engine

Проблема: self-built rootfs даёт `protocol not supported` в netns-plumbing;
живая проверка шла без gvproxy, поэтому `policy allow` против live engine и
publishing портов не подтверждены.

Шаги:
1. Воспроизвести на чистом rootfs: `unshare -n`, `ip link`, netlink-сокет,
   `/run/netns`; зафиксировать точную failing syscall/errno.
2. Собрать rootfs из pinned nerdbox vminitd, добавить необходимые
   netlink/netns компоненты; не расширять capabilities без ADR.
3. Запустить released daemon + patched gvproxy на этом rootfs.
4. Проверить: default-deny, `policy allow` → controlled HTTP fixture,
   TCP/UDP publish, stop/start, policy reload, отсутствие процессов после cleanup.
5. Если netns нельзя починить без ослабления security — зафиксировать
   blocking ADR и не считать M0 закрытым.

Acceptance: raw log с syscall/errno до/после; egress allow/deny positive+negative;
host→guest TCP и UDP; policy reload; evidence hash.

#### B. Policy v2: P-01/P-02/P-03/P-21

1. D1/D2: ADR с профилями и матрицей default/opt-in.
2. **P-02 DNS/egress:** контролируемый resolver/proxy; разрешать DNS только
   через gateway; тесты plain DNS, DoH/DoT, direct-IP, IPv6; без permissive fallback.
3. API: global policy, sandbox policy, rule IDs, scope, source, decision,
   protocol, CIDR/domain, port, filesystem resource, status/provenance.
4. Gateway: enforcement доменов только через контролируемый DNS; запрет
   прямых IP/TLS-host/DoH обходов; IPv4/IPv6 matrix.
4. Daemon: persistence, revision/ACK, live reload, audit.
5. CLI: `policy ls` (global/sandbox), `allow|deny|rm network|filesystem`,
   `check network`, `inspect`, `--json/--wide`, approvals — по мере scope.
6. P-21: JSON/YAML с полным набором полей, стабильные IDs и сортировка.

Acceptance: domain wildcard positive/negative; direct-IP/TLS-host bypass denied;
DNS/DoH/QUIC paths explicit; policy JSON fixture; live reload ACK; no default
allow-all без D1.

#### C. Resources: P-07

1. D3: host-derived defaults: memory 50% host, clamp 512 MiB–32 GiB; CPU —
   logical host count; source (`host`/`config`/`override`) в ответе.
2. API/daemon: deterministic default resolution; explicit `--cpus/--memory`.
3. CLI: create/run output и `ls` показывают source/effective values.
4. Tests: host profiles, min/max, 0/override, cloud unaffected.

Acceptance: на тестовом host default совпадает с документированной формулой;
явные значения не переопределяются; create response содержит source.

#### D. Ports: P-18

1. D7: host-IP и dual-stack ADR; public bind запрещён без approval.
2. API `Port`: `host_ip`, family/protocol `tcp4/tcp6/udp4/udp6`; additive.
3. Gateway: bind per family, conflict detection, dynamic reconcile.
4. CLI: `[[HOST_IP:]HOST_PORT:]GUEST[/PROTO]`, IPv6 brackets, table/JSON.
5. Tests: IPv4/IPv6 loopback, ephemeral, conflict, stop/start, no public bind.

Acceptance: host-IP/tcp6/udp6 работают на owned VM; IPv6 disabled корректно
fail-closed; schema backward-compat plan (deprecation note).

#### E. Secrets: P-04/P-38

1. D4: scope model (global/sandbox), types (registry/service/oauth), approval.
2. Host broker/keychain: no values in SQLite/logs/argv/guest env.
3. Injection только через approved proxy/MCP/hook; redaction и audit.
4. CLI: `secret ls/set/rm/import`, refs; scopes; OAuth refresh.
5. Revoke/isolation tests: cross-sandbox, restart, deletion.
6. Security review + threat model before enabling service secrets.

Acceptance: controlled fake registry/service credentials; positive pull/proxy and
negative cross-scope; raw logs без секретов; keychain-only storage.

#### F. Agents, kits, templates, commands: P-05/P-39

1. D5/D9: scope local vs cloud; список команд с owner/acceptance.
2. Pinned agent images (digest), per-agent entrypoint/config; auth via broker.
3. Kits/templates/settings: local kit dirs/ZIP/OCI, pinning, build cache,
   approvals for build content.
4. Commands: `attach`, `daemon`, `settings`, `template`, `kit`, `env`, `setup`,
   `skills`, `mcp` — local first; `move`, `ttl`, `volume`, `tui` — отдельные
   cloud/UI решения.
5. Negative tests: unknown kit, unsigned/unpinned image, auth missing, cleanup.

Acceptance: shell + минимум один реальный agent на owned VM; kit fixture;
commands либо работают, либо явно `unsupported` с exit code и help.

#### G. Guest Docker Engine: P-06

D6 = **go, как у sbx**. Нужен nested `dockerd` в guest, dedicated profile,
least privilege, no host Docker socket, resource/quota limits, network policy.

1. Rootfs: включить docker CLI/daemon, containerd, runc, storage driver,
   iptables/nftables; pinned versions.
2. Профиль sandbox: privileged/cgroup/namespace требования; отдельная
   security review и явный approval.
3. Docker data volume (`/var/lib/docker`) с quota; cleanup/rm.
4. Network: bridge/NAT внутри guest; не ослаблять host egress policy.
5. CLI/agent: `docker` доступен внутри guest; image pulls через registry
   broker (P-04/P-38).
6. Tests: `docker run hello-world`, build, volume, network, cleanup,
   negative: host socket not mounted, no privileged host access, policy intact.

Acceptance: live `docker run`/`docker build` внутри owned VM; host Docker socket
не смонтирован; host egress policy enforced; resource/quota respected.

#### H. cp metadata: P-37

1. D8: сравнить sbx cp на fixtures: mode, uid/gid, xattrs, sparse, times,
   hardlinks/symlinks, special files.
2. Allowlist metadata; запрет setuid/setgid, device nodes, escapes.
3. Quota/DoS tests; ownership mapping; cross-platform.

Acceptance: fixture matrix with positive/negative controls; no privilege
escalation; explicit documented limitations.

#### I. M7 и релиз

- macOS+Linux suite, SBOM/NOTICE, signatures, upgrade/rollback, independent
  security review.
- Release train: API → core/gateway/runtime → SDK → daemon → CLI.
- Tags только после gates; hotfix отдельным PR.

### 14.4 Порядок исполнения

| Sprint | Содержание | Выход |
|---|---|---|
| 1 | D1–D3 decisions; M0 reproduction/netns fix; live gvproxy baseline | ADR + M0 evidence |
| 2 | P-07 resources; P-18 API/ports v1 (loopback IPv4 + schema) | patch releases |
| 3 | Policy v2 network/filesystem contract; P-21 JSON; D1 profiles | API v-next + tests |
| 4 | P-04/P-38 secrets broker/commands | security-reviewed release |
| 5 | P-05/P-39 agents/kits/templates/local commands | agent + command matrix |
| 6 | P-37 cp metadata; P-06 Docker ADR; M7 hardening | M7 gate review |

Оценка (не обязательство): M0 3–5 дней; P-07 2–3 дня; P-18 1–2 недели;
policy v2 2–3 недели; secrets 2–3 недели; agents/commands 3–4 недели;
cp 3–5 дней; Docker ADR 2–3 дня (+2–4 недели, если go); M7 1–2 недели.

### 14.5 Definition of Done для закрытия пункта

- ADR/decision записан, owner и scope определены.
- Contract PR (если меняется API) + implementation PR + tests.
- `gofmt/vet/golangci-lint/govulncheck/race` зелёные; fuzz для parser.
- Live fixture на owned resource; cleanup; raw evidence + SHA-256.
- docs/PARITY.md и PLAN.md обновлены; статус research/implementation/validation.
- Security invariant не ослаблен; negative test имеет positive control.

### 14.6 Риски

- **D1 allow-all** может стать security regression; без approval не делаем.
- Domain policy без DNS enforcement обходится прямым IP/TLS-host/DoH.
- Secrets broker — новая trust boundary; нужен отдельный review.
- Nested Docker может потребовать capabilities, несовместимые с fail-closed.
- P-39 легко превращается в «stub parity»; закрываем только проверенные команды.
- Host-derived sizing делает тесты зависимыми от машины; нужен deterministic
  injectable host profile.
- M0 rootfs может требовать upstream-патча nerdbox; фиксируем pin и patch hash.

### 14.7 Execution update — M0 и P-07 (2026-10-31)

Принятые решения: **D1 = C** (deny-all остаётся default, `balanced`/`sbx-compat`
только opt-in), **D2 = network + filesystem v1**, **D3 = host-derived defaults**
(реализовано).

M0 live baseline:
- self-built rootfs `/private/tmp/klorq-rootfs-patched.erofs` загрузился с
  netns/eth0; `protocol not supported` не воспроизвёлся;
- default-deny сработал;
- allow-правило на guest-visible `192.168.127.254/32:18200` сначала не работало:
  gvproxy применял policy **после** host NAT и видел `127.0.0.1`; runtime v0.0.9
  перенёс проверку до NAT, после чего egress и audit используют guest-visible
  destination;
- TCP `18201:8080` и UDP `18202:8082/udp` publishing работают;
- evidence `/private/tmp/ksbx-m0-evidence.8rfGUE`, manifest
  `ebc3d173e0a0e09e1e5eabcf93bf1052430c9e74067fa17b62b74ca068913b36`.
- Clean-room rebuild rootfs из pinned recipe остаётся открытым.

P-07:
- daemon v0.0.10: CPU = logical host count (1..64), memory = 50% host
  (512 MiB..32 GiB), explicit overrides win;
- live state-only: 14 CPU / 18432 MiB;
- evidence `/private/tmp/ksbx-resource-evidence.gOwWAQ`, manifest
  `15e3a23367dc7014ed7337853314af9b175ec47deafcf7e84247cf701f45e22f`.

### 14.8 Execution update — P-01 profiles (2026-10-31)

CLI v0.0.10 реализует D1=C: `--policy-profile deny-all|balanced|sbx-compat`.
Default остаётся deny-all; `balanced` разрешает TCP 80/443/53 и UDP 53;
`sbx-compat` — весь IPv4 TCP/UDP. Явные allow/deny мержатся, deny приоритетен.
Live: default deny; `sbx-compat`/`balanced` дошли до `https://example.com` при
явном `--dns-upstream`; без upstream DNS возвращает REFUSED. P-02 (domain-aware
DNS) и filesystem/HTTP policy остаются открытыми.

## 15. Что требуется от владельца продукта

Ниже — входные данные, без которых нельзя безопасно закрыть оставшиеся
пункты. Секреты и пароли не присылать в чат: только имена переменных
окружения/хранилища и scoped test-аккаунты.

### 15.1 Решения (блокирующие)

| ID | Что решить | Варианты | Рекомендация | Если не решено |
|---|---|---|---|---|
| D1 | Семантика `sbx-compat` | только network; network+filesystem | network сейчас, filesystem после policy v2 | P-01 остаётся частичным |
| D1b | Где выбирать профиль | per-create flag; global `policy init`; оба | per-create сейчас, global позже | нельзя закрыть global policy |
| D2 | Policy v1 scope | network; network+filesystem; +HTTP | network+filesystem v1, HTTP позже | P-03/P-21 блокированы |
| D2b | Domain/DNS policy | DNS только для allow-доменов; allow DNS всем; deny DNS | allow для доменов + explicit resolver | P-02 блокирован |
| D4 | Service secrets | registry-only; registry+service broker | оба, с отдельным review | P-04/P-38 блокированы |
| D4b | Injection path | env/argv (запрещено); host proxy; MCP/hook | host proxy/MCP, не env/argv | secret env reference removal implemented in daemon PR #44; broader MCP/hook open |
| D5 | Agents/kits | shell-only; один пилот; все агенты | shell + один пилот | P-05/P-39 частично |
| D6 | Guest Docker | no-go; dedicated privileged profile; host socket (нельзя) | **go: nested dockerd, dedicated profile, no host socket** | P-06 открыт |
| D7 | Ports scope | loopback IPv4; +host IP; +IPv6 | loopback host-IP + IPv6 реализованы (loopback-only); public без approval запрещён | P-18 реализован, live E2E PASS 2026-11-01 |
| D7b | Public bindings | запрещены; только explicit; разрешены | запрещены по умолчанию | нельзя включать host IP |
| D8 | cp metadata | sanitize; mode/times; owner/xattrs/sparse | partial allowlist после review | P-37 блокирован |
| D9 | Commands | local; +cloud; +TUI | local first, cloud/TUI отдельно | P-39 блокирован |

### 15.2 Доступы и ресурсы

- **GitHub:** подтвердить, что я продолжаю merge/tag/release в `quoiner/*`;
  branch protection/reviewers; доступ к Actions.
- **Docker Hub:** scoped pull token или подтверждение rate-limit политики;
  токен — через env, не в чате.
- **Agent/service test accounts:** synthetic GitHub/OpenAI/etc. с лимитом;
  какие сервисы входят в пилот.
- **Private registry:** controlled test registry + synthetic credentials для
  P-38.
- **Cloud:** тестовый tenant и budget, если P-39 включает `move/ttl/volume`.
- **Linux runner/VM:** доступ к Linux ARM64/AMD64 для M0/M7, если GitHub
  Actions недостаточно; разрешение на реальные VM.
- **Independent security reviewer:** кто проводит review P-04/P-06/P-18/P-37.
- **Signing/notarization:** ключи/identity для M7; кто владелец ключей.
- **SBOM/license tooling:** требуемый формат (SPDX/CycloneDX), лицензионные
  исключения.
- **Upgrade/rollback:** тестовая среда и критерии отката.

### 15.3 Security/compliance approvals

- [ ] Default остаётся deny-all; `sbx-compat` — opt-in.
- [ ] `sbx-compat` network-only; filesystem allow-all требует отдельного approval.
- [ ] DNS policy: какие домены/резолверы разрешены, DoH/DoT, IPv6.
- [ ] Service secrets: хранение только keychain, injection через proxy/MCP,
      redaction, retention, revoke.
- [ ] Guest Docker: разрешение на privileged profile или фиксация no-go.
- [ ] Public port bindings: запрещены или только explicit allowlist.
- [ ] cp metadata: какие поля сохраняются, какие санитизируются.
- [ ] Agent images/kits: лицензии, pinning, право распространения.
- [ ] Audit/log retention и запрет секретов в evidence.

### 15.4 Контракты и совместимость

- API/protobuf versioning для P-18/P-21: additive или breaking, окно поддержки.
- JSON-схема policy/ports: имена полей, старые поля, deprecation.
- Command semantics: `attach`, `daemon`, `settings`, `template`, `kit`,
  `env`, `setup`, `skills`, `mcp`, `move`, `ttl`, `volume`, `tui`.
- Agent support matrix и acceptable "unsupported" behavior.
- Exit codes/streams contract (exec, invalid flags).

### 15.5 Минимальный набор, чтобы продолжить сейчас

1. Подтвердить **D1/D1b/D2/D2b**: default deny, `sbx-compat` network-only,
   per-create profiles, network+filesystem policy v1, DNS policy.
2. Дать **D7** (ports scope/public bindings) — можно начинать P-18.
3. Дать **D4** (secrets broker, сервисы, injection) — можно начинать P-04/P-38.
4. Назначить **security reviewer** и Linux runner — нужно для P-06/M7.

Без этих входов следующий безопасный шаг — только P-02 (DNS) после D2b и
P-37 (cp) после D8; остальное упирается в security/contract решения.

### 14.9 Execution update — D1 global profiles (2026-10-31)

D1=C реализован полностью для network-only:
- global `ksbx policy init allow-all|balanced|deny-all` (settings table, default deny-all);
- per-create `--policy-profile` переопределяет global;
- daemon нормализует `sbx-compat` → `allow-all`, строит allow-правила;
- `policy_profile` сохраняется в metadata и показывается в `ls`/`get`;
- API v0.0.6, core v0.0.6, SDK v0.0.7, daemon v0.0.11, CLI v0.0.11.

Released-tag E2E: global allow-all → два allow-правила, JSON `policy_profile=allow-all`; evidence
`/private/tmp/ksbx-rel-prof-evidence.kNIFET`, manifest `2b87512a3e3f4d7e88585c790328e6696dbd73c7cefa99e69661e9187ac95cf8`.
Filesystem/domain/HTTP policy остаются открытыми (D2/P-03).

## 16. Зафиксированные решения и наблюдаемое поведение sbx (2026-10-31)

### 16.1 Решения владельца

- **D1:** network-only; per-create + global; профиль сохраняется в metadata и
  показывается. Реализовано в API v0.0.6/core v0.0.6/SDK v0.0.7/daemon
  v0.0.11/CLI v0.0.11.
- **D2:** нужен полный policy set как в sbx.
- **D2b:** нужны и предустановленные, и тонкие настройки (settings framework).
- **D4:** полный набор secrets/broker как в sbx.
- **D5:** все агенты как в sbx, включая kimi.
- **D6:** guest Docker Engine — **go, как у sbx**: nested `dockerd` внутри
  guest, dedicated privileged profile, без host Docker socket. Мы используем
  Docker/OCI images, containerd и nerdbox; nested engine — отдельный слой.
- **D7/D8/D9:** поведение как у sbx.

### 16.2 Наблюдения sbx v0.50.1

D2 policy:
- `policy allow|deny network [--sandbox] RESOURCES` — domains, `*.x`,
  `**.x`, globs, IP/CIDR, IPv4/IPv6, ports, `--protocol tcp,udp`, HTTP
  `--method/--path/--query`.
- `policy init allow-all|balanced|deny-all`, `policy profile`,
  `approval`, `log`, `refresh`, `reset`, `inspect`, rule IDs.
- `policy ls --wide/--json/--source/--type/--decision`.

D2b settings:
- `settings ls/get/set/unset`; ~40 keys (proxy, no_proxy, kit sources/signatures,
  MCP, SSH, images, logs, diagnostics, model providers, etc.), presets via
  policy init and per-key overrides.

D4 secrets:
- services: anthropic, copilot, cursor, devin, droid, github, google, groq,
  mistral, nebius, openai, openrouter, xai.
- global/sandbox scopes; registry credentials; `--ref` (1Password/AWS),
  `--command`, `--oauth`, refresh, proxy injection.

D5 agents:
- built-ins in v0.50.1: claude, codex, copilot, cursor, devin, docker-agent,
  droid, gemini, kiro, opencode, shell.
- **kimi в v0.50.1 отсутствует**; официального `docker/sandbox-templates:kimi-docker` нет. Собран pinned image recipe `agents/kimi/Dockerfile` (Python 3.13 slim + kimi-cli==0.43); CLI PR #10 добавляет embedded agent registry (`internal/agent/registry.yaml`) с available/preview/unsupported статусами и агентом kimi. Live local image прошёл `kimi --version`. После включения public packages в org settings RHEIC пакет пересоздан workflow и стал public: `ghcr.io/rheic/sandbox-kimi:0.43.0`, digest `sha256:b81684d2216bfa6b5a99872ee3917cf6e25e039bf5a61d47171ebcaaf0a46203`; anonymous pull работает. CLI v0.0.12 выпущен; released E2E `run -d kimi` + `exec kimi --version` прошёл. Остальные агенты/kits остаются открытыми.
- **DeepSeek Harness (dsh)** — новый агент вне sbx-parity (в v0.50.1 отсутствует): open-source harness DeepSeek, web UI `npx @deepseek-ai/dsh web` внутри guest, UI выставляется через D7 ports на loopback. Детали и открытые вопросы — в §16.4 «D5 новый агент».

D7 ports:
- `[[HOST_IP:]HOST_PORT:]SANDBOX_PORT[/PROTOCOL]`.
- tcp/udp bind both 127.0.0.1 and ::1 when sandbox is dual-stack; tcp4/udp4
  loopback IPv4; tcp6/udp6 loopback IPv6; default tcp4.
- ephemeral ports, unpublish semantics; public bindings not promised.

D8 cp: need fixture matrix for mode/owner/xattrs/sparse/times/links.
D9 commands: attach, daemon, settings, template, kit, env, setup, skills,
mcp, move, ttl, volume, tui, reset, plus existing.

### 16.3 Следующий execution order

1. **D6 guest Docker Engine** — следующий активный workstream.
2. **D7** — released (v0.0.14 CLI / v0.0.13 daemon); see §16.4.
3. **D2 policy v2**.
4. **D2b settings**.
5. **D4 secrets**.
6. **D5 остальные агенты (codex/gemini/opencode preview, kits)**.
7. **D8/D9, M7**.

### 16.4 Актуальный план оставшейся работы

Единый исполнительный план: [docs/EXECUTION-PLAN.md](docs/EXECUTION-PLAN.md).
Он заменяет прежние `PARITY-REMAINING-PLAN.md` и `D6-GPT-MULTILAYER-FIX.md` и
содержит только незавершённые local/cloud/governance/release требования,
примеры интерфейсов, тесты и acceptance-критерии.

На 2026-11-01 уже выпущены network policy v2 и settings, host-keychain service
secrets, базовые agents/kits, dsh UI, nested Docker Engine и nerdbox threshold
workaround. Это не полный parity: остаются network bypass/HTTP/IPv6 enforcement,
authenticated proxy/OAuth/registry, все агенты и integrations, полноценные kits/
templates/env/MCP/CLI/TUI, образы с 27+ слоями, fault matrix, cloud, governance,
кроссплатформенные релизы и независимый security review. Фактические результаты
последнего batch — в [docs/PARITY-BATCH-2026-11-01.md](docs/PARITY-BATCH-2026-11-01.md).

Открытые ограничения D7 (задокументированы): guest UDP listener должен биндить
`0.0.0.0` (BusyBox `nc -u` latch); host `[::1]` udp6 доставляет в guest IPv4.

Kimi is a blocking input for D5: need exact kit/OCI reference or a sbx build
where it is built-in.

**D5 kimi release 2026-11-01:** CLI v0.0.12, public image, live released E2E passed. Evidence `/private/tmp/ksbx-kimi-release-evidence.H2FXas`, manifest `6900715dd3e8b08cb147cc2980c2ee4541547945322dde7dd1705b26f955fbe1`. Codex/gemini/opencode preview; other agents/kits pending.

**D7 ports update 2026-11-01 (live E2E PASS):** на ветках `feature/d7-ports-host-ip-ipv6` добавлен additive `Port.host_ip` через API/core/SDK/runtime/gateway/daemon/CLI. CLI принимает `[[HOST_IP:]HOST_PORT:]GUEST[/tcp|udp|tcp4|udp4|tcp6|udp6]`, bracketed IPv6 (`[::1]:HOST:GUEST`), ephemeral host port на выбранном loopback IP; gateway рендерит `127.0.0.1`/`[::1]` и `udp:` forwards, dynamic services reconciler ключует `protocol|local`. Non-loopback/public bind явно fail-closed до отдельного approval. Проверки через workspace: race tests, vet, strict golangci-lint, go mod tidy — зелёные; protobuf regeneration idempotent, source SHA-256 `1cd784ec5f8a4f7d82c77a154f246442ab35808b17a3dc0f775e82f3a2101d1e`. Raw checks: `/tmp/klorq-d7-checks-20261101.log` SHA-256 `9e7ea3fc4346f398c503aec0058b1b82d77fd46ee04ea4cd4728dc75951bfd56`; govulncheck (fresh): `/tmp/klorq-d7-govulncheck-20261101.log` SHA-256 `0130f43bcd33e765556411a319d5fe40895d6ff1ea09bf244be1af423bce90d2`. **Live owned VM E2E пройден** (sandbox `d7ports750bb965`, uniquely named, cleanup проверен): create-time tcp4 `127.0.0.1` и tcp6 `[::1]`, dynamic udp4/udp6, dynamic tcp4/tcp6 publish+unpublish, ephemeral `[::1]:8086/tcp6`, workspace marker, stop/start и TCP после рестарта, rm без остатков. Result `/tmp/klorq-d7-live-result.json` SHA-256 `8e770548e07dbe39ea85b0219c57c246d0b582eb6ec297a6b572b6f8ec6643f6`, live log SHA-256 `ed88c6480fd01ae8424a939bd47b6a16ba084f3d1f461f3231af45e7af2d3cc2`, evidence `/tmp/klorq-d7-live-evidence-d7ports750bb965`. Ограничения: guest UDP listener должен биндиться на `0.0.0.0` (BusyBox `nc -u` фиксирует первого peer-а — особенность guest-инструмента, не Rheic); host `[::1]` udp6 доставляет в guest IPv4 `192.168.127.3`; guest IPv6 listener/data path не заявлен.

**D7 release 2026-11-01:** released across API/core/gateway/runtime/SDK/daemon/CLI (CLI v0.0.14, daemon v0.0.13). Released-tag live E2E: TCP4 127.0.0.1:18090 and TCP6 [::1]:18091 both served the guest response; cleanup verified. Evidence `/private/tmp/ksbx-d7-release-evidence.ZlRSUr`, manifest `a82e2a4b73ac88d7ff1836e9bfa418612af8585447e0bb3ff5e3f18e45368e19`. D6 is next.

**D6 research start 2026-11-01:** pulled `docker/sandbox-templates:codex-docker` (3.1 GB, digest `sha256:982f4518e7e5544e92a23e7fb7eaca9cd5ce9c7178782155a628c92ed723d9de`); image contains Docker Engine 29.9.2 client/server (`dockerd`, `docker`, `containerd`), runs as `agent` with `sudo` and `docker` groups, entrypoint `tini -- codex`. Rheic baseline with the multi-layer image failed before boot: `mount source "/dev/vdc2" ... fstype erofs ... invalid argument`. A flattened single-layer `ksbx/codex-flat:0.1` boots in Rheic. In the guest, `sudo` is blocked by `no_new_privileges`; root `dockerd` starts but fails with `Devices cgroup isn't mounted`, and mounting cgroup2 is denied without `CAP_SYS_ADMIN`. Next: a dedicated privileged profile (cgroup/device capabilities), flattening/import path, then start dockerd and test `docker run`/`build`, quotas and security. This is the D6 runtime blocker.

**D6 blocker update 2026-11-01:** multi-layer codex image fails nerdbox erofs mount; flattened image boots, but dockerd needs a privileged cgroup/device profile. No D6 code released yet; next is runtime `Privileged`/cgroup profile + daemon/CLI plumbing, then live nested Docker.

**D6 partial implementation 2026-11-01:** released `--docker` profile across API v0.0.8, runtime v0.0.11, SDK v0.0.9, daemon v0.0.14, CLI v0.0.15. Profile adds CAP_SYS_ADMIN/CAP_NET_ADMIN/CAP_NET_RAW (not host devices), mounts cgroup2, remounts `/proc/sys` rw, starts `dockerd --storage-driver=vfs` as root. Live owned VM with flattened codex image: `docker info` showed Docker 29.9.2/vfs; `docker run --rm hello-world` succeeded. Workaround: multi-layer codex image fails nerdbox erofs mount; flattened single-layer image works. Still open: auto-start based on `com.docker.sandboxes.start-docker=true`, publish flattened image, restart/stop startup, Docker data quota, overlayfs instead of vfs, security review. Evidence `/private/tmp/ksbx-d6-priv-evidence.JQLwqe`, manifest `6885c392ee47cb83c986fc650d6ba91352601528fdb1b8f7450fb4e5c1b35572`.

**D6 ready variant 2026-11-01:** released CLI v0.0.16 / daemon v0.0.15. `ksbx run -d codex` now resolves the public flattened image `ghcr.io/rheic/sandbox-codex:0.1` (digest `sha256:a20eb5b7b1e9c2e89354ef3fa8c3db523859476ce412635a763878213cb879cc`, public), auto-enables the Docker profile, starts nested dockerd (29.9.2, vfs), and restarts dockerd after stop/start. Live released-tag E2E: `docker info` (vfs, cgroupfs/cgroup v2), `docker run --rm hello-world`, `codex --version` (`codex-cli 0.165.0`), stop/start + docker info again; cleanup verified. Evidence `/private/tmp/ksbx-d6-ready-evidence.Y9JNxh`, manifest `9120d38e75081726c63acb4bd12ae905cf333cba5c674dc3615c58438bc06636`. Remaining hardening: generic image-label auto-detection (codex is auto), quota, overlayfs, security review.

**D6 sbx defaults 2026-11-01:** CLI v0.0.17 makes codex default to `sbx-compat` egress and the Docker profile; explicit `--policy-profile` still wins. With daemon v0.0.15 this provides the ready codex path: public flattened image, auto Docker, nested dockerd 29.9.2 (vfs), restart on start. Remaining: generic image-label detection, quota, overlayfs (kernel/vfs fallback), security review.

**D6 sbx-exact storage 2026-11-01:** runtime v0.0.12 / daemon v0.0.16 / CLI v0.0.18. Mirrors sbx decisions: `/var/lib/docker` is a preformatted ext4 block volume attached as virtio (`/dev/vdd`), default 10 GiB, `DOCKER_SANDBOXES_DOCKER_SIZE` override with 512 MiB minimum, never resized; dockerd uses its default overlayfs on that volume; image label `com.docker.sandboxes.start-docker=true` auto-detects Docker for local images; volume removed on delete. Live E2E: `docker info` overlayfs, `mount` `/dev/vdd` ext4, 2 GiB volume, `docker run --rm hello-world` PASS, stop/start PASS, delete removed volume. Evidence `/private/tmp/ksbx-ext4-evidence.cWjRIk`, manifest `b94b4702da78f97bb3f7a7ddd785079ef19dbd3927cbb0df3c2cd2d909bef902`. Codex still defaults to deny-all, matching sbx; allow egress explicitly for image pulls.

**D6 security review 2026-11-01 (initial):**
- No host Docker socket, no host devices; only CAP_SYS_ADMIN/CAP_NET_ADMIN/CAP_NET_RAW inside the owned VM.
- `/var/lib/docker` is a host-owned sparse ext4 image under the daemon state dir; path is generated from `sb_...` IDs, never guest input.
- `DOCKER_SANDBOXES_DOCKER_SIZE` is parsed as an integer with g/m suffix and a 512 MiB minimum; invalid values fail closed.
- `mkfs.ext4` is an operator-configured binary (default from PATH); failure removes the partial image.
- Docker volume is removed on sandbox delete; failed cleanup is reported.
- Label detection only enables the profile for an image already present locally; missing/invalid labels leave the profile off.
- Residual risks: CAP_SYS_ADMIN is powerful inside the VM; dockerd runs as root in the guest; ext4 image is unencrypted on the host; no per-volume fs quota beyond the fixed image size; security review still needs threat-model sign-off.

**D6 multi-layer diagnosis 2026-11-01:** original codex image has 19 EROFS layers, all generated with 4096-byte blocks (`dump.erofs`). Controlled tests: 2- and 4-layer images boot; 8, 16 and 17-layer images fail at `/dev/vdc1`/`/dev/vdc2` with `erofs invalid argument`. Root cause is the nerdbox multi-layer EROFS/GPT mount path (effective supported chain is small/≤4), not block size or image content. Public codex remains flattened single-layer; generic images with >4 layers need flatten/merge or a nerdbox fix.

**D6 final 2026-11-01:** released CLI v0.0.18 / daemon v0.0.18 / runtime v0.0.12, verified on released tags. Ext4 `/var/lib/docker` (`/dev/vdd`, 2 GiB test), overlayfs, Docker 29.9.2, `docker run --rm hello-world`, `codex --version` (`codex-cli 0.165.0`), stop/start, volume removal and cleanup PASS. Codex image is public flattened `ghcr.io/rheic/sandbox-codex:0.1`; default egress remains deny-all (use `--policy-profile sbx-compat` for pulls). Evidence `/private/tmp/ksbx-d6-final-evidence.tmza9H`, manifest `fa1b7085ec5891116bb5ab57be748231aa0be2a201f8ca0a2d9d66dc8a1d6255`. Residual: generic multi-layer images still require flattening; nerdbox multi-layer/GPT path is not fixed.

**Nerdbox shim RE 2026-11-01:** shim is `github.com/containerd/nerdbox v0.2.5` (Go, source available). `internal/shim/task/mount.go` uses `gptLayerThreshold = 8`: up to 8 plain EROFS mounts become raw virtio disks; more are packed into one GPT VMDK and mounted as `/dev/vdX1..n`. This matches the failure at `/dev/vdc1/2`. GPT generation is in `internal/erofs/gpt.go`; `gptUseZeroExtents=true` by default, with a source comment to flip it if libkrun lacks ZERO-extent support. A local rebuilt shim (both ZERO=true and false) failed before guest boot with `krun_start_enter -22`, so the patch cannot be validated without the matching signed libkrun/build; flattened single-layer remains the safe workaround.

**D6 GPT multi-layer fix 2026-11-01:** H1 reproduced with signed ZERO-extents shim; H2 (`gptUseZeroExtents=false`) reproduced the same `/dev/vdc1` failure, so ZERO is not the cause. H3 fix: raise nerdbox `gptLayerThreshold` from 8 to 128, keeping 9/19 layers on raw virtio disks; 9-layer and 19-layer codex images boot, markers read, Docker/codex PASS. Patch `patches/nerdbox-gpt-threshold.patch`, builder `scripts/build-nerdbox-shim.sh`; evidence `/private/tmp/ksbx-gpt-evidence.rD9H9G` manifest `1e2fd83951c793bc037d62b63321669b44726995d955a549dde36d0a216573b7`. Product delivery of the patched shim remains.

**Docker source re-audit 2026-11-03:** Current `modules/sandboxes-runtime/build/README.md` says nested Docker is blocked and records removal of the former broad cgroup/capability patch because it exposed the guest cgroup filesystem writable to every workload. The earlier §16.4 tagged-release E2E remains historical evidence only. Reader-facing Docker docs now distinguish host Docker account sign-in from guest Docker Engine, warn that `--docker` is not cleared for current source, and link the open acceptance work. No new Docker runtime validation was performed for this documentation change.

### 16.5 Parity batch 2026-11-01: D2/D2b/D4-storage/D5/P-37

Исполнительный отчёт: [docs/PARITY-BATCH-2026-11-01.md](docs/PARITY-BATCH-2026-11-01.md),
P-37 limits: [docs/P-37-CP-METADATA.md](docs/P-37-CP-METADATA.md).

Реализовано и выпущено: API `v0.0.9`, core `v0.0.8`, gateway `v0.0.6`,
runtime `v0.0.13`, SDK `v0.0.10`, daemon `v0.0.19`, CLI `v0.0.19`.

- **Filesystem policy v1 (CLI v0.0.21):** `policy ls` reports read and
  read/write/deny workspace rules with stable IDs; `policy check filesystem`
  evaluates the mount boundary; `--deny-write PATH` installs a read-only
  subpath mount. Global filesystem rules remain open.
- **D2 network policy v2 (partial full scope):** domain/wildcard/glob rules,
  global+sandbox scope, stable `rule_id`, rich JSON/YAML, deny-wins, live
  reapply. Domain enforcement is DNS-bound in patched gvproxy: matching names
  resolve, others REFUSED, resolved IPs enter a bounded cache, and TCP/UDP
  connect checks the rule. Filesystem/HTTP rules and IPv6 CIDRs remain open.
- **D2b settings:** strict `~/.config/rheic/settings.toml`
  (`dns_upstream`, `default_policy_profile`, `default_cpus`,
  `default_memory_mib`, `docker_volume_size`), CLI `settings`, daemon startup
  consumption. DNS/existing gateways need restart; new sandboxes use profile
  and resource overrides. Default `sbx-compat` + DNS upstream reproduced
  default egress live.
- **D4 storage + exec refs (partial, daemon v0.0.23/CLI v0.0.30):** service secrets in OS keychain,
  global/sandbox scopes, CLI set/list/rm/import, non-secret SQLite index,
  sandbox cleanup; daemon/CLI v0.0.20 resolve `-e KEY=${secret:service}` at exec
  time (sandbox scope first, missing secret fails closed) and strip refs from
  create-time env. Values never appear in SQLite/logs/argv. This is explicit env
  injection, not an sbx-style host proxy, so P-04/P-38 remain partial.
- **D5:** codex/kimi available with public digest pins; dsh preview image
  `ghcr.io/rheic/sandbox-dsh-preview@sha256:f37c7065…` (MIT upstream, anonymous)
  with auto loopback port and detached entrypoint; local kits with host-side
  git workspace seeds and fail-closed signatures/MCP. Gemini/opencode remain
  preview.
- **D6 multi-layer:** nerdbox `gptLayerThreshold=128` patch, signed shim build
  script, manifest hash; 13-layer live boot and 12 marker reads PASS.
- **P-37:** sanitize contract documented and tested (mode preserved minus
  setuid/setgid; ownership/xattrs/times/sparse/links/specials dropped).

Evidence: `/private/tmp/ksbx-parity-batch-evidence.*`, manifest
`d1fff2f22d5a338fa5f118e94d8a4fd7618ea3bad1095ef691fb96a49e358fb1`.
All eight modules passed race/vet/strict lint with published-tag dependencies.

M7 progress: internal security review `docs/SECURITY-REVIEW-2026-11-01.md`;
`govulncheck` clean for all eight modules; CycloneDX SBOM and license reports
stored in evidence; `modernc.org/mathutil` BSD-3-Clause NOTICE added in daemon
v0.0.21. Independent review, signing/notarization, clean-room
rebuild, upgrade/rollback and independent review remain open; local
reproducible digest comparison passed for `ksbx`/`sandboxesd`.

Остаётся до полного parity: D4 injection/OAuth/ref-command, D2
filesystem/HTTP/IPv6/SNI-host binding, D5 OCI kits/signatures/seeds/MCP и
остальные агенты, P-39 template/volume/env/daemon/mcp/TUI/cloud, M7
clean-room/signing/independent review/upgrade-rollback.

### P-02/P-03: исследование SNI-aware enforcement

Владелец подтвердил SNI-aware proxy как первый шаг; расшифровка HTTPS и её
trust design остаются отдельным решением. Текущий gvproxy вызывает `Allows`
и открывает TCP-соединение до чтения данных гостя; `Track` повторяет решение
по IP и не сохраняет имя. Поэтому одна проверка ClientHello после `Allows`
недостаточна: доменное решение, идентичность проверенного имени и revision
нужно передать в регистрацию и повторную проверку при reload. Ограничение
ожидания и размера ClientHello, обработка фрагментации и отсутствие SNI должны
быть fail-closed для доменного пути. Прямые CIDR rules сохраняют отдельную
семантику. ECH, UDP/QUIC, HTTP Host и HTTP method/path не покрываются SNI.

Статус: research=in progress, implementation=planned, validation=not run;
изменение runtime enforcement не выполнено. Нужны controlled positive/negative
tests и проверка поведения оригинала; текущие сведения help этого не доказывают.

Экспериментальный незавершённый прототип находится только в отдельной копии
`/private/tmp/klorq-sni.ZtSWXR/src`: ограниченное чтение ClientHello, проверка
имени по DNS-binding и регистрация имени для ревокации. Один локальный запуск
`GOWORK=off go test -race -count=1 ./pkg/services/forwarder ./pkg/types` прошёл;
selected-test count и raw evidence не сохранены, это не acceptance evidence.
Прототип не перенесён в продукт: ещё нужны проверка приоритетов CIDR/domain,
аудит решений, end-to-end тесты потоков и решение семантики не-TLS/UDP. Он
не является подтверждением совместимости или закрытия security gate.

Продолжение прототипа: пересекающиеся доменные deny и IP allow, доменный UDP и
TLS ECH отклоняются как неподдерживаемые. В TCP-пути добавлен audit без SNI и
payload. Контролируемый локальный `go test -json -race -count=1` двух upstream
packages завершился без failures (32 selected tests); raw
`/private/tmp/klorq-sni.ZtSWXR/test.json`, SHA-256
`2a1fbf65c27da1c3a393d512e708969406a74db9129051a08ed537596f3eb9ae`.
Это проверка прототипа, не интеграционный прогон и не evidence parity. DNS TTL,
CNAME/rebinding, end-to-end и сравнение с sbx остаются открытыми; в продукт
патч не перенесён.

Следующее обновление: experimental SNI-aware изменения перенесены в unreleased
`sandboxes-runtime/build/patches/gvproxy-egress-policy-v2.patch`, manifest hash
обновлён. Controlled in-process gVisor TCP test проверяет успешный TLS, отказ
при другом SNI и отзыв активного соединения; DNS re-resolution заменяет старые
bindings. Общий прогон трёх upstream packages под race: 38 selected Go tests,
0 failures; raw `/private/tmp/klorq-sni.ZtSWXR/test-integration.json`, SHA-256
`bacdc359873526f81bd5e1597606afd9625666eb51a67516c128a0e0e73562d5`.
Не доказаны HTTP Host и HTTP rules, реальный DNS TTL/CNAME, полная rebinding/
bypass matrix, live VM, независимый review и release. Пересекающиеся domain
deny и IP allow и доменный UDP отклоняются как unsupported; доменный non-TLS и
ECH не разрешаются. Это промежуточная реализация, не sbx parity.

Финальная проверка этого unreleased среза на Go 1.27.3 darwin/arm64: upstream
`go test -race -count=1` для DNS/types/forwarder — 42 selected events, 0 failures
(`/private/tmp/klorq-sni.ZtSWXR/final-race.json`, SHA-256
`a2b04aa0ad948b15263dda074b2583bdeeb8fa3478106c484e171ed40246ad14`);
`go vet` этих пакетов — pass; runtime manifest race — 7 selected events, 0
failures (`manifest.json`, SHA-256
`2e41930e429b6b95e1e31434c4a04cc7612033740fb7c87c1bcd57de4ae84066`).
Fuzz ClientHello 30 секунд завершился PASS, 222824 executions, но последние
примерно 15 секунд счётчик не увеличивался; raw `fuzz.log`, SHA-256
`95a68477810df6a998c5278a83c4bdb1407c2cb8e71973b4bc61961f6ce33de6`.
Исходники и evidence остаются во временном каталоге, durable CI evidence и
остальные проверки этапа не выполнены.

Проверки изменённого runtime-модуля с `GOWORK=off`: полный `go test -race
-count=1 ./...` — 57 selected events, 0 failures (3 packages), `go vet`,
`gofmt`, `golangci-lint config verify/run`, `go mod tidy -diff` и
`govulncheck` — pass; последний сообщает 0 достижимых и 2 недостижимых
уязвимости зависимостей. Raw `runtime-race.json` SHA-256
`4f80caf49078eb61352f7547a45cfec620e96b7b0c6db1b6e1e4c73aaae07707`,
`runtime-vuln.log` SHA-256
`fcace5a2a45aaa8bf40314f6f9275055f8180faeb22580a275c23a66beb444e8`.
`go list -m all`, CycloneDX SBOM (46 компонентов; SHA-256
`6343b0b431b4c4a108584d32d11d5bf8ccfac952428dc28c74b3b393037bf0ee`) и
license report (`50d139a03c25954acf44979c69f509b31b3c4271d59b640f5fbb095666045972`)
находятся в том же временном evidence-каталоге. Они относятся к Go-модулю
runtime и не являются SBOM для отдельного gvproxy binary/vendor tree.

DNS follow-up, unreleased: policy A/AAAA используют только настроенный upstream;
raw fallback других типов также направлен туда, а не к host resolver из
`resolv.conf`. A/AAAA сохраняют binding максимум на минимальный TTL цепочки,
TTL=0 не создаёт grant; CNAME ограничены 16 переходами и проверяются против
deny, повторный ответ заменяет старые адреса и отзывает затронутые потоки.
Ответ ранее начатого lookup не может перезаписать более новый. Локальная fake
DNS fixture покрывает A/AAAA, TTL/CNAME, zero TTL, delayed alias, deny, loop,
reordering и замену адреса с positive controls. Race: 51 Go test event, 0
failures; `/private/tmp/klorq-sni.ZtSWXR/dns-final-race.json`, SHA-256
`2519f4a3603f93a941493cd61a14df6a82cd1c654400a086e80c82c2ca74f844`.
Upstream `go vet` и upstream-configured lint для изменённых packages прошли;
runtime manifest race прошёл (`dns-manifest.log`, SHA-256
`d02c3120ebd68fcd5b0db626ad931fd383bbaa474a6eebc6f03ba5d999557935`).
30-секундный fuzz DNS record extraction — 224908 executions, PASS; последние
примерно 10 секунд счётчик не рос (`dns-policy-fuzz.log`, SHA-256
`e9257bf0b523ca87b670e3db928e2c4c2f91628a189778ee17adc7e53a73a94a`).
Это не закрывает DNSSEC, truncation/TCP retry, comprehensive rebinding/bypass
matrix, HTTP Host/method/path, live VM или независимый security review.

P-02/P-03 follow-up: для усечённого UDP DNS-ответа на policy A/AAAA gateway повторяет запрос по
TCP только на настроенный upstream; повторное усечение и несовпадающий question
fail closed. Локальная fake fixture покрывает successful retry и оба отказа.
`sandboxes-gateway` теперь проверяет классы и `?` как domain glob, как и
gvproxy для покрытых cases; отрицательный класс не пересекает границу метки.
Некорректные классы отклоняются. Gateway и его local policy check отклоняют
domain UDP и пересекающиеся domain deny/IP allow, не сообщая ложный allow для
этих неподдерживаемых конфигураций. Проверка по-прежнему является симуляцией,
не проверкой фактических DNS binding и SNI.

Проверки unreleased изменений: upstream race — 58 selected events, 0 failures
(`tcp-glob-upstream-race.json`, SHA-256
`c18607d546a1d58ec9d6d08560e8ae6d91793bf0c1421ab19087c549a14e29bc`);
gateway race — 98 selected events, 0 failures, 5 skipped live tests
(`gateway-final-race.json`, SHA-256
`bdda894f657028fdd61912f62b0b179052a1167e500ed54a2a8a46f8d04bf48b`).
Два отдельно выбранных host-side live tests — gateway lifecycle и domain
reload — прошли с проверенной очисткой собственных процессов и каталогов
(`tcp-glob-live.log`, SHA-256
`28ad4733e77b2a9fe15d3abb7dfed3d7d35f272d68b4d8c7131fd33fe423b772`).
GVProxy SHA-256 `4aebbf972f322b4d9ff8818c5d8c3d5f98d5ee7609342affdd5629333c5cb021`,
standalone supervisor SHA-256
`94646edfbeae459300d604beb02e4dbd7a3c4bc0c654b904993c7b9384be9b62`.
Gateway vet, strict lint и govulncheck прошли; upstream vet и его собственный
lint прошли. Два 30-секундных fuzz run: gateway 3646075 executions и upstream
1569694 executions, оба PASS; raw `tcp-glob-gateway-fuzz.log` SHA-256
`7f1cfcd62787cb73454adcd185630e64672a5a5f65d78631056e1e20c701f732`,
`tcp-glob-upstream-fuzz.log` SHA-256
`0b148060e0542a007a266c070d2e366976b622d8db9429698ac621ab951bc862`.
Сборка текущего незакоммиченного daemon checkout в workspace не прошла: server
ссылается на отсутствующие в текущем API checkout `PolicyCheckRequest/Response`;
для host-side tests использован отдельный минимальный supervisor на gateway
API. Интеграция daemon и released-tag build этими тестами не доказаны.
Бинарный owner-VM или side-by-side sbx тест не выполнялся; full HTTP/Host,
DoH/DoT/QUIC и bypass matrix, cross-platform и independent review остаются open.

P-20/P-21 contract follow-up, unreleased: существующий API уже объявляет
`CheckPolicyRequest/Response`; сборку daemon ломали имена `PolicyCheck...` в
незакоммиченном коде. Работа выполнена в отдельных local worktree
`modules/.worktrees/sandboxes-daemon-policy-check`,
`sandboxes-go-sdk-policy-check`, `sandboxes-cli-policy-check`; исходные dirty
daemon и CLI diff сохранены без изменений. Daemon проверяет scope, формат
target и global deny, возвращает типизированные gRPC errors; он выполняет
симуляцию stored rules через gateway matcher, не читает live compiled snapshot.
SDK предоставляет optional `PolicyChecks` без добавления метода в публичный
интерфейс `PolicyService` версии v0.0.10; старый provider/daemon получает
typed unsupported. Оба варианта CLI network check используют этот RPC,
`policy ls` не скрывает unsupported global API, bare host использует порт 443,
`--protocol` выбирает tcp/udp, URL используется только как host/port и его
query/credentials не выводятся. Старая локальная логика сопоставления удалена
из production CLI; упрощённый evaluator остался только в test fake. IPv6 policy
check пока явно unsupported.

Справка установленного sbx подтверждает bare port 443, tcp/udp и host/port-only
семантику URL; raw `sbx-policy-check-help.log`, SHA-256
`3d2036600ba16c782f22e247bc8e1f65e2a0438712ee2032ac551359d7bfb33d`.
Изолированный state-only daemon/CLI E2E: global allow/deny, port, tcp/udp,
наследование sandbox и legacy grammar; собственный sandbox удалён с `--force`,
daemon завершился, socket и процесс отсутствуют. Raw `policy-e2e.log` SHA-256
`01d7c0bd24c23b3b5e0a6e1d9b10e652bb6d614ba8ef62976312dd53774d547a`;
daemon binary SHA-256
`a0440fdd4b1467a1474aa1110cd08229ea61cfd855e1019f8f2da36f87f861ce`,
CLI binary SHA-256
`f74e9b515ceff101ea27b4791ab7b762aa3301a233d14fccd1a2160a6882661a`.
Первая попытка cleanup вызвала `rm` без `--force` и вернула ошибку; тест был
state-only, его временный state удалён, оставшийся daemon не обнаружен. Затем
cleanup исправлен и полный сценарий успешно повторён.

Go 1.27.3 darwin/arm64: workspace race — daemon 151 selected events, 0 failures,
1 skipped native-vault test (`daemon-contract-final.json`, SHA-256
`c8c3c732da65e7ed7042bec203e7360a54ab5b49061a18871b16f51f51e8cdb0`);
CLI 161 events, 0 failures (`cli-contract-final.json`, SHA-256
`7fe92fd48ef618e229104de1ba42b18f64ae0784d3032c9a52129434f91a2fa4`).
SDK отдельно с `GOWORK=off` и tagged API v0.0.10: 29 events, 0 failures
(`sdk-independent-race.json`, SHA-256
`218e19f0c9f40e3ed9158ce93d008a20f54b8657fff08825bae294ee78545268`),
vet, strict lint, tidy-diff и govulncheck pass; последний сообщает 2
недостижимых module findings. Daemon/CLI vet и strict lint прошли в workspace;
независимая сборка пока не проходит: опубликованный gateway v0.0.6 не содержит
новый matcher, а SDK v0.0.10 — `PolicyChecks`. Нужны PR, review, CI и теги в
порядке зависимостей; workspace evidence не является released-tag evidence.
Gateway-backed policy check, HTTP/IPv6 enforcement, живой VM и side-by-side
parity остаются открытыми.

Для этих трёх worktree `gofmt`, `golangci-lint config verify`, `go mod tidy
-diff` и `go list -m all` выполнены; CycloneDX SBOM с tagged зависимостями
содержат daemon 61, SDK 7 и CLI 10 компонентов, hashes соответственно
`18157172778bf5a8ce2465769bc9bad73a5700bb5f7812a809ecf53ce762cb54`,
`f8b6eeda894444334b22901c1df455966889eec5265c131c8da5f03b8644e0fb`,
`7c4cb89e01c458534fc8737e45fd30c5289efe8116bc1df90170a276317e387b`.
`go-licenses` для daemon по-прежнему помечает `modernc.org/mathutil` Unknown;
это не закрывает license gate. `GOWORK=off govulncheck` daemon и CLI не смог
загрузить пакеты из-за отсутствующих в tagged зависимостях новых символов;
это не результат vulnerability scan. SDK независимый scan прошёл. Все эти
артефакты временные, не заменяют CI и release evidence.

**Policy check release train, 2026-11-01 (вечер).** Выпущен срез P-20/P-21
(gateway-consistent policy check) и gateway-валидация glob-классов:
- API v0.0.11 (CheckPolicy RPC), SDK v0.0.11 (optional `PolicyChecks`,
  typed unsupported на старых провайдерах), gateway v0.0.8 (отклонение
  glob-классов, которые patched gvproxy matcher не компилирует; live
  domain-reload test), daemon v0.0.24 → v0.0.25 (CheckPolicy RPC + fix:
  глобальный check без sandbox теперь мержит profile-derived rules;
  найдено released-tag smoke'ом), CLI v0.0.31 (network check через RPC,
  локальный matcher удалён из production-кода).
- PRs: gateway #8, daemon #20/#21, cli #32; каждый merge — зелёный CI.
- Проверки: gofmt/vet/strict golangci-lint (0 issues)/go mod tidy/race/govulncheck
  зелёные на изменённых модулях с опубликованными тегами, `GOWORK=off`,
  Go 1.27.3.
- Released-tag state-only smoke (daemon v0.0.25 + CLI v0.0.31): global
  allow-all check разрешает IPv4 tcp, deny-all запрещает, sandbox-наследование
  global rules работает, отсутствующий sandbox → typed not found, cleanup
  (sandbox rm, daemon stop, socket) проверен. Evidence
  `/private/tmp/klorq-pc-smoke`: daemon `9554e563…`, ksbx `53427686…`,
  smoke log `2066f168…` (SHA-256 выше в docs/PARITY.md).
- Ограничения: check — симуляция stored rules, не running-gateway decision;
  domain target матчится только доменными rules (CIDR-only allow-all
  профиль deny'ит доменные check'и); gateway-backed проверка DNS binding,
  HTTP/IPv6 enforcement и live VM bypass matrix остаются открытыми.
  Это не sbx parity claim.

Unreleased остаются: runtime SNI-aware gvproxy patch (`build/patches/
gvproxy-egress-policy-v2.patch` + manifest) — перенос в релиз ждёт
полноценного P-02/P-03 среза с bypass matrix и live VM; три worktree
`modules/.worktrees/*-policy-check` больше не нужны — работа перенесена
в released ветки, worktree можно удалить владельцем после проверки.

**Runtime SNI patch release, 2026-11-01 (вечер).** Выпущен experimental
gvproxy egress patch v2 как runtime v0.0.14 (PR quoiner/sandboxes-runtime#14,
CI green): SNI-bound domain TCP authorization, DNS A/AAAA только через
настроенный upstream с TCP-retry для усечённых UDP-ответов, bounded CNAME
(≤16) и expiry binding'ов по минимальному TTL (TTL=0 не создаёт grant,
новый ответ заменяет старые адреса и отзывает потоки), audit без SNI/payload.
ECH, domain-only UDP и пересекающиеся domain deny + direct IP allow
отклоняются как unsupported. Manifest hash обновлён (`6acb1216…`),
README фиксирует статус experimental и открытые пределы (нет HTTP Host,
нет полной rebinding/bypass матрицы). Проверки модуля зелёные (race 3
пакета, vet, strict lint, tidy, govulncheck). Upstream-прогоны и live
domain-reload на patched binary зафиксированы ранее в этом файле.
Это не sbx parity claim; следующий срез этапа 1 — bypass matrix на live VM
и gateway-backed проверка решений.

**SNI live matrix + pre-NAT fix, 2026-11-01 (ночь).** Live VM тест SNI-bound
domain egress с патчем v0.0.14 выявил регресс M0: forwarder оценивал policy
после host NAT (audit видел 127.0.0.1), доменные правила не матчились,
egress не работал end-to-end. Исправлено в runtime v0.0.15
(PR quoiner/sandboxes-runtime#15, CI green): решения/audit/tracking по
guest-visible адресу до NAT (TCP и UDP), regression test
`TestTCPPolicyEvaluatesBeforeNAT`, patch пересобран из pinned upstream
(applies + builds clean), manifest hash обновлён.

Live owned-VM evidence (sandbox `snilive-a1b2c3`, macOS ARM64, released
daemon v0.0.25 + CLI v0.0.31, patched gvproxy `dd09df139d05…`, controlled
TLS fixture с cert на тестовые имена и fake DNS upstream на documentation
адреса): default deny; allowed domain + matching SNI → тело fixture;
direct-IP connect без имени → deny `tls-name-denied`; non-TLS на
domain-only rule → deny `tls-name-denied`; `policy rm` → DNS REFUSED;
reload → revoke активного потока (`revoke:default-deny`); audit на
всех шагах с guest-visible destination. Wrong-SNI negative только
in-process (в guest нет openssl). Evidence `/private/tmp/klorq-sni-live`,
`SHA256SUMS.live`.

Ограничения: полная rebinding/bypass матрица, HTTP Host, DoH/DoT/QUIC,
IPv6 и сравнение с sbx не выполнены; exec-транспорт зависает после wget
с TLS-сессиями (отдельный баг, не policy); временный каталог
`/private/tmp/klorq-gvproxy-src|fix|check` — build scratch, можно удалять.
Не sbx parity claim.

**Domain egress v3, rebinding/TTL матрица и audit rule IDs, 2026-11-01
(ночь, продолжение).** Выпущены runtime v0.0.16 (PR quoiner/sandboxes-runtime#16),
gateway v0.0.9 (PR quoiner/sandboxes-gateway#9), daemon v0.0.26
(PR quoiner/sandboxes-daemon#22, версия #23) и CLI v0.0.32
(PR quoiner/sandboxes-cli#33). Изменения:

- gvproxy patch: policy DNS отвечает с реальным TTL из upstream, TLS-поток
  авторизуется по SNI, привязанному к разрешённому адресу; deny приоритетен;
  audit пишет стабильный reason и ID правила (`flow-allowed`,
  `denied-by-rule`, `tls-name-denied`); IP-literal в domain-правиле
  отклоняется, а не превращается в правило, которое никогда не сработает.
- runtime: `Rule.ID` доносит ID правила до gateway; exec-output drain
  ограничен grace-периодом, чтобы orphaned guest helper не вешал exec.
- daemon: проброс `NetworkRule.RuleID`, monotonic revision на start,
  валидация IP-literal; CLI: `policy allow|deny network` с bare IPv4
  сохраняет `/32` CIDR (раньше deny молча становился dead domain rule),
  IPv6 и IP-literal domain отклоняются.

Это security-исправление: до него `ksbx policy deny network <ip>:<port>`
создавал domain-правило, не матчившее ни один IP-поток, то есть deny
не применялся. Проверено live: deny теперь `cidr: <ip>/32`, TLS-probe
DENIED, audit `reason=denied-by-rule`, `rule=rul_…`.

Live owned-VM матрица (sandbox `snidrain-x1y2z3`, patched gvproxy v7
`9db7bb83…`, controlled DNS/TLS fixtures, 23 шага): allowed domain + SNI →
ALLOWED; unlisted name на том же IP → DENIED; DNS unlisted → NORESOLVE;
TTL=2 истёк → DENIED, повторный resolve → ALLOWED; rebind на 192.0.2.66 →
старый IP DENIED, возврат → ALLOWED; invalid TLS bytes/DoT 853/UDP 443 →
0 байт; IPv6 в guest отсутствует. Evidence
`/private/tmp/ksbx-egress-v3-evidence.b6c74987` (README + SHA256SUMS,
`03-gvproxy-v7.patch` hash `f16f2275…`).

**Gateway loss recovery + CNAME live, 2026-11-02.** Выпущен gateway v0.0.10
(PR quoiner/sandboxes-gateway#10) и daemon v0.0.27: gateway manager замечает
неожиданный выход процесса, сообщает о потере через `OnExit`, удаляет свои
unixgram/api sockets и различает штатный stop. Daemon по этому событию
останавливает sandbox (`sandbox stopped after gateway loss`), поэтому
пользователь видит `stopped` и может снова `start` — раньше VM оставалась
`running` с мёртвой сетью, а повторный start падал на stale socket.
`Stop` для untracked sandbox чистит stale sockets; supervisor печатает
ошибку запуска в stderr.

Live owned-VM: `kill -9` gvproxy → sandbox `stopped` + запись в лог,
sockets удалены, `start` + `exec` прошли. CNAME-цепочка
`cname.example.test → ttl.example.test → 192.168.127.254` при exact-правиле
разрешена, audit `flow-allowed` + rule ID; заведомо испорченный ClientHello
(несоответствие длины SNI) отклонён как `tls-hello-invalid`, то есть
malformed TLS fail-closed. Evidence
`/private/tmp/ksbx-egress-v3-evidence.b6c74987` (`08-cname-live.txt`,
`09-gateway-loss-audit.jsonl`).

**Proxy channel phases 1–3 (transport), 2026-11-02.** Выпущены runtime
v0.0.18 (патч nerdbox shim: аннотация `io.rheic.proxy`, порт через
`krun_add_vsock_port2`; live echo guest→host на owned VM, host CID 2,
порты 1025/1026 reserved), runtime v0.0.19 (`Config.ProxyPort/ProxySocket`
→ аннотация при create) и daemon v0.0.29 (broker: unix-сокет 0600,
per-VM токен, инъекция секрета, стриминг; guest helper: loopback→vsock,
токен, отказ CONNECT, `/dev/vsock` из `/proc/misc`). Тесты покрывают
инъекцию секрета, path/method, 403 на неверный токен.
В опубликованных версиях `${proxy:service}` **остаётся fail-closed**. Рабочие ветки ниже добавляют start-path и env-контракт, но до verification/live acceptance/review/release это не считается реализованной parity. Evidence
shim: `/private/tmp/ksbx-proxy-channel-evidence.462ff6f0`.

**Follow-up P-04 broker socket hardening, 2026-11-02 (implementation locally verified; release pending).** В daemon branch
`feature/P-04-enable-secret-proxy` broker больше не удаляет существующий путь
перед `net.Listen`: требует абсолютный Unix-socket path короче 104 байт,
реальный приватный каталог, его owner UID должен совпадать с daemon euid, и
отсутствие уже существующего объекта. Добавлены
регрессионные тесты на сохранность существующего файла и отказ для каталога с
правами доступа группы/остальных. Эти изменения прошли итоговый CI-equivalent прогон вместе с тремя модулями; они не выпущены и сами по себе не закрывают P-04.

**Реализация `${proxy:service}` в feature branches прошла локальный CI-equivalent прогон.** Вместо
token-файла helper запрашивает 32-byte token через bootstrap route на своём
уникальном per-VM vsock→Unix-сокете при каждом запросе. Token остаётся в памяти
daemon и helper; нигде не записывается в argv/env/SQLite/host-файл. Broker
socket создаётся только в коротком приватном каталоге owner daemon UID, существующий
путь не удаляется. Runtime монтирует статический Linux ARM64 helper read-only и
запускает его init-командой; service name — единственное сохраняемое proxy
metadata. Реальный credential повторно читается из keychain на Create/Start,
применяется только broker-ом и немедленно обновляется/отзывается в активных
broker-ах при secret set/rm. Перед каждым запросом broker проверяет sandbox
network policy; host DNS обязан разрешать только публичные unicast адреса с TLS
hostname verification. HTTP method/path/query scopes пока не ограничиваются; request body имеет лимит 64 MiB, response body общего size cap не имеет, отдельный audit log отсутствует. CLI передаёт proxy reference для подготовки канала,
daemon удаляет его до runtime env и на exec подставляет placeholder + provider
base URL. Начальная реализация ограничивает sandbox одним service и образами с
`/bin/sh`; runtime/daemon/CLI изменения и тесты написаны, прошли `make check/test/lint/vuln` в `GOWORK=off`, runtime fuzz smoke 30s и Linux ARM64 helper cross-build. Backend live acceptance и cross-VM deny позже прошли на owned VM; также подтверждены in-flight cancellation при broker stop и fail-closed после guest helper termination (см. § P-04 backend live acceptance). Отдельно протестированы нативный keychain round-trip, отмена in-flight запроса при credential revoke и broker process kill/recovery. Service-level daemon Create/Stop/Start/Exec/revoke/Delete acceptance теперь прошёл (см. ниже). Owned full-daemon SIGKILL/recovery и CLI-to-daemon acceptance теперь пройдены (см. evidence ниже). Actual host OS/power crash cleanup, OAuth account token expiry/refresh lifecycle and independent/formal review remain open. Parity остаётся partial.

**Create failure cleanup, 2026-11-02.** runtime v0.0.17
(PR quoiner/sandboxes-runtime#17) и daemon v0.0.28: если `ctr run` создал
контейнер и упал (например, snapshotter не смог отформатировать слой),
runtime удаляет частичный контейнер и возвращает исходную ошибку. До фикса
имя sandbox оставалось занятым, и повторный `create` падал с
`container already exists` до ручной очистки. Тест
`TestCreateRemovesContainerWhenRunFails`, race/vet/lint/govulncheck зелёные.

Ограничения: HTTP method/path/query и HTTP Host policy не реализованы;
guest IPv4-only; ECH и domain-only UDP отклоняются; DoT/QUIC блокируются
flow deny, а не детекцией протокола. Gateway restart теперь переводит
sandbox в `stopped`, а не восстанавливает сеть без restart. Не sbx parity
claim.

**P-04 release preparation evidence, 2026-11-02.** Runtime PR [#20](https://github.com/quoiner/sandboxes-runtime/pull/20), daemon PR [#29](https://github.com/quoiner/sandboxes-daemon/pull/29), and CLI PR [#34](https://github.com/quoiner/sandboxes-cli/pull/34) are open. Required CI passed on the then-current heads after adding pinned CycloneDX SBOM generation and artifact uploads. `GOWORK=off go mod tidy` left all module manifests unchanged; `go list -m all` completed. CycloneDX module SBOMs and hashes are under `/private/tmp/ksbx-P04-evidence-20261102-0146/manifest.json`. License checks passed runtime and CLI; daemon `go-licenses` cannot classify `modernc.org/mathutil` because its cached module omits a recognized license file, but daemon `NOTICE` contains BSD-3-Clause and the CycloneDX SBOM reports BSD-3-Clause. `govulncheck` found no reachable vulnerabilities and reported two existing vulnerabilities with no affected call paths. User reviewed and accepted the implementation in chat, but all PRs are authored by the same GitHub account, so formal GitHub approvals remain unavailable from that author. Later helper/vsock fixes and test updates have fresh CI and artifact-matched live evidence below; daemon service, CLI flow, and owned-daemon SIGKILL/recovery acceptance are complete; host OS/power crash cleanup, OAuth account token expiry/refresh lifecycle, independent security review and formal review remain open; owned daemon/containerd process-group recovery has a fresh live pass. No module was merged or tagged.

**P-04 daemon asset CI, 2026-11-02.** Daemon PR head `57f0ca9e03510730c6e441f29145f728d3d4282a` passed CI run [41389237906](https://github.com/quoiner/sandboxes-daemon/actions/runs/41389237906). Artifact `sandboxes-daemon-assets-c50cba22a26adb24e8aefd03833ce4de3f3d0748` contains CycloneDX SBOM, statically linked Linux ARM64 `rheic-proxy-helper`, and SHA-256 sidecar. Its helper SHA-256 is `02802b16b12bae2990b07fca621850d8b237c28ca1401b087061594a438853c5`; archived under `/private/tmp/ksbx-P04-evidence-20261102-0146/daemon-ci-57f0ca9/`. This artifact predates helper bind/vsock fixes and is not a signed release asset; current helper provenance is recorded in later acceptance entries. Actual host OS/power crash cleanup, OAuth account token expiry/refresh lifecycle, independent security review, and formal GitHub review remain release blockers.

**P-04 backend live acceptance, 2026-11-02 (PASS on feature branch).** Helper
regression testing found two defects: `http.Server` omitted `Addr` and listened
on wildcard port 80; Go `net.FileConn` rejected AF_VSOCK with
`address family not supported`. The helper now binds the configured guest
loopback address and wraps the nonblocking vsock descriptor as a pollable
`net.Conn`; connect waits honor request cancellation. Regression tests cover
the bind address and connection wrapper. On macOS 27 ARM64, the isolated owned
VM acceptance completed in 19.68 seconds: VM A received the controlled
authenticated response, VM B without a broker grant was denied, stopping the
broker failed closed, restarting it with a rotated token restored VM A access,
and the fixture saw exactly two successful requests. The synthetic secret was
absent from guest environment and scanned owned host state; cleanup passed.
Raw output is `/private/tmp/ksbx-P04-evidence-20261102-0146/live-vsock-acceptance-restart.log`
(SHA-256 `4ff01b9a7973120120f6bfe0d7b1528634eafead007a14525878e36f5ef03f2b`);
helper SHA-256 `100c69a7e1e1fb24a6fd8aba378e3ea312dccab11addcc0478c68f89f938d392`.
The test exercised runtime backend + real VM/vsock + host broker against a
controlled loopback fixture, with a test-only egress dial override; it does not
validate daemon keychain/CLI flow or production DNS/TLS egress. The earlier
diagnostic13/14 failed runs are superseded; diagnostic15’s 6-minute run is
invalid as acceptance because it allowed the global context expiry to count as
denial. P-04 remains partial: host OS/power crash cleanup, OAuth account token expiry/refresh lifecycle,
independent security review and formal PR review are still gates. Owned daemon
SIGKILL/recovery and CLI acceptance are recorded below. Do not
merge/tag/release until the remaining gates pass.

After the passing run, the helper added CID/fd bounds checks and treats
interrupted nonblocking connect as an in-progress connection. Fresh race tests,
vet, strict lint, govulncheck and Linux ARM64 cross-build pass on that source;
local candidate SHA-256 is
`df7f2a1b5880161d3eb848d68a8fa059103457d930f4bfa51327c03fc12bace2`. Commit
`1b9998c79b3c318feb9229ed5a37db511224469a` is pushed to daemon PR #29 and
passed CI run [41392548440](https://github.com/quoiner/sandboxes-daemon/actions/runs/41392548440),
including build, race tests, vet, strict lint and govulncheck. CI artifact
`sandboxes-daemon-assets-f657d0c2bf36586c12bfdc2e7f47a3fb089b121d` includes
the helper, CycloneDX SBOM and checksum; helper SHA-256 is
`7224ee5457d1784ae5c0b7f1a4748015ed41231f8fedea9110049a6b37ca2141`. It is
archived under `/private/tmp/ksbx-P04-evidence-20261102-0146/daemon-ci-1b9998c/`.
A repeat of the tagged live test with the local candidate first stopped before
VM creation because the default public registry returned HTTP 429 while pulling
Alpine. The exact helper artifact from the successful CI run was then tested
against the same owned VM fixture using `mirror.gcr.io/library/alpine:3.22`;
the full test passed in 15.92 seconds. This validates the final bounds/EINTR
build from commit `1b9998c` as well as its CI artifact. Raw output is
`/private/tmp/ksbx-P04-evidence-20261102-0146/live-vsock-acceptance-ci-artifact.log`
(SHA-256 `d906f7827bc3ef92ac1bc1ce02230a35e26d1884a7825cfe73dc8c4a3d7fc8b3`);
the exact helper binary SHA-256 is
`7224ee5457d1784ae5c0b7f1a4748015ed41231f8fedea9110049a6b37ca2141`.
The live acceptance now also holds an upstream request open, stops the broker,
asserts cancellation reached the controlled upstream and guest request, restarts
with a rotated token, and confirms service recovery. The expanded test first
passed in 15.76 seconds using the previous CI helper artifact. Test-only commit
`1d4e79b663ddf59bd233e250fa2e73c8525756e8` passed CI run
[41393144872](https://github.com/quoiner/sandboxes-daemon/actions/runs/41393144872).
That run uploaded artifact
`sandboxes-daemon-assets-c6b3bda9cb1a57d31e5a9478df1d3b243ccb8b94` with helper
SHA-256 `88717c37c429681056df83ece7c1e3ce85c7e564ec9d4111203ad4fc218c8a2a`;
the artifact is archived under
`/private/tmp/ksbx-P04-evidence-20261102-0146/daemon-ci-1d4e79b/`. The expanded
live test was repeated on the exact helper artifact and passed in 15.99 seconds;
the fixture observed three successful controlled requests. Raw output is
`/private/tmp/ksbx-P04-evidence-20261102-0146/live-vsock-acceptance-ci-1d4e79b.log`
(SHA-256 `3cdcd78fa305d34efba8a3ab9caf430cee75953ab8654ff84341358b2146d445`).
The same live fixture additionally terminated the guest helper while the broker
was available; the guest request failed closed and the upstream call count did
not increase. Test commit `024c7c015295b3bef5d3a9285400e907307d96cc` passed CI
run [41393501949](https://github.com/quoiner/sandboxes-daemon/actions/runs/41393501949).
Its artifact `sandboxes-daemon-assets-01661b9745dfecf0bfdc8c7726240807062d2057`
is archived under `/private/tmp/ksbx-P04-evidence-20261102-0146/daemon-ci-024c7c0/`;
the helper SHA-256 is
`2b365634bb8688e03491cd71eef2e5303e316e6064dca097bca7de6f4381decc`. The full
expanded acceptance passed on this exact CI helper in 12.46 seconds; raw output
is `/private/tmp/ksbx-P04-evidence-20261102-0146/live-vsock-acceptance-final-ci.log`
(SHA-256 `5482cf0bcdfb4c024fae0c2377a49f65169d9e289c3a13c93bef304dfb1b901c`).
It covers broker shutdown during an in-flight request and guest helper
termination, but not cleanup after host OS crash, expired provider credentials, production
DNS/TLS egress, or full parity. Full daemon SIGKILL/recovery and CLI flow are
covered by later acceptance entries.

**Native keychain adapter acceptance, 2026-11-02.** A tagged macOS-only test
used `servicesecrets.NativeVault` with an isolated random sandbox-scoped account
and synthetic value; read-after-write matched and the test cleanup deleted the
owned item. It passed in 0.12 seconds. Raw output is
`/private/tmp/ksbx-P04-evidence-20261102-0146/keychain-native-roundtrip.log`
(SHA-256 `06dcae515982fc1d1229a3e6a7432762a71ad323967c209a398c24ce3a36378a`).
The test is commit `8a8869614f8890fb0d0310f4d7ead2ab5e001ffb` on daemon PR #29,
which passed CI run
[41393921125](https://github.com/quoiner/sandboxes-daemon/actions/runs/41393921125).
Its helper artifact `sandboxes-daemon-assets-f7bcc2d6e6d8e2856c99b670691306a5a3a53a36`
is archived at `/private/tmp/ksbx-P04-evidence-20261102-0146/daemon-ci-8a88696/`
with helper SHA-256
`5f92f8431677ce1aeba6bede71b3e062fa04bcf0868745a64934402aa8040ea7`. The
expanded owned-VM acceptance passed against that exact CI helper in 12.44
seconds; raw output is
`/private/tmp/ksbx-P04-evidence-20261102-0146/live-vsock-acceptance-current-ci.log`
(SHA-256 `50d3dfc0cc2f6178c65bbad4bfe066fb1d128ac624d44c62ef0b57f19f7691ee`).
This validates the native keychain adapter in isolation plus backend live
acceptance, not the daemon Create/Start/Exec or CLI path end to end.

**P-04 broker security negative controls, 2026-11-02.** Added a controlled
positive/negative race test for scoped credential revocation: the request first
reaches the fixture, revoke cancels the in-flight upstream context and closes
the guest-facing request, and a subsequent connection cannot reach upstream.
Raw output is
`/private/tmp/ksbx-P04-evidence-20261102-0146/security-revoke-inflight.log`
(SHA-256 `f8c2873f4506219bfd1c650fde6f07169332923f57f056edb05c630f42cfdf34`).
The authenticated forwarding test now also sends guest-controlled
`Authorization` and `X-Api-Key`; the positive control confirms the upstream
receives only the broker-injected Authorization and no guest API key. Raw
output is
`/private/tmp/ksbx-P04-evidence-20261102-0146/security-header-injection.log`
(SHA-256 `41f4f3054afdea2ef3216b2649a2e262051c3986b9114a7add9282ebec0d6afc`).
Commit `7bf1be529a0701cc36ecbda884ca586ed7a5c22a` passed CI run
[41394604174](https://github.com/quoiner/sandboxes-daemon/actions/runs/41394604174).
The exact helper artifact `sandboxes-daemon-assets-e9f7956bd45f96aa22f25be836badb4cf94a7232`
(SHA-256 `b646e10e5ada999cf4758e331bb5a7c44c8a97a8a3b8f9941b732c9477d42295`)
was re-tested on the owned VM; broker stop/revoke and guest-helper loss remained
fail-closed. Raw output is
`/private/tmp/ksbx-P04-evidence-20261102-0146/live-vsock-acceptance-security-ci.log`
(SHA-256 `a15291e1cbaa3da9950fe99a874efd85a837de4217294b8926264c7dfa3b08eb`).
These backend checks do not establish OAuth account token expiry/refresh lifecycle or host OS crash
cleanup. Daemon service-level revoke, owned-daemon SIGKILL/recovery, and CLI
revocation are verified in later acceptance entries; independent security
review remains open.

**P-04 broker process-death fault control, 2026-11-02.** A subprocess race test
starts a broker in its own uniquely named mode-0700 directory, holds an
upstream request open, kills only that broker process, verifies upstream
cancellation, removes the owned stale socket, then starts a new broker on the
same path and confirms a successful controlled request. Cleanup removes the
owned test directory. Raw output is
`/private/tmp/ksbx-P04-evidence-20261102-0146/security-broker-process-death.log`
(SHA-256 `2ed1dcedc504a7f50e72f30249c372c011ea25cd2cd96e9ddac4f89be795ce1a`).
Commit `8584df45c0e0109ac7c8e5f60498c61df9a06f4b` passed CI run
[41424285663](https://github.com/quoiner/sandboxes-daemon/actions/runs/41424285663),
including race tests and strict lint. It is broker-process evidence only; full
daemon termination and cleanup following host crash remain open.

**P-04 service exec override routing, 2026-11-02 (service acceptance PASS).** A real service-level acceptance exposed that `Service.Exec` passed the resolved proxy placeholder/base URL to generic `ctr exec`, which rejects environment and user overrides. `Service.runExec` now dispatches override requests only through runtime `NativeExecutor` and returns a conflict when unavailable. It never retries through generic exec after a native error, since the guest command may already have run. Regression coverage verifies native selection, exact env forwarding and no fallback on native error; the gRPC fixture implements the same capability. `make test` (race, `-count=1`), `make check`, strict `make lint`, and `make vuln` pass; govulncheck found no reachable vulnerabilities (two dependency advisories remain without detected call paths).

The tagged macOS ARM64 daemon service Create/Stop/Start/Exec/revoke/Delete acceptance passed in 14.11 seconds. It used the current daemon supervisor built from commit `eb15b7a` (binary SHA-256 `8aa56018dda1b9f35d9b9a05a971eed18f381bb82fa5deb859c6b7c823f6be73`), controlled `gvproxy-policy-v2`, and the daemon CI helper artifact `sandboxes-daemon-assets-e9f7956bd45f96aa22f25be836badb4cf94a7232` (helper SHA-256 `b646e10e5ada999cf4758e331bb5a7c44c8a97a8a3b8f9941b732c9477d42295`). It confirmed the sandbox-scoped native keychain credential drove Create/Start, both Exec calls received only the proxy placeholder and loopback base URL, Stop closed the broker, Start reloaded the keychain value, service-level revoke blocked subsequent Exec, Delete removed proxy metadata, and SQLite contained no synthetic credential. Raw output is `/private/tmp/ksbx-P04-evidence-20261102-0146/service-live-acceptance-latest-helper.log` (SHA-256 `6d05ee99e84295243f5f1efe71f83604f094f807a715d394473bcba7e8b8ad78`). Cleanup completed and a process check found no remaining test containerd, gateway, or VM process. The earlier failed runs identified harness input mismatches (stale CLI daemon supervisor, missing `SAILOR_PATH`, and an older helper); these are corrected in the tagged test. Follow-up harness commit `110fb47` passed daemon CI run [41431114131](https://github.com/quoiner/sandboxes-daemon/actions/runs/41431114131). User `sbx daemon` remained untouched. Independent/formal review, actual host OS/power crash cleanup and OAuth account token expiry/refresh remain open; owned full-daemon SIGKILL and runtime process-group recovery are recorded below. No release claim is made.

**P-04 CLI secret confirmation, 2026-11-02.** CLI commit `9f968ec` removed the stale message claiming service secrets are not used by sandboxes after storage. `ksbx secret set` now reports only the verifiable fact that the value was stored in the host keychain; a regression test verifies scope and secret-value redaction. CLI race, vet, strict lint and govulncheck passed; PR #34 CI run [41431644094](https://github.com/quoiner/sandboxes-cli/actions/runs/41431644094) is green.

**P-04 CLI-to-daemon owned-VM acceptance, 2026-11-02 (PASS).** A tagged macOS ARM64 test built `ksbx` from the CLI checkout, launched its own containerd and daemon with private state/socket/gateway paths, and created one uniquely named sandbox using `mirror.gcr.io/library/alpine:3.22`. Through the actual CLI and native host keychain it set a sandbox-scoped synthetic OpenAI credential, ran with `${proxy:openai}`, verified `ksbx exec` received only the placeholder and loopback base URL, stopped/started the sandbox, verified exec again, revoked the secret and confirmed the next exec failed, then removed the sandbox. A follow-up acceptance also SIGKILLed only its owned daemon: guest execution remained available as a positive control, the broker socket became unreachable (fail closed), and restarting the daemon plus `ksbx start` restored broker access. It then revoked and removed the sandbox. The test scanned SQLite state for the synthetic credential and cleaned its keychain item, sandbox, processes and temporary directory. User `sbx daemon` was not touched. Initial raw output `/private/tmp/ksbx-P04-evidence-20261102-0146/cli-live-acceptance.log` SHA-256 `f1961416aaebbb133bcb4bd41edc16c5e54336045c8f2ea2f7af3679704a9ca8`; full SIGKILL/recovery output `/private/tmp/ksbx-P04-evidence-20261102-0146/cli-live-acceptance-daemon-kill.log` SHA-256 `8b7edcbd699564bc4533ca0e2f623cd1671c36838329a766f19432b3874b4f43`. Both used helper SHA `b646e10e5ada999cf4758e331bb5a7c44c8a97a8a3b8f9941b732c9477d42295`. CLI commit `24ffbf9` passed local race/vet/strict lint/govulncheck and tagged live acceptance; CI run [41433449034](https://github.com/quoiner/sandboxes-cli/actions/runs/41433449034) passed. Service API credentials are opaque provider values; the proxy forwards provider responses and does not claim expiry-aware OAuth refresh. This does not cover host OS crash cleanup, OAuth account token expiry/refresh, production DNS/TLS egress, formal review or full parity.

**P-04 owned runtime process-group loss/recovery, 2026-11-02 (PASS).** The tagged macOS ARM64 CLI acceptance now isolates its owned containerd in a dedicated process group, SIGKILLs that entire group after killing its owned daemon, confirms group exit, removes only the stale sockets under its unique private test root, and restarts containerd and daemon from the same persisted state. `ksbx start` restores the sandbox and broker; guest proxy env and broker positive controls pass, revoke denies subsequent Exec, and `rm`/cleanup complete. This exercises abrupt loss of the owned host runtime process tree on a live VM, not OS reboot, power loss or filesystem crash consistency. Fresh race acceptance passed in 15.10 seconds; raw output `/private/tmp/ksbx-P04-evidence-20261102-0146/cli-live-acceptance-runtime-stack-loss.log`, SHA-256 `9f939e939c6bf61ed3d6f97e19f8dce4740ce23900d8b6dd81f4314c5562c9ca`. Daemon binary was built from the local feature workspace (SHA-256 `c93635d54107795de37a0ac4dd609184a4e84080f7e1ea8c54944f59d60b7fb8`); helper was the exact daemon CI asset, SHA-256 `b646e10e5ada999cf4758e331bb5a7c44c8a97a8a3b8f9941b732c9477d42295`. CLI commit `9abeca0bd08406f847820e73a73e2aceaead0a8c` passed tagged race acceptance, tagged vet/strict lint, and CI run [41440017718](https://github.com/quoiner/sandboxes-cli/actions/runs/41440017718). The test removed its synthetic keychain item, sandbox, private state and sockets; a process check found no remaining owned acceptance processes. Actual host OS/power-crash cleanup remains open.


**P-04 controlled DNS/TLS and OAuth lifecycle security checks, 2026-11-02 (PASS).** A synthetic resolver positive control confirms the proxy dials the checked public answer; private and mixed public/private answer sets and resolver failure are denied before dialing. A trusted test certificate succeeds for its matching URL hostname and is rejected for a mismatched hostname. These fixtures validate resolver pinning and TLS hostname verification without production DNS or external credentials. The same daemon follow-up covers fresh/expired OAuth account tokens, persisted refresh rotation across manager reconstruction, redacted `invalid_grant` handling that removes rejected local credentials, and transient failures that preserve retryable state. Full `GOWORK=off make test check lint vuln` passed; no reachable vulnerabilities were reported (two dependency advisories had no detected call paths). Raw output `/private/tmp/ksbx-P04-evidence-20261102-0146/daemon-security-followup-final.log`, SHA-256 `8d9b33642e80a8ae0e6adc8eaf99acef1a72d75f2f92d1484c52d6133e96826d`. Daemon commit `367b0044c44ef3613724f53354c4e2d46997802a` passed CI run [41441148651](https://github.com/quoiner/sandboxes-daemon/actions/runs/41441148651). Production DNS/TLS egress, real provider behavior and process-crash token rotation remain unverified; OAuth account flow is not wired to the service-secret proxy.

**P-04 OAuth error parser fuzz and security gate, 2026-11-02 (PASS).** Added `FuzzClassifyTokenError` with valid invalid-grant/transient seeds and malformed UTF-8 input. It checks that arbitrary provider response bodies either classify only the exact `invalid_grant` case as reauthentication-required or return a fixed redacted error. A fresh 30-second run passed with 2,962,092 executions and 200 new interesting inputs; raw output `/private/tmp/ksbx-P04-evidence-20261102-0146/oauth-error-fuzz.log`, SHA-256 `12249d40002c426aa111cdc200947f74845b7572167db59a61001688c16cddad`. Fresh `GOWORK=off make test check lint vuln` passed with race tests, gofmt, vet, strict lint (0 issues), and govulncheck (0 reachable findings; two dependency advisories without detected call paths); raw output `/private/tmp/ksbx-P04-evidence-20261102-0146/daemon-security-fuzz-final.log`, SHA-256 `0d6731b972f34e33564b2a937c734ea39a7fb8d190c6bd37e951e5d3d0a789f5`. Daemon commit `99ee1ef56017de2258dececc5463a7aed5190086` is pushed to PR #29; CI run [41442694629](https://github.com/quoiner/sandboxes-daemon/actions/runs/41442694629) passed (race tests, vet, strict lint, vulnerability check and SBOM). This fuzz evidence does not close provider integration, OAuth account wiring, crash consistency, or independent review.

**P-04 three-module code verification, 2026-11-02 (PASS).** On the current feature heads, fresh `GOWORK=off make test check lint vuln` passed in daemon, CLI and runtime: race tests selected package tests, gofmt was clean, vet passed, strict golangci-lint reported 0 issues, and govulncheck found 0 reachable vulnerabilities (two dependency advisories had no detected call paths). `GOWORK=off go mod tidy -diff`, `go list -m all`, and `go build ./...` also passed for all three modules without manifest changes. Raw logs: daemon `/private/tmp/ksbx-P04-code-audit-daemon-final-20261102.log` SHA-256 `5bd326825b191fcaae0af69eb9e83c6903f9c39a1e44763f6681fbaa4a16cf40`; CLI `/private/tmp/ksbx-P04-code-audit-cli-20261102.log` SHA-256 `78a7c98a2d3ba37a3f5dca6c533510690ebf6113864c997759e8ef46cad308dd`; runtime `/private/tmp/ksbx-P04-code-audit-runtime-20261102.log` SHA-256 `c867bc1c39ae9b4582b91992b64f087e486433143f2d5404dc0eb3563d259364`. Additional tidy/list/build commands emitted no output and exited successfully. This verifies the checked feature heads; it is not a substitute for independent security review or the remaining release gates.

**L14-OA-04 device-code terminal handoff, 2026-11-02 (implementation PASS; API CI PASS).** Added additive bidirectional `AccountService.LoginDevice`: daemon retains the provider `device_code`; CLI receives only the printable user code and validated HTTPS verification URL, displays both, and waits for Enter before the daemon opens the browser and starts polling. EOF/Ctrl-C cancels before handoff; stream cancellation stops local polling. The parser rejects control characters and overlong user codes before terminal display. A daemon gRPC integration test verifies no browser callback or token polling before continuation, then positive controls for authorization, PAT storage and completion; SDK covers successful handoff and client cancellation; CLI covers code display, wait status and EOF cancellation. No real account or browser was used. API contract version/source fingerprint is `0.0.12` / `c8559ca84c621619724c92d9ea845947eb65260b0d67bfe3d7dd2e937986d0ca`. API commit `0fc06ba341376fd3d259d383fed42efc29a4c63e` is PR [#9](https://github.com/quoiner/sandboxes-api/pull/9); CI run [41460268251](https://github.com/quoiner/sandboxes-api/actions/runs/41460268251) passed contract drift, race tests, vet, lint and govulncheck. Follow-up local commits: SDK `896f427`, daemon `5cabfef`, CLI `4c03384`; each full `make test check lint vuln` passed in the local `modules/go.work` workspace. Raw logs: API `/private/tmp/ksbx-L14-oauth-device-login-api-20261102.log` SHA-256 `b40e24b2cd2d83efc8a41d93cc29185db421cde3fd696b3ec697d465df441435`; SDK `/private/tmp/ksbx-L14-oauth-device-login-sdk-20261102.log` SHA-256 `0f7d6045d701e899e6258777a235187343aa8fb47a4c1c571d9c01fead6679f0`; daemon `/private/tmp/ksbx-L14-oauth-device-login-daemon-20261102.log` SHA-256 `e7ae9589ec43988b895b1b2c63ee1e05f63686508329171aefe2b32658b5ce4c`; CLI `/private/tmp/ksbx-L14-oauth-device-login-cli-20261102.log` SHA-256 `82ad38f7795b385dd50e739370aa389dabf08b0d657c8e69ae17d8a300eb2d4c`. Independent tagged-module CI for SDK/daemon/CLI must follow API `v0.0.12` publication; their commits remain local pending that dependency. Cancel stops Rheic's stream/polling but does not revoke the already-issued provider device code, which expires at the provider. Actual browser/provider verification, OAuth status inspection, process-crash refresh rotation, OAuth wiring to service-secret proxy, and independent review remain open.

**L14-OA-11 account credential-presence status, 2026-11-02 (local gates PASS; API CI PASS).** Extended API PR #9 with `AccountService.Status`; generated contract fingerprint `4fcb2fa016d8b60ee5fa01f109234a7d22985775cea50c78b104683ac9a74e17`. Daemon checks only whether its host vault contains OAuth tokens or a Docker PAT ownership marker and returns a boolean; SDK and `ksbx login --status` expose only that boolean. This does not prove credentials are valid, unexpired, or accepted upstream. Unknown/unconfigured providers fail closed, vault errors return unavailable, and no account name, token, or fingerprint leaves the daemon. Synthetic tests cover OAuth and Docker marker present/absent, unconfigured providers, and the negative control that a host vault failure maps to gRPC `Unavailable`; no real keychain/account was inspected. `make test check lint vuln` passed independently in API, SDK, daemon and CLI, and passed again in daemon after the vault-failure control; govulncheck found no reachable vulnerability (2 module-only advisories reported). Updated API PR CI run [41462852773](https://github.com/quoiner/sandboxes-api/actions/runs/41462852773) passed. Daemon follow-up commit `b371735829f28c4af3bac5b8f89baa00702e5e35` remains local pending tagged API dependency. Raw outputs for incremental runs are not retained; CI is durable API evidence and local command results are recorded here. Downstream status changes remain unpushed until API v0.0.12 is reviewed and published. Remaining: actual provider/browser behavior, status validity semantics, service-secret proxy refresh wiring, process-crash token rotation recovery, cross-platform vault/browser tests, private-image guest broker, and independent review.

**L14-OA-04 manual device URL fallback, 2026-11-02 (CLI/daemon gates PASS).** The CLI shows the Docker user code and verification URL before browser handoff and explains how to use them manually. Browser launch now returns a typed `ErrBrowserUnavailable`; only that error is non-fatal, so daemon polling continues for manual verification. Context cancellation/deadline and other handoff errors still stop login. Synthetic daemon tests cover the browser-unavailable positive control completing authorization and the canceled-context negative control; CLI test covers the user instruction. CLI and daemon `make test check lint vuln` passed; daemon also passed `GOOS=linux GOARCH=amd64 go build ./...`. Govulncheck found no reachable vulnerability and reported two module-only advisories. No browser or provider was contacted. PKCE loopback still has no manual callback fallback. CLI commit `a205cb4`, daemon commit `ac80260741b3ed5c7ecff786fe2cff4ba872aa79`; both remain local with downstream API consumers until API v0.0.12 is reviewed and published.

**P-04 proxy response bound tests — 2026-11-03 (merged).** Daemon PR [#37](https://github.com/rheic/sandboxes-daemon/pull/37), branch `feature/P-04-secret-proxy-response-limit`, adds four regression checks: an exactly-at-limit response is allowed, a declared Content-Length above 64 MiB is rejected, a streaming body at its byte limit is allowed, and the first excess byte fails with `errResponseTooLarge`. All PR CI jobs passed, including Windows Build/Test. The implementation and security behavior are unchanged. Focused tests and full daemon checks passed: `GOWORK=off go test -race -count=1 ./...` (all packages, selected tests > 0), `go vet`, strict `golangci-lint`, `govulncheck` (no reachable vulnerabilities), and `go mod tidy -diff`. Logs: `/private/tmp/rheic-p04-response-cap.Yq2T1p/`; SHA-256: race `104805339c8f76859812b29a7616279dbfbe1e9bea33214476d14d90bdfd039e`, lint `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`, vuln `3016e51e4eac0d421674d2128bbbdefb2924b4646e0c14a1ab034977ad73fae5`; vet/tidy/config logs are empty. No external endpoint or credentials were used. This closes only the response-bound test gap; OAuth wiring, request audit/scopes, fault matrix and independent review remain open.

**P-04 proxy helper shell removal — 2026-11-03 (merged).** Runtime PR [#27](https://github.com/rheic/sandboxes-runtime/pull/27) now executes the trusted static helper directly with fixed argv instead of `/bin/sh -c`; daemon documentation PR [#38](https://github.com/rheic/sandboxes-daemon/pull/38) records that proxy-enabled images no longer require a shell. A PID 1 review found that the helper must explicitly catch SIGTERM/SIGINT; daemon PR [#39](https://github.com/rheic/sandboxes-daemon/pull/39) adds bounded HTTP shutdown and a real SIGTERM test. Runtime and daemon race tests, vet, strict lint, module tidy, vulnerability scans, formatting and full GitHub CI passed. The Linux/arm64 daemon race suite and `go vet` passed in the original Docker Engine on this Mac; the static Linux ARM64 helper build hash is `e95d17a5f178b0b629c1c97e99725c9fb7b43a70d3e41b2373d85bfd7934917a`. Fresh `GOWORK=off go test -race -count=1 ./...` and `go vet ./...` also passed on this Mac for all eight modules. The one-service-per-sandbox limitation remains open; no real Docker side-by-side or external provider credential was used.

**Docs status correction — 2026-11-03.** EN/RU user guides now distinguish state-only control plane (which does not start a VM), limited macOS ARM64 VM acceptance, optional guest `dockerd` startup, and nested workload commands still blocked by `unshare`. Service-proxy requirements and remaining review/fault-matrix work are consistent across CLI, credentials, security, Docker and agent pages. The parity ledger moved from repository root to `docs/PARITY.md` to satisfy the root-file boundary; plan links were updated. `./docs/site/dev.sh check` and `git diff --check` pass; MkDocs prints its upstream 2.0 warning but builds both languages successfully. These documentation edits remain local because the plan repository has no configured Git remote.

## 18. Переименование организации RHEIC → QUOINER

Решение владельца от 2026-11-02: целевое имя организации — `QUOINER` (слово
из архитектуры: угловой камень). Владелец переименовал организацию; GitHub API
подтверждает login `QUOINER` и прежний organization ID `340585407`.

Перед сменой login обнаружены восемь публичных модулей, частный репозиторий
`quarshell`, три GHCR container packages (`sandbox-codex`, `sandbox-kimi`,
`sandbox-dsh-preview`) и открытые PR #9 (API), #20 (runtime), #29 (daemon),
#34 (CLI). Значения package download count через доступный API не вернулись;
порог, при котором GitHub навсегда резервирует старый image namespace,
не проверен. GitHub предупреждает, что после rename старый профиль URL и API
запросы по прежнему owner login возвращают 404; ссылки репозиториев обычно
перенаправляются, а package namespace перемещается автоматически.

В локальных checkout-ах всех восьми модулей заменены module/import paths,
protobuf `go_package`, generated Go bindings, GitHub links и `origin` remotes на
namespace `QUOINER`. Также обновлён локальный `modules/go.work`; в нём заданы
untracked локальные overrides, поскольку старые опубликованные v0.0.x manifests
ещё объявляют `github.com/quoiner/...`. Protobuf bindings перегенерированы;
fingerprint API: `9005be9f7ae0e4be54029e07c65b0967f9d8a2f4498879ddb59a3fcb49423737`.
Entries прежнего GitHub namespace удалены из локальных module `go.sum`.

Workspace verification 2026-11-02: все восемь модулей прошли gofmt, vet,
strict golangci-lint, govulncheck, `go test -race -count=1 ./...`,
`go list -m all` и `go build ./...`; выбраны тесты в 27 package summaries.
Reachable vulnerability findings: 0; govulncheck отметил две dependency-only
advisories без найденных call paths в API, SDK, runtime, daemon и CLI. API также
прошёл `GOWORK=off go mod tidy -diff` и module graph; повторный `buf lint` /
`buf generate` оставил generated tree идентичным. Downstream `GOWORK=off` tidy/
build пока блокируются старыми тегами, чьи `go.mod` ещё объявляют RHEIC module
paths. Raw logs и SHA256SUMS: `/tmp/quoiner-import-check-20261102-221527/`, hash
manifest `3e3626a3028cceab752090c82e155a254ccb2530427236bbb3e35b62886b8008`.
Legacy local Go module `rheic/` также прошёл gofmt, tidy, vet, race tests и build.
Изменения запушены 2026-11-02: API `7243434` (PR #9 CI pass), runtime `7541e07`
(PR #20 CI pass), core `177adaa`, gateway `960e2cf`, SDK `a3d573e`, daemon
`bc2772c` + P-04 response-bound `6fbe03e`, CLI `caf48cc`, guest `9e4ceb0`.
Дополнительно imports запушены в daemon/CLI P-04 PR heads (`c2f1d91`, `c60dd51`),
но их CI не разрешил новый SDK module path без нового tag: `go vet` остановился
на отсутствующем QUOINER `go.sum` entry. Эти два path-only коммита откачены
обычным revert (`127bb0b`, `4659967`) для восстановления зелёных feature PR;
повторный CI выполняется. P-04 PR heads пока сохраняют старый namespace. Новые
L14 ветки SDK/daemon/CLI несут миграцию, но downstream CI ожидает публикации
совместимых major tags. Ветка root PLAN не имеет настроенного remote.

Миграция должна продолжаться согласованными PR и tagged releases в dependency
order, не смешивая будущую работу с текущими feature PR:

1. Синхронизировать import changes с remote PR heads, затем открыть/обновить
   rename PRs для оставшихся module branches.
2. Опубликовать новые major-version tags с migration notes в dependency order.
   Старые v0.0.x tags содержат прежние `module` directives и не могут быть
   зависимостями нового import namespace.
3. Перенести namespace публикуемых образов `ghcr.io/rheic/*` и обновить agent
   registry/build workflows. До публикации новых образов сохранить проверяемую
   совместимость существующих digest-pinned sandbox images.
4. Переименовать новые пользовательские environment/path/label identifiers
   в коде только с совместимым чтением старых значений и документированной
   миграцией. Не менять без migration: `com.rheic.*` keychain records,
   `io.rheic.*` guest/runtime annotations, существующие state paths/IDs,
   published image digests и исторические RE/evidence утверждения.
5. Сохранить canonical CLI `qsbx`, репозитории `sandboxes-*` и Docker alias
   `sbx`; имя организации не меняет эти продуктовые контракты.
6. Перевести все модули на tagged dependencies по новому namespace, затем
   выполнить полный `GOWORK=off` CI-equivalent прогон и проверить registry pull,
   SBOM/license, ссылки, пакетную доступность и upgrade существующих sandbox.

Оставшиеся блокеры: синхронизировать локальные import edits с PR head branches,
выпустить major tags (требуют M7 release gates/review), обновить sums и проверить
каждый модуль с `GOWORK=off`. До появления новых tags независимый tagged-module
CI не может разрешить новые module paths через старые v0.0.x manifests.


## 19. Переименование CLI `ksbx` → `qsbx`

На 2026-11-02 canonical user-facing binary и все активные примеры/команды
переименованы в `qsbx`. Имя Go-модуля и репозитория остаётся
`github.com/quoiner/sandboxes-cli`; `sbx` по-прежнему принадлежит Docker и
не устанавливается как alias. Совместимый alias `ksbx` не добавлялся: для запуска
используется только `qsbx`. Entry point перемещён из `cmd/ksbx` в
`cmd/qsbx`; Makefile, completion, ошибки, integration fixtures и scripts
используют новое имя. Исторические RE/evidence captures оставляют прежнее
написание, если именно его содержал зафиксированный вывод. PR #35 now includes
a migration note to update scripts/package references and regenerate shell
completions; the supported install/upgrade path and carrying that note into
release materials remain open.

## 20. Release-readiness pass — 2026-11-02

**CLI rename PRs and CI:** canonical CLI rename is prepared on current `main` in
CLI PR [#35](https://github.com/quoiner/sandboxes-cli/pull/35); CI is green
(run `41503407003`, race/vet and help/completion checks also passed locally).
Daemon user-facing error guidance is in PR
[#30](https://github.com/quoiner/sandboxes-daemon/pull/30), CI green. API PR
[#9](https://github.com/quoiner/sandboxes-api/pull/9) now also carries the
`qsbx` API README reference and pinned CycloneDX artifact step; latest CI run
`41502789891` passed. Guest namespace migration plus CycloneDX CI artifact is
PR [#3](https://github.com/quoiner/sandboxes-guest/pull/3); CI run
`41503634857` passed. These PRs still have no formal GitHub review.

**SBOM/NOTICE coverage:** all eight modules have LICENSE and NOTICE. The
pinned CycloneDX v1.12.0 artifact step now exists in the CI branch heads for
all eight: API, core, gateway, SDK and guest additions are pushed; CLI, daemon
and runtime already had it. Core, gateway and SDK CI additions still need
reviewable PRs. A local Go 1.27.3 / cyclonedx-gomod v1.12.0 / go-licenses pass
produced provisional JSON SBOM and license reports for every module under
`/tmp/quoiner-release-readiness-20261102/`; manifest SHA-256 is recorded in
`SHA256SUMS` there. The local `modules/go.work` makes internal module versions
empty/`HEAD`, so these artifacts are inventory only and must not be attached to
a release. `go-licenses` marks `modernc.org/mathutil` as Unknown in daemon;
the CycloneDX evidence identifies BSD-3-Clause and daemon NOTICE contains the
upstream license text. Tagged clean-room generation and versioned license
inventory remain open.

**Release decision:** do not create tags/releases yet. M7 is still blocked on
formal reviews (including independent security review), Linux+macOS gates on
the final tagged dependency graph, signed/provenance-backed artifacts,
upgrade/rollback evidence, complete tagged `GOWORK=off` checks, and merge of the
`qsbx` rename/migration note plus a supported install/upgrade path. Existing
module PRs #20/#29/#34 also still require review. No release artifacts have been
published by this pass.

## 21. Lowercase Go namespace and TUI comparison — 2026-11-02

All eight active Go module checkouts now use `github.com/quoiner/...` in
`module` declarations, imports, dependency manifests, generated protobuf
`go_package` metadata, linter configuration and linker flags. The local legacy
`rheic/` Go module was updated too. The protobuf source fingerprint was
recomputed after changing `go_package`; `buf generate` produced no further
drift. `modules/go.work` is restored to the normal eight-module workspace.

Fresh `GOWORK=modules/go.work go test -race -count=1 ./...` passed for API,
SDK, core, runtime, gateway, daemon, guest and the TUI CLI branch: 38 package
summaries, zero cached results. `go list -m all`, `gofmt -l`, `go vet ./...`, and
`git diff --check` passed. Raw race output is
`/private/tmp/quoiner-lowercase-imports-race-fresh-20261102.log`, SHA-256
`dca4d666ed41c472ef493d3ca79fedd9324ea784b22fc1b5162e16b4f0191790`.
The primary CLI module checkout also passed a fresh race run; output
`/private/tmp/quoiner-cli-root-race-20261102.log`, SHA-256
`f4f6d9b3d65be85aced8aba2556977166f0d4c3e651ed4825c3209cdeb51a4ff`.
`GOWORK=off go mod tidy -diff` passed API, core, runtime, gateway and guest.
SDK, daemon and CLI standalone tidy remain blocked on old tagged internal
dependencies.

The latest changes were pushed. Green PR CI now covers API PR [#9](https://github.com/quoiner/sandboxes-api/pull/9), run `41512832543`; runtime PR [#20](https://github.com/quoiner/sandboxes-runtime/pull/20), run `41512831210`; guest PR [#3](https://github.com/quoiner/sandboxes-guest/pull/3), run `41512838556`; core PR [#6](https://github.com/quoiner/sandboxes-core/pull/6), run `41513098284`; and gateway PR [#11](https://github.com/quoiner/sandboxes-gateway/pull/11), run `41513097857`. All five current heads passed their CI job, including format, vet, race tests, strict lint, govulncheck and SBOM upload.

The SDK (`903be3d`), daemon (`a20be96`), primary CLI (`c602435`) and TUI (`ccc700c`) commits are pushed to their feature branches. Their PR CI is held until API and internal dependencies have reviewed lowercase-path tags; current tagged `GOWORK=off` builds cannot resolve those modules. API and the other green PRs still require review; no merge or tag was made.

The TUI brand implementation uses the brandboard's QUOINER wordmark and a
terminal-rendered logo mark with the approved purple/lavender/orange palette.
An interactive PTY smoke test rendered it, displayed the daemon-unavailable
state and exited without mutating sandbox state. The Docker `sbx` binary is
v0.50.1; its TUI opened the create-sandbox landing screen and exited without
creating a sandbox. This confirms a product-flow difference: the current
`qsbx tui` lists and inspects local sandboxes, while Docker's TUI starts at a
create flow. The local qsbx daemon socket was absent, so live list/detail
parity against existing sandboxes remains unverified. No sandbox or VM was
created during this comparison. A 2026-11-06 recheck of `sbx v0.50.1` could
not reach the dashboard because the host was signed out and `sbx tui` entered
device-login; the probe was stopped before authentication, and its temporary
log containing a one-time device code was deleted. This does not supersede the
earlier authenticated dashboard comparison. The local Docker daemon process predated this probe (started 2026-10-29) and was left untouched.

Standalone dependency validation is still blocked: for example,
`GOWORK=off go mod tidy -diff` in SDK resolves the old published API `v0.0.10`,
whose `go.mod` declares `github.com/quoiner/sandboxes-api`. The new lowercase
module path must be reviewed and released in dependency order before tagged
downstream CI can pass. Remaining: review and merge the API migration, publish
compatible lowercase-path tags in dependency order with migration notes, update
SDK/daemon/CLI dependency versions and open their PRs, run clean-room
`GOWORK=off` checks, and repeat the TUI comparison with an isolated running
qsbx daemon and owned uniquely named sandbox. No tag or merge was made here.

## 22. Release review and tag preflight — 2026-11-03

The lowercase namespace changes are mechanical across Go imports and module
metadata; the namespace commit makes no wire-level API changes. The separate
additive L14 RPCs remain in API PR #9. Protobuf `go_package` metadata changed
as intended, and generation plus source-hash tests pass. A
full local CLI CI set (`make test check lint vuln`) passed on the TUI branch
after review found and fixed a shutdown leak in its event-forwarding goroutine.
The event pump now exits on dashboard cancellation or tcell screen shutdown;
the new regression test covers both. Fix commit `74f52f9` is pushed to the TUI
branch. Raw `make test check lint vuln` output:
`/private/tmp/quoiner-tui-shutdown-review-20261103.log`, SHA-256
`6147d8e57bbe6b38bbce01797b097178f721b873dee79fdec98a88a3e430f01d`.
Govulncheck found no reachable findings and reported two dependency advisories
without a detected call path.

Current PR CI is green for API #9, core #6, gateway #11, runtime #20 and guest
#3. Their PR authors are the same GitHub account and `reviewDecision` is empty;
formal independent approvals are still absent. SDK, daemon, CLI and TUI feature
heads are pushed, but no PR CI is available for them until lowercase-path
dependencies are released and their `go.mod` versions are updated.

Do not tag yet. `AGENTS.md` requires tags from `main` after M7 gates; the
handoff still lists independent security review, Linux KVM/Windows WHP gates,
signed/provenance-backed artifacts, platform signing/notarization,
clean-room rebuild and upgrade/rollback validation as open. The API PR also
needs a formal review and merge before downstream modules can consume a
lowercase API tag. Module repositories do not yet have release-specific
CHANGELOG sections; follow the major-tag version plan in §18 when preparing
release notes. Cross-build review passed Linux/amd64 and macOS/arm64 across the
eight-module workspace. Windows/amd64 compilation failed in gateway and daemon:
gateway uses Unix-only `Setsid`, `O_NOFOLLOW` and `Stat_t`; daemon and its proxy
helper use Unix-only `Flock`, `O_NOFOLLOW`, `SYS_CONNECT`, `Poll` and `Mknod`.
Raw output is `/private/tmp/quoiner-m7-cross-build-20261103.log`, SHA-256
`6d996ce60f45418fea55c95c0d31a986b2cdddf17c76f828f35be38e1c458591`. This
compile failure confirms Windows support is not ready; no stubs or build-tag
workarounds were added. No tag, merge, release or review bypass was performed.

**Windows M7 blocker recheck — 2026-11-03.** Re-ran actual cross-compilation
with the repository workspace (`GOOS=windows GOARCH=amd64 go build ./...`) for
gateway and daemon. Both still fail: gateway requires a Windows process
lifecycle, secure no-follow/private-file checks and Windows-compatible gateway
transports; daemon requires a Windows state-directory lock and local IPC; its
`rheic-proxy-helper` is specifically a Linux guest binary (AF_VSOCK, Linux
syscalls, poll and device-node creation). Evidence:
`/private/tmp/quoiner-windows-blocker-recheck-20261103.log`, SHA-256
`8453b44589a705546fd2677f4843f2ec5d92063ec9da3b6cd3d5b60046bc3ecd`.
This is not only a compile cleanup: the runtime module currently has no WHP
backend, and gateway's configured gvproxy protocol is Unix socket based. Do
not mark Windows supported or satisfy M7 by excluding packages, adding stubs,
or substituting weaker file/IPC semantics. Closure requires an implemented
WHP backend, authenticated Windows IPC/locking/file operations with negative
controls, a Windows runner exercising those contracts, and end-to-end owned
VM evidence. Windows support remains an explicit release blocker.

**Execution environment decision.** Implement and cross-compile Windows code
from the current macOS ARM64 development host. Add native Windows compile,
unit and security-contract jobs to each affected module's GitHub Actions CI
using a Windows runner. Treat that as compile/contract evidence only: GitHub
hosted runners are virtual machines and nested virtualization availability is
not established for this project. WHP lifecycle/network acceptance must run on
an owned Windows machine or a specifically provisioned self-hosted runner
whose WHP capability is checked at job start; absent that runner, mark runtime
acceptance `blocked` and keep M7 open. The Windows host path should use WHP
through a maintained VMM (QEMU WHPX is a candidate to evaluate), plus a
Windows-native, access-controlled local IPC and gateway transport. Do not
reuse Unix socket assumptions or claim that a successful cross-build proves
the VM isolation boundary. References: [Microsoft WHP API](https://learn.microsoft.com/en-us/virtualization/api/hypervisor-platform/hypervisor-platform),
[Microsoft nested virtualization requirements](https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/nested-virtualization),
[gvisor-tap-vsock Windows gvproxy transports](https://github.com/containers/gvisor-tap-vsock#run-with-vsock).

First implementation slice: daemon's `cmd/rheic-proxy-helper` is now explicitly
Linux-targeted because it is a guest-side AF_VSOCK executable, not a Windows
host program. Linux amd64 and arm64 builds pass; Windows `go build ./...` no
longer reports helper syscall errors and now reaches the remaining daemon and
gateway host-platform errors. Raw output:
`/private/tmp/quoiner-proxy-helper-platform-20261103.log`, SHA-256
`a66adc0ae7eb9df8ee340f674fea7e73ffe11974a1fa92ec8cc2921cf80b6e90`.
Source change is on daemon branch `feature/M7-windows-host-support` and remains
uncommitted; this narrows a guest/host target mix-up but does not close any WHP
or Windows host-support gate.

The Windows host-support slice also crosses the SDK/CLI boundary: the SDK
currently constructs a `unix:` gRPC target, and CLI help/default paths call
the endpoint a Unix socket. The Windows transport contract must therefore be
introduced in the SDK and consumed by CLI, daemon and gateway together; do not
ship a Windows daemon that local clients cannot reach or silently fall back
to loopback TCP.

**Windows implementation follow-up — 2026-11-03.** SDK, daemon and gateway
now cross-build with `GOOS=windows GOARCH=amd64` in the local eight-module
workspace, and Windows test binaries compile. The SDK uses a per-user named
pipe endpoint derived from the logical socket address; daemon listens on that
pipe with a current-user/SYSTEM-only DACL. The daemon Windows state path creates
owner-only directories, rejects reparse-point path components, validates the
lock file owner/DACL/link count and uses nonblocking `LockFileEx`. Linux daemon
race suite passed after splitting Unix and Windows implementations. The
Windows daemon tests cover named-pipe gRPC, exclusive lock/release, ACL
controls and a junction traversal negative control, but have not run on a
Windows host yet.

Gateway now uses platform-specific process/file helpers, validates private
Windows files using the open handle, and rejects hard links/reparse points.
Until the WHP/vsock transport and lease/reload paths exist, `Manager.Start`
returns a typed error before creating resources. A Windows CI job and native
security-contract tests are in gateway PR [#12](https://github.com/quoiner/sandboxes-gateway/pull/12),
stacked on namespace PR #11; Linux and Windows CI run `41524246878` are green.
Windows CI executed the ACL, hard-link, junction and fail-closed tests. SDK,
daemon and CLI changes
remain uncommitted on their `feature/M7-windows-host-support` branches; their
standalone CI cannot yet resolve the reviewed lowercase namespace tags. Raw
gateway evidence:
`/private/tmp/quoiner-m7-gateway-local-gates-20261103.log`, SHA-256
`da9a733158548d6e02fc4c5dd92a6f430ef127e610323aa8c8a099520a60c044`.

The local Windows 11 ARM VMware VM is present but stopped and encrypted;
`vmrun start` returned “A password is required for this operation.” No password
was read or requested in chat. Native daemon Windows tests therefore remain
unrun until the owner unlocks the VM and provides a safe connection path. The
host is macOS/arm64 under VMware Fusion; Broadcom documents nested
virtualization as unsupported on Apple silicon, so this VM may validate Windows
IPC and file contracts but cannot be presumed to provide WHP runtime evidence.

The gateway's native Windows security tests now pass on GitHub Actions, but the
daemon Windows tests have only cross-compiled. They still need execution on the
user's Windows VM or a suitable runner. The WHP backend, actual guest
networking, Windows service-secret transport, and end-to-end owned-VM
acceptance remain open. M7 remains blocked; no Windows support or release
parity is claimed.

**M7 Windows and namespace follow-up — 2026-11-03.** Fresh local checks on the
current daemon, Go SDK and CLI worktrees completed successfully:
`make test check lint vuln` passed for all three modules. The race suites,
formatting, vet and strict lint passed; vulncheck reported no reachable
vulnerabilities and two module-only advisories in SDK/CLI (daemon had the same
module-only advisory count). Fresh `GOOS=windows GOARCH=amd64 go build ./...`
passed for daemon, SDK, gateway and CLI; Windows test binaries compiled for
daemon, SDK and gateway. This is compile evidence only: the daemon's Windows
tests have not executed on a Windows host. The local VMware VM is currently not
running (`vmrun list`: zero running VMs).

Standalone dependency validation is still blocked. With `GOWORK=off`,
`go mod tidy -diff` for daemon and SDK resolves published API/core/runtime/
gateway tags whose `go.mod` still declares `github.com/RHEIC/...`, while the
current source requires `github.com/quoiner/...`. The relevant namespace PRs
are still open: API #9, core #6 and gateway #11. Do not add `replace` or use
`modules/go.work` in CI to hide this incompatibility. Merge and publish the
lowercase module-path releases in dependency order, then refresh sums and run
each module's standalone gates before stacking daemon/SDK Windows CI changes.
A source scan of the current workspace found no remaining `github.com/RHEIC`
imports outside historical plan/research text; the old paths survive in the
currently tagged dependency manifests, so the organization rename is not yet
complete at the reproducible-build boundary.

Windows remains a hard M7 blocker: native daemon contract tests, a Windows
runtime/WHP backend, gateway Windows transport/lease/reload integration, guest
networking and owned-VM lifecycle acceptance are still open. No Windows
support or release readiness is claimed.

**Owner clarification — Windows validation scope, 2026-11-03.** For this
implementation stage, validate Windows IPC and security contracts on GitHub's
hosted Windows CI and keep local macOS checks as the development gate; an
unlocked Windows VM is not required for this stage. Gateway PR #12's Windows
job passed in run `41524246878` (ACL, hard-link, junction and fail-closed
contracts). Add equivalent native Windows test jobs for daemon and SDK once the
lowercase dependency tags are available and their focused PRs can run
standalone. This CI evidence covers IPC/file contracts only; it does not close
the WHP runtime, guest networking, or owned-VM lifecycle gate.

**Windows cross-platform lint follow-up — 2026-11-03.** Running strict lint
with `GOOS=windows GOARCH=amd64` exposed issues hidden by macOS-only lint:
deprecated current-process token calls in gateway/daemon/SDK, ACL helper
complexity above the configured limit, two unused daemon ACL parameters, one
unsafe ACE SID conversion without an audit rationale, and a goimports ordering
issue in CLI. Replaced deprecated token calls with the x/sys pseudo-token API,
extracted ACE parsing helpers with an explicit Win32 layout justification,
removed unused parameters, and formatted the CLI file. Windows cross-lint now
passes with zero issues in gateway, daemon, SDK and CLI.

Gateway fix is commit `029df66` in PR [#12](https://github.com/quoiner/sandboxes-gateway/pull/12).
Latest Linux+Windows CI run [41527098248](https://github.com/quoiner/sandboxes-gateway/actions/runs/41527098248)
passed both jobs; the Windows job ran the native ACL, hard-link, junction and
fail-closed tests. Local macOS gateway `make test check lint vuln` passed;
Windows build, vet, test-binary compile and strict cross-lint passed. Evidence:
`/private/tmp/quoiner-m7-gateway-gates-20261103.log` SHA-256
`8d7da864e24b54ef93b2474264aaf269c8697cdfd403071d86e6c8012a95b608`;
`/private/tmp/quoiner-m7-gateway-windows-gates-20261103.log` SHA-256
`da04a3394568de428049e43c32251a2aeb3c3b533d4fdba63b9c3dd9fa10baa8`;
Windows test binary SHA-256
`8c13a883a06cba126872cb86ee5d9db711727fdfffc30867f9cd679e20d36a5e`.

Daemon commit `13cb68b`, SDK commit `f426b90`, and CLI commit `0c873cf` now
preserve the focused Windows endpoint changes on their local
`feature/M7-windows-host-support` branches. Fresh Windows amd64 build/vet,
strict cross-lint and test-binary compilation (daemon/SDK) pass. Fresh local
macOS `make test check lint vuln` passed for daemon, SDK and CLI. Raw local logs:
daemon `/private/tmp/quoiner-m7-daemon-gates-20261103.log` SHA-256
`a629b2d6956cd05821fd92d5b4ce6e8dad2e72130df33571a36f6023710d5de8`;
SDK `/private/tmp/quoiner-m7-sdk-gates-20261103.log` SHA-256
`82f54c919e425b9c63886567eb04c5e8d908d1b9ea7ec0ad91b9ad37cee4c85a`;
CLI `/private/tmp/quoiner-m7-cli-gates-20261103.log` SHA-256
`fd0330aa6f946fa5883b6aae59a1417e50dfb29fba5a123ee7d64c3588e11fd7`.
Windows logs: daemon `/private/tmp/quoiner-m7-daemon-windows-gates-20261103.log`
SHA-256 `bf1330636b7e19b052aa4d603179650cb44d6b4a5c6bda381f50811321b07624`;
SDK `/private/tmp/quoiner-m7-sdk-windows-gates-20261103.log` SHA-256
`f86025095136656f05341870009450a8c1a0f2acf16743b5cc174147d7b6110b`;
CLI `/private/tmp/quoiner-m7-cli-windows-gates-20261103.log` SHA-256
`3e8c134ea9423a47fd1827822f5f405a2ab5e7a6bc169e86ddcdd206e5d1f8ac`.

Daemon/SDK/CLI Windows changes are not yet published as PRs: their current
source branches consume lowercase internal module paths that cannot pass
standalone CI until the reviewed namespace module tags are available. Keep the
local commits; after dependency PRs/tags land, add native Windows jobs and run
them in GitHub CI. The gateway PR is the current hosted-Windows contract
evidence; this does not close WHP or full Windows runtime acceptance.

**Windows CI and dependency-security follow-up — 2026-11-03.** Strict
Windows-targeted lint found and fixed platform-only issues. Gateway PR #12 head
`029df66` passes Linux+Windows CI run [41527098248](https://github.com/quoiner/sandboxes-gateway/actions/runs/41527098248).
API PR #9 now includes `golang.org/x/net v0.62.0` (commit `4007d9c`); CI run
[41528086589](https://github.com/quoiner/sandboxes-api/actions/runs/41528086589)
passed contract drift, race, vet, lint, vulncheck and SBOM generation. Runtime
PR #20 includes the same security update (commit `1affd8a`); CI run
[41528091653](https://github.com/quoiner/sandboxes-runtime/actions/runs/41528091653)
passed format, vet, tests, fuzz smoke, lint, vulncheck and SBOM generation.
Both PRs still await formal review.

`govulncheck -show verbose` had identified GO-2026-6860 and GO-2026-6866 in
`golang.org/x/net` v0.61.0, both fixed in v0.62.0. The exact version is now
selected across API/core/runtime/SDK/daemon/CLI. All six modules passed fresh
macOS `make test check lint vuln`; Windows-targeted govulncheck reports no
vulnerabilities for those six. SDK/daemon/CLI local commits pin the security
update (`142da31`, `e79e1ac`, `0eb1c30`); tagged standalone tidy remains blocked
by the lowercase internal module dependencies described above.

The daemon and SDK now pin tagged `github.com/Microsoft/go-winio v0.6.4` rather
than a pseudo-version. Its tagged source provides the required named-pipe API
and rejects remote pipe clients. The SDK has a Windows integration test that
connects via `New(Config{Address: ...})` to a protected named-pipe gRPC server;
its Windows test binary compiles. Daemon/SDK/CLI local branches add Windows
GitHub Actions jobs (`ec2d451`, `ae11a79`, `8692777`), and daemon/SDK commits pin
go-winio plus checksums (`e8440d6`, `82f888f`, `77e3349`, `c592397`). Current
Windows build/vet/cross-lint/test-compile/vulncheck pass locally. Raw evidence:
SDK macOS `/private/tmp/quoiner-m7-sandboxes-go-sdk-final-gates-20261103.log`
SHA-256 `f287ed65b8c395e2a1a04c889b440eb3142df9e7d5ebfadf01b3d9e409d44a05`;
SDK Windows `/private/tmp/quoiner-m7-sandboxes-go-sdk-final-windows-gates-20261103.log`
SHA-256 `2bb5aed9cab689a57a78917819d63ed55071d739286cca1b148c636de1b835de`;
daemon macOS `/private/tmp/quoiner-m7-sandboxes-daemon-final-gates-20261103.log`
SHA-256 `e85307b4c71dbca16307ef6f905ef19ffcd36aefe8e20cf80d0f6a3caa7e5485`;
daemon Windows `/private/tmp/quoiner-m7-sandboxes-daemon-final-windows-gates-20261103.log`
SHA-256 `2bb5aed9cab689a57a78917819d63ed55071d739286cca1b148c636de1b835de`.
Windows test-binary hashes: SDK `08ddbeb26fb9ffeb5000a82463e0d351b105b9bd3e2b1a87bbe42a59f139d9c4`,
daemon `fd407d3411154817a68308a0635e85f4328b0b9af3d4423b738fdb692534b4a9`.

The new daemon/SDK/CLI Windows CI branches remain local until the namespace
dependency releases are reviewable and standalone checks can resolve them. This
stage now has hosted Windows evidence for gateway and local cross-platform
evidence for daemon/SDK/CLI; it does not claim Windows VM runtime support.

**M7 security follow-up — 2026-11-03.** A source review of the daemon's P-04
public-address filter found that `isPublicUnicast` relies on
`net.IP.IsGlobalUnicast` plus a hand-maintained deny list. The Go API explicitly
documents that `IsGlobalUnicast` can return true for IPv6 outside the allocated
`2000::/3` range; IANA's current registry also lists `3fff::/20` as
documentation-only and `5f00::/16` as not globally reachable. Those prefixes
are not in the current deny list. A temporary test against the actual package
confirmed `isPublicUnicast` returns true for `3fff::1`, `5f00::1`, and `4000::1`
while accepting the public positive control and denying `2001:db8::1`. Raw
output: `/private/tmp/quoiner-m7-ipv6-review-repro-20261103.log`, SHA-256
`ca25221cb9c7de882d3da783182e0b22b27990b94d97c80f06b39013dd2a7b4e`. This is
an SSRF/egress-policy gap in the service-secret broker and requires a
fail-closed code fix, regression tests, and independent review before the
P-04/M7 security gate can close. Owner decision requested before changing this
security contract. References:
[Go `netip.Addr.IsGlobalUnicast`](https://pkg.go.dev/net/netip#Addr.IsGlobalUnicast),
[IANA IPv6 Special-Purpose Address Space](https://www.iana.org/assignments/iana-ipv6-special-registry),
[IANA IPv4 Special-Purpose Address Space](https://www.iana.org/assignments/iana-ipv4-special-registry).

The daemon OAuth token-error classifier fuzz target passed a fresh 30-second
run (selected targets: 1; baseline inputs: 176; executions: 36,128; new
interesting inputs: 21; failures: 0). Raw output:
`/private/tmp/quoiner-m7-oauth-fuzz-20261103.log`, SHA-256
`21564a83faa4c45afaca5d60803f9dde1215da6b09b94fd24e51d05ff14e4dc9`.

Daemon PR #29 now runs this fuzz target on every PR: commit `6c194da` added
the bounded job, and Linux CI run
[41530731583](https://github.com/quoiner/sandboxes-daemon/actions/runs/41530731583)
passed the full workflow, including race tests, fuzz smoke, strict lint,
govulncheck and SBOM generation. The exact PR-head fuzz output is
`/private/tmp/quoiner-daemon-pr-fuzz-20261103.log`, SHA-256
`59953050c9db1428bfa5d857a32c7c2f8eecec9f95b9c6978042a2e964f2dcec`.

The release reproducibility script was rerun with a private `/private/tmp`
workspace, but its required clean `GOWORK=off` build is currently blocked:
CLI cannot resolve the lowercase SDK import from the published dependency
graph (`missing go.sum entry for module providing package
github.com/quoiner/sandboxes-go-sdk`). No release digest was produced. Raw
output: `/private/tmp/quoiner-m7-repro-check-20261103.log`, SHA-256
`d13be50dfe60f471928b977fe7c64af06802b690f90ec9f8639cced0820639a8`.

A separate D6 source review found that `ensureDockerVolume` follows an existing
`<sandbox-id>.ext4` path with `os.Stat` and returns it without validating that
it is a regular, daemon-owned, single-link file with private permissions. The
returned host path is consumed as a writable VM disk. A temporary test against
the actual `ensureDockerVolume` confirmed that both a symlink and a hard link to
an unrelated synthetic host file are accepted and resolve to that same file.
Raw output: `/private/tmp/quoiner-m7-d6-volume-review-repro-20261103.log`,
SHA-256 `c6a985530ac7bea23f5d34656b09fd01c93d3278961feb6772c885deaeed46d6`.
This leaves a path substitution/symlink and hard-link validation gap against
the project's descriptor-relative file-safety requirements. A fail-closed fix
and regression tests require owner approval before changing the security
contract; this finding is not independently reviewed and keeps D6/M7 open.

**Runtime build-source integrity — 2026-11-03.** The native shim/gvproxy build
scripts previously applied patches to any supplied checkout without checking
that its commit matched `build/manifest.yaml` or that the source tree was clean.
Runtime PR #20 now adds a shared preflight that rejects non-Git trees, commit
mismatches, and tracked/untracked modifications before copying or patching the
source; a manifest regression test keeps each script's commit pin synchronized.
The synthetic Git fixture passed positive (matching clean original/copied
checkout) and negative (wrong commit, dirty/untracked checkout, non-Git
directory) controls. Both build scripts also rejected a wrong commit before
creating build output. Runtime `make test check lint vuln` passed (selected
tests: 3 packages; 0 lint issues; govulncheck clean). Raw log:
`/private/tmp/quoiner-runtime-build-pin-gates-20261103.log`, SHA-256
`d603adca54bbc8836370f3b0a93853c6c23467fe496c3839a35f1f76a8640c56`.
Commits `f9a8c07` and `f7f8f1a` are pushed to PR #20; the second commit repeats
the pin/clean-tree check on the copied checkout before patch application, to
catch source changes during copying. Latest CI run
[41533003380](https://github.com/quoiner/sandboxes-runtime/actions/runs/41533003380)
passed the complete runtime workflow including fuzz, lint, govulncheck, and
SBOM artifact upload. This closes only source-checkout validation in the
scripts; clean-room rebuilds, digest comparison, and signed artifacts remain
open.

**Tagged namespace dependency blocker recheck — 2026-11-03.** The public
lowercase API tag `v0.0.10` still declares `module github.com/RHEIC/sandboxes-api`.
As a result, the current SDK branch's required `GOWORK=off go mod tidy -diff`
fails with `module declares its path as ... RHEIC ... but was required as
... quoiner`. The current SDK/daemon/CLI Windows branches cannot run standalone
CI against the published graph until reviewed namespace module changes are
merged and compatible tags exist. A `replace` or workspace-based CI workaround
would violate AGENTS.md; creating tags before M7 conflicts with the release
gate. Raw SDK output:
`/private/tmp/quoiner-sdk-tag-namespace-tidy-20261103.log`, SHA-256
`866e7b7d13c8ebe2125ff9eb123684441d09b5cf75638ad2f9a0a6a692cef512`.
This ordering conflict needs an owner/reviewer decision; no tag was created.

**CLI migration-note follow-up — 2026-11-03.** CLI PR #35 commit `9185ea9`
adds a user-facing `ksbx` → `qsbx` migration note: update scripts/package
references and regenerate completions; socket and sandbox data stay unchanged,
and no `sbx` alias is installed. CI run
[41533147602](https://github.com/quoiner/sandboxes-cli/actions/runs/41533147602)
passed. The note is ready for review/merge; a supported installer and upgrade
path remain release blockers.

**Daemon store upgrade/rollback compatibility probe — 2026-11-03.** On an
owned temporary directory and synthetic SQLite database, daemon `v0.0.29`
created a sandbox row and setting; the current lowercase-namespace branch
opened/read them, updated the setting, created a SQLite `VACUUM INTO` backup,
and then wrote a post-backup change. The backup was restored and `v0.0.29`
reopened it, preserving the current-version value and sandbox row. All three
selected cross-version store tests passed. Raw output:
`/private/tmp/quoiner-m7-store-upgrade-rollback-20261103-retry2.log`, SHA-256
`279cd4803994fc20d9e763c83f8d39950bb6ea3e13f0224259dd7b86555ca642`.
This confirms SQLite store backup/restore compatibility for that old/current
code pair only; it does not validate installer backup, interrupted migration,
binary/service rollback, OS crash recovery, or the complete release graph.
Those M7 gates remain open.

**Native runtime artifact rebuild — 2026-11-03.** The initial duplicate
gvproxy builds from the same clean pinned source had equal sizes but different
digests, exposing path/build metadata in the current build recipe. Runtime PR
#20 now builds both native Go artifacts with `-trimpath -buildvcs=false
-ldflags=-buildid=` and tests that the flags remain present. Using the official
scripts against two independently fetched clean copies of each pinned source,
the two gvproxy outputs were byte-identical at SHA-256
`6033d6615634d4423b4980f49208c9751285af8db2d44a30ac45882597a21bfe`; the two
locally ad-hoc-signed shim outputs were byte-identical at SHA-256
`11e2471f0202786bf6f8c25a45cc197f7f4a21aaada4e5b6e6a4a36572fd87f7`.
Build logs: `/private/tmp/quoiner-m7-native-rebuild-normalized-20261103/`
(`script-gv-a.log` SHA-256 `953f354f8396f511bdc2b22aba0806f94d7662403763c3a2bc4d0f9d77240659`,
`script-gv-b.log` `b2fd59b0bae7365948d8d472ae61a0ec3dbbd21fc34863f7aafc6f21b1c4556a`,
`script-shim-a.log` `a21bb059b10c538b17daf01be45d1138db039778ac876122e4c2981806f80857`,
`script-shim-b.log` `6c0df607c9a47787ca6bce22ec18e642ad01622f9df47a9fcffa23375419707d`).
This is same-host duplicate-build evidence only: it does not establish
cross-host/clean-room reproducibility, signed release identity, notarization,
provenance, or final kernel/rootfs reproducibility. Runtime PR #20 remains
subject to review. Local runtime `make test check lint vuln` with the absolute
workspace path passed: 3 package test summaries, gofmt/vet clean, strict lint 0
issues, govulncheck clean. Raw output
`/private/tmp/quoiner-runtime-reproducible-native-build-gates-20261103.log`, SHA-256
`0342b55815564dd72bd1231b510ccb1016013b37ba69ed1effabd97879a0e472`. Runtime
PR #20 commit `700a68d` passed GitHub Actions run
[41534320464](https://github.com/quoiner/sandboxes-runtime/actions/runs/41534320464)
including format, vet, race tests, fuzz smoke, lint, govulncheck and SBOM.
Formal review and all release-signing/clean-room gates remain open.

**QUOINER container namespace migration — 2026-11-03.** CLI PR #35 now points
the pinned Kimi, Codex, and DSH images and their publication workflows at
`ghcr.io/quoiner`, with the matching new Codex digest and corrected DSH preview
package path. Registry inspection confirmed current public tags/digests:
Kimi `0.43.0` at `b81684d2216bfa6b5a99872ee3917cf6e25e039bf5a61d47171ebcaaf0a46203`,
Codex `0.1` at `9e691b40406f264fd63f9e0d48c50fcaa0dff34acdc51dceeaaa63929ea8d652`,
and DSH preview `0.2.1-rc.5` at
`f37c7065aca89c14b0b45418c68cda74b451047688a34df6364694381d97d772`. The
former pinned Codex path under `ghcr.io/rheic` returns `not found`. Raw registry
inspection: `/private/tmp/quoiner-cli-image-namespace-registry-20261103.log`,
SHA-256 `01ce27dc7fdd151039dfc76adb58764d34fc8ccbeb4552b2d1f8c15458cd35be`;
local CLI `GOWORK=off go test -race -count=1 ./...` passed, raw output
`/private/tmp/quoiner-cli-image-namespace-tests-20261103.log`, SHA-256
`af1035d9d8baed56d11e535358ba7d12c677190908d4207d369f6dd2689bc8d8`. Commit
Commits `0f7bd55`, `30b8c1a` and `4de5f56` are pushed to PR #35. A regression
test now requires all GHCR agent images to use `ghcr.io/quoiner` and valid
immutable SHA-256 references. The same PR pins the Docker Codex source index
used by its publishing workflow to
`sha256:982f4518e7e5544e92a23e7fb7eaca9cd5ce9c7178782155a628c92ed723d9de`,
observed through Docker manifest inspection (raw log
`/private/tmp/quoiner-codex-source-image-pin-20261103.log`, SHA-256
`4ecbe5a4772253dae50c09eef16a2d76d77c076a0aa456944af87b3b110d1ea1`). Follow-up
commit `30b8c1a` passed CLI CI run
[41535105808](https://github.com/quoiner/sandboxes-cli/actions/runs/41535105808)
(format, vet, race tests, lint and govulncheck). Registry presence and digest
inspection do not prove image contents match the prior namespace artifact.
The main parity ledger was corrected to label the prior Kimi/DSH CLI E2E as
historical: direct inspection also confirms their old `ghcr.io/rheic` digests
now return `not found`, while the new QUOINER paths resolve. Raw old-path
checks: `/private/tmp/quoiner-cli-old-namespace-check-20261103.log`, SHA-256
`a95415cc1f7140e0216659c928255c893ad091838bc0baaf2251315f63594216`.
The current CLI PR head passed CI run
[41535668510](https://github.com/quoiner/sandboxes-cli/actions/runs/41535668510)
after the registry invariant test was added.

The three currently published QUOINER agent image digests have no GitHub SLSA
provenance attestations (verification returned HTTP 404 for each). CLI PR #35
adds attest generation to Kimi/Codex/DSH publication workflows with narrowly
scoped OIDC/attestation/package permissions and full-SHA-pinned Actions; it
also computes Codex's pushed manifest digest from the raw registry manifest.
The three workflow files pass `actionlint v1.7.12` (no diagnostics; captured
output `/private/tmp/quoiner-cli-image-workflow-actionlint-20261103.log`, SHA-256
`e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`). Raw
attestation verification output:
`/private/tmp/quoiner-cli-current-image-attestation-check-20261103.log`, SHA-256
`01ae36425fb827d02a92276805a873f6227951ecd5bc7ec5cec5ed802abf0acf`. These
workflow changes only attest future publications; current package tags remain
unattested until explicitly rebuilt and republished. The attestation action's
documented permissions and image-digest inputs are described in the [official
`actions/attest` documentation](https://github.com/actions/attest) and [GitHub
artifact provenance guidance](https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/establish-provenance-and-integrity/upload-linked-artifacts).
Commit `c071d4b` is pushed to PR #35; CI run
[41536188279](https://github.com/quoiner/sandboxes-cli/actions/runs/41536188279)
passed.

CLI PR #35 follow-up commit `6655bd1` adds a verification step after each
image attestation. It checks both the signed artifact and the expected
`quoiner/sandboxes-cli` signer workflow before the publication workflow can
finish successfully. The local invocation against an existing unattested image
rejected it as expected; actionlint still passes. This gives future workflow
runs both generation and verification, but does not retrofit current packages.

Daemon PR #29 commit `b16f3e2` also adds a protected-main-only attestation job
for the static Linux ARM64 guest proxy helper and its CycloneDX SBOM. The job
downloads assets from the successful build, uses a full-SHA-pinned attestation
action, and scopes `id-token`/`attestations` permissions to that job; it does
not run for pull requests. `actionlint v1.7.12` passed (same empty-log SHA-256
`e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`). PR CI run
[41536421243](https://github.com/quoiner/sandboxes-daemon/actions/runs/41536421243)
passed (format, vet, race tests, fuzz smoke, lint, govulncheck and SBOM); the
`attest` job was skipped on this pull request by design. Neither this nor CLI PR #35 attests existing artifacts; their
workflow changes must merge, and the publication jobs must be run, before
those artifacts have usable provenance. Go CLI/daemon release binaries and
runtime native artifacts still lack release build-and-attest workflows.

**M7 stop/go snapshot — 2026-11-03.** Runtime PR #20 (`d15d3b3`) and CLI PR #35
(`6655bd1`) both have green current-head CI and local targeted suites pass.
Runtime CI run [41537389116](https://github.com/quoiner/sandboxes-runtime/actions/runs/41537389116)
passed format, vet, race tests, fuzz smoke, lint, govulncheck and SBOM. The release-critical
PRs API #9, core #6, gateway #11/#12, runtime
#20, daemon #29 and CLI #35 all remain open, with no formal review recorded.
The Windows gateway implementation has hosted Windows CI, but daemon/SDK/CLI
Windows branches still cannot be validated against the published tagged graph
while its module-path mismatch remains; no WHP VM acceptance evidence is
recorded. The namespace/tag sequencing decision remains unresolved.

Do not merge or create release tags yet. P-04 IPv6 special-range filtering and
D6 Docker-volume link validation have confirmed reproducers; their owner
decisions are still pending, so neither security contract was changed. The
independent security review is outstanding. Signed release artifacts and
provenance, macOS notarization/Windows signing, clean-room kernel/rootfs
rebuilds, and installer-level upgrade/interrupted-migration/binary-rollback
evidence are also outstanding. The new duplicate native builds close only
same-host byte reproducibility for the patched gvproxy and ad-hoc-signed shim;
the store probe closes only one old/current SQLite backup/restore pair. Keep
M7 blocked until the corresponding gates and formal reviews are completed.
The verification step is in commit `6655bd1`; current CLI PR-head CI run
[41536679581](https://github.com/quoiner/sandboxes-cli/actions/runs/41536679581)
passed format, vet, race tests, strict lint and govulncheck.

**Pinned runtime source ignored-file bypass — 2026-11-03.** A new synthetic
Git test demonstrated that the previous source preflight accepted an ignored
`generated.go`, although Go could include that file in the build. Runtime PR
#20 commit `a6be783` now asks Git to report ignored files as well as tracked
changes and untracked files, and rejects any such source-tree content. The
functional regression test passed after first failing against the old checker;
all four independently fetched clean pinned upstream trees pass the stricter
check. Full local `make test check lint vuln` passed (race tests, vet, strict
lint 0 issues, no govulncheck findings), raw output
`/private/tmp/quoiner-runtime-pinned-source-ignored-file-gate-20261103.log`,
SHA-256 `4b138577a6f5a567f4c4e7ced3dccb70b2fbfbe575e68c1a627ff3d2ad472ece`.
GitHub CI runs [41537155960](https://github.com/quoiner/sandboxes-runtime/actions/runs/41537155960)
and [41537389116](https://github.com/quoiner/sandboxes-runtime/actions/runs/41537389116)
passed all gates. Follow-up `d15d3b3` skips the POSIX script test on Windows
test hosts.
A separate end-to-end fixture proved an ignored Go file changes executable
behavior despite clean ordinary Git status, while the strict preflight rejects
that tree. Raw output `/private/tmp/quoiner-runtime-ignored-go-build-repro-20261103.log`,
SHA-256 `c983d3b24067703b9c8299c380574b6d345085ab7e12fe2b39512bad0f0c8858`.

**Windows branch refresh — 2026-11-03.** The latest local Windows support
heads were rechecked against the development workspace: SDK `c592397`, daemon
`82f888f`, and CLI `8692777`. On macOS, each passed Windows/amd64 `go build
./...`, `go vet ./...`, and test-binary compilation (`go test -run=^$
-exec=true ./...`). The daemon and CLI test packages compiled successfully;
these commands do not execute Windows binaries. Raw output:
`/private/tmp/quoiner-m7-windows-branch-refresh-20261103.log`, SHA-256
`92a98b619f4aecd29b06ab18c69174b4c63e0ee936a3d0f8838657c9a593385a`.
This is local cross-compilation evidence only: no hosted Windows run exists for
these exact heads, and the workspace does not replace the required standalone
tagged-module CI. Publishing these changes remains sequenced after resolving
the lowercase namespace/API tag dependency; no tag or dependency workaround
was introduced.

The same three exact heads also passed fresh macOS `go test -race -count=1
./...` runs with the local development workspace. Raw output:
`/private/tmp/quoiner-m7-cross-platform-branch-race-20261103.log`, SHA-256
`78efea50dcccc9d2ccfb3ad3431325a7c8c4272b32bc5070143486db83cfdf38`.

Windows-target `golangci-lint run ./...` and `govulncheck ./...` also passed on
all three heads (0 lint issues and no vulnerabilities reported). Raw output:
`/private/tmp/quoiner-m7-windows-branch-static-security-20261103.log`, SHA-256
`a5684fd9ae27caf18d688bed77aa1a7f7eed785da48d5f7a09312cbce464d8a5`. These
static checks and cross-compilation do not substitute for hosted Windows tests
or standalone CI against tagged dependencies.

**Pinned-source verifier bypasses closed — 2026-11-03.** Further review of
runtime PR #20 found that ordinary Git status could be redirected to another
worktree through `core.worktree` or inherited `GIT_DIR/GIT_WORK_TREE`, and could
hide changed tracked source when the index marked files `skip-worktree` or
`assume-unchanged`. The verifier now sanitizes inherited Git configuration,
binds Git operations to the physical directory being copied, rejects local
filters, and rejects those index flags. Regression tests include clean positive
control and each bypass; a before/after synthetic replay showed the old verifier
accepted all four cases and the new verifier rejects them. Raw replay:
`/private/tmp/quoiner-runtime-source-preflight-bypass-repro-20261103.log`,
SHA-256 `4d212dd9790ec5164a5a7e499c1c39a9adbf521b49adb5c7e69998af034bd182`.
Pinned upstream gvproxy and nerdbox source checkouts also pass the hardened
preflight: `/private/tmp/quoiner-runtime-source-preflight-pinned-upstream-20261103.log`,
SHA-256 `f3b0df05826f711e01d20feba8bd4a1f9fa4684a69207a7a5dac02d386b46f05`.
Full runtime `make test check lint vuln` passed (3 test packages, strict lint
0 issues, govulncheck clean), raw log
`/private/tmp/quoiner-runtime-source-preflight-hardening-20261103.log`, SHA-256
`217bcdf19b7573466bbabb7c4727b72b2b45f3226082fb291a01526c9a8f136`.
Commits `aaa3117` and `b7e2c7c` are pushed to runtime PR #20; latest head
`b7e2c7c` passed GitHub Actions run
[41539377723](https://github.com/quoiner/sandboxes-runtime/actions/runs/41539377723)
(format, vet, race tests, fuzz smoke, strict lint, govulncheck and SBOM).
Formal review and merge remain outstanding.

**Pinned-source submodule bypass follow-up — 2026-11-03.** A synthetic source
with a Git submodule marked `ignore=all` also passed the previous verifier while
containing additional buildable Go source. The verifier now rejects Gitlink
entries because the pinned runtime components do not declare submodules. The
before/after replay now covers five bypasses; old verifier accepted each and
the hardened verifier rejected each:
`/private/tmp/quoiner-runtime-source-preflight-final-repro-20261103.log`,
SHA-256 `644de4bd61835dafb4dcbe9d2655281025a7a06da28f8cf03c177e1bedda0ad1`.
The final local runtime `make test check lint vuln` passed after this change;
raw output `/private/tmp/quoiner-runtime-source-preflight-final-gates-20261103.log`,
SHA-256 `edf8c73bf2a30daf692dd2bbbd63844301d44fba1640dd72a544df10722e0c4b`.
Both exact manifest-pinned upstream trees still pass the final verifier:
`/private/tmp/quoiner-runtime-final-upstream-source-verification-20261103.log`,
SHA-256 `d61f6a993282ad343c0554bb21d020b96f477f16b437017bdcf18cd1943b1e05`.

**Windows-branch dependency audit — 2026-11-03.** On SDK `c592397`, daemon
`82f888f`, and CLI `8692777`, workspace `go list -m all`, CycloneDX generation,
and `go-licenses report ./...` completed. These are local workspace snapshots,
not standalone/release SBOMs; the generated CycloneDX files include the
workspace graph and report module versions as `HEAD`. Daemon license output
still reports `modernc.org/mathutil` as Unknown, already covered by the BSD-3-Clause
text in daemon NOTICE. Raw logs and CycloneDX hashes are under
`/private/tmp/quoiner-m7-windows-branch-audit-20261103/`; CLI log SHA-256
`8a2aa522f0d012c3dce7556272aa57c58958fea88268673438edcb3eef051c93`, daemon
`053b15c2e58ec4b95400b61d2d2220c679d238cc26090ebee77c7eeb18e2c6e0`, SDK
`c1d7cc68ed17046439bfd467d9633ccfe798f77f478548f2e431a53a823350b1`.
CycloneDX SHA-256 values: CLI
`6295dd181aad69e21b0e7d3997cd83b29d37bb3a5a9f8daf8aa4e04bac04f960`, daemon
`2f1f908bd986f84ab7ef09b01d65cfec9991071188d7fbf1f076eb900369e67c`, SDK
`0adcfdf924677095e2e36d8700d67b407ab2588886cd64780ab8d8cf278b56dc`.
`go mod tidy -diff` remains blocked for all three because the published API/SDK
tags declare the old uppercase `RHEIC` module paths; raw failure logs are
`sandboxes-go-sdk.log` SHA-256
`866e7b7d13c8ebe2125ff9eb123684441d09b5cf75638ad2f9a0a6a692cef512`, daemon
`2f037c5cc02319c3449828abf99e3478823605bd5ed558a2fffec9855b117643`, and CLI
`fb0fbbef2cad36711b4a7ec9281ebf42aaf33050d98a2819b59c9aec01c26f50`.

**M7 IPv6 and Docker-volume security follow-up — 2026-11-03.** Daemon PR #32
(`fix/M7-ipv6-special-ranges`, head `0ddda97`) restricts IPv6 proxy destinations
to global unicast and adds positive/negative controls for the newly identified
special ranges. Its GitHub Linux and Windows jobs passed (run `41582688622`).
Daemon PR #33 (`fix/D6-volume-link-validation`, head `b720146`) anchors volume
operations to `os.Root`, rejects symlink/hard-link and unsafe-mode entries, and
formats the already validated inode through an inherited descriptor. GitHub
Linux and Windows jobs passed (run `41584299810`). Local macOS evidence for
PR #33: full `make test check lint vuln`, `go mod tidy -diff`, Windows/amd64
test-binary compilation, Linux/arm64 test-binary compilation, and the
`FuzzClassifyTokenError` 30-second smoke all passed. Raw logs:
`/tmp/quoiner-m7-daemon-d6-final-20261103.log` SHA-256
`9f69bebcc378644062f800f728fac21843369335a196d3cea40c2e3faafdda43`,
`/tmp/quoiner-m7-daemon-d6-windows-compile-20261103.log` SHA-256
`b573a76ec918d2cfca6fe63aaa5c1231594b045a5639177aa943a1e5fe9bca3a`,
`/tmp/quoiner-m7-daemon-d6-linux-arm64-compile-20261103.log` SHA-256
`3f4f5c3bbe3a63d013b43ca56d2ec199ffa05fd0c560f9ae7a6bc191c60b3e3e`, and
`/tmp/quoiner-m7-daemon-fuzz-oauthsession-20261103.log` SHA-256
`72717480e791ce71cfd6dbf6f792f40617837f4e694d6ec385bc0eb569b6e96a`.
Both security PRs still lack independent review; this code/CI evidence does not
close the M7 security-review gate or authorize merge/tag.

**UTM owned-VM setup — 2026-11-03.** Created two uniquely named UTM VMs: Linux
ARM64 `C55E9724-14AE-4DB9-9013-D4E78BA1C005` and Windows ARM64
`DDA9995F-B755-4C79-9C42-B818B383FB2B`. Existing `Windows`, `Linux`, `Linux 2`,
and `macOS` VMs were not changed. Debian 13.7.0 ARM64 netinst was fetched from
the official Debian image host, verified against its published SHA256SUMS
(`6e93fa1759bd9d4b0fc11e938987de6967ee7de5297dac1be27c3a75cc17024b`), attached
to the Linux VM and first boot was requested; both new VMs are currently
stopped. Guest installation and runtime evidence are pending because the
interactive UTM display is currently inaccessible to this session. The Windows VM
is an empty test machine: CrystalFetch presented Microsoft's license terms, so
they were not accepted on the owner's behalf and no Windows guest was installed.
Neither UTM guest proves Linux KVM or Windows WHP host-runtime support; those
platform gates remain open.

**Owner decision — Windows implementation may proceed before host testing — 2026-11-03.**
Implement the Windows host/runtime path now; defer Windows runtime and WHP
acceptance tests until the owner can run them on physical Windows hardware.
Local Apple Silicon Windows VMs are not a substitute for that evidence. The
implementation must retain fail-closed IPC, filesystem, network-policy and VM
lifecycle behavior, and use the planned WHPX-capable VMM path. Do not report
Windows host support or release readiness until physical-host acceptance and
the remaining independent security/release gates are complete.

**WHPX implementation slice — 2026-11-03.** Runtime module adds Windows-only
`whpx.BuildArgs` and `whpx.Runner`. The builder fixes QEMU acceleration to
WHPX, uses explicit kernel/initrd/root-disk inputs, and restricts its QEMU
socket peer to IPv4 loopback. The runner owns QEMU processes in kill-on-close
Windows Job Objects, applies a reduced environment, and kills the process tree
when stopped. This layer is deliberately not wired into daemon composition
and does not implement `runtime.Backend`: there is still no owned image/disk
lifecycle, guest RPC/workspace transport, authenticated gateway service API
and owner lease on Windows. It is implementation scaffolding only; Windows
support, runtime acceptance and release readiness remain open. Per the owner
decision, no Windows-host checks were run in this slice. The gateway control
API follow-up below supersedes the earlier service-API/reload gap. Remaining
work includes the QEMU-secured guest control channel, guest agent, workspace
transport, disk/image lifecycle, runtime adapter, and daemon wiring.

**Windows gateway control API slice — 2026-11-03.** Gateway networking now has
an authenticated HTTP client path, a private random bearer-token file on
Windows, and a Windows process Job Object lifecycle; the runtime network
attachment carries an optional QEMU endpoint. Unix still uses its existing
supervised Unix sockets. These are transport building blocks only. The Windows
gateway entry point continues to fail closed because QEMU's socket network
backend is unauthenticated TCP, so another local process could claim or inject
the guest network stream; bearer auth protects the separate services API, not
that packet channel. Windows policy reload also lacked a Windows-native
revision-ACK protocol at the time of this note. Neither gateway nor WHPX
integration is production ready, and no validation was run for this code slice.

**Windows gateway services API follow-up — 2026-11-03.** The gvproxy patch now
applies bearer authentication to the complete services mux and adds a bounded,
strict JSON policy-reload endpoint with a revision response. Gateway reload on
Windows uses that endpoint and requires an exact revision ACK; all reload
errors cause the common manager to stop the gateway. Patch SHA-256 and runtime
manifest are kept synchronized. This closes the services-API/reload portion
only. It does not authenticate QEMU's guest packet socket, wire a Windows
runtime backend, or qualify Windows support. No build or tests were run for
this follow-up.

**Windows compatibility and guest channel slice — 2026-11-03.** Rechecked the
Windows implementation against Docker's documented Windows 11 x64 + WHP
platform and user-visible behavior. The inspected `sbx v0.50.1` is macOS-only;
its Windows `win-sshproxy` static path does not establish the guest IPC or
filesystem transport, so the QEMU WHPX/virtio-serial design is recorded as a
Rheic choice, not parity evidence (see `docs/REVERSE-ENGINEERING.md`). Runtime
now adds a random per-VM virtio-serial pipe and a host stream bridge. A pinned
QEMU 11.1.3 patch applies a protected current-user + SYSTEM DACL and rejects
remote pipe clients; host code checks the exact DACL and fails closed for
stock/unpatched QEMU. This transport is only a foundation: guest agent RPC,
workspace passthrough, network packet-channel authentication, runtime backend,
and daemon wiring remain outstanding. No build or test checks were run.

**Rheic naming, bilingual documentation, and macOS live acceptance — 2026-11-03.** Replaced the active legacy brand across the product modules, commands, module metadata, docs, labels, and runtime helper naming with Rheic/`rsbx`; preserved archived evidence paths and explicit legacy migration identifiers for compatibility. Settings read from the old config directory only when the new file is absent. Keychain reads fall back to old service identifiers without mutating the vault; a subsequent write stores the new item first and then removes the old item. Added tests for both behaviors. Added English/Russian MkDocs Material docs under `docs/site/`, with local branding and responsive styling. Strict docs build passed. The referenced Instagram reel could not be retrieved in this environment, so the design uses the local Rheic mark and editorial styling rather than claiming a direct recreation.

Final live acceptance on macOS arm64: Go 1.27.3, containerd 2.4.2; selected test count 1; `TestP04CLIServiceSecretLifecycleAgainstOwnedDaemonAndVM` passed in 23.891s against an owned local daemon and VM, synthetic service credential, and controlled local HTTP fixture. Cleanup passed. Kernel and EROFS were reused from the previously live-verified local bundle, not rebuilt in a clean room. Raw log: `/private/tmp/rheic-P04-evidence-20261103-KZIBdU/cli-live-acceptance-final.log`, SHA-256 `54f629e3fda337019fd7e8165c1b2f7725f1a9596c3b5603a1a0aed7a7c22660`; the evidence manifest records binary, source-worktree, and bundle hashes. This does not close the independent security review, Windows qualification, OAuth expiry/refresh, or release gates.

**Documentation landing page refresh — 2026-11-03.** Reworked the public English/Russian home pages into a product landing layout with a local CLI preview, platform support callout, concrete security controls, workflow steps, and quick-start CTA. The visual hierarchy takes inspiration from the referenced Docker Sandboxes product page while retaining Rheic's own visual identity and accurate early-access platform caveats. Added executable `docs/site/dev.sh`: default `serve` provisions pinned docs dependencies and starts hot reload; `check` performs a strict bilingual build in a disposable temporary directory. `./docs/site/dev.sh check` passed, then `serve` on `127.0.0.1:8179` returned both English and Russian landing pages with their expected headline. `bash -n` and `git diff --check` passed.

**Product landing visual iteration — 2026-11-03.** Rebuilt the bilingual docs homepage after browser review showed the docs theme was constraining the hero into a narrow column. The homepage now hides documentation-only sidebars/breadcrumbs, uses a broad macOS-style glass window with real `rsbx` commands, diagrams the host/microVM boundary, explains supported network/workspace/credential controls, documents local platform status and answers common setup questions. Added mobile and reduced-motion handling. Playwright review at 1440px desktop and 390px mobile returned HTTP 200 for English/Russian, found no horizontal overflow or browser errors, verified glass blur and FAQ disclosure interaction. `./docs/site/dev.sh check` builds both locales strictly. The owner's existing MkDocs preview is serving the updated site at `http://127.0.0.1:8000`; its process was left untouched. `dev.sh serve` recognizes that matching preview instead of starting a conflicting second listener.

**Standalone module/tag and repository hygiene blockers — 2026-11-03.** Removed
tracked root Mach-O `klorq-proxy-helper` from the daemon repository, added it to
`.gitignore`, and merged daemon PR #36 after all Linux/Windows CI jobs passed.
Published the Rheic module tags used by dependent modules: API `v0.0.14`, core
`v0.0.11`, gateway `v0.0.13`, runtime `v0.0.22`, Go SDK `v0.0.14`, CLI
`v0.0.34`, and daemon `v0.0.32`. Merged the daemon rename/dependency PR #35 and
CLI rename/dependency PR #39 after their required CI passed. Re-ran standalone
`GOWORK=off` `go mod tidy`, `go test -race -count=1 ./...`, `go vet ./...`,
`go list -m all`, and `git diff --check` on daemon and CLI after publishing their
tags; all passed. The SDK's standalone validation also passed against tagged API
`v0.0.14` and is recorded with its merged PR #12. Remaining work: independent
upstream review/CI for gvproxy PR #765 (`containers/gvisor-tap-vsock`), which
adds policy enforcement, services-mux bearer auth, and protected
`POST /egress-policy/reload`. Local race tests for all available gvproxy
packages, vet, and diff checks pass. QEMU/vfkit integration tests remain
unverified because the generated `../bin/gvproxy` helper and `vfkit` are absent;
`go build ./...` also hits the existing `test-qemu/qemu_cmd.go:138` undefined
`efiArgs` error in the upstream test package.

**WHPX launch contract checks — 2026-11-03.** Runtime PR #24 added Windows-only
positive/negative tests for QEMU WHPX arguments, loopback gateway addressing,
virtio-serial endpoint, root disk configuration, and invalid resource inputs.
The same PR refactored WHPX process startup and named-pipe ACL validation into
smaller helpers, preserving kill-on-close and ACL semantics, and made strict
Windows-target lint pass with zero findings. Local macOS race/vet/build/lint/
govulncheck passed; Windows amd64 build, Windows-target strict lint, and test
binary compilation passed. CI run `41679414717` including Windows Build/Test
and all required jobs passed; runtime PR #24 is merged. This remains scaffold
validation and does not implement or prove a production Windows VM backend.
PR #25 adds Windows named-pipe ACL positive/negative tests; PR #26 adds a
Windows runner test for unexpected QEMU process exit and instance cleanup.
Both passed the full required CI matrix (including Windows Test) and are merged.
Upstream gvproxy PR #765's DCO and Packit matrix pass; maintainer approval and
the final OpenScanHub result are still pending.

**Multiple service secrets per sandbox — 2026-11-04.** Runtime PR #28 adds
fixed multi-route arguments without changing the public runtime config. Daemon
PR #41 builds one host-side broker channel per sandbox with independent
provider secrets/tokens and guest loopback listeners; route selection is
host-configured, guest route metadata is overwritten, and revoked/unknown
routes fail closed. Local macOS race tests, vet, strict lint, govulncheck,
module checks, and Windows cross-compilation passed; an additional review pass
added route-scoped cancellation so revoking a secret terminates its active
requests without stopping other provider routes. Runtime and daemon CI are
green on the current heads (including Windows Build/Test). Both PRs require
review before merge. Published multi-provider support also requires the
runtime route capability to be available as a tagged dependency. This slice
does not close OAuth refresh and rotation, registry guest integration,
agents/MCP, Linux KVM, Windows WHP, or the M7 security/release gates.

**Registry pull streaming — 2026-11-04.** Daemon PR #40 replaces whole-body
buffering in the standalone authenticated pull handler with `io.CopyN`, bounded
backpressure, a configurable limit (maximum 16 GiB), and rejection of unknown
or over-limit response lengths before success headers are written. A wire-level
HTTP test proves a truncated upstream body is surfaced as `unexpected EOF`; a
synthetic response over 32 MiB confirms bounded writes. macOS full daemon race,
vet, strict lint, govulncheck, module tidy, and Linux/arm64 Docker Go 1.27.3 race
suite passed; all GitHub CI jobs including Windows Build/Test passed. Daemon
branch `feat/P-04-registry-guest-integration` now connects Docker Hub pull
requests to guest Docker through a scoped host broker and mirror. Full live
DNS/policy enforcement and private-image acceptance remain open. The pinned
gvproxy patch has DNS binding/CNAME and TLS SNI source-level tests, but deployed
binary and VM acceptance are still unknown (see RE); the broker's outbound
transports evaluate each resolved address against sandbox policy.

**Encoded manifest response handling — 2026-11-04.** A follow-up to daemon
PR #42 now explicitly requests `Accept-Encoding: identity` from the registry,
so Go's automatic gzip decompression cannot erase the upstream length used by
the bounded stream. `Content-Encoding` is forwarded and a synthetic gzip
manifest fixture verifies that encoded bytes and metadata survive the broker.
Daemon commits `7c6cbbd`, `223c569`, `c55b696`, `fa4b3b1`, `1330570` and
`6b3460e`, `fcd9af8`, `dd02ffe` and `ef4abac` preserve encoded pull response
framing, reject guest request bodies, bound admission, and return registry `404`
responses to guest Docker. Limits are four
active requests per sandbox, 16 active and 32 waiting per daemon; saturation
returns 503 with `Retry-After`, cancellation releases capacity. Synthetic tests
cover those bounds, overload response, cancellation and missing manifests. Fresh
local race, vet, strict lint, govulncheck and module tidy passed; raw output
`/tmp/rheic-registry-no-request-body-checks-20261104.log`, SHA-256
`49b8103e1eb926f5fa12b73d4b06e08cdfe8f2680c10ba7ab0c1338d915cd2bd`.
Daemon README documents the implemented scope and remaining acceptance gaps.
Final head CI run
[41844354446](https://github.com/rheic/sandboxes-daemon/actions/runs/41844354446)
passed all jobs, including Windows Build/Test. The PR remains draft pending
review and owned-VM acceptance. At that point registry push remained open: the local v0.50.1
binary's static strings show write-related code paths, but not their routing or
security behavior; the OCI upload-session protocol requires separate handling
for `POST`/`PATCH`/`PUT`, `Location`, and cross-origin authorization (details
in RE). The subsequent **Docker Hub auth-forward and registry writes** entry below
implements a synthetic-tested upload path; live VM and same-platform `sbx`
comparison remain open. A versioned `secret set --help` check describes the installed v0.50.1
registry option as pull credentials, while current Docker credentials docs say
the host proxy also supports guest image pushes. Treat that as a docs/help
version discrepancy, not proof of v0.50.1 runtime behavior. `AGENTS.md` now
requires same-platform, versioned `sbx` behavior comparison and separates docs,
source, static and runtime evidence.

**Docker Hub auth-forward and registry writes — 2026-11-04 (local validation and synthetic contract PASS; runtime comparison open).** Implemented a per-sandbox TLS forward path modeled on Docker's documented `forward` proxy: guest CONNECT is accepted only for `registry-1.docker.io`, `auth.docker.io`, and `production.cloudfront.docker.com`; the host presents a short-lived host-bound certificate under a persistent CA held in the native vault; guest helper installs only the public CA into a private combined trust bundle. CONNECT target, TLS SNI and HTTP Host must agree. Auth requests produce opaque repository/action-scoped sentinels; the host exchanges credentials for each registry operation and strips the sentinel before upstream. Docker Hub manifest PUT and OCI upload POST/PATCH/PUT are handled, upload `Location` is bound to host/repository/session/query, and DELETE is limited to a proxy-issued upload session. Artifact deletion, unknown sessions, cross-host upload locations, unknown auth hosts, and `delete` token scope fail closed. The read-only gateway `RegistryTransport` is unchanged; daemon uses a separate IP-pinned transport that permits only parsed Distribution pull/push operations. A controlled synthetic registry/auth fixture passed challenge, scoped pull, upload POST/PATCH with Location rotation, digest PUT, manifest PUT, issued-session cancellation, and negative controls for credential/sentinel leakage, wrong repository/action, artifact deletion, unknown session and foreign host/location. Root `AGENTS.md` records user's alpha authorization: legacy/API/config behavior may break before 1.0; migrations must remain explicit and must not silently lose data. On Go 1.27.3 Darwin/arm64, fresh `GOWORK=off make test check lint vuln` passed (race tests, gofmt, vet, strict lint 0 issues, govulncheck no vulnerabilities); `go mod tidy -diff`, `go list -m all`, `go build ./...`, Linux/arm64 helper cross-build and `git diff --check` passed. Raw output `/tmp/rheic-registry-auth-full-checks-20261104.log`, SHA-256 `a332559ecee90462ec4e68092101047036485ea1372ecfe4399bc95cdc897305`; module list SHA-256 `f3e050969e5faaceb3214732283224ee2a6b7319261f70e419c96ef3b3b25342`; helper SHA-256 `aa14aaca72b11ec126bbed7ea1ec337d7b8cb48d2c255efb785cd47c06cf0b3a`. No real registry endpoint or VM was used. Live VM comparison against installed `sbx v0.50.1` remains open; this is implementation and synthetic fixture evidence, not runtime parity. Docker documents its forward mode as host-side TLS termination and certificate injection; sources: https://docs.docker.com/ai/sandboxes/configuration/credentials/ and https://docs.docker.com/ai/sandboxes/troubleshooting/.

The bilingual MkDocs site check also passed after the credential and OAuth RE updates; both English and Russian pages rendered. Raw output `/tmp/rheic-docs-oauth-research-20261104.log`, SHA-256 `cad1f5eed805a67a5b6555007e1207b250f3fab88a8aca446fd30f46e7d42360`.

**Docker OAuth behavior comparison — 2026-11-04 (documentation/source evidence; no account flow run).** Current Docker local-sandbox docs describe Codex OAuth as a host-side browser flow whose tokens are stored in the OS keychain before the sandbox launches; proxy-managed OAuth replaces token responses with guest sentinels and injects the host token on requests to declared resource hosts. Kit OAuth config separately describes exact token host/path, access/refresh sentinels, credential-file structure and resource hosts. Registry login, Docker account login and agent-provider OAuth are distinct contracts. The L14-OA-02 host-side OpenAI login/storage slice and fixed `api.openai.com` bearer broker are implemented in isolated module worktrees. CLI kits support one explicit credential declaration (`openai` OAuth with resource host `api.openai.com`); `run --kit` checks credentials and initiates host login before creating/attaching the sandbox. Built-in `run codex` now follows Docker's host-first selection: explicit API configuration wins, applicable stored OpenAI API-key metadata selects the API-key proxy, otherwise the CLI checks/starts host OpenAI OAuth. Only references reach the sandbox; token values remain on the host. Merged `--env`/`--env-file` inputs are checked for key/base-URL collisions. This remains a fixed provider-specific subset, not Docker's configurable token-endpoint interception contract. Guest token-endpoint interception, Codex credential-file setup, additional resource hosts/providers, and runtime comparison remain open (L14-OA-02/06/07). No user account, browser, or keychain entry was accessed. Sources: [Docker credentials](https://docs.docker.com/ai/sandboxes/configuration/credentials/), [Docker Codex guide](https://docs.docker.com/ai/sandboxes/agents/codex/), [Docker v2 kit OAuth fields](https://docs.docker.com/ai/sandboxes/customize/kits-v2/).

**L14-OA-02 OpenAI OAuth and fixed resource broker — 2026-11-04 (host implementation/static gates PASS; runtime and configurable broker open).** Daemon worktree `modules/.worktrees/sandboxes-daemon-openai-oauth`, branch `feature/L14-OA-02-openai-oauth`, adds a fixed OpenAI Codex PKCE provider contract, loopback callback on preferred port 1455 with a fixed fallback, trusted authorization parameters, ID-token retention across refresh, and bounded no-redirect token revocation. Logout removes the local credential first and then attempts provider revocation; a revocation failure is reported without restoring locally held credentials. CLI worktree `modules/.worktrees/sandboxes-cli-openai-oauth` adds `secret set openai --oauth` and `secret rm openai --oauth` through the SDK account service, rejects unsupported providers/scopes before connecting, and exposes `--oauth` in shell completion. The daemon additionally supports explicit `OPENAI_API_KEY=${oauth:openai}`: the sandbox receives only a placeholder, while the fixed `api.openai.com` proxy route refreshes the host-held access token and replaces guest auth headers after policy authorization. Missing credentials and refresh failures deny upstream access; this route is separate from API-key secrets and does not forward OAuth tokens to other hosts. CLI kit files support only `credentials: [{service: openai, oauth: {resourceHosts: [api.openai.com]}}]`; other providers, extra hosts, duplicate entries, key/base-URL collisions, and unsupported OAuth properties fail validation. `run --kit` adds the proxy reference and checks account status/login before sandbox creation. Built-in `run codex` checks explicit environment configuration first, then only non-secret secret-index metadata: an applicable stored OpenAI API key selects `${proxy:openai}`, otherwise host OAuth is checked/started and `${oauth:openai}` is passed to the agent. The sandbox receives no host token value. Merged `--env` and `--env-file` values are validated together. Both module READMEs and bilingual credential/kit pages document that boundary. Synthetic tests cover OAuth route parsing/isolation, placeholder handling, dynamic host credential injection and failure, token refresh, provider parameters/callback URI, fallback binding, authorization parameter override rejection, ID-token preservation, revocation request/redirect handling, local-first logout, CLI routing/completion, kit conflicts/auto-login, and built-in Codex API-key/OAuth selection. Fresh final CLI raw output `/tmp/rheic-cli-oauth-codex-auto-20261104.log`, SHA-256 `e72027b51b8cdbb93e54db90f2da8dcfca71b189643d7d3086651fdab3e7252b`; CLI module list `/tmp/rheic-cli-oauth-codex-modules-20261104.txt`, SHA-256 `fa924a68f226fd294418e15dbb0b516683476008ad99e0f87a574d0ddaea173e`. Daemon full gates remain as recorded above: `/tmp/rheic-daemon-oauth-final-20261104.log`, SHA-256 `36a44b915202936ced736660b09fb73af4d01412c3bdf8cf6a33dc71c17ce0b8`; native and Windows/amd64 builds passed. CLI/daemon module lists, daemon fuzz, and bilingual docs evidence are recorded above. No real browser, account, or keychain was used. Guest token-endpoint interception, Codex credential-file setup, configurable OAuth kit declarations/resource hosts, complete cross-platform vault validation, runtime provider acceptance, and independent security review remain open; L14-OA-02 is partial and no Docker parity claim is made.


**L14-OA-02 kit contract follow-up — 2026-11-05 (unit/static gates PASS; end-to-end support remains unavailable).** CLI kit parsing now models token endpoint host/path, resource hosts, access/refresh sentinels, credential environment/file structure/template, response field names, and passthrough. API v0.0.15 adds these fields to local sandbox Create; SDK v0.0.15 serializes them. The daemon contains bounded strict-JSON token response masking, refresh-token restoration, scoped resource-host injection primitives, and invalid_grant deletion tests. However, the broker is not wired into the daemon's TLS CONNECT path, per-sandbox vault lifecycle, or guest credential-file writer. `SandboxServer.Create` rejects custom OAuth declarations with `FailedPrecondition`; this is deliberate fail-closed behavior. OpenAI kit metadata continues through the existing fixed provider adapter. Race, vet, strict lint, and govulncheck passed for API, SDK, CLI, and daemon using local untagged API/SDK worktrees; artifacts and hashes: `/tmp/api-oauth-kit-final-20261105.log` SHA-256 `a33f62237228ee232e0fd7bc2aae2895a0775f43db8de8a3c7b81debdbdc075a`; `/tmp/sdk-oauth-kit-final-20261105.log` `f0694588faaa1114372988e765a3be71741d040f4a00b7e907488ceed1ed45f6`; `/tmp/cli-oauth-kit-final-20261105.log` `f0ad1138fbb3393900068d917d25a75525f0637cd35d8e7ba915ba5cbaaacea9`; `/tmp/daemon-oauth-kit-final-20261105.log` `784fac3b5a5eb6298b633c51d73b3c81145a5352f1d6941837b46bf69c677dde`. These are local checks, not standalone tagged-module CI or Docker runtime parity. Do not push/release this as completed OAuth compatibility; independent security review, TLS/runtime integration, cross-platform vault checks, credential-file setup, cleanup/revoke coverage, and provider acceptance remain open.

**Docker v2 comparison follow-up — 2026-11-05.** Rechecked the local original Docker `sbx` binary via Go build metadata: `v0.50.1+dirty`, Go 1.27.3, arm64, SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`. Synthetic Docker Kits v2 `spec.yaml` and `spec.yml` OAuth references pass original `sbx kit validate --offline`; `rsbx kit inspect <directory> --format json` now accepts the same five positive cases and denies the same missing-sentinels negative control. Both CLIs also prefer `spec.yaml` over malformed `spec.yml` when both are present. This uncovered and fixed a CLI positional-flag parsing mismatch and added directory-kit support. The matrix includes nested `tokenEndpoint`, `resourceHosts`, `sentinels`, `credentialFile` (`~` path, structure and template), `responseFields`, `skipIfEnv`, numeric/string `schemaVersion`, optional `resourceHosts`, passthrough without sentinels, and schema-level IP host acceptance. CLI recognizes the tested `schemaVersion/kind/name/sandbox.image/credentials` envelope for sandbox kits, rejects unknown fields, and uses nested API/SDK messages. Docker runtime parity remains unknown: daemon Create rejects generic OAuth, so token interception, guest credential files, lifecycle cleanup, live VM observations and security review remain open. Evidence: original binary SHA-256 above; sanitized original/local accept-deny logs `/tmp/rheic-sbx-parity-20261105-0100/sbx-kit-probes.log` and `rsbx-kit-probes.log`, both SHA-256 `5374752bf5f634d43610a543fcaf503b09e1e214727ae6ce7a9a3c54d04e7dcf`; directory precedence logs both hash to `aec09eff400c6d17705d37e96be0766093a31ec88290b94227a23441d0a61b5`. All temp fixtures auto-cleaned. Earlier gate hashes above predate this nested-schema update and are superseded below.

**Schema/security boundary probe.** The same Docker `sbx v0.50.1` accepted synthetic kit declarations with token hosts `127.0.0.1`, `localhost`, `a..example.test`, `-bad.example.test`, and `bad-.example.test`; it rejected missing sentinels unless `passthrough: true`. The CLI kit parser mirrors these schema-level host acceptance results so validation behavior does not silently drift. They are not authorized runtime destinations: the daemon broker retains a stricter hostname/TLS validation and sandbox Create currently rejects generic OAuth entirely. This intentionally keeps Docker schema acceptance separate from the security decision to enable a route. Positive controls: a valid `auth.example.test` normal OAuth fixture and passthrough fixture passed; negative control: missing sentinels without passthrough was denied. Fixtures were synthetic and auto-cleaned.

**Fresh local gate evidence, 2026-11-05.** After Docker directory-kit and positional-flag support, API 2, SDK 29, CLI 190, and daemon 222 selected tests passed under `-race -count=1`; all four also passed gofmt, vet, strict golangci-lint (0 issues), and govulncheck (no vulnerabilities). CLI `FuzzDecode` ran for 30 seconds, 1,586,216 executions, no crash. Raw fresh output files are under `/tmp/rheic-sbx-parity-20261105-0100/`: API `d10485f9c0fec699c7dd9d8bd7f53b319afbe0747f2d976b305223bdf115f03c`; SDK `82c66bef0d7829794904722a743b0c3ad932bf241d6f84afc942b3e4cab29e65`; CLI `f409180bc5c49f7634a17ab9743ab57d8b7f5ff481714597eecafa4a1ceb1c1d`; CLI fuzz `f8e89c756f4c50621e84cf7606af7b5aed52b6a32e17fd8e85a947ff51c2fa26`; daemon fresh OAuth worktree `/tmp/rheic-daemon-oauth-fresh-20261105.log`, SHA-256 `3cbc3413a1a2850e6c921e72589a188b8d9b2e089a0cdd070d4299349e05a2a3`. API's standalone `go mod tidy -diff` passes. The fresh daemon run used `/tmp/rheic-oauth-kit.work` local module replacements; it is not standalone CI evidence. SDK/CLI/daemon standalone tidy cannot resolve the unpublished v0.0.15 API/SDK dependency tags; temporary local replacements are not committed. A local `go-licenses check` cannot classify `modernc.org/mathutil`'s BSD-style LICENSE text; the release CI's CycloneDX `-licenses` SBOM does identify the module as BSD-3-Clause. Fresh full SBOM `/tmp/rheic-daemon-license-review.cdx.json`, SHA-256 `fa8b743685b896ddf4aebc7cd67bf6d9741591823cb9514131544c29a05dfa13`; upstream package metadata also labels v1.7.1 BSD-3-Clause. Track the go-licenses parser limitation, but the required SBOM contains the license. At the time of this snapshot API PR #13 had no GitHub checks; the follow-up below records the rebase and rerun. No OAuth module has been merged or tagged.

**P-04 registry forwarding follow-up.** The daemon PR #42 was updated and pushed through commits `22a1676482b53393d9a9a49baf11e42a91d95e82` and `f4b9d50` on `feat/P-04-registry-guest-integration`, stacked on PR #41. Initial GitHub CI found three strict-lint errors in the new CA bootstrap; all were fixed without suppressions, and response validation gained explicit valid-CA/malformed/leaf tests. Latest GitHub CI run 41915057658 passes all jobs: Linux and Windows build/test, fuzz smoke, lint, SBOM, vulnerability, format, module tidy, and vet. PR #42 is ready for review but unmerged: no owned-VM pull or independent security review yet, and it depends on PR #41.

**OAuth API PR rebase and CI — 2026-11-05.** PR #13 initially conflicted with the current `main` because it retained three already-merged branding commits. Rebased the feature branch onto `origin/main`, retaining only OAuth contract commits; new head `859a19c6218a7f56e957e09244f055620761cfaf` is mergeable and has no conflicts. Fresh `GOWORK=off` API checks passed (race tests, gofmt, vet, tidy, strict lint, govulncheck, protobuf regeneration); raw log `/tmp/rheic-api-oauth-rebase-20261105.log`, SHA-256 `d5cdb291e0a88a9c09bcfa07c1491fdbae36de8b3cd27afc6a1647713b2d49e9`. GitHub CI run 41919298184 passed all jobs, including build, race tests, contract generation, SBOM and vulnerability checks. PR remains unmerged and awaits review; dependent SDK/CLI/daemon standalone module checks still need released API v0.0.15 tags.

**Kit v3 compatibility status correction — 2026-11-09.** The 2026-11-05 probe above records the state before CLI commit `24a8301530860042338fa2026a86910d3f480ee6` (`Parse Docker kit v3 descriptors for offline inspection`, merged in CLI `origin/main` at `ea243c4bcb56dd7d1ab8fcf0ddc762c03c3eef8b`). The current CLI strictly parses the implemented descriptor subset, locates `<kit>/<kit>.yaml`, reports whether a local descriptor needs a builder, and supports offline `kit inspect`; it explicitly rejects v3 in `run --kit`. The release candidate v0.0.42 does not claim v3 execution in its changelog. Fresh `GOWORK=off go test -race -count=1 ./internal/kit ./internal/command` passed; raw output `/private/tmp/rheic-kit-v3-cli-race-20261109.log`, SHA-256 `2f891b0f16f8b6cf8aba20a25ed0014399c9e7ef1d25f0cba8f76f59fd9c1dd0`. Existing v3 parser tests cover representative valid and invalid descriptors, but no Docker Kit v3 TCK was run. This closes the earlier parser/layout-only gap, not KIT parity: OCI artifact resolution, image build/publish, workload/mixin/set composition, capability review/enforcement, provenance/signatures, and runtime application remain unsupported. Docker currently recommends v3, requires all kits in a v3 sandbox to be v3, and documents v2 as still supported; its public spec describes the OCI artifact, build frontend, and runtime conformance suite and remains experimental. No v3 builder/runtime acceptance or same-scenario comparison was performed. Treat v3 execution as an open compatibility/release-scope gap, not a completed OAuth feature. Sources: https://docs.docker.com/ai/sandboxes/customize/ and https://github.com/docker/sandbox-kit-spec.

**OAuth token error parser bound — 2026-11-05.** Reduced the bounded response body used only to classify non-success OAuth token responses from 64 KiB to 8 KiB, matching the broker's existing limit for this path; oversized responses still produce the same generic redacted failure. Added a regression control for oversized `invalid_grant` bodies. Fresh daemon race/static/vulnerability gates pass with 222 selected tests; raw output and hash are in `/tmp/rheic-daemon-oauth-fresh-20261105.log` (`3cbc3413a1a2850e6c921e72589a188b8d9b2e089a0cdd070d4299349e05a2a3`). Coverage-guided fuzz ran 30 seconds without a crash; minimization left 1,798 executions, raw log `/tmp/rheic-daemon-oauth-fuzz-instrumented-20261105.log`, SHA-256 `9902fb3242542925c07ed51b96f637026458103856fe0b8fa6ad60dfc1414c27`. A 60-second non-coverage-guided run completed 8,758,466 executions without a crash. These checks used the local OAuth worktree with temporary workspace replacements; standalone tagged dependency CI is still pending.

**Autonomous compatibility and security pass — 2026-11-05.** Root `AGENTS.md` now makes same-version/platform Docker `sbx` behavior the required baseline and requires pinned binary identity, comparable positive/negative probes, evidence classification, cleanup, and release-blocker tracking for unresolved security conflicts. Fresh race tests passed across the daemon OAuth worktree and CLI OAuth worktree; outputs: `/tmp/rheic-daemon-oauth-autonomy-20261105.log` SHA-256 `5e66fe4d6281f330f2fc57d86dd441ef1401e6e5bd8aa9e2cf7549fe43e101d3`, `/tmp/rheic-cli-oauth-autonomy-20261105.log` SHA-256 `c0b82a2eedcc8ddc726fe5428934489a4a88d6031cf4a4a6d2bf837c03052c69`. Daemon OAuth worktree strict lint and `govulncheck` passed; CLI strict lint passed. Focused fresh registry/service-secret race tests and lint passed on the PR #42 worktree: `/tmp/rheic-daemon-registry-security-20261105.log` SHA-256 `eefb0dc8f082f3718a7261ec5f0f522864a5a8289baa0cbf6a7cf4988344a3bb`; lint log `/tmp/rheic-daemon-registry-lint-20261105.log` SHA-256 `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`. Bilingual docs check passed. These Go checks use local workspaces and do not replace standalone module CI. No issue was found in this scoped static review of route isolation, credential-header replacement, fixed upstream authorities, address pinning, redirect handling, bounds, and revoke cancellation; this is not the independent security review required by M7. Daemon PRs #41 and #42 remain open and have no reviews; neither is merged. OAuth remains partial: the fixed OpenAI resource proxy is implemented in a worktree, while the newly added generic token interception primitives are not connected to TLS CONNECT, sandbox-scoped vault storage, or guest credential-file setup. No full parity, release readiness, or generic OAuth runtime support is claimed.

**Credential revocation and CLI surface comparison — 2026-11-05.** Reviewing OAuth exposed that logout removed host credentials but did not close active OpenAI OAuth proxy routes; registry logout likewise deleted Docker Hub credentials without revoking active sandbox routes. The daemon OAuth worktree now revokes matching `openai-oauth/global-oauth` and `docker-hub/all-sandboxes` routes immediately after local credential deletion, canceling route-bound in-flight requests; `LogoutRegistry` revokes the exact Docker Hub scope and still removes the metadata index if socket cleanup reports an error. Unix integration tests verify route removal, verify OpenAI proxy revocation precedes the provider network request, and prove that removing one sandbox-scoped registry credential leaves another sandbox's route active. Fresh daemon `go test -race -count=1 ./...`, vet, strict lint, and `govulncheck` pass using `/tmp/rheic-oauth-kit.work`; test output `/tmp/rheic-daemon-oauth-revoke-final2-20261105.log` SHA-256 `811e56adce0c5bfe4a0a55b98ddf622c14ae48721bcf8914342e394f8fa1efa9`, vet empty-output hash `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`, lint `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`, vuln `3016e51e4eac0d421674d2128bbbdefb2924b4646e0c14a1ab034977ad73fae5`. Windows/amd64 service test compilation also passed. Same pinned Docker binary `sbx v0.50.1` help comparison shows `secret rm` has aliases, interactive selection, `--all`, `--all-sandboxes`, `--force`, `--registry`, and `--sandbox`; current `rsbx` help only exposes `--oauth` and `--sandbox`. This is a concrete remaining CLI parity gap, not a runtime behavior probe. Raw help output: `/tmp/rheic-sbx-secret-rm-help-20261105.log` SHA-256 `76b3efa37f24260d38e257a5faa784f61c0af59b444e4d40ed24cb2b0a8d368a`, `/tmp/rheic-rsbx-secret-rm-help-20261105.log` SHA-256 `50547855a5a1cd155c7254e84ee1bfe12cc36045609cc9028060a6b1f08d3644`. Docker's credential documentation says service credential add/update/remove takes effect in existing local sandboxes without restart; see [Manage credentials](https://docs.docker.com/ai/sandboxes/configuration/credentials/). The implementation change is local/uncommitted and awaits its normal review and tagged dependency CI.

**Follow-up: `secret rm` behavior parity — 2026-11-05.** The CLI OAuth worktree provides Docker's `rm/remove/delete/unset` aliases for service and registry credentials, `--force`/`-f`, confirmation for interactive deletion, and refusal to delete noninteractively without `--force`. Registry deletion without a scope removes host-only and all-sandboxes entries; `--all-sandboxes` and `--sandbox` select a single scope. OpenAI OAuth removal continues through its explicit `--oauth` route. `secret list` is an alias for `secret ls`, which supports `--global`/`-g`, `--sandbox`, `--service`, and `--quiet`/`-q`; synthetic tests cover combined filters and quiet output. `secret rm --all` preflights service, registry, and Docker/OpenAI account inventories, then removes supported entries across scopes; custom-secret storage remains unsupported, and a mid-delete failure can leave partial removal. No-name `secret rm` now presents an arrow-key selector for inventoried supported credentials and deletes only the selected record on Enter; `q`/Escape cancels. EN/RU docs disclose the inventory limits. Service secret creation is now atomic: a new API `Create` RPC checks native-vault presence and writes under the daemon credential gate; CLI uses it unless `--force` explicitly calls `Set`. Old daemons fail closed with `Unimplemented`. Duplicate and concurrent writes are covered by CLI, daemon service, and RPC tests. API commit `6fa08e5` is pushed to API PR #13; SDK/daemon/CLI changes remain in feature worktrees pending API CI/review/release dependency. Latest local full race checks pass for all four modules; raw logs `/tmp/rheic-atomic-secret-{api,sdk,daemon,cli}-20261105.log` have SHA-256 respectively `1fcea68c7c4bffc00f48154f58b091ba1acf6d6fc032d87a310bf7085d4cb99e`, `516368ebc2abd468e0acf2a745b94ebce33f591c784ca0627a4e6f8e29642d03`, `b0268eb68f614400b7e60f5b68b377e60fd1934b2d6d1350f48c0b5dee45dda1`, `4f1c34d990e4628bade5954271f326f5b47b32e2a16b26cb29f5cfb91599ddc6`. All four passed vet, strict lint, govulncheck, and Windows/amd64 build; combined static log SHA-256 `2bb5aed9cab689a57a78917819d63ed55071d739286cca1b148c636de1b835de` (API/SDK/daemon; CLI gate completed separately). These local checks do not replace tagged-module CI, independent security review, or same-platform runtime comparison. Dynamic `--ref`/`--command`, custom/placeholder secret removal, and cross-host registry auth endpoint remain open.

**`secret rm --all` fresh verification update — 2026-11-05.** Full CLI `go test -race -count=1 ./...` after the inventory wording/test fix passed; raw `/tmp/rheic-secret-rm-all-cli-20261105.log`, SHA-256 `d7e8776fd6ddc118627c89c369a8a07d3a4d5b4461a077b03bfb75c2d6cbd5c9`. The final CLI vet, strict lint, govulncheck, and Windows/amd64 build also passed; static log `/tmp/rheic-secret-rm-all-cli-static-20261105.log`, SHA-256 `2bb5aed9cab689a57a78917819d63ed55071d739286cca1b148c636de1b835de`. `./docs/site/dev.sh check` rebuilt English and Russian pages successfully and `git diff --check` passed. Inventory is based on currently indexed service/registry entries and known account status; it is not an atomic transaction and can leave partial removal after a mid-run failure. API PR #13's CI passed after commit `6fa08e5`; no review approval is present. This supersedes the prior CLI race hash in the preceding entry.

**Secret-remove CLI surface probe — 2026-11-05.** Rebuilt the local `rsbx` from the OAuth feature worktree and read `secret rm --help` from it and pinned original `sbx v0.50.1` (no daemon or secrets accessed). At probe time Rheic exposed `--all` but lacked the selector; Docker also supports custom-secret deletion, while Rheic currently inventories only implemented service, registry, and account records. Raw outputs: Docker SHA-256 `76b3efa37f24260d38e257a5faa784f61c0af59b444e4d40ed24cb2b0a8d368a`, Rheic SHA-256 `c4573183de65ddd1cf5b4e358bc9b5a69cfe086861708912dc4a344ba94b8a07`. The selector has since been implemented with synthetic screen tests; custom/placeholder removal remains a concrete gap. The temporary binary directory was removed; sanitized help logs remain under `/tmp`.

**Atomic no-overwrite secret creation — 2026-11-05 (local feature worktrees; review/release open).** The preceding CLI metadata precheck had a time-of-check/time-of-use race. API v0.0.15 worktree now adds a distinct `SecretService.Create` RPC (rather than an ignored field on old `Set`, so an older daemon returns `Unimplemented` and cannot silently overwrite); SDK exposes `SecretService.Create`; daemon checks the native vault and writes under its existing per-key credential gate, returning gRPC `AlreadyExists`; CLI uses this create-only path unless the user passes `--force`, which retains explicit overwrite via `Set`. Concurrent-writer service test verifies exactly one create succeeds, and server/CLI tests verify duplicate refusal and no overwrite. This implementation is in the existing API/SDK/daemon/CLI OAuth-kit feature worktrees, not published; it is not merged or security-reviewed. Fresh local race tests passed for all four modules using `GOWORK=off` for API and `/tmp/rheic-oauth-kit.work` for SDK/daemon/CLI. `go vet`, strict `golangci-lint`, and `govulncheck` passed all four; Windows/amd64 `go build ./...` passed all four. Raw logs for the final rerun are to be recorded before the worktree changes are proposed for PR review. No real keychain entry or user credential was read or mutated.

**Secret command compatibility probe — 2026-11-05.** Same pinned binary help comparison found `secret ls` supports `ls/list` and filters `--global`, `--sandbox`, `--service`, `--quiet`, `--format`, and `--json`; Rheic now implements the alias and filters with synthetic tests. `secret set` help also exposes interactive service choice, dynamic `--ref`/`--command` sources and their refresh/verification flags, force-overwrite, and trusted cross-host registry auth endpoint. At the initial help probe, Rheic required `--force` for token-based overwrite; the intervening metadata precheck was non-atomic and was subsequently replaced by the atomic API `Create` RPC described in the following entry, so concurrent create attempts no longer rely on a client-side precheck. Dynamic secret sources remain explicitly unsupported. Complete same-version help hashes and evidence paths are recorded in `docs/REVERSE-ENGINEERING.md`; these help probes did not use or mutate user secrets.

**Kit decoder fuzz evidence — 2026-11-05.** Ran `go test -run=^$ -fuzz=FuzzDecode -fuzztime=30s ./internal/kit` in the CLI OAuth worktree with the local SDK workspace. It returned PASS and no crash after 983,330 executions; raw output `/tmp/rheic-cli-kit-fuzz-20261105.log`, SHA-256 `9e2200f77c953598ece19de4670fd8c775931b5f6273b537a1328c29b2203f12`. The execution counter stopped increasing after 9 seconds and stayed flat for the remainder of the 30-second run; a single-worker 5-second follow-up showed the same brief plateau after 3 seconds while still returning PASS. Replayed all 566 cached corpus inputs individually; none took more than 50 ms, raw `/tmp/rheic-cli-kit-replay-20261105.log`, SHA-256 `92ee3a05cde4ae711e21305115721f5fc4a8bcc8220ea515674b790db994eee3`. No crashing input or slow cached seed was found. The unexplained fuzz-generation throughput plateau remains noted; no parser-specific slow corpus input was reproduced.

**OAuth SDK local gates — 2026-11-05.** The feature SDK worktree passed race tests, vet, strict lint, `govulncheck`, gofmt, diff check, and Windows/amd64 test cross-compilation with the local API/SDK workspace. Logs: `/tmp/rheic-sdk-oauth-final-20261105.log` SHA-256 `a94fb3ec327ce3c5c097e142c940213efce5e0251410359b86ea7034d61ea2eb`, vet `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`, lint `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`, vuln `3016e51e4eac0d421674d2128bbbdefb2924b4646e0c14a1ab034977ad73fae5`. These local checks use unpublished API v0.0.15 workspace code; they do not replace standalone/tagged module CI or reviewer approval.

**Pushed Docker Hub registry branch standalone recheck — 2026-11-05.** `modules/sandboxes-daemon` on `feat/P-04-registry-guest-integration` passed `GOWORK=off` full race tests, vet, strict lint, govulncheck, `go mod tidy -diff`, and Windows/amd64 test cross-compilation. Race raw output `/tmp/rheic-daemon-registry-pushed-final-20261105.log`, SHA-256 `57c299cf0935edaf107a9580ca429014c806f9a29cbfa5cada3ceab4f182f523`; vet `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`, lint `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`, vuln `3016e51e4eac0d421674d2128bbbdefb2924b4646e0c14a1ab034977ad73fae5`. The cross-compile emitted temporary `.test.exe` files in the checkout; all were removed and clean branch status reverified. These checks validate the pushed source only; they do not replace PR review, independent M7 review, or owned-VM and Docker `sbx` runtime acceptance.

**Daemon token-classifier fuzz — 2026-11-05.** Standalone 30-second fuzzing of `FuzzClassifyTokenError` returned PASS without a crash, after 29,525 executions. Raw output `/tmp/rheic-daemon-token-classifier-fuzz-20261105.log`, SHA-256 `3aa753c7d35de6f1283d2c9d2daf2534b379842c73ae659f97b35cc113434919`. The reported execution counter stopped after 3 seconds for the rest of the run; replayed 222 cached inputs individually and none took over 50 ms (`/tmp/rheic-daemon-token-classifier-replay-20261105.log`, SHA-256 `c2c4c44cf3e6265cb8621c0e593ff86f7836346f14659d953ad453c75f298144`). No slow corpus input was reproduced; unexplained fuzz worker throughput behavior remains a tool/runtime observation, not a discovered classifier failure.

**Open PR gate snapshot — 2026-11-05.** Read-only GitHub status shows API #13, runtime #28, daemon #41 and daemon #42 all open, mergeable and green on their current CI runs, with no review approvals/latest reviews. These include API/OAuth metadata, multiple guest proxy routes, service secret lifecycle and the Docker Hub registry broker. Do not merge or tag these security-adjacent changes until independent review is recorded; user authorization to work on the alpha does not satisfy that project gate. No other open PRs were returned by the checked API/core/daemon/gateway/SDK/guest/runtime/CLI repositories.

**Secret removal parity follow-up — 2026-11-05.** Comparing the pinned `sbx v0.50.1` help and implementing its service-removal behavior exposed that `secret rm openai` removes both the global API key and OAuth session, while `--sandbox` only targets that sandbox's API key. Rheic now matches that selection behavior; its explicit `--oauth` option remains available for OAuth-only removal. The no-name selector is implemented with tcell, arrow navigation, Enter to remove the selected supported credential, and q/Escape/Ctrl-C to cancel; the screen finalizes on all paths. Added synthetic tests cover selector choice/cancel, screen restoration, global OpenAI API-key plus OAuth removal, and sandbox-only removal. Fresh full CLI race output `/tmp/rheic-secret-rm-parity-cli-race-20261105.log`, SHA-256 `614484b4c537ea806e2c09cdbdf7b9c851fa6972b8c99e4d5e8bb5ef1b4f967e`; vet, strict lint/config, govulncheck, and Windows/amd64 build passed with `/tmp/rheic-oauth-kit.work`, combined output `/tmp/rheic-secret-rm-parity-cli-static3-20261105.log`, SHA-256 `2bb5aed9cab689a57a78917819d63ed55071d739286cca1b148c636de1b835de`. English/Russian docs build passed via `./docs/site/dev.sh check`. Custom/placeholder secrets and non-OpenAI OAuth service credentials remain unsupported. API PR #13 is green but still has no review; API v0.0.15 and dependent SDK/daemon/CLI work remain unpublished, so standalone tagged-module CI and merge/release gates are unresolved. No user credentials or runtime `sbx` secret mutations were used.

**Secret set selector parity follow-up — 2026-11-05.** The same pinned `sbx v0.50.1` says omitting SERVICE from `secret set` opens an interactive service picker. Rheic now provides the same arrow/Enter selection over its supported service names, with q/Escape/Ctrl-C cancellation; on non-TTY input it fails with an instruction to name SERVICE explicitly. Synthetic tests verify the selected `github` service and stored value, the no-argument OpenAI OAuth default, cancellation cleanup, and sanitization of terminal controls/bidi overrides in inventory labels, alongside the previous removal-selection tests. Final full CLI race output `/tmp/rheic-secret-interactive-parity-cli-race-final-20261105.log`, SHA-256 `3fa8f6a2a7a4adaf803bdc60c86be24765954883057cb8c3815f9199786c60b5`; gofmt output is empty (`e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`); vet, strict lint/config, govulncheck, Windows/amd64 and Linux/amd64 builds passed, combined output `/tmp/rheic-secret-interactive-parity-cli-static-final-20261105.log`, SHA-256 `2bb5aed9cab689a57a78917819d63ed55071d739286cca1b148c636de1b835de`. Help comparison logs: Docker set `16751cdcb2705c2c990a37a095f792961091c217ee1700a5159dc07e8d797110`, Rheic set `9780d85fe811443d53e883b076c451c0c832116ee19d855623c2ed148f4c590e`; Docker rm `76b3efa37f24260d38e257a5faa784f61c0af59b444e4d40ed24cb2b0a8d368a`, Rheic rm `d326ec6f4c5d63822834ef63e007a5e264ee6e6227ecfbc292328b3140000848`. English/Russian credential docs and `secret set --help` describe this behavior. Dynamic secret references/commands, refresh/verification controls, custom placeholder removal, and general cross-host registry auth remain unimplemented. No real credential was read and no live `sbx` mutation/runtime parity was tested.

**Standalone dependency gate recheck — 2026-11-05.** `GOWORK=off go test -run='^$' ./...` in the CLI feature worktree fails before compilation because the requested SDK `v0.0.15` has no `go.sum` entry; only SDK `v0.0.14` is published, and API/SDK `v0.0.15` depend on the unreviewed API change. Raw failure `/tmp/rheic-secret-cli-standalone-blocker-20261105.log`, SHA-256 `73d5b5243c663c98af2d334bc87e0da9c0d829813ab8d8c60b1f99236a0cb8d8`. Do not add a guessed checksum or publish dependent module tags. Current PR snapshot: API #13, runtime #28, daemon #41/#42 CI green with no review approvals; SDK has no open PR. Rebase is also required before proposing the local CLI feature branch, which is based on the unmerged Rheic rename commits and behind current `main`.

**OAuth feature worktree commits — 2026-11-05.** The locally validated CLI, SDK and daemon feature diffs are now committed as CLI `36e3957`, SDK `9fb38cc`, and daemon `42c22db`; API `6fa08e5` remains pushed to PR #13. CLI/SDK/daemon full race and static evidence is recorded in the entries above. These feature commits are intentionally not pushed or merged yet: CLI/SDK depend on unpublished API/SDK `v0.0.15`, the CLI worktree is behind `main` and requires rebase, and API/runtime/daemon security PRs have no independent approval. Root documentation edits remain uncommitted on the existing documentation branch. No remote branch protections were bypassed.

**Feature branch rebase preparation — 2026-11-05.** Replaying the old CLI rename commits directly onto current `main` conflicted because those rename changes are already present there; the rebase was aborted without losing work. Created clean CLI and SDK feature worktrees directly from current `origin/main` and cherry-picked only the feature commits, yielding CLI `202f1bd` and SDK `3775a09`. Both rebased trees passed full race tests, vet, strict lint, govulncheck, Linux/amd64 and Windows/amd64 builds using `/tmp/rheic-oauth-kit-rebased.work`; CLI race hash `b42e87571c80e72ec39fc6908468e773483f408dad12f8d7f04c47d7c8b613c9`, SDK race hash `0b2db47d79b1f320d2c95392a56ca875ed561f60adf8719095486522bf7516b1`, static output hash for each `2bb5aed9cab689a57a78917819d63ed55071d739286cca1b148c636de1b835de`. These are still local and cannot produce standalone green CI until API v0.0.15 and SDK v0.0.15 are released. Daemon OAuth commit remains stacked on the open multi-service/registry branches and must be rebased after their reviewed merge; do not merge it independently.

**CLI token flag and completion parity follow-up — 2026-11-05.** Same pinned `sbx secret set --help` exposes `-t` as a shorthand for `--token`; rebased CLI now accepts it both before and after SERVICE and documents it in help/EN/RU docs. Secret shell completions now include supported aliases and the matching token/force/scope/list flags across bash, zsh, fish and PowerShell. Testing exposed that the existing Fish generator emitted short flags as long flags; it now uses valid `-s` syntax and has targeted coverage. Final race output `/tmp/rheic-cli-fish-completion-race-20261105.log`, SHA-256 `cb37afd7618e8ee4d90cffcd3ec86e06c56f00a6d33f2c59ce537508b9f90a9f`; gofmt empty hash `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`; vet, strict lint/config, govulncheck, Linux/amd64 and Windows/amd64 builds passed, static output `/tmp/rheic-cli-fish-completion-static-20261105.log`, SHA-256 `2bb5aed9cab689a57a78917819d63ed55071d739286cca1b148c636de1b835de`. Bilingual docs build and diff checks pass. Changes are committed on the rebased CLI branch as `4019998`, `5ca4fc8`, and `e317c6e`; the branch remains unpublished because the SDK/API tags are unavailable.

**Top-level help parity follow-up — 2026-11-05.** Read-only comparison of pinned `sbx v0.50.1 --help` found Rheic's help omitted `reset`/`template`, gave no grouped overview, and did not distinguish unsupported command families. `rsbx --help` now groups sandbox and management commands, accurately describes limited kit/template support, and lists unsupported Docker command families; `rsbx agents` returns an explicit unsupported message and is included in shell completion. Tests verify help and fail-closed dispatch. Output hashes: Docker `83282d9482c2c1017e6de5c9e76d6568de70c7a7ac2227e1eb65a3683f28177a`, Rheic `6180d74d0b3897fe44a09e600eccc54315560e8e1e33f3fa4ca811e5cb71332d`. Fresh full CLI race output `/tmp/rheic-cli-root-help-parity-race-final-20261105.log`, SHA-256 `9067023a4e9397ee5f592c56297fc08482bafb5fa2ebcc6cbccbe99bde1c0350`; gofmt empty hash `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`; vet, strict lint/config, govulncheck, Linux/amd64 and Windows/amd64 builds passed, static output `/tmp/rheic-cli-root-help-parity-static-final-20261105.log`, SHA-256 `2bb5aed9cab689a57a78917819d63ed55071d739286cca1b148c636de1b835de`. These are CLI-surface/unit/build checks, not full runtime parity.

**Autonomous parity follow-up — 2026-11-05.** The help/surface slice above is committed on the clean CLI feature branch as `c0aab2b` (`docs: align root help with Docker sbx surface`), following the already recorded OpenAI OAuth, token shorthand, and completion fixes; the branch is based on `origin/main` and remains local. Re-ran `./docs/site/dev.sh check`: English and Russian builds both passed. Live same-platform VM parity, independent review, and publication of the API/SDK dependency tags remain open release gates; no merge or tag is claimed by these local checks.

**Secret import parity and fail-closed inventory — 2026-11-05.** Same-version Docker `sbx v0.50.1` help advertises `secret import [SERVICE]`, `--all`, `--force`, and `--dry-run`; it also accepts flags after SERVICE. Rheic import now reads its supported provider environment variables, asks per entry unless `--all` or `--force`, prompts before interactive overwrite, skips existing globals with `--all`, overwrites without prompting with `--force`, and stops before any write if credential inventory cannot be read. Non-forced writes use the atomic API/SDK/daemon create-only RPC; explicit `--force` uses overwrite. Added coverage for inventory failure/no-write, atomic create usage, explicit overwrite and Docker's `SERVICE --force` grammar. Added an import help page and completion entries. `secret set-custom` now returns an explicit unsupported/fail-closed result stating no secret was stored; completion/help expose the gap rather than treating it as an unknown command. EN/RU credentials docs updated. Fresh CLI race output `/tmp/rheic-cli-secret-import-final-race-20261105.log`, SHA-256 `fc51632c50d8fbd4566a12d2bb7b7d86541682850e9f2501929c12cc49dc9c8c`; vet log is empty, SHA-256 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`; strict lint passed with 0 issues, SHA-256 `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`; govulncheck found no vulnerabilities, SHA-256 `3016e51e4eac0d421674d2128bbbdefb2924b4646e0c14a1ab034977ad73fae5`; bilingual MkDocs check passed, SHA-256 `a8bbfd0c0aee3b9b2a63399eb9d684b7678193f88ff512444d89736f8329a1f8`. This is local CLI and synthetic evidence only. Dynamic `--ref`/`--command`/refresh, custom placeholder substitution/removal, cross-host registry auth, and full `sbx` runtime parity remain open; no real environment credential or `sbx` mutation was used.

**OpenAI OAuth precedence on secret import — 2026-11-05.** Docker's import help documents skipping an API-key environment variable when OAuth credentials already take precedence. Rheic now checks the local OpenAI OAuth-presence status before importing `OPENAI_API_KEY`; it skips the key when the session exists and stops before any writes if status is unavailable. Synthetic tests cover both cases. Full CLI race output `/tmp/rheic-cli-secret-import-oauth-final-race-20261105.log`, SHA-256 `0672f37525e523f35c8cbcb3e65e966fb6619f4fee0b4251f3fc8d210a734729`; vet output empty (SHA-256 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`); strict lint 0 issues (SHA-256 `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`); govulncheck no vulnerabilities (SHA-256 `3016e51e4eac0d421674d2128bbbdefb2924b4646e0c14a1ab034977ad73fae5`); bilingual docs build passed (SHA-256 `aab42017145bb2daead74785addebc153c4ecdf51d029ea331c328881b237efd`). This only covers the locally supported OpenAI OAuth provider; other Docker OAuth providers and runtime parity remain unimplemented/unverified.

**Secret import force shorthand — 2026-11-05.** Verified Docker's `-f, --force` import flag against the same v0.50.1 `sbx secret import --help`; Rheic completion/help advertised `-f` but the parser did not accept it. Registered `-f` and added coverage for `secret import SERVICE -f`; commit `7e7049b` on the local rebased CLI feature branch. Full fresh race suite passed (SHA-256 `8cb8783571a2b1d8a89d0e78e92037188dfb1f35a425eb7bfcc4ebf8e588ad60`), vet clean, strict lint 0 issues, govulncheck no vulnerabilities. Local tagged-dependency limitation and required independent review remain unchanged.

**Secret list help parity — 2026-11-05.** A read-only comparison with `sbx secret ls --help` found Rheic fell through to Go's generic `flag` usage output. Added a Docker-style description, aliases, examples, and the already implemented filters; both `secret ls --help` and `secret list --help` are covered. Latest full CLI race suite passed (SHA-256 `97059656ac19986c2bebac33d10741d01a7c22afb9c8b5381864288ec086e43f`); vet is clean; strict lint reports 0 issues; govulncheck reports no vulnerabilities; Linux/amd64 and Windows/amd64 builds passed. Same-platform binary help probe is surface evidence only. Change is in the local rebased CLI feature branch and awaits downstream dependency publication/review.

**Secret import overwrite prompt parity — 2026-11-05.** A complete read-only review of pinned `sbx secret import --help` exposed a behavior Rheic's earlier summary got wrong: interactive import asks before overwriting; `--all` skips existing entries; `--force` overwrites unconditionally without prompting. Implemented those three paths, including last-four preview for interactive overwrite and a correct no-environment message after the user declines. Added positive and negative controls for confirm, deny and `--all` skip. Commit `f244ee8` follows the local import parity commits. Final full race suite passed, SHA-256 `cbc8f2952db47fbb4e7b11abbedc75fad928879c560e74c02ca8b2bb188974c5`; vet clean; strict lint 0 issues; govulncheck no vulnerabilities; Linux/amd64 and Windows/amd64 builds passed; EN/RU docs check passed (SHA-256 `1ad8de5f449e81fd2f1aad74634aff09a176417bcf8e21138222cc203116b799`). No user credentials or sandbox was accessed. OAuth import precedence is only implemented for Rheic's OpenAI provider; other services remain unverified.

**Secret command surface recheck — 2026-11-05.** Saved same-binary raw help for pinned Docker `sbx v0.50.1` and current `rsbx`; SHA-256: Docker `secret ls` `9be4c30b1c6593262d9f515c16c827946f42cdff6adbad3f4b0df8cd561bc387`, Docker `secret import` `9ef8cb6fb4af12b5cd25466a8432380577cd65edd0b64acff0cc6c630008ec42`, Rheic `secret ls` `d0fee38b0e2ae1d26bef4517601c391cb64f7d32930d02f709e5ff3ee2209cf7`, Rheic `secret import` after prompt parity `87ddf0540dd1683f299ed694be0ba0616ad1288b0e18b81db95d44def56bfe6b`; raw outputs are under `/tmp/*-final2-20261105.log`. The side-by-side diff confirms the option surface and key import modes while highlighting remaining copy/product differences; help hashes are not behavioral parity. Added `secret set-custom --help` that describes Docker's placeholder substitution and explicitly states the local command cannot store/inject a custom secret; dispatch remains fail-closed. Commit `fabbc37`. Full final local checks after this change: race `/tmp/rheic-cli-secret-help-custom-final-race-20261105.log` SHA-256 `b78ec2cec7810c065931972edb66919db1aad529525324b257f0d5cf69d7b9cd`, vet clean, strict lint 0 issues, govulncheck no findings, Linux/amd64 and Windows/amd64 builds passed, bilingual docs build passed (SHA-256 `78fa01cb61a2e6cd85a5f0d0478d45e3e40d491ca08672c601738452aa3831c6`). Branch still depends on unpublished API/SDK feature tags and has not been pushed; current upstream API/runtime/daemon PRs are all CI-green and mergeable but lack the required independent review, so they remain unmerged.

**Docker-style secret import preview — 2026-11-05.** A controlled read-only probe with synthetic `GH_TOKEN` confirmed `sbx v0.50.1 secret import --dry-run` prints a last-four-character preview; one- and three-character synthetic values are masked with bullets. Its synthetic interactive negative control (`n`) also confirmed `Import github from GH_TOKEN (last 4: oken)?` followed by a skipped result and no write. Rheic now mirrors this preview for interactive prompts and dry-run; full synthetic values are never written to output. Coverage includes multibyte values and no-write assertions. Docker raw outputs: `/tmp/docker-secret-import-dryrun-20261105.log` SHA-256 `03847da57e7b8f54203732e0beb7f8f8f5e785e6e86bc57630288b2498c00a1f`; interactive negative control was captured in terminal output only. Rheic synthetic run could not reach the stopped local daemon (`~/.sandboxes/sandboxesd.sock` absent) and failed closed before writing; raw `/tmp/rheic-secret-import-dryrun-20261105.log`, SHA-256 `ab8fb2f29b8c3e4f2ab0545a352d8f83349cc2432d8f25ecd11592e399c61e85`. This is an environment/runtime comparison, not evidence of parity. Full local CLI race SHA-256 `7680afab2701b0e0333025e03bdeae47e9a3f78a5fd74fc7e63b2c2a5befd511`; vet clean, strict lint 0 issues, govulncheck no vulnerabilities, Linux/amd64 and Windows/amd64 builds passed, EN/RU docs build passed (SHA-256 `8146c9c29e0a8732b2f5b52fd18dd5ca682e2b5c7ddd7b2ec10af5c61082b52b6`). Commit `4ae2807` on local CLI branch. No real credential or existing sandbox was accessed.

**Secret import dry-run, same-environment runtime parity — 2026-11-05.** Repeated the Docker `sbx v0.50.1` probe with an isolated state-only Rheic daemon built from the local worktree. Daemon state, socket, settings, run and FIFO paths were uniquely created under `/tmp`; containerd, gvproxy, helper networking, sandbox creation and VM startup were disabled. Both CLIs received the same synthetic `GH_TOKEN=synthetic-parity-token`, `GITHUB_TOKEN` was empty, and ran `secret import github --dry-run`. Both exited 0 and emitted byte-identical `Would import github from GH_TOKEN (last 4: oken)\n`; SHA-256 for each output is `1466001c206c90bac9284ec9cbe9be560fcf624d0d1deff5b8e954c6dc12fc8c`. Docker output `/tmp/docker-secret-import-same-token-20261105.log`; Rheic output `/tmp/rheic-secret-import-same-token-20261105.log`. Daemon process stopped and its entire uniquely owned temporary state was verified and removed. This closes the earlier dry-run socket-availability gap for this scenario only; it does not test secret writes, OAuth precedence, stored-entry collisions, VM guest behavior or general runtime parity. Synthetic token only; no real credential or existing sandbox was touched.

**Secret import interactive negative-control parity — 2026-11-05.** Repeated the local same-platform comparison with an isolated state-only daemon and the same synthetic `GH_TOKEN`; piped `n` to both Docker `sbx v0.50.1` and Rheic `rsbx secret import github`. Both exited 0 and produced byte-identical output: `Import github from GH_TOKEN (last 4: oken) into the global keychain? (Y/n)`, then `  0 secrets imported · 1 skipped`. SHA-256 for each raw output is `1a694a0cdd4b9ad8f6bb6dd69633de2bff4992aeddeb7678c79a138ae915b374`; paths `/tmp/docker-secret-import-negative-final-20261105.log` and `/tmp/rheic-secret-import-negative-final-20261105.log`. The explicit negative answer caused no write; state-only daemon had no containerd or VM, was stopped, and its uniquely owned `/tmp` state removed. Unit controls cover blank-line default-yes and EOF cancellation; those write paths were not exercised against Docker's user keychain. This establishes parity for the synthetic negative-prompt scenario only.

**Default-yes import confirmation and summary parity — 2026-11-05.** The same-binary Docker negative control showed the exact interactive prompt is `Import github from GH_TOKEN (last 4: oken) into the global keychain? (Y/n)` and the post-decline summary is `  0 secrets imported · 1 skipped`. Rheic matched both byte-for-byte with the same synthetic value and `n` response; raw hash `1a694a0cdd4b9ad8f6bb6dd69633de2bff4992aeddeb7678c79a138ae915b374` for each output. CLI commit `8e29952` also matches blank-line default-yes in unit tests and treats EOF as cancel. Fresh full local race suite `/tmp/rheic-cli-secret-import-interactive-final-race-20261105.log` SHA-256 `55079f50f5b645787adcdd3c0ec10e4f443edd6ee6f93807af66303fdc6e0bad`; vet clean; strict lint 0 issues; govulncheck no vulnerabilities; Linux/amd64 and Windows/amd64 builds passed; EN/RU docs check passed, SHA-256 `d853ec90f78e7fb8c0bbb3411c5990db461a1489d4dc67cd2245f52bb3d40f48`. No positive write was run against Docker's user keychain; runtime evidence is the no-write negative path plus isolated dry-run above.

**Empty-environment import parity — 2026-11-05.** With `GH_TOKEN` and `GITHUB_TOKEN` explicitly set empty, Docker and Rheic `secret import github` both exited 0 and emitted byte-identical `No env var detected for "github" on the host. Either the env var isn't set, or "github" isn't a known credential service.\n`; output SHA-256 `1463c68ebf9fef4fa21573bf4555c381f499db3a85549defa5e5ddc618b0d793` for both. Rheic used an isolated temporary state-only daemon with no VM/containerd; it was stopped and all owned state removed. Docker raw output `/tmp/docker-secret-import-empty-final-20261105.log`; Rheic `/tmp/rheic-secret-import-empty-final-20261105.log`. No env credential or sandbox state was read or changed.

**Empty-environment dry-run output — 2026-11-05.** Docker `sbx secret import github --dry-run` with `GH_TOKEN` and `GITHUB_TOKEN` explicitly empty emits the same missing-environment diagnostic as normal import and exits 0 (raw `/tmp/docker-secret-import-empty-dryrun-20261105.log`, SHA-256 `1463c68ebf9fef4fa21573bf4555c381f499db3a85549defa5e5ddc618b0d793`). Rheic previously suppressed this diagnostic in dry-run; commit `e90a7e9` removes that inconsistency, and unit coverage checks both normal and dry-run invocations with empty synthetic env vars. Focused race test and strict lint pass. No secret or sandbox was accessed.

**No-env all-services import parity — 2026-11-05.** Cleared every provider environment variable in both processes and ran `secret import` against Docker and Rheic; both exited 0 and reported no detected host credentials with the same next-step guidance, differing only in executable branding (`sbx secret set` vs `rsbx secret set`). Docker raw SHA-256 `62d526a9f384885179da15bc3eb0c875d5af9fe9259ed7132b6de93b76c04389`; Rheic `9d279ef2d4f17011cc3ebf526cd858d5a40b58523ad3de23dcfa13cd01368c86`. Rheic used a unique state-only daemon with no VM/containerd; process stopped and `/tmp` state cleaned. Commit `8441f8b`; tests cover normal and `--dry-run` empty-env forms. No credential or sandbox was touched.

**Secret import completion flag — 2026-11-05.** Docker `secret import --help` includes `--dry-run`; the implementation accepted it, but shell completions omitted it. Added `--dry-run` to the shared secret completion map and test. CLI commit `f5b3393`; focused completion race tests and strict lint pass. No runtime state was touched.

**Invalid secret-import service diagnostic — 2026-11-05.** Docker `sbx secret import invalid-service --dry-run` exits 1, lists available services, and points to `secret import --help` (raw `/tmp/docker-secret-import-invalid-20261105.log`, SHA-256 `384681cb62d03d4284b79f588dfb579c74c843f017b327a6465d78303542db75`). Rheic now matches the message/status using quoted user input and does not contact the daemon for invalid SERVICE. Synthetic test and strict lint pass; CLI commit `97d2368`.

**Extra-positional import error parity — 2026-11-05.** Docker `sbx secret import github extra` exits 1 with `error: accepts at most 1 arg(s), received 2` and a help hint (raw `/tmp/docker-secret-import-extra-arg-20261105.log`, SHA-256 `57a530927fbdf5d7a96c3218f5c401b88bc5f663f82dcf75079b6eaffceaba34`). Rheic now matches this diagnostic/status and rejects before contacting the daemon; synthetic unit control passes. Commit `915e728`.

**Secret-import parity block final local verification — 2026-11-05.** After the latest empty-env/invalid-argument corrections, fresh CLI race suite passed (SHA-256 `0076e451a62ad35165c1980748d5dca84fbdfd8450c61413e614cbf28c0f22f7`); vet clean (`e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`); strict golangci-lint 0 issues (`e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`); govulncheck no vulnerabilities (`3016e51e4eac0d421674d2128bbbdefb2924b4646e0c14a1ab034977ad73fae5`); Linux/amd64 and Windows/amd64 builds passed; EN/RU docs build passed (`ac3f85708fc91041bcd4b8a41d2e7cd286ef1ee05319febae2129539a935a690`). Raw logs are `/tmp/rheic-cli-secret-import-final2-{race,vet,lint,vuln,linux,windows,docs}-20261105.log`. Checks used the existing unpublished API/SDK worktree workspace; they do not unblock standalone tagged-module CI, independent review, or merge.

**Standalone CLI dependency gate after parity commits — 2026-11-05.** Re-ran `GOWORK=off go test -run='^$' ./...` at CLI branch head `915e728` plus the preceding parity commits. It fails during setup because `github.com/rheic/sandboxes-go-sdk` at the required unpublished v0.0.15 has no `go.sum` entry/tag; packages that do not import SDK still compile/test. Raw `/tmp/rheic-cli-secret-import-standalone-final-20261105.log`, SHA-256 `35e2a336a709c53d6ae4dfa2a47df23a9689cc6aa5482f81e60265cd21ee1845`. Do not guess checksums or push a PR that cannot pass standalone CI. API PR #13 is green/mergeable but still has no independent review; publish SDK/API dependencies only after the required review/merge sequence.

**Fresh local verification after secret-import parity fixes — 2026-11-05.** Re-ran the complete CLI race suite, vet, strict golangci-lint, govulncheck, Linux/amd64 and Windows/amd64 cross-builds after commit `915e728`; all passed (lint: 0 issues; govulncheck: no vulnerabilities). The run used a temporary `/tmp/cli-oauth-rebased.go.work` linking the unpublished API, SDK and CLI feature worktrees, with explicit local replacements for their unpublished v0.0.15 tags; no repository module files or sums were changed. An initial workspace attempt without replacements and `GOWORK=off` both reproduced the standalone dependency gate above. `./docs/site/dev.sh check` also passed for English and Russian. Thus source-level verification is green, but tagged standalone CI remains blocked until reviewed API/SDK dependency PRs are merged and published. The verification covers the secret-import slice only and does not establish full Docker `sbx` behavioral parity.

**Unknown secret-import flag parity — 2026-11-05.** Re-probed pinned Docker `sbx v0.50.1` and local Rheic CLI with `secret import --bad-option`. Docker emits the normalized unknown-flag diagnostic and exits 1; Rheic previously emitted the Go flag parser's extra raw usage block before its own message. CLI commit `b04b0e9` suppresses only that redundant parser output; the normalized Rheic output, with the executable name normalized (`rsbx` → `sbx`), is now byte-identical to Docker output. SHA-256 for both normalized outputs: `72800b9b33567889f3655118f5c3b92c51e8de82684112f617bf38a31c8c4d4a92`. The parser rejects before daemon/client access. Fresh full CLI race suite, vet, strict lint (0 issues), govulncheck (no vulnerabilities), Linux/amd64 and Windows/amd64 builds, gofmt, and `git diff --check` passed using the temporary unpublished-dependency workspace described above. This is one argument-diagnostic scenario, not broad CLI parity.

**Secret removal scope follow-up — 2026-11-05.** Compared pinned Docker `sbx v0.50.1` for deprecated `--global`, legacy positional sandbox scopes, scope conflicts, and extra arguments to `--all`. Rheic now implements the tested legacy forms with deprecation guidance, filters the interactive selector to global credentials for `--global`, routes registry global scope to host-only credentials, and rejects tested conflicts before daemon access with Docker-compatible diagnostics and exit statuses. Eleven same-platform error probes cover all/global, global/sandbox, registry scope conflicts, positional/explicit scope conflict, extra `--all` arguments and all four removal aliases; every probe matched Docker byte-for-byte after executable-name normalization and exited 1. Sanitized normalized output `/tmp/rheic-secret-rm-invalid-matrix-20261105.log`, SHA-256 `fa15729cc212ed21b2fff887b185ed7971f241c9b8d5d6dedf8544c93427b831`. Fake-client tests cover service/registry scope routing and no-connect negative controls. Fresh local checks in the CLI feature worktree passed `go test -race -count=1 ./...`, `go vet ./...`, strict `golangci-lint run ./...` (0 issues), `govulncheck ./...` (no vulnerabilities), `git diff --check`, and Linux/amd64, Windows/amd64 and macOS/arm64 builds. Build artifacts: `/tmp/rsbx-secret-rm-linux` SHA-256 `463494766668ca46ac6af5f3ed3c5ac29d9292c3cbd0362094d7af9b81f0f039`; `/tmp/rsbx-secret-rm-windows.exe` `6fb2ed39128a7784ed3273c7494f6b56111c52b49d1dc1b35d60fdfad14dbce7`; `/tmp/rsbx-secret-rm-darwin-arm64` `3e9887a2e8248427633a6511bfae237e009c44c30c11303321beda11e2b92e87`. Probes used synthetic invalid values/arguments only; no credential writes/removals, user keychain access, or sandbox operations occurred. Broader credential-removal parity remains unknown. The CLI workspace uses unpublished API/SDK feature worktrees; PR #40 CI remains blocked by missing SDK v0.0.15, so these checks do not establish standalone tagged-module CI or release readiness.

**Named secret removal preflight — 2026-11-05.** A non-interactive Docker probe showed `secret rm` checks whether the target exists before requesting confirmation: a missing service/registry target returns a target-specific error, while an existing target refuses stdin with exit 1 and `error: stdin is not a terminal; use --force to skip confirmation`. Rheic previously rejected non-TTY input before inventory lookup (exit 2), creating a parity gap. CLI now checks non-secret service/registry metadata first, reports missing targets before prompting, and fails closed when inventory or OpenAI OAuth status cannot be read; existing-target non-TTY confirmation now uses Docker's exit and message. It also renders the observed `SCOPE / SERVICE / SECRET` table for an existing named service API key, with the secret column empty, and sanitizes terminal controls in displayed metadata, legacy warnings, and prompts. Fake-client tests cover table bytes/sanitization, missing targets, inventory failures, and OpenAI status-error no-mutation behavior. Registry table behavior and exact interactive prompt parity remain unverified. Docker probes queried only local credential metadata for one service and one registry; no values were printed and nothing was removed. Do not treat this as a positive removal test or broad keychain parity. Fresh complete CLI race/static/vulnerability checks passed after this change; raw log `/tmp/rheic-cli-secret-rm-final-20261105.log` SHA-256 `25d45d17f388a19393b2dee5e1b99bbae1edef130696da847f604f8a4c16962e`. Current build hashes: macOS/arm64 `/tmp/rsbx-secret-rm-darwin-arm64` `b7e6a43a22c96ca49cbaf32facda9b33028716fce1e753e3567d19b9c092ec47`; Linux/amd64 `/tmp/rsbx-secret-rm-linux` `c4f54f69c0774737b2747a6ea6aa5b6dd61fb89361e507fc8f481fa29e6cf2be`; Windows/amd64 `/tmp/rsbx-secret-rm-windows.exe` `550fb3eaf580fef3331f005a83bcb826eccaf2989d740f990bccc46e50ecc0db`. The 11-case invalid argument matrix was re-run against the rebuilt binary and remained byte-identical (artifact/hash above). The local workspace still substitutes unpublished API/SDK feature worktrees; CI/review/release gates remain unresolved.

**Custom-secret removal parity follow-up — 2026-11-05.** Read-only help from the pinned original `sbx v0.50.1+dirty` explicitly supports `secret rm --placeholder` and says `secret rm --all` includes custom secrets, OAuth tokens, and registry credentials. Raw help `/tmp/docker-sbx-secret-rm-help-20261105.log`, SHA-256 `76b3efa37f24260d38e257a5faa784f61c0af59b444e4d40ed24cb2b0a8d368a`; binary SHA-256 remains `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`. Rheic has no custom-secret store, so placeholder removal and inclusion of custom secrets in `--all` remain unsupported; keep these paths fail closed until storage, API, scope, and lifecycle support are implemented. No secret metadata or values were queried or changed. This adds CLI-surface evidence only, not runtime behavior evidence.

**Secret-import help surface and OAuth scope recheck — 2026-11-05.** Compared same-version `sbx secret import --help` with the CLI at branch head `2832400`. Docker help hash `9ef8cb6fb4af12b5cd25466a8432380577cd65edd0b64acff0cc6c630008ec42`; Rheic help hash `5cebeb90e30c815f64e7f8e39f8f268f0a8a4bc3eb8cc5a4712a6c4cc420baf5`. Updated local help to describe the implemented prompt, skip/overwrite, dry-run and OpenAI OAuth behavior without implying that other OAuth providers are handled. The comparison still confirms an open functional gap: Docker describes skipping services with configured OAuth tokens (including Anthropic), while this implementation only queries OpenAI account status. This remains a parity item; do not count help wording as implementation. Fresh CLI race suite with `-count=1` passed (SHA-256 `b5259cbbe0984044ee3e53792a7085a3eb5bedcc3ab79b6328bd0bea9fc13d7d`); vet clean; strict lint 0 issues; govulncheck no findings; Linux/amd64 and Windows/amd64 builds passed. Raw logs are under `/tmp/rheic-secret-help-final-20261105/`. Rechecked `GOWORK=off go test -run='^$' ./...` at head `2832400`; standalone CLI setup still fails for missing `go.sum` entry for unpublished `sandboxes-go-sdk v0.0.15`. No tag or PR publication is unblocked by the workspace-only run.

**Secret removal scope validation parity — 2026-11-05.** Docker `sbx v0.50.1 secret rm --all-sandboxes --force` without `--registry` exits 1 with `error: --all-sandboxes requires --registry` and a help hint. Rheic previously treated `--all-sandboxes` as an unknown service-removal flag. CLI commit `ae7a877` adds the same validation and exits before daemon access; after normalizing `rsbx` to `sbx`, outputs are byte-identical (SHA-256 `994517515a8544bc10106c45886156e67b794247164e7a1e98322ba45f7f3410`). Synthetic invalid-argument probe only; no credentials were removed. Fresh full CLI race tests with `-count=1`, vet, strict lint (0 issues), govulncheck (no findings), gofmt, Linux/amd64 and Windows/amd64 builds passed in the temporary local feature workspace. This closes one argument-validation case only; no claim of full `secret rm` parity.


**OAuth SDK contract PR — 2026-11-05.** Published the previously local one-commit SDK feature as draft PR [rheic/sandboxes-go-sdk#13](https://github.com/rheic/sandboxes-go-sdk/pull/13), head `3775a09`, based cleanly on `origin/main`. It adds typed OAuth metadata serialization and atomic `SecretService.Create`; public interface compatibility impact is documented in the PR. Fresh workspace checks against the unmerged API contract passed race tests, vet, strict lint (0 issues), govulncheck, Linux/macOS builds, `gofmt`, and diff checks; raw log `/tmp/rheic-sdk-oauth-final-20261105.log` SHA-256 `c8a2af37c5d607ea067695525e2e6085b99d6454e64fd8a9f5761a566a36faf1`. Standalone CI run `42009399915` fails because API v0.0.15 does not exist yet; the API contract is in `rheic/sandboxes-api#13`, whose CI is green but which has no formal review. Both SDK and dependent CLI PRs remain unmerged; independent security review and tagged dependency publication are outstanding.


**Create-only SDK compatibility follow-up — 2026-11-05.** Avoided a source-breaking SDK interface change by moving atomic `Create` out of public `SecretService` into the optional `SecretCreator` capability (`SecretCreation`); a regression test proves existing `SecretService` implementations remain valid. CLI commit `35fd541` uses the capability and refuses non-atomic writes when unavailable. SDK commit `080dba4`; both are pushed to SDK PR [#13](https://github.com/rheic/sandboxes-go-sdk/pull/13) and CLI PR [#40](https://github.com/rheic/sandboxes-cli/pull/40). Fresh SDK/CLI race suites, vet, strict lint (0 issues), govulncheck (no vulnerabilities), and Windows/amd64 builds all passed with temporary local mappings for unpublished dependencies; module manifests were restored unchanged. Combined raw log `/tmp/rheic-oauth-interface-final-20261105.log`, SHA-256 `5dbeea5dbf12a3ba46420da8382e82d6f3924ec4820cfa5b20bbd4d081f60904`. CI runs SDK `42013945875` and CLI `42013943111` still fail only on unpublished API/SDK v0.0.15 and missing sums; Format passes. API PR #13 is CI-green but still has no formal review, and its OAuth/secret contract still requires independent security review. No merge or tag is ready.

**SDK optional OAuth message presence — 2026-11-05.** SDK PR #13 commit `b57dcc7` changes newly introduced nested OAuth fields to pointers and preserves `nil` through gRPC serialization. Previously the mapper always constructed empty `sentinels`, credential-file, response-fields and token-endpoint messages, collapsing absent fields into present-but-empty fields; this loses the distinction required by the Docker Kits v2 passthrough case, which permits omitted sentinels. A bufconn regression sends one normal declaration and one passthrough declaration without nested messages and verifies protobuf presence. `GOWORK=off go test -race -count=1 ./...` and `go vet ./...` passed using a temporary `-modfile` that maps API v0.0.15 to API PR #13; raw `/tmp/rheic-sdk-pr13-optional-oauth-race-20261105.log`, SHA-256 `ad825a0659effdcb3834470fa2774c214610d87b916a3f8f5f47985c7122ee88`. Linux/amd64 and macOS/arm64 builds and Windows/amd64 package cross-compilation passed locally. golangci-lint could not typecheck this isolated worktree with the temporary modfile, so no lint result is claimed for this follow-up. SDK CI run `42030501842` fails on unpublished API v0.0.15/missing sums, while Format passes; standalone CI remains blocked until the API dependency is reviewed, merged and tagged.

**CLI optional OAuth kit presence — 2026-11-05.** CLI PR #40 commits `1bdda0a`, `801aa49`, `9022c2f` and `083cab9` change nested YAML kit fields to pointers and map only present objects into SDK pointers. The parser accepts passthrough OAuth without sentinels and preserves nil through conversion. A same-version Docker `sbx v0.50.1` offline kit-validation probe confirms passthrough without sentinels and passthrough with empty sentinels/responseFields are accepted, while empty `credentialFile` and empty `tokenEndpoint` are rejected; raw `/tmp/docker-sbx-oauth-optional-presence-20261105.log`, SHA-256 `e0a82d322f9a56b4beea418853bad260c76e448ca9cd541008e3eeafd32a3f83`. Added decode/conversion tests cover absent versus explicitly empty messages and reject empty credential-file and token-endpoint objects. Full CLI race suite, vet, and 30-second `FuzzDecode` passed at final head `083cab9` using a temporary modfile mapping SDK/API to their feature PR worktrees. Race raw `/tmp/rheic-cli-pr40-oauth-presence-final-race-20261105.log`, SHA-256 `64e397138137a891eb71f430a3bf19e1b839cae18c3c84786a887238e8bb93ed`; fuzz raw `/tmp/rheic-cli-pr40-oauth-presence-fuzz-20261105.log`, SHA-256 `36770219a6d8706c97d228bdd3ac2c7075c1adfc5e0ab078cb47b521f670f49d` (495,882 executions, no failure). Linux/amd64 build, Windows/amd64 package cross-compilation/tests, and macOS/arm64 build passed; raw outputs `/tmp/rheic-cli-pr40-optional-linux-20261105.log`, `/tmp/rheic-cli-pr40-optional-windows-20261105.log`, `/tmp/rheic-cli-pr40-optional-darwin-20261105.log` (empty successful build logs hash to SHA-256 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`; Windows output hash `a4c2dc63a86a3513bf50e2f58d45f2868f7c8572de590a4f445ade8b59171b18`). Latest CI run `42033099108` at `083cab9` fails during dependency resolution because SDK `v0.0.15` is unpublished (`unknown revision`); Format passed. Earlier run `42032393258` at `9022c2f` had the same dependency blocker. Strict lint after these changes remains unverified.


**OAuth and registry PR gate recheck — 2026-11-05.** SDK PR [#13](https://github.com/rheic/sandboxes-go-sdk/pull/13) is now at `58e4d56` (optional `SecretCreator`, backward-compatibility test, bufconn RPC/AlreadyExists test, changelog). CLI PR [#40](https://github.com/rheic/sandboxes-cli/pull/40) is at `35fd541` and uses that optional capability. Combined full local verification, including both race suites, vet, strict lint (0 issues), govulncheck (none), and Windows/amd64 builds: `/tmp/rheic-oauth-interface-final2-20261105.log`, SHA-256 `2d712fd3e440091ba7cae411370edb40188ee8d231382f5fae88c277c1fc81cb`. Local module graphs resolve API/SDK v0.0.15 only via temporary worktree mappings. `go mod tidy -diff` confirms the downstream manifests still need the real v0.0.15 checksums and API indirect-version update after publication; no guessed sums or replacements were committed. SDK CI run `42015033728` and CLI CI run `42013943111` fail on unpublished dependency revisions/missing sums; Format passes. API PR [#13](https://github.com/rheic/sandboxes-api/pull/13) remains all-green at run `41934593469`, but has no formal review. Runtime PR [#28](https://github.com/rheic/sandboxes-runtime/pull/28) and daemon PRs [#41](https://github.com/rheic/sandboxes-daemon/pull/41)/[#42](https://github.com/rheic/sandboxes-daemon/pull/42) also have green CI; #42 is stacked on #41, and these security-sensitive PRs have no formal review. No merge/tag is made pending independent review and dependency publication.


**Temporary module graph/SBOM evidence — 2026-11-05.** With local-only API/SDK worktree mappings, `go list -m all` and CycloneDX generation succeeded for SDK and CLI. `go mod tidy -diff` reports expected tag-dependent drift: old v0.0.14 checksums must be replaced with the actual public v0.0.15 checksums, and CLI's API indirect requirement must advance to v0.0.15. Those cannot be calculated from a local replace and must be generated after the API/SDK tags exist. Both SBOM commands warned that no git version reference was available in the temporary worktrees; they exited 0, so this is local inventory evidence, not CI attestations. Raw log `/tmp/rheic-module-tidy-sbom-final-20261105.log`, SHA-256 `5ce80c2bb925d3063905f2350b5bfe238ed1b6397a0aa012e2a4fd5343b6879f`; SBOM files are `/tmp/rheic-sdk-interface-sbom-20261105.json` and `/tmp/rheic-cli-interface-sbom-20261105.json`.


**OAuth metadata downgrade guard — 2026-11-05.** Contract review found that a daemon generated from API v0.0.14 can ignore the new protobuf OAuth metadata field while successfully processing `Create`. SDK commit `e9a8459` now queries `GetVersion` before any OAuth-bearing `Create`, requires API version >=0.0.15, and fails closed when the version is old, malformed, or unavailable. Bufconn tests prove the older daemon receives no Create request; version parsing tests cover prerelease/malformed values. README/API docs now describe this guard and the remaining requirement that daemons with the newer API still reject unsupported runtime declarations. Local SDK+CLI race/static/vulnerability checks and Windows/amd64 builds pass; raw log `/tmp/rheic-oauth-api-version-guard-final-20261105.log`, SHA-256 `06daeb9aa4aeea71bbf572b86093312a53c225cfa5a48da4946d4c0169e7cd81`. SDK PR #13 head `e9a8459`; CI run `42017000370` has Format green and dependency-dependent jobs failing on unpublished API v0.0.15/missing sums. No new independent review has arrived. This prevents common SDK downgrade behavior but is not an independent security review and cannot constrain direct protobuf callers.

**Multi-route proxy self-review recheck — 2026-11-05.** Read through the daemon PR #41/#42 route lifecycle, request authentication, credential injection, revocation, socket ownership, and response/request bounds. The route key is host-selected, helper tokens are per-route and constant-time checked, inbound auth and proxy-auth headers are removed before injection, and route revocation cancels in-flight request contexts. A fresh `go test -race -count=1 ./internal/secretproxy ./internal/service` on the PR #42 branch passed; raw output `/tmp/rheic-daemon-proxy-selfreview-20261105.log`, SHA-256 `47394dbcfb691a0421597c6ac60478a03f717a67cd4ca735385b3746c146e866`. This was an internal self-review, not the required independent security review; no confirmed authorization bypass was found in this pass. The route-set update path intentionally rejects changed configurations and requires sandbox restart; do not interpret this review or targeted test as production qualification. PR #41/#42 remain gated on independent review and owned-VM runtime comparison.

**Secret-reference injection-path security gate — 2026-11-05.** Cross-checking daemon `exec` against decision D4b found that the existing whole-value `${secret:service}` implementation resolves the host-vault value and sends it as a guest process environment entry (`internal/service/exec.go:239-258`); daemon README also documents this behavior. D4b explicitly rejects env/argv injection and selects host proxy/MCP. This is a real policy/implementation mismatch and means D4b/P-04 cannot be marked complete. The current multi-route PR does not introduce this path, but its overall security review must account for it. No implementation change was made because disabling or redesigning a public secret-delivery contract is a security-contract change requiring an explicit product decision under AGENTS.md. Required follow-up: decide whether `${secret:...}` is withdrawn/disabled (fail closed) or D4b is formally revised with an accepted threat model and guest-isolation guarantees; document user-visible migration before claiming production parity.

**Runtime multi-route self-review — 2026-11-05.** Read current runtime PR #28 head `402b671` for route argument parsing, host/port validation, helper argument construction, and legacy-route compatibility. Arguments are passed as distinct argv entries (no shell), and routes enforce unique service names/ports, bounded count, valid service identifiers and host characters, and guest ports >=1024. Fresh `go test -race -count=1 ./ctr` passed; raw output `/tmp/rheic-runtime-proxy-pr28-selfreview-20261105.log`, SHA-256 `391101b1edbad705ef9f00a7b53336c8c3649c7b1a08e8d4fcce6a14f59562b3`. This is a local self-review only; no owned VM runtime parity or independent security review was performed, so PR #28/M7 remain gated.

**Docker Hub forward-broker self-review — 2026-11-05.** Bounded read-through of current daemon PR #42 reviewed the TLS SNI/Host binding, allowed Docker Hub authorities, repository/action token grants, exact upload-session Location binding, IP-pinned registry transports, upload/body bounds, and response-header allowlist. A fresh `go test -race -count=1 ./internal/registrycredentials` passed; raw output `/tmp/rheic-daemon-registry-selfreview-20261105.log`, SHA-256 `e7ee9d9995412bcf979c05d4748abc2dd62daa3a9a49153903d3d990cf5ea1a4`. Standalone `FuzzClassifyTokenError` also passed with 52,009 executions (`/tmp/rheic-daemon-registry-branch-oauth-fuzz-20261105.log`, SHA-256 `1833590bbf41dddc142fd0d570650f3d314ffbe953712f19b8952d2f2105cdb1`). This limited internal pass found no confirmed credential or authorization leak; a separate direct-CDN operation-scope question is recorded above. These are not an exhaustive audit, independent review, or owned-VM/Docker runtime validation. PR #42 remains blocked on those gates.

**Create-only secret gate canonicalization — 2026-11-05.** Security review of the local daemon OAuth/API-v0.0.15 feature branch found that `CreateServiceSecret` keyed its in-process atomic gate with the raw service/scope/sandbox strings, while `servicesecrets.Store` trims and lowercases them before selecting the host-vault account. Concurrent direct RPCs using equivalent inputs such as `openai` and ` OPENAI ` could therefore perform two successful create-only checks against the same canonical vault entry. Fixed by canonicalizing service/scope/sandbox identity before acquiring the gate. Added a deterministic barrier-vault race regression test for the case-folded service alias. Commit `a8d2bd2` is local on the OAuth feature branch; full daemon race suite passed with the local API/SDK workspace (raw `/tmp/rheic-daemon-secret-create-normalized-gate-20261105.log`, SHA-256 `da6efd2cd8c886556cc15d38d6c43125fa0819f31b48cc514e19e094b21792f9`), `go vet` passed, strict lint 0 issues, and `govulncheck` found no vulnerabilities. This feature branch is behind the latest registry PR head and depends on unpublished API v0.0.15, so the fix is not yet pushed as a reviewable standalone PR; rebase after the prerequisite PRs are reviewed/merged and rerun tagged CI.

**OAuth PR integration checkpoint — 2026-11-05.** SDK PR #13 now includes commit `ef49c3d`, which strictly validates SemVer build metadata in the OAuth API-version preflight; local SDK race tests, vet, strict lint, and diff checks pass using a temporary API v0.0.15 workspace. CI run `42018973632` remains blocked before package analysis by unpublished API v0.0.15 (`unknown revision`/missing `go.sum`); Format passes. Rebased the local daemon OAuth feature onto current daemon registry PR #42, resolved multi-route OAuth credential validation, and opened draft PR [#43](https://github.com/rheic/sandboxes-daemon/pull/43) targeting the PR #42 branch. Current daemon head `3c3a65a` passes full workspace race tests, vet, strict lint (0), and govulncheck (none); its CI run `42020116470` reproduces the same unpublished API v0.0.15 dependency blocker. API PR #13 remains all-green but has no formal review; PRs #28, #41, #42, #43 likewise have no reviews yet. No PR was merged or tag created.

**Daemon OAuth PR cross-compilation — 2026-11-05.** Current rebased daemon draft head `3c3a65a` additionally builds for Windows/amd64, Linux/amd64, and Linux/arm64; Windows/amd64 test packages compile successfully with `go test -exec=true -run='^$' ./...`. Raw output `/tmp/rheic-daemon-oauth-current-cross-20261105.log`, SHA-256 `a08e3293417aa073733d47d9f5d3cb7ea59c777bb11dc5dc3e812a903e71ff57`. This is compile-only evidence, not Windows runtime or WHP VM validation. Draft PR #43 CI fails at dependency setup/typecheck because API v0.0.15 is not published; Format and Fuzz Smoke pass. No source lint failure was found in CI—the lint typecheck also stops at the missing API checksum.

**SDK OAuth version parser follow-up — 2026-11-05.** SDK PR #13 is now at `166f0c3`. The API-version parser rejects malformed build metadata while accepting valid hyphenated build identifiers; local full race tests, vet, strict lint (0 issues), and diff checks pass using a temporary API v0.0.15 workspace. Raw race output `/tmp/rheic-sdk-oauth-semver-final-20261105.log`, SHA-256 `876193cfaa1473b42f1bb4a3dee2277dbf76839561d294ab6f2a61cdc458479a`. CI run `42020599060` still stops on the unpublished API v0.0.15 dependency; Format passes. No formal review is recorded.

**SDK OAuth cross-compilation — 2026-11-05.** At SDK PR #13 head `166f0c3`, Windows/amd64 and macOS/arm64 package builds and Windows/amd64 test-package compilation passed using the temporary API v0.0.15 workspace. Raw output `/tmp/rheic-sdk-oauth-semver-cross-20261105.log`, SHA-256 `130fcb5f38437b549545d79ea9d3903cbfeb4cb229f877d4b2bd0da8cdf4487b`. This does not replace standalone CI, which remains blocked until API v0.0.15 is published.

**CLI → SDK → API current-stack verification — 2026-11-05.** Re-ran the complete rebased CLI race suite using the latest SDK head `166f0c3` and local API PR #13 source: all packages passed (`/tmp/rheic-cli-sdk-api-stack-race-20261105.log`, SHA-256 `a240e089ff4e9862ede50ec28bc25e1ba8eefbb15b55bae70e9974cab917e6f5`). CLI vet passed, strict lint reported 0 issues, govulncheck found no vulnerabilities, Windows/amd64 and macOS/arm64 builds passed, `git diff --check` passed, and committed `go.mod/go.sum` remained unchanged. This workspace-only result does not establish standalone CI: CLI PR #40 still needs the published SDK/API v0.0.15 tags, and no PR review has been recorded.

**Atomic secret race fixture stability — 2026-11-05.** Increased the barrier test's scheduling window from 100 ms to 500 ms so the negative-control alias calls can reliably reach the fake vault on loaded CI runners. Five consecutive race-enabled runs passed. Commit `9afa53d` is pushed to draft daemon PR #43; its GitHub CI is rerunning and remains subject to the API v0.0.15 dependency gate.

**Daemon OAuth PR #43 dependency-gate result — 2026-11-05.** CI run `42021310933` on head `9afa53d` completed with Format and Fuzz Smoke green; build, test, vet, lint, Windows jobs, SBOM, vulnerability, module tidy, and dependency jobs stop because API v0.0.15 is not published (`unknown revision` and missing `go.sum`). No source-level lint or compile diagnostic was reached. Local full workspace checks and cross-compiles remain the available evidence until API PR #13 is reviewed/tagged.

**Docker account logout failure-ordering review — 2026-11-05.** In the local daemon OAuth branch, `LogoutAccount` for the Docker device provider (`RevokeEndpoint` without a `RevokeToken` callback) calls the provider before local cleanup. If revocation fails, the refresh token, PAT, fingerprint, and active registry credentials remain for retry; the function currently returns `removed=true` with `ErrOAuthRevocationFailed`, whose text says credentials were already removed locally. The existing `TestDeviceAccountLoginStoresAndLogoutRevokesHostTokens` codifies the retained-state behavior, so this is an explicit implementation choice with inconsistent status/error reporting, not an untested edge. Docker's public [`sbx logout` reference](https://docs.docker.com/reference/cli/sbx/logout/) says logout signs out but does not specify provider-outage ordering. No change made pending the product/security decision: local-first cleanup with partial-revocation reporting, or provider-first retry with corrected `removed=false`/error semantics and parity evidence.

**OAuth revocation error wording correction — 2026-11-05.** Daemon OAuth PR #43 (`752248b`) now uses the state-neutral message `OAuth provider revocation failed`: OpenAI logout clears local tokens before contacting the provider, while Docker logout retains its local OAuth/PAT state on provider failure so the user can retry. A regression asserts the retryable Docker state remains present and the error no longer falsely says credentials were removed. `go test -race -count=1 ./internal/service` passed with a temporary `-modfile` mapping to the API PR worktree; raw `/tmp/rheic-daemon-oauth-errorword-race-20261105.log`, SHA-256 `a298a41869f949b6e83a8fbb7d8478e2d5ceb07bd9756e1bbce94e543cde9e6f`. The behavior/order is unchanged. The service still returns `removed=true` with an error on the provider-first path; its RPC returns a failure and does not expose that bool. Correcting the bool/failure ordering is a separate public/security behavior decision and remains open. Latest PR CI run `42029734786` was in progress at the time of this entry; prior runs are blocked by the unpublished API `v0.0.15` dependency. Independent review remains required.

**Docker credential-boundary reference — 2026-11-05.** Current Docker [`Manage credentials`](https://docs.docker.com/ai/sandboxes/configuration/credentials/) documentation says proxy-managed credentials are looked up on the host, the host overwrites the auth header, and the real value never enters the sandbox; it also advises against manually setting API keys in the sandbox. This corroborates the existing D4b host-proxy decision and confirms `${secret:service}` guest-environment expansion is incompatible with the stated Docker parity/security boundary. The implementation change remains pending the explicit decision requested above.

**Docker OAuth partial-login cleanup regression — 2026-11-05.** Daemon PR #43 now includes commit `42b73ca`, which injects a synthetic keychain failure on the second registry-scope write after device OAuth and PAT creation. The regression verifies the first scoped credential is owned by the OAuth fingerprint and that logout removes it along with the OAuth token and fingerprint while leaving the failed scope absent. Full workspace `go test -race ./...` passed (`/tmp/rheic-daemon-oauth-partial-cleanup-race-20261105.log`, SHA-256 `77b5b70d43b94a25f4a5a43609cc923a01d23ef2f7eb345c998588a48786d112`); Windows/amd64 test packages compile and Linux/amd64 + Linux/arm64 builds pass (`/tmp/rheic-daemon-oauth-partial-cleanup-cross-20261105.log`, SHA-256 `fb02204d4314077e0c40239a702cec3eade59d07cc587cb76d055250326a234c`). `go vet`, strict `golangci-lint config verify`/`run` (0 issues), `govulncheck` (no vulnerabilities), and `git diff --check` passed with a temporary local API v0.0.15 workspace. This is synthetic local evidence only. PR #43 CI still needs the API v0.0.15 publication, and independent review, Docker logout failure-ordering decision, D4b resolution, and VM runtime validation remain open.

**Registry broker direct-CDN scope finding — 2026-11-05.** Review of daemon PR #42 found that `serveBlobRedirectRequest` forwards any GET/HEAD path sent to `production.cloudfront.docker.com` without requiring a preceding authorized Docker Hub blob redirect or binding the request to an issued URL. A synthetic package-level negative control sent `/arbitrary/object?sig=synthetic` directly, with no registry session or redirect, and the broker forwarded it successfully (`go test -race -run '^TestReviewEvidenceCloudFrontRequestWithoutRegistrySession$'`; raw `/tmp/rheic-registry-unbound-cloudfront-review-20261105.log`, SHA-256 `7bb07fd3471e7714079b16fdb552f0658b59ee3dc0af98919958513c0e2e0f4d`). The temporary reproducer was removed after the run; no network or real credentials were used. This demonstrates an operation-level scope gap for an already allowlisted CDN hostname, not a proven general egress-policy bypass. The production transport still pins that hostname and checks resolved addresses against the sandbox egress policy; this test does not demonstrate access to private data or credential leakage. Keep the security review open until an independent reviewer confirms whether direct CDN GET/HEAD is intended. If only registry-authorized blob fetches are intended, bind exact issued URLs to the requesting sandbox with bounded expiry and explicit replay/use semantics while preserving valid Docker Hub pulls. Validate both the positive pull path and negative direct-CDN control.

**Docker account CLI help parity — 2026-11-05.** CLI PR #40 now includes commits `2baad58`, `d33a3a3`, and `86cb59b`: login/logout help follows Docker's description/examples/long-flag layout, `logout` documents stopping local sandboxes, `-f` aliases `--force`, shell completions include both force spellings, and both `--help`/`-h` spellings are covered. Same-platform help-only comparison: Docker/Rheic login output hashes `4317a9e76b9bac459b1f94e89b6f473c6faf839d69b2909e783c29057f2a0230` / `2bdceef91cfccacbd66e86df661f1726727825e5eccb32e190bc6a4f51fc3b30`, and Docker/Rheic logout hashes `9e5e0b39dd850b26f2f83b22c13fb2de9924a99d56082a87bd28ab3fadefeb24` / `0a416a15f2b5c79bd3f2783e9a3fdaa1f73c5a4c43b845466f261e567aaa9457`; final raw Rheic outputs are `/tmp/rheic-login-help-final-20261105.log` and `/tmp/rheic-logout-help-final-20261105.log`. Focused CLI race tests and latest full `go test -race ./...` passed (`/tmp/rheic-cli-account-help-final2-race-20261105.log`, SHA-256 `3969e6587fdca1f7d08b802085983bb45624f111a8773b2a8a3965bb63fc8a86`); `FuzzDecode` ran 30 seconds with 493,439 executions and no failure (`/tmp/rheic-cli-account-help-fuzz-20261105.log`, SHA-256 `69a36740c3106be050ceafecf65d322285901cb1b23f3ae3831e02cf8dce31ee`); vet, strict lint (0), govulncheck, Windows/amd64, Linux/amd64, Linux/arm64, and macOS/arm64 builds passed (`/tmp/rheic-cli-account-help-final-cross-20261105.log`, SHA-256 `e599644aeb6396114f680cbef07862a59f6e56086c795a935415db8ac375fb1e`), as did diff checks. No credential or sandbox was accessed. Latest CLI PR CI run `42027938670` fails on unpublished SDK `v0.0.15` (`unknown revision` / missing go.sum); Format passes.

**API/SDK publication and dependent PR status — 2026-11-05.** API PR [#13](https://github.com/rheic/sandboxes-api/pull/13) merged at `a660fcb` with all 10 CI checks green; API tag `v0.0.15` is published. SDK PR [#13](https://github.com/rheic/sandboxes-go-sdk/pull/13) merged at `80657dd`; standalone CI passed all 11 jobs, and SDK tag/release `v0.0.15` is published at https://github.com/rheic/sandboxes-go-sdk/releases/tag/v0.0.15. Both module versions resolve through proxy.golang.org. CLI PR [#40](https://github.com/rheic/sandboxes-cli/pull/40) merged at `eb5eb1e`; its standalone Linux/macOS/Windows, race, vet, lint, vulnerability and SBOM CI passed, as did main CI run `42060514835`. Daemon PRs [#41](https://github.com/rheic/sandboxes-daemon/pull/41), [#42](https://github.com/rheic/sandboxes-daemon/pull/42), and [#43](https://github.com/rheic/sandboxes-daemon/pull/43) merged at `14dde83`, `193cf21`, and `5fcb171`; branch CI passed for each latest head. Main CI runs `42062156336` (#41) and `42063100276` (#42) passed; run `42063732655` for #43 passed all required checks. No daemon release tag is proposed.

**P-04 registry broker security follow-up — 2026-11-05.** The unbound direct-CDN request finding recorded above is fixed in daemon PR [#42](https://github.com/rheic/sandboxes-daemon/pull/42), commit `4a3f236`: the broker stores only validated Docker Hub-issued CDN URLs for the same sandbox, keyed by exact URL, with a 15-minute lifetime, bounded session count, and 16-use retry budget. Guest requests with an unissued path, altered query, untrusted host, or expired grant fail closed. New positive/negative tests cover exact URL matching, expiry and use exhaustion. Standalone daemon race tests, vet, build, strict lint (0 issues), govulncheck, tidy diff and whitespace checks passed. Security-fix CI run `42061935983` passed all checks at the fix head, and updated-head CI run `42062312226` passed all checks after synchronizing with `main`. PR #42 merged at `193cf21`; main CI run `42063100276` passed. This is remediation evidence, not an independent security review. Owned-VM private-image pull/push, independent review, broader Docker parity and M7 gates remain open. PR #43 (OpenAI OAuth) is merged at `5fcb171` after green CI run `42063154896`; generic kit OAuth remains explicitly rejected. Latest `main` CI run `42063732655` passed all required checks. No M7 or release-completion claim is made.

**Service proxy and credential mutation security review — 2026-11-05.** Review of the merged service-secret and OpenAI OAuth proxy paths found that request-time egress authorization checked the hostname, but the proxy did not apply CIDR rules to the DNS-resolved destination before dialing. A sandbox allowing `api.openai.com` while denying the resolved address range could therefore bypass its CIDR deny rule on this credential-bearing route. The fix authorizes every resolved public address against the combined domain/IP policy, pins the actual dial to that checked address, rejects on policy errors, and disables keepalive reuse for policy-aware transports. A second finding was that concurrent `SetServiceSecret` and `RemoveServiceSecret` used different/no gates; raw/case/whitespace aliases could allow a successful remove to race a write and leave an active credential. Both operations now share a canonical gate through vault, proxy, and index updates. Regression tests include deny/allow controls and a deterministic blocked-vault race. Fresh standalone daemon `go test -race -count=1 ./...`, Windows/amd64 test-package compile, vet, strict lint (0 issues), govulncheck (no findings), gofmt, tidy-diff and whitespace checks pass. Changes are on daemon branch `fix/P-04-service-proxy-ip-policy`; PR/independent review and CI are pending. This does not resolve the separate D4b finding: `${secret:service}` still places the value in the guest process environment; no contract change was made pending the owner decision already recorded above. M7 remains open.

**Service proxy security fix CI — 2026-11-05.** Daemon PR [#44](https://github.com/rheic/sandboxes-daemon/pull/44), head `6f81409`, has green CI run `42068135189`: dependencies, build, race tests, vet, format, strict lint, Windows build/tests, fuzz smoke, vulnerability scan, SBOM and module tidy all passed; the optional attest job was skipped. The matching fresh local checks also passed. PR is open with no review submitted, so it is not merged. Independent review and the D4b secret-in-environment product decision remain outstanding; no release/M7 claim is made.

**D4b guest-visible secret reference removal — 2026-11-05.** The accepted decision table already selects host proxy/MCP and prohibits env/argv delivery. Implemented the missing enforcement rather than revising that contract: daemon rejects `${secret:service}` on Create and Exec before runtime activity, and CLI rejects it from `run`, `exec`, and env files before daemon connection; the previous silent create-time stripping was removed. Added deny tests for direct and embedded refs while ordinary values and supported `${proxy:...}` tests remain intact. Updated daemon/CLI READMEs, bilingual credentials docs, P-04/P-38 status, and marked the 2026-11-01 parity snapshot historical. Daemon change is in PR [#44](https://github.com/rheic/sandboxes-daemon/pull/44) at `a074358`; CLI change is in PR [#41](https://github.com/rheic/sandboxes-cli/pull/41) at `aa9729f`. Local full daemon and CLI race/static checks pass; daemon Windows test compile, CLI Windows test compile and macOS/arm64 build pass; strict bilingual MkDocs build passes. Latest daemon CI run `42070444863` and CLI CI run `42070585187` are still running. Neither PR has a review; no merge/release is claimed. M7 and independent security review remain open.

**D4b enforcement CI checkpoint — 2026-11-05.** Both PRs are green on their latest heads: daemon #44 `a074358` / CI `42070444863`, and CLI #41 `aa9729f` / CI `42070585187`; all required build/test/race/vet/lint/Windows/fuzz/supply-chain jobs passed, optional attest was skipped. Local daemon+CLI race/static checks, daemon and CLI Windows test-package compiles, CLI macOS/arm64 build, and strict bilingual docs build passed. The host-only secret boundary is now enforced in the pending PR branches, but the PRs remain unmerged because neither has a submitted review. Independent security review, owned-VM proxy acceptance, and M7 gates remain open.

**Canonical secret removal and rollback security follow-up — 2026-11-05.** Extended daemon PR #44 after a second pass found two vault/index consistency gaps: an SQLite index failure during overwrite could delete the prior keychain value, and `RemoveServiceSecret` passed raw scope/sandbox aliases into proxy revocation and index deletion even though the vault normalized them (empty scope is global). Set now restores the prior value on index failure, revokes proxy routes if restoration fails, and reports all rollback errors. Remove canonicalizes inputs and continues route/index cleanup when retrying a stale index whose vault value is already gone. Synthetic tests use an injected SQLite trigger and a stale-index setup. Commit `b6af493` is pushed; current CI `42072978377` is running. Latest CLI PR #41 CI `42070585187` is green. Merge rule in this workspace's AGENTS.md now permits either a review or explicit written project-owner approval; your approval for a specific PR is still pending. No PR merged.

**Service secret rollback fail-closed and Windows CI recheck — 2026-11-05.** A further fault-injection pass covered simultaneous SQLite index and keychain restore failures. Daemon commit `78eedfd` now deletes the uncertain credential as a fallback, clears the index where possible, and revokes active proxy routes; the synthetic regression verifies the vault item and route are gone. Windows CI initially found Unix-socket assumptions in two new tests; commit `1405a75` scopes the socket lifecycle cases to supported platforms while preserving canonical index cleanup coverage on Windows. Latest daemon PR #44 head `78eedfd` CI run `42074796088` is green across build, tests/race, Windows build/tests, vet, strict lint, fuzz smoke, vulnerability, SBOM and module tidy; optional attest skipped. CLI PR #41 head `aa9729f` CI `42070585187` is green across all required jobs. Fresh local daemon race/static/Windows compile and 30-second OAuth error-classifier fuzz passed; CLI race/static, Windows compile, macOS/arm64 build and bilingual docs build passed. Both PRs remain open and unmerged pending the specific written owner approval described in AGENTS.md. Independent security review and owned-VM proxy acceptance remain M7 gates.

**P-04 security self-review recheck — 2026-11-05.** Re-read the complete current diff for daemon PR #44 and CLI PR #41, including service proxy DNS/policy authorization, vault/index rollback and deletion ordering, canonical credential gates, guest env validation, and test failure paths. Confirmed that DNS answers are unwrapped before policy checks, non-public answers are rejected, each remaining IP is authorized before the dial is pinned to it, and policy-aware transports disable keep-alives. No additional confirmed issue was found in this bounded pass. Fresh focused race suites passed: daemon `./internal/service ./internal/secretproxy ./internal/servicesecrets`, CLI `./internal/command`. This is an internal self-review only, not independent security review, full system validation, or M7 sign-off. PR #44/#41 remain open with green CI and clean merge state; there is no written approval identifying either PR, so neither was merged.

**Approved P-04 merge train — 2026-11-05.** The owner explicitly instructed merging all open Rheic PRs after green CI. Runtime PR #28 merged first at `b027665` (multi-service proxy routes); its post-merge main CI run `42079747812` passed. Daemon PR #44 merged at `96ca84f`; CLI PR #41 merged at `4c67cd4`. Their required PR checks were green before merge, and post-merge main CI runs `42079977466` (daemon) and `42080000954` (CLI) both completed successfully, including Windows jobs, race tests, strict lint, vulnerability scans and SBOM. No releases/tags were created. This closes only the merge/CI checkpoint: no independent security review or same-platform `sbx` runtime acceptance is claimed; M7 remains open.

**Post-merge credentials surface comparison — 2026-11-05.** Built `rsbx` from the merged CLI #41 head (`aa9729f`; binary SHA-256 `636d66e668be47171f4624d274420149ecb9e113a0da0fdb15486e344fcb5aec`) and captured read-only help beside installed `sbx v0.50.1` (`ddb0268…`). Docker advertises `secret set --ref/--command/--refresh/--no-verify/--show-error`, registry options on the same command, and custom-secret placeholder substitution for selected hosts. Rheic currently fails closed for dynamic sources and `secret set-custom`. Raw help hashes and exact behavior differences are recorded in `docs/REVERSE-ENGINEERING.md`; outputs are under `/private/tmp/*-20261105.log`. This is CLI-surface comparison only, not runtime parity. Next P-04 slice is the dynamic credential source/lifecycle design; arbitrary host commands require isolated cwd/env, output limits, deadline and process-tree cleanup before they can be enabled. Upstream gvisor-tap-vsock PR #765 remains open, blocked on maintainer review/labels despite passing build checks; it is outside Rheic repositories and was not merged.

**P-04 fixed-provider `--ref` implementation checkpoint — 2026-11-05.** Started clean API, SDK, daemon and CLI worktrees on `feature/P-04-dynamic-secret-refs` from each module's current remote main. API and SDK contracts are bumped to v0.0.16; daemon/CLI consume those module versions. Added source envelope storage in the host keychain, fixed `op read` and AWS Secrets Manager CLI invocations without a shell, reference validation, `--refresh` duration/`on-demand`, cache bounds, temporary working directory, reduced environment, timeout/output limits, and process cleanup. Source values resolve on the host during initial verification and when an authenticated proxy route needs a credential; verification output is discarded, the source envelope is not sent to the guest, and resolved values stay out of guest state. Static overwrites clear any dynamic resolver callback. Local API, SDK, daemon and CLI builds passed; daemon macOS/arm64 and Windows/amd64 builds passed; API/SDK/CLI vet and strict lint passed; daemon vet and strict lint passed. These checks used temporary workspaces because new API/SDK tags are not published. No tests were added or run, no real provider credential was accessed, and no live VM or Windows runtime probe was performed. This is implementation/build evidence only: branches are not published, no CI/review/security review exists, and Docker behavior parity is unknown. `--command`, source lifecycle test coverage, owned-VM proxy acceptance, output/error comparison, OAuth providers and M7 remain open. Upstream gvisor-tap-vsock PR #765 is outside this implementation.

**P-04 host command source and IDE workspace follow-up — 2026-11-06.** Extended the same local API/SDK/daemon/CLI worktrees so `SecretSource` carries either a validated provider reference or an explicitly opted-in host shell command, plus `OP_ACCOUNT`/`AWS_PROFILE` captured by the CLI for reference resolution. `--command` uses `/bin/sh -c` on macOS/Linux and `cmd.exe /d /s /c` on Windows; all sources keep the existing 30s timeout, 8 KiB stdout/4 KiB stderr bounds, fresh temp cwd, allowlisted environment and cache/on-demand policy. Windows uses a suspended child assigned to a kill-on-close Job Object before resuming its primary thread. TUI was launched from the final CLI build in an interactive PTY, rendered the brand/dashboard and daemon-unavailable state (expected: no daemon/socket is running), and exited with status 0 on `q`; raw PTY log `/tmp/rheic-p04-tui-pty-20261106.log` SHA-256 `67d7b8368f9507bc48494bfce94b5e8525faff0587290d7ce2515ccec1f60325`; it did not mutate sandbox state. `secret set --help` now includes both service/dynamic-source and currently supported registry options, and explicitly calls out the unsupported cross-host auth endpoint. Read-only help comparison against pinned `sbx v0.50.1` confirms that both expose `--ref/--command/--refresh/--no-verify/--show-error` and registry scope flags; `sbx` additionally supports `--registry-auth-endpoint`, still open here. Raw help hashes: sbx `16751cdcb2705c2c990a37a095f792961091c217ee1700a5159dc07e8d797110`, local CLI `c51d3579f1d950eb15738bc6edb4012259e377efcdf70ee901f9ecc1bc6657ea` (`/tmp/{sbx,rsbx}-secret-set-help-20261106.log`). IDE diagnosis: JetBrains GoLand 2025.3 had Go 1.27.3 configured and recognized `modules/go.work`, but daemon resolution used the stale local API module and failed on missing RPCs. Updated the ignored local `modules/go.work` to use current API/SDK/daemon/CLI worktrees and local versioned workspace replacements; GoLand's subsequent `go list -m -json all` returned 0, `gopls check` reports no diagnostics in the touched daemon/CLI files, and `go build ./...` succeeds in all eight workspace modules. `./docs/site/dev.sh check` renders English and Russian pages successfully (raw log `/tmp/rheic-docs-check-20261106.log`, SHA-256 `5e4c3aea388a0d45f67f055cbb1fe5d1c76dd038e257c24f0dbc928b5fd44824`). Standalone `go mod tidy -diff` remains blocked because API/SDK v0.0.16 tags are not published (`unknown revision`). API/SDK/daemon/CLI `make check lint vuln build` pass; govulncheck reports no vulnerabilities in all four; daemon Linux/amd64 and Windows/amd64 cross-builds plus resolver test-package compiles pass; the Windows environment-allowlist test is cross-compiled only, not executed on Windows. Static logs: API/SDK/daemon SHA-256 `ed08811d82bd354b0b19cf9c748309c55319b9c21f6aa8c8b28ec8a7107adb17`; CLI `1c9db05bceb60549e06c683229c3a41a64a74bc85f2cce54f65a29129a76598c` (log files `/tmp/rheic-p04-dynamic-secret-{api,sdk,daemon,cli}-static-20261106.log). `buf generate` leaves generated files unchanged. Added tests verify resolver output limits, filtered environment/fresh cwd, host-command help warning, cache modes, cancellation and proxy routing. Fresh full race suites pass (API 4 packages, SHA-256 `47a43ddf8abe27bb1787432ccc6b1c7c9b7fbfedea950199700fc2e77f16fb16`; SDK 1, `e2731833ebe7bed7746a22e9d50b18cafa24c20007c7e65aeb362adca30b366e`; daemon 12, `148748f7a4ba0d66d24b846b3f3d4ea8e232cd2b540af1cf9e26ea596899c4d5`; CLI 6, `a7eefe49474ace483007701ff4fd5c012a179e908d79942ad5212b8da9eae760`). Fresh 30-second fuzz runs passed: decode source 7,787,822 executions (SHA-256 `a048cc71a8aeadbb0ad97c0acc8750d101b9ab6810dbbb17d36e027b5573fcfe`) and validate reference 6,995,369 (SHA-256 `2300b7199c10f11af5d8857a7bd0d83f36e2fe09af0d931acb27813f7c81c1d4`). Raw logs are in `/tmp/rheic-p04-{dynamic-secret-{api,sdk,daemon,cli}-race,decode-fuzz,reference-fuzz}-20261106.log`. No real provider credential/keychain item was accessed; command execution was only via synthetic unit fixtures. API contract commit `2d87a5d` is pushed in PR [#14](https://github.com/rheic/sandboxes-api/pull/14); its CI run `42110026151` passed all 10 jobs; the PR has no review yet. Open-PR inventory across all eight modules found only API #14; no other PRs are waiting. SDK/daemon/CLI commits `7520bc4`, `8b09cdd`, and `dd5955c` remain local because standalone CI needs the API v0.0.16 tag. No merge/tag was made. Windows runtime, owned-VM proxy acceptance, `sbx` behavior parity and independent review remain open.

**P-05 agent access implementation — 2026-11-06 (local CLI feature branch, not released).** Compared installed Docker `sbx v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4` (binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`): its run help lists Claude, Codex, Copilot, Cursor, Devin, Docker Agent, Droid, Gemini, Kiro, OpenCode, and Shell. CLI worktree `modules/.worktrees/sandboxes-cli-agent-availability`, branch `feature/P-05-agent-availability` based on local OAuth CLI commit `36e3957`, now maps all eleven built-ins to Docker template images pinned by SHA-256 manifest digest, selects the dedicated guest Docker profile, and exposes `rsbx agents list`. All eleven remain `preview` (launchable) until provider authentication, image/runtime startup, nested Docker, stop/start, cleanup, licensing/SBOM and independent security acceptance pass. Rheic `kimi`/`dsh` extensions remain separate; `cline` remains unsupported. `run` now follows the documented Docker rule that a first flag after `--` extends default args while a bare subcommand/prompt replaces them; exact default-command parity against v0.50.1 remains unverified because its run help does not show per-agent argv and no sandbox was started. Official image manifests for all eleven advertise linux/amd64 and linux/arm64; ARM64 configs identify user `agent`, workdir `/home/agent/workspace`, entrypoint `tini --`, and label `com.docker.sandboxes.start-docker=true`. The no-pull OCI/config evidence is `/tmp/rheic-p05-docker-agent-images-20261106.txt`, SHA-256 `9d6fde2e0b35390d37cb8afaa63ec49a67913b90c944877dcfc3df6b1003fc3b`. No Docker image layers were pulled, no sandbox/agent was launched, and no account or credentials were accessed.

The branch adds offline JSON/table agent discovery and tests that every Docker built-in resolves to a digest-pinned image and Docker profile, plus Docker-style argv selection. `GOWORK=/tmp/rheic-agent-go.work go test -race -count=1 ./...`, `go vet ./...`, strict `golangci-lint run ./...` (0 issues), `govulncheck ./...` (no findings), `go build ./cmd/rsbx`, and `gofmt -l .` passed against the local API/SDK OAuth-kit worktrees. `go mod tidy` updated the indirect API requirement from v0.0.14 to v0.0.15. Standalone tagged-module compilation is still blocked by the existing CLI/API/SDK feature-version mismatch; this slice is uncommitted and unpushed. The binary smoke `rsbx agents ls --format table`, `rsbx run --help`, and root help passed without contacting the daemon. Docker docs used for default flag/auth details are current pages, not pinned to sbx v0.50.1; those claims are documented as limits in `docs/REVERSE-ENGINEERING.md`. Owned-VM agent/auth acceptance, exact same-version argv capture, image licensing/SBOM review, and M7 gates remain open.

**P-05 host credential handoff follow-up — 2026-11-06.** The local CLI feature branch now detects a stored host-scoped or matching sandbox-scoped `anthropic` API key for `claude` and supplies only `ANTHROPIC_API_KEY=${proxy:anthropic}`; the daemon's existing fixed Anthropic route performs host-side injection. Explicit `ANTHROPIC_API_KEY`/`ANTHROPIC_BASE_URL` overrides remain untouched. Tests cover secret selection and override behavior. Codex continues to select stored OpenAI API credentials or host OAuth. Gemini now selects a stored Google API key through a new fixed `generativelanguage.googleapis.com` host-proxy route. The route overwrites guest-supplied `x-goog-api-key`, uses the existing per-sandbox token/policy checks, and sets Gemini CLI’s proxy base URL. OpenCode and Docker Agent also select matching stored keys for the daemon-supported OpenAI, Anthropic, Google, Groq, Mistral, OpenRouter and xAI routes; focused tests confirm that only scoped proxy references are placed in guest env and that unrelated sandbox secrets are omitted. Agent-side provider configuration and live requests remain unverified. Offline smoke logs: `/tmp/rheic-p05-agents-list-final-20261106.log` (SHA-256 `da354d01e560ee270e6ed6bfcd76aec74806914e17381e20ddd3572be0eec4c8`) and `/tmp/rheic-p05-run-help-final-20261106.log` (SHA-256 `6089d978107c89cd45bb85a9c632ed5d3eb5451d1b5c6db9e2353c9d150b19dc`). Fresh full CLI race suite passed (raw `/tmp/rheic-p05-cli-race-final-20261106.log`, SHA-256 `966432cc887dd04961a1502e9861fe505c4cffeced624a44070af5a0415a7656`); vet, strict lint (0 issues), build, docs rendering, and govulncheck also passed against local API/SDK feature worktrees. Standalone tagged-module compilation remains blocked by unpublished/mismatched dependency versions. No real credentials or provider account were accessed. This narrows the API-key gap for Claude but is not live VM/provider acceptance. Claude subscription OAuth, Google account/Vertex auth, Cursor/Droid OAuth, Devin host credential relay, and Kiro device-flow host relay; multi-provider live acceptance for Docker Agent/OpenCode, same-version default argv capture, image licensing/SBOM, and independent security review remain blockers. Current Docker credential docs are newer than the pinned v0.50.1 binary and are supplementary research, not v0.50.1 parity evidence.


**P-05 fixed host credential routes — 2026-11-06.** Extended the daemon's fixed-service proxy and the CLI credential preparation for the Docker built-ins. Gemini uses the `google` secret at `generativelanguage.googleapis.com` with `x-goog-api-key` and `GOOGLE_GEMINI_BASE_URL`. Copilot selects the stored `github` token and enables six fixed routes (`api.github.com`, `github.com`, `raw.githubusercontent.com`, `gist.github.com`, `copilot.github.com`, `api.githubcopilot.com`). Cursor selects stored `cursor` API keys for four documented hosts; Droid selects stored `droid` Factory API keys for three documented hosts. Every host has a unique local proxy port and per-route network-policy authorization; aliases resolve credentials from the provider's own vault service, and guest-provided auth headers are replaced at the proxy. Synthetic tests cover route/host/key contracts, alias initialization, scoped-secret selection and Google header overwrite. Docker host/domain docs are current pages and not pinned to v0.50.1, so these host lists are provisional integration contracts requiring runtime confirmation. Daemon and CLI full race suites, vet, strict lint and `go mod tidy -diff` passed. `govulncheck` found daemon's transitive `klauspost/compress v1.20.0` affected by GO-2026-6865; upgraded to fixed v1.20.2 and reran `govulncheck` successfully (no findings). Daemon race log `/tmp/rheic-p05-daemon-race-final2-20261106.log`, SHA-256 `ee98cb189d111fdbf41aab4de625b89d243fdc685a27bd13dd8d592db6559e44`; CLI race log `/tmp/rheic-p05-cli-race-final2-20261106.log`, SHA-256 `ce3019a4dfc34cd0d527cce551238176a207e44b7aedd450e1c9e4cd2578d44f`. No real tokens, provider accounts, or agent sandboxes were used. Remaining blockers: per-agent live VM and exact `sbx v0.50.1` auth/argv comparison; Claude/Cursor/Droid OAuth brokers; Devin host auth relay; Google account/Vertex auth; Kiro device-flow relay (Docker persists auth inside the guest, which conflicts with Rheic host-only secret storage); agent image licenses/SBOM; independent security review; published API/SDK feature tags needed for green standalone CLI CI. The feature worktrees remain uncommitted/unpushed.


**P-05 final local verification — 2026-11-06.** Re-ran after the last CLI/daemon edits. Daemon `GOWORK=off go test -race -count=1 ./...`, `go vet ./...`, `go mod tidy -diff`, `govulncheck ./...` (no vulnerabilities), and `golangci-lint run ./...` passed. CLI race suite passed using the temporary local API/SDK workspace; `go vet`, `go mod tidy -diff`, `govulncheck` (no vulnerabilities), strict lint (0 issues), and `go build ./...` passed. Fresh race logs: daemon `/tmp/rheic-p05-daemon-race-final3-20261106.log`, SHA-256 `9dff758cec123e4e808a67c66686fcb37627d6bfd772cac6c0fcf7a8813fa925`; CLI `/tmp/rheic-p05-cli-race-final3-20261106.log`, SHA-256 `448985f1dd4ce0de42de514e5a85ab1768271d31724de5d494e78ceb120fb208`. `docs/site/dev.sh check` rendered English and Russian successfully. The CLI still cannot be validated as a standalone tagged module until the dependent API/SDK changes are published. No VM/provider login was attempted; all OAuth, live VM, Docker-version-matched agent behavior, SBOM/license acceptance and independent security review blockers remain open. Changes are local and uncommitted.


**P-05 macOS arm64 owned-VM acceptance — 2026-11-06.** Built the guest kernel/rootfs and shim from pinned `containerd/nerdbox` commit `28c86e8e16c62a08079531ebe99e24a7bdad3d62`, applying the checked-in GPT-threshold and proxy-channel patches; built patched gvproxy from pinned `gvisor-tap-vsock` commit `0b0819c174331f5b86d96db3ab7aad7dd126078e`. Local containerd 2.4.2 exposed EROFS snapshotter+differ. Daemon P-05 service acceptance passed on an owned VM: synthetic service key remained placeholder-only in guest env, survived stop/start through host vault, revoke closed the proxy, Delete removed metadata, and the canary was absent from SQLite. Raw `/tmp/rheic-p05-owned-vm-service-final-20261106.log`, SHA-256 `ea437cff54747e2808164439c2532923f24225a0dd8eb426b773517ddbe07abb`. Two-VM vsock acceptance passed: VM A received controlled authenticated responses before/after broker restart, VM B was denied, broker loss/helper termination failed closed, token rotation worked, and secret was absent from guest env/owned host files; raw `/tmp/rheic-p05-owned-vm-vsock-final-20261106.log`, SHA-256 `1e3ee33c40a35b10d5fe1cfb66df1c1c9a278ca4ac5ec5b92e3622efd34f8414`.

**P-05 standalone CLI gate follow-up — 2026-11-06.** Running with `GOWORK=off` exposed two downstream integration defects against the now-published SDK v0.0.15: CLI called create-only storage through the base `SecretService` interface instead of optional `SecretCreator` (`SecretCreation`), and built OAuth metadata using value fields where the SDK intentionally uses pointers to preserve optional protobuf-message presence. Both were corrected in the local CLI feature branch. Fresh `GOWORK=off go test -race -count=1 ./...`, `make check`, strict `make lint` (0 issues), `make vuln` (no vulnerabilities), `go build ./cmd/rsbx`, `go mod tidy -diff`, and `git diff --check` pass. Raw combined output `/tmp/rheic-p05-cli-final-20261106.log`, SHA-256 `a5d0f1a65e8a648739a80d505c6773204fc033c908c3b15bb302c5566cacdbf9`. This closes the local standalone compile/test gap; it does not constitute a tagged release or CI result. Commit `449e5a7` is rebased on current CLI `main`, pushed in [PR #42](https://github.com/rheic/sandboxes-cli/pull/42); all PR CI jobs pass, review is pending. Agent provider/runtime acceptance, licensing/SBOM, parity, and independent review remain open.

**P-05 PR follow-up — 2026-11-06.** Added daemon fixed host-proxy routes for Google, GitHub/Copilot, Cursor, and Factory Droid in [daemon PR #45](https://github.com/rheic/sandboxes-daemon/pull/45), commit `4ed4387`. Fresh standalone daemon race tests, vet, strict lint (0 issues), govulncheck (no vulnerabilities), tidy and diff checks pass; raw output `/tmp/rheic-p05-daemon-final-20261106.log`, SHA-256 `df076c61788cf803346dc5ed66b6a41296e5a20561852361eb21b34f7ff38c3b`. All daemon CI jobs pass (attestation job skipped); the change is security-sensitive and requires independent review before merge. Runtime patch/dependency correction is [runtime PR #29](https://github.com/rheic/sandboxes-runtime/pull/29), commit `af8b544`; full local race/vet/lint/vuln/tidy checks pass (raw `/tmp/rheic-p05-runtime-final-20261106.log`, SHA-256 `8988aa4047cc835e2efe9a69d6d04040ebcc7d6fb73b84ffbfe6195430dfca88`) and all PR CI jobs pass, review pending. Agent documentation was corrected in both languages; the site build passes (raw `/tmp/rheic-docs-final-check-20261106.log`, SHA-256 `5cc3ab03457e570e806d81b95b2e1fb6e313bf8ce1124519b6648fb3ebf8f006`). None of these PRs is merged or released. Remaining plan work includes same-version per-agent auth/runtime comparisons, image licensing/SBOM, other provider OAuth, kits/templates/env/clone, MCP, network policy gaps, durable recovery, cloud/governance, Linux KVM, Windows WHP runtime, and M7 release gates.

**P-05 daemon PR rebase — 2026-11-06.** Rebasing daemon PR #45 onto current `main` exposed no conflicts; updated head is `e893d89784a0e9c4b006a0307390ab48a3f5231c`. Fresh CI run `42188431974` passed build, format, fuzz smoke, lint, module tidy, SBOM, tests, vet, vulnerability, Windows build, and Windows tests; attestation was skipped by workflow policy. The PR remains unreviewed and security-sensitive, so merge and independent security review are still open.

**P-05 run-help and agent inventory comparison — 2026-11-06.** Read-only probe against the installed Docker `sbx v0.50.1` (`/opt/homebrew/bin/sbx`, SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`) showed its `sbx run --help` covers reuse/prompt behavior, local and cloud modes, kit forms, examples, and cloud-only options. Its help names 11 built-ins: claude, codex, copilot, cursor, devin, docker-agent, droid, gemini, kiro, opencode and shell. The Rheic `agents list` reports these same 11, all as `preview`, alongside Rheic extensions; it does not claim their Docker availability state. Capture `/tmp/rheic-p05-rsbx-agents-list-20261106.txt`, SHA-256 `895b7dbff1cd53f0999781e1c58ff1336fd6b5d60c3e32f086c60b860f981cd0`. The Rheic P-05 CLI commit `9573452` now explains local naming/reuse, TTY vs non-TTY behavior, `--new`, `--detach`, workspace paths, agent arguments, and explicitly unsupported cloud/remote kit paths. Its built binary SHA-256 is `0f3e1ac3b934933ccfbeaa71ce21b60106e8ccd15c5a323945594e97cf6b52cf`; raw help captures are `/tmp/rheic-p05-sbx-run-help-20261106.txt` (125 lines, SHA-256 `5ff8202c0faff7e988a0c93391b900a9d41fbaaefb6bae390576ca2857179725`) and `/tmp/rheic-p05-rsbx-run-help-20261106.txt` (48 lines, SHA-256 `49180840b46ee8086fb2478daaf6336459a6a9dd03070a8eade44cc5f8633730`). Focused help test, `go vet` and build pass locally; updated CLI PR #42 CI run `42189333175` passed all required jobs, including Windows tests, lint, SBOM and vulnerability scan. This is command/help evidence only: no sandbox was started and it does not establish agent runtime parity. Cloud/OCI kits, mixins, skills, MCP and several other Docker options remain unimplemented.

**P-04 dynamic-source cache security follow-up — 2026-11-06.** Static review of the unreleased `feature/P-04-dynamic-secret-refs` daemon branch found that the resolver cache was keyed only by service/scope account. A concurrent source rotation could allow an in-flight lookup holding the old reference to repopulate that account cache after invalidation; a later lookup using the new reference could then receive the old resolved value. Commit `e494c00` binds cache entries to SHA-256 of the normalized source envelope, retains per-account single-flight locking, and invalidates every fingerprint for an account. Added `TestSourceCacheDoesNotReuseCredentialAfterSourceChanges`. The same branch had `klauspost/compress v1.20.0`; `govulncheck` reported GO-2026-6865, so it now uses v1.20.2. Fresh workspace daemon race suite, vet, strict lint (0 issues), and govulncheck (no vulnerabilities) pass; raw `/tmp/rheic-dynamic-secret-stale-cache-final-20261106.log`, SHA-256 `c7756674aa388205d8a2b0fc6807723238369e9518931fff51d97f655dad471c`. The revised resolver test package and daemon also cross-compile for Windows/amd64 (SHA-256 `79963dcb50668b70827e9ed1df185a4070678ff5c2b0a6c7684ec7ef822bd3a8` and `6b21175cdbfc19c360d264e03a5495ed76a4ca1a9f89b6faf0cc67946b971403`); this is compile evidence only, not Windows runtime validation. API/SDK/CLI dynamic-source race suites, vet, strict lint, and govulncheck also pass locally. This branch depends on API v0.0.16, which is not published; API PR #14 is CI-green but has no review. Downstream tagged CI cannot pass until that contract is reviewed, merged, and tagged. No provider credentials or external resolvers were used. This is not independent security review or Docker behavior parity.

The first full CLI launch exposed that unqualified `docker/sandbox-templates@sha256:…` is interpreted by containerd as registry host `docker`; changed all eleven pinned references to `docker.io/docker/sandbox-templates@sha256:…` and added a full-authority regression assertion. An isolated CLI→daemon→containerd live run launched the Docker shell built-in from pinned manifest `sha256:b178ca62ec2e79af2a044e3ec321bdb72188690e1c15d573ea5524b397554d3d`, executed a guest shell fixture (`P05_SHELL_AGENT_OK`), exited 0, and left `rsbx ls` empty after `--rm`. Raw `/tmp/rheic-p05-shell-agent-live-20261106.log`, SHA-256 `277e7dc3caafe182891124f0ede5d8f6249197c4f296618405af90b056baed1f`. A second live run launched the pinned Gemini CLI image (`sha256:c7a31819508e076e2761a9140316cee4d32832b81dddbeb2e6f30e20e27966c3`) with only `GEMINI_API_KEY=synthetic-invalid`, executed `gemini --version` (`0.65.0`), exited 0 and left `rsbx ls` empty; no provider endpoint was called. Raw `/tmp/rheic-p05-gemini-agent-live-20261106.log`, SHA-256 `59d38f48e2981a04da830e8a7f0751ef36d5ed04a17fe789115650c1285f481b`. These prove two image launch/version fixtures, not model prompt completion, authenticated provider requests, stop/start of active agent sessions, or same-version Docker side-by-side. Kimi is marked `available` in open CLI PR #42 based on separate live evidence; Docker built-ins remain `preview` pending full provider behavior. Provider auth, licensing/SBOM and independent security review remain open.

The gvproxy build initially failed because its tracked patch had malformed hunk counts and an invalid trailing context line. Fixed patch formatting in runtime worktree `modules/.worktrees/sandboxes-runtime-p05-gvproxy-patch-format` (`fix/P05-gvproxy-patch-format`), verified `git apply --check` against the pinned clean source, rebuilt gvproxy, and added `TestGVProxyPatchHunkCounts` so malformed patch sections fail CI. Updated manifest patch hash to `4346fabeb3b2c6679d113d419577a9675ac088a4b121f5018be0a98b2835cec8`. Upstream focused DNS/forwarder/types race suites passed. Runtime full race suite passed (raw `/tmp/rheic-p05-runtime-race-final2-20261106.log`, SHA-256 `47e309b9c28618a25fc5ced64cd5feca52223fdf63197308539c266f2032787d`); manifest parser fuzz ran 30s. `govulncheck` then found GO-2026-6865 in runtime's transitive `klauspost/compress v1.20.0`; upgraded runtime to v1.20.2. Repeated runtime race suite, strict lint, vet, tidy and `govulncheck` passed with no vulnerabilities. CLI strict lint, vet, tidy, build, race suite and `govulncheck` also pass after image-reference changes; CLI race log `/tmp/rheic-p05-cli-race-final5-20261106.log`, SHA-256 `3af1fc16228b65751305f90e98c3e94f5f63e171a222afac48ae69fb3ff12fe8`; `FuzzDecode` ran 30s. Runtime race log after dependency upgrade `/tmp/rheic-p05-runtime-race-final2-20261106.log`, SHA-256 `47e309b9c28618a25fc5ced64cd5feca52223fdf63197308539c266f2032787d`. Standalone CLI CI still awaits published local API/SDK OAuth feature tags. These are local, uncommitted branches; no full parity or M7 claim.

**P-13 static environment preview and status reconciliation — 2026-11-06.** CLI PR [#43](https://github.com/rheic/sandboxes-cli/pull/43), commits `828ad16`, `9dd0776`, `9d94005`, `24e9a34`, `ec2ef8f`, `11d4bd4` and `87a1278`, adds `rsbx env plan [PATH...]` for explicit YAML files/directories and default path resolution. With no paths it loads current-directory `sbxenv.yaml` and optional `~/.sbxenv.yaml` defaults first; explicit paths skip home defaults. `--name` overrides the preview name, including when supplied after a positional path. It strictly validates the implemented subset, merges inputs in order, bounds files to 1 MiB, resolves relative workspace paths, discards values while listing environment variable names, quotes workspace paths so control characters cannot inject terminal output, rejects YAML aliases, caps parse-tree depth/nodes, and includes a parser fuzz target. It never calls the daemon or changes state; environment apply/create/run/exec/rm, stale-plan detection and host commands remain absent. Default paths follow pinned `sbx v0.50.1` help; same-version runtime output comparison remains unknown. `GOWORK=off make check test lint vuln`, Linux/amd64 and Windows/amd64 builds passed locally; `FuzzDecodeDocument` ran 30 seconds without failure (619,183 executions). Default-path CI run `42201473935` and name-override CI run `42202070681` both passed all 11 jobs, including Windows tests. The bilingual docs build passed after both guides were updated. The synthetic Docker runtime probe was rejected before process start; this is not output/runtime parity. PR #43 is open without review and was not merged. The plan repository has no remote, so these plan/site status corrections remain local commits on `docs/stage0-housekeeping`; no publishable PR can be created from this checkout.

2026-11-06 follow-up: CLI PR #43 advanced to `a80620f`; it now supports the
documented `env.projectDir`/`env.fileDir` workspace references and a bounded
static preview of declared ports. CI run `42205492288` passed all 11 jobs;
review and Docker runtime parity remain open. The bilingual CLI docs and
`docs/EXECUTION-PLAN.md` describe the current limits.

Fresh main security audit 2026-11-06: standalone `govulncheck` found reachable
GO-2026-6865 in runtime and daemon at `github.com/klauspost/compress v1.20.0`.
The findings were reproduced against the exact pre-fix `origin/main` commits;
raw scan hashes and all-module audit/fuzz evidence are in
`docs/EXECUTION-PLAN.md`. Runtime PR #30 and daemon PR #46 update to v1.20.2.
Their CI runs `42206547926` and `42206545452` pass all jobs, including Windows
tests, SBOM and fuzz smoke. Both PRs await review; until merge and tagged
releases, published main/tags retain the affected dependency. This does not
close the independent security-review or M7 gates.


**P-13 preview redaction security follow-up — 2026-11-06.** Security review CLI PR [#43](https://github.com/rheic/sandboxes-cli/pull/43) found that a declared argument could be interpolated into visible preview metadata (`name`, `agent`, workspace, ports or sandbox options), bypassing the existing redaction of env and argument lists. Commit `57a0dd0` tracks argument-reference use per preview field and redacts affected fields without disabling interpolation; an explicit `--name` override remains visible. Regression tests verify that synthetic values do not appear in stdout. `GOWORK=off make check test lint vuln`, tidy, Windows/amd64 test-package compile/build and CI run `42235592810` passed. PR review remains pending. This closes the preview output leak only; it does not establish live Docker parity or complete P-13.


**P-13 reference-redaction fuzz follow-up — 2026-11-06.** CLI PR #43 commit `aa9bfdd` adds argument-reference scanning to the bounded YAML decoder fuzz target. A 30-second `FuzzDecodeDocument` run completed 532 071 executions without failures, though throughput stalled during part of the run; raw log `/tmp/rheic-p13-env-redaction-fuzz-20261106.log`, SHA-256 `8e4047adbc4850ef6bcc80d81aa510224e3a967c6b3b059a45820e4f5b2ea467`. CI run `42236268906` passed all 11 jobs. Treat the local throughput stall as a limitation requiring future investigation, not as evidence of a hang or a clean performance bound.


**P-05 daemon PR #45 internal security review — 2026-11-06.** Reviewed fixed upstream selection, per-sandbox route tokens, guest-auth header replacement, host credential scope, proxy policy checks and address authorization in daemon PR [#45](https://github.com/rheic/sandboxes-daemon/pull/45), head `e893d89784a0e9c4b006a0307390ab48a3f5231c`. No confirmed finding in this bounded maintainer pass. Fresh `GOWORK=off make check test lint vuln` passed (race tests, vet, strict lint 0 issues, govulncheck no findings); raw `/tmp/rheic-p05-daemon-pr45-review-20261106.log`, SHA-256 `c9854bbb485a3bc6ab3e0b1f8c82408a8c5b1b07fe68f648b8047a942390cc7c`. Focused domain-allow/CIDR-deny test passed; raw `/tmp/rheic-p05-daemon-pr45-policy-control-20261106.log`, SHA-256 `d6c678aea1231b34fa9882aa1d68831ff07103f4fd138ff690c80ab52eb373fd`. Tidy, Windows/amd64 build and test-package compile passed; raw `/tmp/rheic-p05-daemon-pr45-cross-checks-20261106.log`, SHA-256 `6c943298e872756dfbae157465d74495f2f40ff8bae342b2c2887c6e2c8b6880`. The first local cross-check omitted `GOWORK=off` on subsequent shell commands and failed because the parent workspace does not include the isolated module worktree; the commands passed when rerun correctly with `GOWORK=off`. PR CI run `42188431974` is green across 12 required jobs; reviewDecision is empty. This is an internal self-review, not independent security review, provider runtime acceptance, same-version Docker parity or M7 sign-off.

**P-13/P-39 continuation — 2026-11-07 (historical snapshot; superseded by checkpoints above and below).** At this point CLI env lifecycle and MCP API/SDK/daemon work were still in candidate branches. The contemporaneous API payload-limit, fuzz, SBOM and workspace-check evidence is retained here as historical evidence. Current status: CLI env lifecycle PR #49 is merged (see the updated P-13 checkpoint above); MCP remote API/SDK/daemon changes are merged, CLI remote registration/host allowlist is merged, and CLI MCP host-vault PR #54 was merged and released as `v0.0.40` against SDK `v0.0.20` (this supersedes the earlier dependency note). Production trusted approval and MCP policy enforcement remain fail-closed blockers. Current CI, release and M7 state is in the security completion checkpoint at the top of this plan.

**P-39 MCP implementation continuation — 2026-11-07.** API PR #16 is at `b12e910be20395a8582d3cc19af7916fc4e7b0a7`; CI run `42312624488` passed all 10 jobs. Approval RPCs accept only challenge IDs; these select pending work and are not proof of consent. API contract requires a daemon-trusted host approval provider. PR remains open without review. SDK local branch `feature/MCP-call-SDK` adds registration/removal and approval wrappers without a caller-provided boolean, plus typed approval-required errors; tests, race, vet, strict lint, vulnerability scan and Windows cross-build pass using `/tmp/rheic-mcp.work`, which maps the candidate API source. SDK changes remain unpublished because API `v0.0.18` is not yet a tagged dependency.

Daemon local branch `feature/P-39-mcp-runtime` implements a persisted local-stdio registry, redacted listing, one-use challenge selection, lazy persistent MCP sessions, bounded JSON arguments/results and timeouts, executable identity checks, restricted child environment, and owned process-tree cleanup (Unix process groups; Windows Job Object). Consent is delegated to an injected daemon-trusted `ApprovalProvider`; RPC challenge IDs and CLI prompts are not proof. No production OS approval provider is configured, so MCP registration and calls fail closed in production. Registration/replay/expiry/deny, missing-provider fail-closed, sandbox-state revalidation, executable-change, tool call, session reuse and removal cleanup have synthetic tests. Full workspace race tests, vet, strict lint (0 issues), govulncheck (no findings) and Windows/amd64 test-package compile pass with `/tmp/rheic-daemon-mcp.work`; `go mod tidy -diff` and standalone CI cannot resolve API `v0.0.18` until it is tagged. CLI branch `feature/P-39-mcp-cli` extends the existing command parser with `mcp ls/add/call/rm`; tests cover flag reordering, output formats and that non-interactive calls/registers make no daemon RPCs. CLI prompt is only a user-facing preflight; daemon approval remains authoritative. CLI race/vet/strict lint/vulnerability and Windows tests pass with `/tmp/rheic-cli-mcp.work`; standalone checks await SDK `v0.0.18`. No MCP server was started outside synthetic test fixtures, and no credentials were used.

This is an implementation slice, not P-39 completion or Docker parity. It supports local stdio registration only; remote URL/OCI servers, Docker's separate load/unload/inspect/auth flows, gateway integration, OAuth and identity display are not implemented. `mcp call` remains a Rheic extension. MCP command arguments are persisted as registry metadata and reject recognizable credential-option names; arbitrary positional secrets cannot be detected, so do not pass secrets in command arguments. Local stdio processes have host permissions and are not VM-isolated. The production OS-backed trusted approval provider is a release blocker. Independent security review and same-version runtime comparison remain open. Do not merge or tag any PR without review or written approval naming that PR; M7 remains open.

**P-39 local commit record — 2026-11-07.** The no-boolean SDK changes are committed as `7a340de`; the daemon fail-closed implementation and no-provider tests are `839f10e`, `d6a56c3`, `e749d5d`, and `dde995c`; the CLI branch is rebased onto current `origin/main` `749df78` with commits `732455e`, `be06548`, `e2010d9`, and `5ac97d2`. They remain local and unpushed because their tagged API/SDK dependencies are not yet available. Workspace suites after the latest source changes passed: SDK race/vet/strict lint/vuln and Windows cross-compile; daemon race/vet/strict lint/vuln and Windows test-package compile; CLI race/vet/strict lint/vuln and Windows test-package compile. API PR #16 remains the only pushed MCP change; its latest head `c1d5a8c` passed all 10 CI jobs and has no review. No merge or release tag was created.

**P-39 approval prompt data minimization — 2026-11-07.** Daemon commit `dde995c` gives the trusted approval provider only executable identity, counts, sandbox/tool identity, argument key names and byte length; raw command argument and tool argument values are excluded from the approval context. Rebased CLI commit `be06548` likewise shows argument counts only; `e2010d9` documents host execution and secret limits, and `5ac97d2` registers the subcommands in the current command/completion trees. Focused daemon race/static/vulnerability and CLI race/static checks pass in the candidate workspaces. Registry command arguments remain plaintext metadata and callers must not put secrets there; a host credential broker is still needed for secret-bearing MCP configurations.

**P-39 candidate module SBOMs — 2026-11-07.** `cyclonedx-gomod v1.12.0` generated candidate SBOMs for API/SDK/daemon/CLI with 6/8/68/16 components and zero components missing license evidence. Artifact SHA-256 values: API `3707a78c9f8faf204555a48f33f57e2f06ef7b581c22ea87e2af885ca0ca478e`; SDK `6b318fc349e217ef4b3ba72744448b4c9271ece0539f1d926cc23772b080cdc3`; daemon `1a0aa98511d16ea295aac7c1ca1952a5f75393a0eaa2bf6c47477668abd3c446`; CLI `31d266c56425bb4da5be460691a3cae525ab24f99894d4991f5fdfc339564248`. Raw metadata `/tmp/rheic-mcp-sbom-metadata-20261107.log`, SHA-256 `3b48f7ca4bee4a9644fb93c94ca715579904088294ddad0beea984b365561f6f`. The generator could not infer version from untagged local branches; these are candidate artifacts, not release SBOMs.

**P-39 API contract review correction — 2026-11-07.** Internal cross-module review found the `MCPCall` proto comment claimed the daemon authorizes calls against current policy, while the implementation only checks that the sandbox exists and is running before issuing an approval challenge. The contract comment was corrected to state this limitation and require policy enforcement before host execution. API commit `c1d5a8c` is pushed to PR #16; focused race tests, vet, strict lint (0 issues), govulncheck, and protobuf regeneration passed locally. CI run `42315885239` passed all 10 jobs; review remains absent. The daemon still has no MCP-specific policy evaluator or production trusted approval provider, so host execution remains fail-closed and blocked. This correction is not a policy implementation or security sign-off.

**Pinned MCP inventory probe — 2026-11-07.** Read-only `sbx mcp ls --json` against v0.50.1 exited 1 because this environment is not signed in to Docker. No login was attempted, no registry data was returned, and no state changed. Raw `/tmp/rheic-sbx-mcp-ls-runtime-20261107.txt`, SHA-256 `d314ccc8c6e0f31af9496275a3175016db755666579e543f0275a8511c2235ed`. Docker registry/gateway runtime semantics remain unknown.

**Linux release-candidate qualification — 2026-11-09.** Installed Lima 2.3.0 through Homebrew and created an isolated Ubuntu 24.04.5 ARM64 VZ VM (`rheic-linux-kvm-20261109`, 8 vCPU, 16 GiB RAM, 80 GiB disk, no host mounts, containerd disabled) with nested virtualization enabled on an M3 Max/macOS 27 host. Guest image digest: `sha256:50e24e1fb79e89116e939d90aa7738f7af48c442fa1bc2510131e0b39c50348e`. Installed Go 1.27.3 from the official Linux ARM64 archive and verified its published SHA-256 `a06e99309dbcbdca1a8ccd2282c3ee146e55930886e26b4f1193269587165f49`; pinned `golangci-lint v2.14.0`, `govulncheck v1.9.0`, QEMU 8.2.2, GCC 13.3.0.

Exact committed candidate snapshots API `b95683b`, SDK `73f239c`, daemon `881b445`, CLI `441c257` were transferred as source archives and checked against their host hashes. On Ubuntu/Linux ARM64, fresh uncached `go test -race -count=1 ./...` passed for all four (selected test-run events API 5, SDK 67, daemon 605, CLI 467); `gofmt -l .`, `go vet ./...`, `golangci-lint config verify`, `golangci-lint run ./...` (0 issues/module), `govulncheck ./...` (no findings/module), `go mod verify`, `go mod tidy -diff`, and `go list -m all` passed. Nested KVM was validated beyond device/QMP detection: QEMU booted a Linux 6.8.0-147 kernel with KVM acceleration and two vCPUs, ran a synthetic initramfs that printed `RHEIC_NESTED_KVM_GUEST_BOOT_OK`, then powered down cleanly. This proves the test host can run ARM64 KVM guests; it does not prove Rheic's product VM backend runs on Linux.

Evidence bundle (raw output and per-file SHA-256 manifest) is at `/private/tmp/rheic-linux-evidence-20261109/rheic-linux-evidence-race2`; manifest SHA-256 `8ad1ca860b476e0a23762f0c5596fc357ea75db61cea233b31def3a1f65ba78c`, QEMU boot log SHA-256 `15ab68ae0e0ee788515bf2e40db02a6ff0c6cbe34a92da51c31495638486c8d8`. This first pass closed the Linux source/test gap for four candidates; the follow-up Linux ARM64 qualification below covers all eight candidates and a narrow product-runtime task. Release CI on tagged dependencies, native Linux host acceptance, full lifecycle, Docker side-by-side parity and independent security review remain open. Runtime commit `c4e5d49` removes the macOS-only Homebrew/codesign assumption from the Linux shim build path and skips nerdbox's unused macOS-only shutdown eventfd symbol on non-Darwin. At capture time, the runtime manifest had not yet pinned libkrun/libkrunfw; the pinned nerdbox Docker recipe builds libkrun `v1.19.0` and mutates its `imago` Cargo dependency with `cargo update`, so it does not qualify the selected libkrun `v1.19.6`. The isolated Lima VM is retained for follow-up testing; task/containerd resources were cleaned and containerd stopped.

**Linux libkrun pinned-source recipe — 2026-11-09.** Local runtime branch `feature/linux-shim-build` adds manifest pins for libkrun `1.19.6` commit `227b2de6ed323fe180e02f871c5f325a90c13cc2`, libkrunfw `5.6.2` commit `f14ac64ca8a04c6c9d76cac1c61ee050809c88c9`, and Linux kernel `6.12.109` archive SHA-256 `5484e552a334e15019f4aeba89e5b58f04651cf2f4e24e04de9f152f1c38e3fa`. `scripts/build-libkrun-linux.sh` clones and source-verifies clean pinned checkouts in a temporary tree, checks Rust `1.90.0`/GCC `13.3.0`, requires an empty output prefix, verifies the kernel archive digest, and rejects Cargo.lock drift before installing libkrun. The full recipe passed on Ubuntu 24.04.5 ARM64; output hashes are libkrun `7c1eb292728aa92b08ef0ff63b15424fee08450075addbf47c8d56ab53e32484` and libkrunfw `3bdd6fd7bc9f30f0399af04605a5426255dca2a92cdcd8ed0bc05b1429035568`. These differ from the earlier manual build output hashes, so bit-for-bit reproducibility is not established. Negative controls confirmed a non-empty prefix is rejected without changing artifacts and duplicate build-info fields are rejected. Linux-only automated race tests now cover a tampered library, duplicate metadata, and preservation of an existing prefix; they pass in the fresh runtime package check. A fresh production-shim task using the pinned Alpine digest passed on guest kernel `6.12.109 aarch64`, printed `RHEIC_PINNED_RECIPE_TASK_OK`, and left container/task lists empty before containerd shutdown. Runtime `make check test lint vuln runtime-verify`, `go build ./...`, `go mod tidy -diff`, `go mod verify`, and `go list -m all` passed on Linux ARM64. A live `/proc/<shim-pid>/maps` observation confirms this task loaded `/tmp/rheic-libkrun-prefix-repro/lib64/libkrun.so.1.19.6` from `LIBKRUN_PATH=/tmp/rheic-libkrun-prefix-repro/lib64`. Raw build, task, loader, negative-control, toolchain, and module-check logs plus all earlier Linux ARM64 matrices are in `/private/tmp/rheic-linux-evidence-20261109/final`; current `SHA256SUMS` digest is `dae33c0c17cfd23f2d865d13891058647e76f6eb6d5bbe7993489326cd13f954`. The prefix verifier detects file drift, but its metadata is self-generated beside artifacts and is not independent provenance. Pinned nerdbox searches PATH before LIBKRUN_PATH and treats empty PATH entries as the current directory; an untrusted earlier path can supply a library ahead of this verified prefix. The captured process map proves only the controlled smoke configuration. Changing loader selection is a security-contract decision and remains pending owner direction. Full build image/toolchain digest, signed provenance, and release packaging that controls the loader search path remain release gates. Containerd/libkrun shutdown logs still show deferred proxy-removal and closed-TTRPC warnings; task records are empty, but warnings need independent triage.

**MCP remote approval-context security finding — 2026-11-09.** Maintainer security review of candidate daemon `881b445` confirmed that registration approval receives the remote URL but not configured header names or vault reference identifiers; per-call approval receives neither the destination URL nor header scope. If a trusted provider is later wired, it could approve remote egress and credential use without showing the approver that scope. No production provider is configured and missing-provider behavior fails closed, so this is a blocker before enabling a provider, not a currently reachable production bypass. Minimum safe context is action/server, normalized HTTPS destination, header names and value class (`vault-backed`/`static`) plus vault placeholder IDs; never header values. Add a regression that changes destination or SecretHeaders after challenge creation and proves the pending approval is invalidated. Additional upgrade blocker: candidate `New` validates legacy remote registry `Headers` only for map size and URL presence; `startRemoteSession` still emits these legacy values as static headers. The previous daemon accepted literal custom values such as `X-API-Key`, so an upgrade from v0.0.48 can keep transmitting a persisted credential without migrating it into the host vault: v0.0.49 loads the same `mcp_stdio_servers_v1` state, `validateStoredRemoteServer` does not validate legacy `Headers`, and `headerTransport.RoundTrip` sends them after call approval. Old entries are currently retained, but retained values are not made safe by the new registration checks. Safest fix: schema-aware quarantine of every legacy remote entry with non-empty `Headers`, preserving recoverable configuration without sending or displaying values; require explicit user re-registration or vault migration. Header-name heuristics or mixed placeholder/literal templates are not safe classifiers. Add synthetic v0.0.48 serialized-registry upgrade controls: blocked legacy X-API-Key/Cookie/custom values with zero fake-endpoint requests and preserved recovery data; a headerless legacy server and new benign static header positive controls; synthetic vault migration and write-failure controls. No such upgrade fixture exists today. A second residual is that secret-looking custom static header values can evade name-based heuristics and be persisted if callers misclassify them as non-secret; owner policy decision is pending. No header-value policy was changed pending that decision. Independent security review remains required.

**MCP header syntax parity decision — 2026-11-09.** Same-platform read-only help for pinned Docker `sbx v0.50.1` (binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`) documents secret `${placeholder}` substitution through repeatable `--header`. Rheic candidates split static `--header` and vault-backed `--secret-header`. This confirms a user-visible syntax difference, but not runtime semantics: no safe side-by-side registration probe was run. Owner decision is pending whether Rheic should preserve the explicit secret flag as a security invariant or accept the Docker syntax; do not claim CLI parity until resolved. Captures and method: `/private/tmp/rheic-sbx-mcp-baseline-20261109/SHA256SUMS`, digest `a429e1602b05171e180de3dfe2d54c20a2cb5ffe57e71c1fbdaf4c8ea478e8d0`.

**CLI MCP header parse-error redaction — 2026-11-09.** CLI branch head `6514389` (Go source unchanged since code head `aef1920`) no longer includes malformed `--header` or `--secret-header` input in parser errors; canary regressions cover bare credential input and CRLF injection for both parsers, including the actual `mcp add` stderr path without a daemon. Fresh `GOWORK=off make test check lint vuln`, `go build ./...`, `go mod tidy -diff`, and `go mod verify` passed on macOS/arm64; strict lint had 0 issues, govulncheck found none, and Linux/amd64, macOS/arm64 and Windows/amd64 cross-builds passed. Raw output and source identity: `/private/tmp/rheic-cli-secret-header-redaction-final-20261109`; `SHA256SUMS` digest `d08219cc3a59135940672572bcbedc2ac3e6178fd484d367fef8f0e9c5c0809b`. A read-only CLI/daemon RPC, logging and audit trace found no additional header-value disclosure: candidate validators return generic errors and the MCP manager does not log header maps. Legacy persisted literal `Headers` remain the separate upgrade blocker above. The same-platform `sbx v0.50.1` binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e` help probes show an MCP `--header` interface but no Rheic-style `--secret-header`; no registration runtime probe was made, so exact malformed-input parity remains unknown. Raw help and method hashes: `/private/tmp/rheic-sbx-mcp-baseline-20261109/SHA256SUMS` (`a429e1602b05171e180de3dfe2d54c20a2cb5ffe57e71c1fbdaf4c8ea478e8d0`).

**Release graph audit — 2026-11-09.** Candidate worktrees remain local and based on current `origin/main`; published tags remain API `.22`, SDK `.20`, daemon `.48`, CLI `.41`, and candidate tags `.23/.21/.49/.42` do not exist. Runtime Linux shim base is `c4e5d49`; source-pinned build recipe `2afcdf9` and README logo `43388e5` are committed locally, with branch head `4103080` (automated Linux prefix negative controls and loader-precedence disclosure); none is pushed. Candidate module order and `go.mod` pins are consistent: API → SDK → daemon/CLI. Daemon `.49` still pins released runtime `.29`; local `feature/linux-shim-build` is not in the candidate dependency graph and its Linux backend is not a daemon release claim. Proto source hash matches generated version metadata. Local file-proxy qualification is not tagged CI; required candidate PR CI and downstream tag CI remain unrun. Daemon `.49` and CLI `.42` now require exactly one literal-matching CHANGELOG heading and use that version section as release notes (`c6dc497`, `6514389`); synthetic checks reject regex-like version mismatches, duplicates, missing headings, empty sections, and invalid version arguments. `actionlint v1.7.12` passed across workflow YAML in all eight candidate worktrees; output manifest `/private/tmp/rheic-actionlint-candidate-review-20261109/SHA256SUMS` (`f91f6dc01b7f18552ffb12953689b7d518b80eda8b777fae40f3625d964c31ba`). Extractor/shell/actionlint evidence for both current branches: `/private/tmp/rheic-release-notes-validation-20261109/SHA256SUMS` (`397a754ef1363bb6efe1e0008d6b5fc312d5c1fed2c99ae32c3481e0889b097f`). M7 fail-closed workflow gates are now committed locally: daemon `443f54f`, CLI `9f125c4`, gateway `6d53563`, guest `147d681`; CLI manual container-image gates are `f43cd2b`. Every tag-release build and all three CLI image-publication builds depend on `m7_gate`, which requires `M7_EXTERNAL_SECURITY_REVIEW_APPROVED=true` in the `m7-external-security-review` environment; `actionlint v1.7.12` passed on all seven affected workflow files, and shell controls denied unset/false while allowing true. Read-only GitHub checks found all four environments and repo variables absent, so these workflows block by default. Raw logs, source commits and the docs build result are checksummed at `/private/tmp/rheic-m7-release-gates-20261109/SHA256SUMS` (manifest SHA-256 `9679b3597c80f43a640b07b70bed29d3a6071d4b5574025b08044f41856ab370`). Configure each protected environment with required reviewers only after independent M7 review; tagged CI has not been run. Remote `main` still has mutable runner/action refs; all eight local module CI branches now pin Ubuntu 24.04 plus checkout/setup-go/upload-artifact tag SHAs: API `325af0f`, SDK `96fc513`, daemon `6957d87`, CLI `d6a00da`, core `05296bb`, gateway `fdf75d9`, guest `b98186e`, runtime `f4843bd`. Actionlint passed; remote CI remains unrun. Evidence: `/private/tmp/rheic-ci-action-pins-20261109/SHA256SUMS` (manifest SHA-256 `b90d1df85e8c4eb435ba5b17c7be351b9a137175610a4f7432c44ea24fd407f`). Supplied logo PNG is duplicated consistently in all module READMEs; this plan records that the project owner supplied the asset and explicitly directed its use. Do not publish candidate tags until M7 gates and required independent review pass.

**CLI `ls` listing regression checks — 2026-11-09.** On release candidate `sandboxes-cli v0.0.42` (`441c257`), `GOWORK=off go test -count=1 ./internal/command -run 'TestList'` passed. Existing tests cover JSON fields, empty JSON array, YAML, quiet names, invalid format and flag combinations. This is local implementation evidence only; it does not replace the version-matched live Docker `sbx v0.50.1` matrix, and no new listing mismatch was established in this step.

**CLI Linux VM qualification — 2026-11-09.** Built static `linux/arm64` `rsbx v0.0.42` on macOS/arm64 with Go 1.27.3, `GOWORK=off`, and a local file proxy containing exact unpublished API `.23`/SDK `.21` candidate sources; binary SHA-256 `46b2aabef9b50e3b50ea2561bf14075d1aa943a097f3e8a0fae510b6ef787524`. Downloaded the official Go 1.27.3 Linux/ARM64 archive and verified SHA-256 `a06e99309dbcbdca1a8ccd2282c3ee146e55930886e26b4f1193269587165f49`; installed it and pinned `golangci-lint v2.14.0`/`govulncheck v1.9.0` inside Lima Ubuntu 24.04.5 ARM64. Extracted the exact CLI candidate source archive inside the Linux guest and ran native `go test -race -count=1 -json ./...` (471 passing Test events, 0 failing), `go vet`, `go build`, `go mod tidy -diff`, `go mod verify`, strict lint (0 issues), govulncheck (no findings), `gofmt` (empty), and `go list -m all` (API `.23`, SDK `.21`). Binary `version`, top-level help and `mcp add --help` worked inside the guest. Non-TTY MCP header invocations failed closed before host action with no synthetic canary; this did not exercise parser-error redaction, which remains covered by CLI canary tests. No daemon, container, sandbox, or real credential was used. Temporary source/proxy/test files were removed from the guest; Go and validation tools remain installed in the isolated VM, which is stopped. Evidence `/private/tmp/rheic-cli-linux-vm-smoke-20261109/SHA256SUMS`, manifest SHA-256 `6cd6bb9da5c1b44e543c322f1b197c8aba56f87109b272e6836e2b4ab6ea5f67`. This is Linux-guest evidence hosted by macOS, not physical Linux acceptance, full daemon/runtime lifecycle, or Docker `sbx` parity.

**Fresh candidate vulnerability scan and libkrun teardown-warning triage — 2026-11-09.** Re-ran `govulncheck v1.9.0` with Go 1.27.3 against exact local API `.23`, SDK `.21`, daemon `.49`, CLI `.42`, core, gateway, guest, and runtime candidate heads in one temporary Go workspace; all eight scans returned `No vulnerabilities found`. The tool reports DB last modified `2026-11-05T23:49:57Z`, matching the live canonical [Go vulnerability database index](https://vuln.go.dev/index/db.json) during this run; this is the latest published snapshot observed, not a promise about future advisories. Source heads and per-module raw outputs are checksummed at `/private/tmp/rheic-vuln-refresh-20261109/SHA256SUMS` (manifest SHA-256 `3fb888c979c05e73caac08da1a08c96bb9c2b41774970db2aabc867bf9a26a4c`). English/Russian docs build passed via `./docs/site/dev.sh check`; raw log `/private/tmp/rheic-docs-check-final-20261109.log`, SHA-256 `f4535cfc4d4545de801103867662e3705f8ad93659e101fc6bfeca1c7a7f1b24`. Source-level triage against pinned libkrun v1.19.6 commit `227b2de6ed323fe180e02f871c5f325a90c13cc2` confirms `deferring proxy removal` is emitted by its `ProxyRemoval::Deferred` path before queuing the proxy for the five-second reaper; the same release contains the clean-vsock-shutdown proxy release fix (`b13ddc5`). In the retained smoke log, task deletion begins at 02:15:59.777+04:00, deferred-removal warnings occur at 02:15:59.813+04:00, and containerd stops at 02:15:59.884+04:00, before a five-second reaper interval could elapse. Empty task/container listings and stopped processes prove harness cleanup, but do not establish that deferred proxies completed cleanup before containerd exit or that the TTRPC close warning is harmless. Keep shutdown warning triage open until a controlled rerun waits past the reaper interval and verifies reconnect/cleanup behavior; no libkrun contract or code was changed. Pinned source references: [libkrun v1.19.6 muxer](https://github.com/libkrun/libkrun/blob/227b2de6ed323fe180e02f871c5f325a90c13cc2/src/devices/src/virtio/vsock/muxer_thread.rs), [reaper](https://github.com/libkrun/libkrun/blob/227b2de6ed323fe180e02f871c5f325a90c13cc2/src/devices/src/virtio/vsock/reaper.rs), and [clean-shutdown fix](https://github.com/libkrun/libkrun/commit/b13ddc5).

**Linux teardown-warning retest — 2026-11-09.** Rebuilt the pinned Linux ARM64 shim/libkrun path in the isolated Lima guest and ran a fresh Alpine task with explicit runtime `io.containerd.nerdbox.v1` (unique ID `rheic-shutdown-grace-retest-20261109-0716`). The task printed `RHEIC_SHUTDOWN_GRACE_OK`, exited 0, and `ctr --rm` left no task/container records. The shim requires `nerdbox-kernel-arm64`; the earlier smoke setup used the wrong `aarch64` suffix, corrected for this run. The same warnings reproduced: `deferring proxy removal` at 07:12:43.699+04:00, then `failed to close TTRPC connection` with `use of closed network connection` at 07:12:43.727+04:00. The seven-second pause began after `ctr run --rm` returned, when shim/VM shutdown had already completed; it does not prove that the live reaper processed queued proxies. Pinned source review suggests the TTRPC warning is a redundant close (`Client.Close` closes the connection before the VM manager closes it again), but proxy cleanup and same-guest reconnect remain unverified. Keep the runtime/release gate open. Filtered task/log evidence: `/private/tmp/rheic-shutdown-triage-20261109a/evidence/retest.log`, SHA-256 `19eef30d0717897b6b013da04b4b204ffa08ef6448f41d71afe9189223723fa4`.

**Linux patched-shim build follow-up — 2026-11-09.** The runtime development branch `feature/linux-shim-build` now also includes local commit `4dfa7bd` (`fix: package pinned Linux kernel image`). A fresh Linux/ARM64 libkrun/libkrunfw/kernel build completed in the isolated Ubuntu 24.04.5 Lima guest using the pinned commits and kernel archive digest. This exposed that the prior build recipe removed its temporary kernel source before preserving the raw `Image` required by nerdbox. The recipe now installs `nerdbox-kernel-arm64`, records its SHA-256, and the prefix verifier rejects a missing or changed image. Linux manifest race tests passed against the built prefix. Raw build output and metadata are in `/private/tmp/rheic-nerdbox-ttrpc-evidence-20261109/libkrun-full-smoke-build-v2.log` and `libkrun-prefix-info-v2.txt`; test output is `linux-manifest-tests-v2.log`. The checksummed evidence bundle is `/private/tmp/rheic-nerdbox-ttrpc-evidence-20261109/SHA256SUMS` (SHA-256 `e91c904824e8045660742e3f38707e3f174bdf535e0ac717512f3eee09fce937`). This was build/verifier evidence only: the complete patched-shim task smoke has not yet been repeated, so the prior unpatched-shim task result does not validate this patch. The source build remains non-reproducible and unsigned; no candidate daemon dependency or release gate is changed.

**Linux EROFS cleanup and patched-shim smoke — 2026-11-09.** Runtime development branch `feature/linux-shim-build` local commit `0307a15` adds cleanup for host rootfs mounts created while preparing a Linux task, after VM shutdown succeeds, and retains mounts if shutdown fails. The first patched-shim smoke exposed a real leak: `ctr --rm` removed task/container records but left an EROFS layer mounted under the task bundle, and containerd logged `failed to clean up after shim disconnected ... read-only file system`. Two subsequent Alpine task runs with the cleanup patch completed successfully; their task/container records were empty, their EROFS mounts were gone, and neither the bundle cleanup nor TTRPC double-close warning appeared for those task IDs. A race-enabled test suite against pinned nerdbox v0.2.5 `internal/shim/task` passed with the cleanup patch. The same source test pass also caught and fixed the previous GPT threshold off-by-one: a threshold of 128 attempted to encode 129 layers despite a 128-partition descriptor limit; it is now 126, so the tested 127/128-layer GPT paths fit. Linux runtime module race tests, vet, strict lint, manifest verification, and shell syntax all passed.

The live smoke used the official Docker Sandboxes v0.50.1 Linux ARM64 guest image from the Ubuntu 24.04 package (package SHA-256 `2ebbb351dd90b590e32356c10c48af0cf67a3507738f91234f4c84805e324cc6`, rootfs SHA-256 `115bdd6ffa959942219a084aab63414611ad07d83683085b86ab1c3459242c87`), pinned Alpine digest `sha256:2e0b81d60597f449baa56dc25d355367869d2dca4cd57e866f1e2b52af3eb55f`, and exact containerd v2.4.2 revision `b7a25261e029d68978bbf290df0a62fc819b3c51`. The package and its proprietary guest artifacts were used only inside the isolated Lima VM and were not committed. Evidence bundle: `/private/tmp/rheic-linux-patched-shim-smoke-20261109/SHA256SUMS` (manifest SHA-256 `607c366d501e35fe3a8faaa669100a8cd1ae839cb7ce30fbed414786aecc61e5`).

The runtime gate remains open. Fourteen `deferring proxy removal` entries appeared in the combined debug log; no `removing proxy` line appeared after waits longer than the pinned five-second timeout, so VSOCK reaper cleanup/reconnect remains unverified. Two later task starts failed with `VM did not connect within 15s`. For one failed start, vminitd had started at guest ktime 10.69 seconds, but the host did not connect before the deadline; the failure cleanup also reported an executable lookup error although the shim remained present. Successful boots took 13.9–14.9 seconds. These runs used nested KVM inside macOS-hosted Lima, not physical Linux. This does not prove a product defect or parity and requires repeatable Linux acceptance on a supported native Linux host. The runtime branch still is not in daemon `.49`'s candidate dependency graph.

**MCP v0.0.48 registry upgrade reproducer — 2026-11-09.** Read-only source comparison confirms daemon `v0.0.48` persisted remote `Headers` in `mcp_stdio_servers_v1`; candidate daemon `.49` retains that JSON shape. A temporary `go test -overlay` against exact candidate `6957d87e5863d69e3441bbe501d077ad79973366` loaded a synthetic v0.0.48-shaped registry entry and captured the candidate transport applying both an old literal `X-API-Key` canary and an old `${vault_key}` placeholder as request headers. The canary values were synthetic, the RoundTripper was in-process, no network request was made, and the candidate worktree stayed clean. Reproducer/source identity and raw selected-test output are at `/private/tmp/rheic-legacy-mcp-repro-20261109/SHA256SUMS`; this confirms the upgrade-compatibility blocker and does not choose or implement a migration/blocking policy. Owner policy decision and independent review remain required.

**Linux nerdbox TTRPC shutdown warning fix — 2026-11-09.** Runtime development branch `feature/linux-shim-build` commit `ea93e951cc5caadb30bfcf22e5272aa643b58d75` adds a hash-pinned patch against nerdbox v0.2.5 commit `28c86e8e16c62a08079531ebe99e24a7bdad3d62`: `ttrpc.Client.Close()` already closes its underlying connection, so VM shutdown now avoids closing it a second time, while retaining raw connection cleanup if client construction failed and ignoring `net.ErrClosed`. Race tests for both close paths passed on Darwin/arm64 and isolated Ubuntu 24.04.5 ARM64. The full patch chain built an ad-hoc signed macOS/arm64 shim through `scripts/build-nerdbox-shim.sh`; a Linux/arm64 shim also built natively in Lima with Go 1.27.3 and `CGO_ENABLED=1`, plus a Linux cross-build. Runtime module race tests, vet, strict lint, manifest validation, and shell syntax passed. Evidence bundle `/private/tmp/rheic-nerdbox-ttrpc-evidence-20261109/SHA256SUMS` (manifest SHA-256 `e91c904824e8045660742e3f38707e3f174bdf535e0ac717512f3eee09fce937`). This fixes the source-level redundant-close warning on the Linux shim development branch; a full task smoke with the patched binary has not been run. It does not prove libkrun proxy reaper cleanup/reconnect. Daemon `.49` still pins released runtime `.29`, so this branch is outside the current release candidate graph and is not a release qualification claim.

**Fresh Linux candidate preflight — 2026-11-09.** Revalidated exact clean release commits API `325af0f`, SDK `96fc513`, daemon `6957d87`, and CLI `d6a00da` in the retained Lima Ubuntu 24.04.5 ARM64 VM. Source archives were created from those commits, SHA-256 checked on host and guest, and checked with `GOWORK=off`, `GOTOOLCHAIN=local`: fresh `go test -race -count=1 -json ./...` produced respectively 5/67/604/471 passing Test events, 0 failures; `go vet ./...` and `go build ./...` passed for all four. CI-pinned `golangci-lint v2.14.0` config verification and strict lint passed with 0 issues/module; CI-pinned `govulncheck v1.9.0` reported no vulnerabilities/module. Evidence archive `/private/tmp/rheic-current-linux-candidates-20261109/linux-candidate-checks.tar.gz`, SHA-256 `b3cc390d2fdf6077355099998f0d0e850cf159809ab93feac006e19f6a39a09f`. Lima is installed through Homebrew as `limactl v2.3.0`; its retained VM is under the custom Lima home `/Users/vladimirzikman/.local/share/rheic-lima-linux` and must be queried with `LIMA_HOME=/Users/vladimirzikman/.local/share/rheic-lima-linux`. This fresh source qualification does not provide tag-triggered remote CI, physical Linux runtime acceptance, Docker parity, or independent security review; the runtime smoke and MCP migration blockers above remain open.

**MCP removal during approval regression coverage — 2026-11-09.** A review hypothesis that concurrent removal during trusted approval could execute a stale MCP call was checked against daemon `.49` source. `findSession` already revalidates the active registration before process startup, so the candidate fails closed; the hypothesis was not a production vulnerability and no production code was changed. Added daemon test commit `02a85f0` on local branch `chore/P-39-mcp-removal-race-regression` to cover removal inside the approval callback, alongside the existing successful stdio call control. The test passed against the original `.49` manager source through a Go overlay and in Lima Ubuntu 24.04.5 ARM64 (`-race`, two selected test pass events, zero failures). Full daemon race, vet, strict lint (0 issues), and govulncheck passed after the test-only change. Evidence `/private/tmp/rheic-mcp-removal-race-20261109/mcp-removal-race-evidence.tar.gz`, SHA-256 `73bb22d8cdb59e3ed9a0efa0c8ddebcf4dacd09b966751a8b651461a2497d872`. This test branch is local and not included in the `.49` release candidate; separate legacy registry credential migration and independent security review remain open.

**VSOCK reaper live-shim cleanup and reconnect — 2026-11-09.** Follow-up to the earlier `ctr run --rm` smoke: the reaper is owned by the per-VM VSOCK muxer, so waiting after `ctr run --rm` returned was invalid because that command had already shut down the shim. Kept one Alpine container task and its shim running, sent two controlled guest TCP connections through the VSOCK proxy to a host-local endpoint, and observed the exact deferred proxy IDs removed after 5.005s and 5.009s. Both client calls received the endpoint marker; the second connection succeeded on the same still-running VM after the first proxy was reaped. Endpoint was bound only to VM loopback; no external host or credentials were used. Evidence archive `/private/tmp/rheic-vsock-reaper-20261109/vsock-reaper-evidence.tar.gz`, SHA-256 `4821943a7176cad335e78aae45e7b02c9b6c7b9dff54bf4258e7a7566277b27d`. Containerd, task, endpoint, and all test mounts were stopped/removed and verified absent. The environment was nested Lima Ubuntu 24.04.5 ARM64 on macOS, so this validates the pinned shim/libkrun reaper path in that environment, not native Linux host acceptance or daemon `.49` (which still pins runtime `.29`).

**Release-candidate module graph verification — 2026-11-09.** On the exact clean API `.23`, SDK `.21`, daemon `.49`, and CLI `.42` snapshots, `GOWORK=off GOTOOLCHAIN=local go mod tidy -diff`, `go mod verify`, and `go list -m all` passed independently for all four modules. Dependency graph outputs are preserved at `/private/tmp/rheic-release-module-graph-{api,sdk,daemon,cli}-20261109.txt`. This supplements, and does not replace, tagged-dependency CI, SBOM/license workflow, remote release gates, or security review.

**Release-candidate remote-state and branding audit — 2026-11-09.** Read-only GitHub API checks returned 404 for candidate refs API `v0.0.23`, SDK `v0.0.21`, daemon `v0.0.49`, and CLI `v0.0.42`; `gh pr list --state open` returned no open PRs in all four repositories. All four release worktrees remain clean, each has exactly one matching version heading, and `git diff --check origin/main...HEAD` is clean. The API and SDK candidates have only `ci.yml` workflows triggered by main pushes and pull requests; unlike daemon/CLI, they have no tag-triggered workflow. A tag event cannot prevent publication of the public Go source version, so release approval must be completed before creating any candidate tag; this check does not make post-tag enforcement equivalent to tag protection. Confirmed the supplied shark PNG is present in each README at `docs/assets/rheic-shark.png` with identical SHA-256 `713dab64b20019a1a171600ee177e337d283743200d2db2d134ba2548fcda21c`. CLI `.42` TUI renders a block-glyph mask of the shark silhouette and labels it RHEIC. No repository state was changed by these remote/read-only checks.

**Complete README and CLI TUI shark branding audit — 2026-11-09.** Rechecked all locally prepared release/branding worktrees plus the two product-level READMEs. The supplied source PNG SHA-256 is `713dab64b20019a1a171600ee177e337d283743200d2db2d134ba2548fcda21c`; all 17 discovered README files now contain a valid relative image link to identical copies, including CLI DSH/Kimi and runtime build documentation. Existing release candidate branches API `.23`, SDK `.21`, daemon `.49`, and CLI `.42` already contain the image; CLI `.42` renders a blue shark silhouette as Unicode block glyphs. The formerly missing core, gateway, guest, runtime, and current CLI-main branding is prepared on clean local `docs/rheic-shark-branding` branches at commits core `f8d46dd`, gateway `c8d353b`, guest `cb0d2ff`, runtime `e61f561`, and CLI `29207df`, each based on current `origin/main`. CLI TUI was changed narrowly from the existing `.42` shark-logo implementation and its focused race test passed: `/private/tmp/rheic-shark-branding-cli-tui-20261109/test.log`, SHA-256 `7e5095d6bd77fdce265bdcf607212273bf51f49c7e2df4f1edec40ce677292fa`. All branch diffs pass `git diff --check`; source PNG and rendered README links were verified. These five branches remain local because PR publication was not authorized; default `main` visibility awaits PR merge.

**CLI shark TUI full suite — 2026-11-09.** After the focused branding test, ran fresh `GOWORK=off GOTOOLCHAIN=local go test -race -count=1 ./...` on CLI branding branch `29207df` using Go 1.27.3 Darwin/ARM64. All CLI packages passed (five test packages, two packages with no tests); raw output `/private/tmp/rheic-shark-branding-cli-tui-20261109/cli-race.log`, SHA-256 `3d68c46db351a9763161b490f8d482929c2fb2f960d7d23a0107b372a2bc5410`.

**GitHub protection ruleset correction — 2026-11-09.** A fresh read-only REST audit found active rulesets, correcting the legacy branch-protection endpoint's misleading HTTP 404: all four repositories have an active default-branch ruleset requiring PRs, thread resolution, and the configured CI status checks, with no bypass actor. All four also have active `release-tag-creation-v1` rulesets limiting `refs/tags/v*` creation to organization admins, plus `release-tag-integrity-v1` rulesets that deny tag updates/deletions with no bypass. The creation ruleset explicitly grants `OrganizationAdmin` an `always` bypass (the authenticated owner can bypass), so it is an access-control guard, not a cryptographic M7 approval gate. Candidate tag refs remain absent; all four repositories still have zero M7 environments and zero repository variables. Daemon/CLI release workflows fail closed before binary publication, but API/SDK have no tag workflow; an organization admin must still follow the independent-review-before-tag process manually. Full API response evidence `/private/tmp/rheic-github-ruleset-detail-audit-20261109.json`, SHA-256 `d23a59304bf1882b045d2acbc1af5152fa28befef6c5d219e1d6dc16db388bab`. This supersedes the earlier implication that no tag-creation ruleset existed; it does not remove M7 review or owner-bypass risk.

**Daemon `.49` MCP removal race regression included — 2026-11-09.** Cherry-picked the test-only `TestRemovedServerDuringApprovalCannotExecuteCall` into local release branch `release/v0.0.49` as `89abb8c`. Candidate and previously validated test branch have identical tree hash `bf0d76d3e5e7366e01ffe551e0faddcc72fe00f7`; no production source changed. Fresh `GOWORK=off GOTOOLCHAIN=local go test -race -count=1 ./...` passed every daemon package on Darwin/ARM64; output `/private/tmp/rheic-daemon-v049-mcp-removal-candidate-20261109/race.log`, SHA-256 `724964c7681f55c369f37ca8da34a0e7e33b7219cce0292ef117b51d7530a1d4`. Existing Linux ARM64 evidence for this identical source tree is in `/private/tmp/rheic-mcp-removal-race-20261109/mcp-removal-race-evidence.tar.gz`. The candidate branch is now one commit beyond its previously qualified commit and remains local/unpublished.

**Pre-tag M7 approval workflow preparation — 2026-11-09.** Added manual `workflow_dispatch` workflows to all four release candidates: API `526c7797b4d95d24561e6a1ed5ac8846f7bf43c7`, SDK `465f042441f02cb8415c4730fa708b042df1a5f5`, daemon `abddcc4b87bfc217d3f2d8068cd6f825d5164845`, and CLI `48082fe47ee5703dd3a09cf3cfdbfc8d11b8dbc0`. They accept an explicit version, require dispatch from `main`, assert checkout SHA equals the triggering SHA, reject an existing remote version tag, validate the exact non-empty changelog section, then require the `m7-external-security-review` environment and `M7_EXTERNAL_SECURITY_REVIEW_APPROVED=true`. API/SDK now carry the release-notes extractor and its negative/positive shell fixture checks. `actionlint v1.7.12`, `gofmt -w .`/clean format, `git diff --check`, shell fixture scripts, and exact candidate changelog extraction passed in all four worktrees. These are local workflow files; no workflow run or protected environment is configured. GitHub creates a newly referenced environment without protection rules unless an admin configures it, so the missing variable causes the job to fail closed but is not proof that reviewers are configured. For tag creation to be enforced by GitHub, organization admins must configure required reviewers with self-review/bypass disabled, set the approval variable only after independent M7 review, and update each `refs/tags/v*` ruleset with a required deployment on this environment while removing the `OrganizationAdmin` always-bypass. The current remote rulesets do none of that; no tag may be created based only on these local workflow commits. Sources: https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments and https://docs.github.com/en/rest/orgs/rules.

**Pre-tag gate exact-SHA quality follow-up — 2026-11-09.** The pre-tag approval job now depends on a reusable call to that module's complete `ci.yml`; each CI file accepts `workflow_call`. GitHub's reusable-workflow contract says a same-repository `./.github/workflows/ci.yml` call uses the caller's commit and inherits its `github` context, so review approval cannot precede the candidate's full CI pass. Follow-up commits: API `04d3a27`, SDK `e59e5b7`, daemon `02f2014`, CLI `6107eea`. `actionlint v1.7.12`, format check and `git diff --check` pass on both workflow files in all four candidates. GitHub has not run these local workflows; the main-branch rules and protected environment configuration must be installed before this provides an enforceable required deployment. Source: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows.

**Pre-tag guard positive/negative controls — 2026-11-09.** Extracted ref/SHA/tag/changelog checks into `scripts/validate-release-candidate.sh` and added `scripts/test-release-candidate.sh` in all four candidate branches. Identical helper SHA-256: `824a1a7d670b9ea4d80276354fc3efb77b3975025596cd162fcd3e05d390cb34`; test SHA-256: `f847bc151ea4473095d6d93aef2d86a75f4a15ed9ec05d0552d9ebe76303130b`. On macOS/ARM64 all four candidates reported one passing positive control and five rejected negatives: wrong ref, wrong SHA, invalid version, unreachable origin and existing remote version tag. Release-note script controls, actionlint, formatting and diff checks also passed. The same scripts and API `.23` changelog were archived from exact API candidate commit `b7e721e`, archive SHA-256 `b601db49bf2bc5927f3e26bffb395c6b0c74ddad2d80e68b3c0df7e4b94f5adf`, and exercised inside Lima Ubuntu 24.04.5 ARM64; log `/private/tmp/rheic-api-pretag-linux-20261109.log`, SHA-256 `8420640828f93b348207f11c946b9585d3f5b97a9d2656e596bbf58578b1ce1b`, reported the same 1+5 controls. Guest checkout/archive were cleaned and Lima stopped. Current candidate heads: API `b7e721e`, SDK `e9b3324`, daemon `3651acf`, CLI `4296ab5`. This validates the helper logic, not an actual GitHub deployment, environment reviewer configuration or tag ruleset enforcement.

**Release state recheck — 2026-11-09.** A fresh read-only GitHub API inventory confirms candidate tags API `v0.0.23`, SDK `v0.0.21`, daemon `v0.0.49`, and CLI `v0.0.42` are absent; all four repos have zero open PRs, zero Actions environments, and the active `main`, `release-tag-creation-v1`, and `release-tag-integrity-v1` rulesets. Summary JSON `/private/tmp/rheic-release-state-audit-20261109.json`, SHA-256 `b201d24b65089ace8720bc3dc571ec26f9580c1cccf5308efb32e3e8c1971988`. This confirms candidate work remains local and external M7 configuration is still absent.

**D4b guest-secret environment status correction — 2026-11-09.** The earlier 2026-11-05 finding that `${secret:service}` could reach guest process environment was fixed in the selected release branches and is not a current `.23/.21/.49/.42` blocker. Rechecked exact CLI `.42` and daemon `.49` candidate sources: CLI `validateExecEnvEntry` rejects whole/embedded references for `exec -e`; shared `buildExecEnv` covers env files; `run` rejects before client creation. Daemon `normalizeCreateEnv` and `resolveEnvEntry` independently reject the reference before runtime activity. Existing synthetic controls cover Create's ordinary values and rejection, CLI `exec`, `run`, env-file paths, daemon `Create`, and daemon `Exec`; no real credentials are read. See the refreshed security handoff `docs/SECURITY-REVIEW-2026-11-07.md` §9. No behavior change was made in this audit. The previous async request for an owner decision about this already-resolved behavior is withdrawn; no decision is needed for D4b.

**Remote MCP removal during approval regression — 2026-11-09.** Daemon `.49` candidate commit `1c9a8e8` adds a test-only remote counterpart to the stdio approval-removal regression. Its trusted approval callback removes the pending remote server; the test asserts `ApproveCall` rejects the stale snapshot before the vault resolver is called. Production code is unchanged. Fresh Darwin/ARM64 daemon `go test -race -count=1 ./...`, `go vet`, `go build`, strict `golangci-lint` (0 issues), and `govulncheck` (no vulnerabilities) passed. Exact source tree `1db209d8c725f41edccfe98bf536375be582b56f` also passed the full Linux ARM64 daemon race suite in Lima with `GOPROXY=off`; raw output `/private/tmp/rheic-daemon-v049-mcp-remote-race-20261109/linux-full-race.log`, SHA-256 `5a9ee513583cd413f18a22a987e443aa447c2bf447592fed1e083cd710f51eb0`. Focused remote-regression Linux output SHA-256 `9890798dfd3ed4de09a09cf980996ccddb2ca32e2ce7dc55a560c34956ded2eb`; full Darwin race `f1a11bbf6fc03c4e2b7601bb63fca5d830993e373dc67ae124f5f168d4a53928`; lint `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`; govulncheck `3016e51e4eac0d421674d2128bbbdefb2924b4646e0c14a1ab034977ad73fae5`. This closes the removal-during-approval test gap for both stdio and remote sessions. It does not close the separate approval-context disclosure gap or legacy-header migration policy.

**Remote MCP policy revocation during approval regression — 2026-11-09.** Daemon `.49` commit `dbbf2cc` adds a test-only case where the trusted approval callback removes the remote host from the allowlist. `ApproveCall` rejects the request before resolving any vault secret; no production code or network path changed. Candidate tree `f02b154422396b11d3d11d0dda5a83cf5b9a989d` passed full race tests on Darwin/ARM64 and Lima Ubuntu 24.04.5 ARM64 (`GOPROXY=off`); Linux log `/private/tmp/rheic-daemon-v049-policy-revoke-20261109/linux-full-race.log`, SHA-256 `57307a29c47d87a3cfa73b9c2c2667a958c34d0857906970cc9c1183e9b93fd9`; Darwin full race SHA-256 `8ae5d466d632b3834de357a20e930541a639e79b8e40083a27fab0697fc7a9ae`. Vet, build, module tidy/verify, strict lint (0), and govulncheck (no findings) passed on Darwin; output hashes are preserved in the same `/private/tmp/rheic-daemon-v049-policy-revoke-20261109/` directory. The exact candidate source tree now has test coverage for removal and policy revocation while approval is pending. Approval-context disclosure and legacy `Headers` migration remain separate security blockers.

**Pre-tag shell review on Linux — 2026-11-09.** On the exact API `.23`, SDK `.21`, daemon `.49`, and CLI `.42` candidate snapshots, ShellCheck `0.11.0` reported no diagnostics for any `scripts/*.sh`; `bash -n`, `scripts/test-release-notes.sh`, and `scripts/test-release-candidate.sh` passed for each module. Each candidate guard test reported one positive and five rejected negative controls. Raw output `/private/tmp/rheic-pretag-shellcheck-all-v0.11.0-20261109.log`, SHA-256 `18182184a0ac33e8bada54712345f796f5446aba532ed2815da6e7b700de82b2`. Tests ran in the isolated Lima Ubuntu 24.04.5 ARM64 guest; they do not substitute for GitHub CI or configure M7 enforcement.

**Final candidate guard hygiene and state recheck — 2026-11-09.** A fresh `git diff --check origin/main...HEAD` found one extra blank line at EOF in each new pre-tag validation/test script. Removed those blank lines on all four local release branches and committed API `e63cc5167adf7085d38ceb5333ddd94a33e41068`, SDK `466b2b2e0d17842345b1470430776cb3f7e11e30`, daemon `a5d8b7d0e195dabf12d81d700af2f977df6809f9`, and CLI `75240d7b9c11aeaa517d8353f00ddb23dc0aa6d2`. For each final commit, `git diff --check origin/main...HEAD`, `bash -n`, release-note tests, and pre-tag guard tests pass; each guard test accepts one positive and rejects five negative controls. ShellCheck `0.11.0` also reports no findings on all shell scripts in these exact snapshots. Log `/private/tmp/rheic-pretag-final-shellcheck-20261109.log`, SHA-256 `c02a08205ecd5b41d584a464aa089da8e933ff517200796186a99b7a35df35bc`. Read-only GitHub recheck: each remote `main` still matches the candidate base; the four exact candidate tags are absent, there are zero open PRs, zero Actions environments and zero repository variables. Active tag-creation rulesets still grant `OrganizationAdmin` an `always` bypass, while integrity rulesets deny update/deletion without bypass; no required deployment rule is configured. No remote state was changed.

**Strict stable-version validation — 2026-11-09.** Security review found the pre-tag version regex accepted leading zeroes such as `0.0.01`, despite claiming SemVer. Updated the release-note extractor and guard in all four candidate branches to accept only stable `major.minor.patch` components without leading zeroes; the manual workflow input now describes that supported form. Added leading-zero negative controls to both release-note and candidate-guard tests. Exact final heads API `b523c1f48f682e929ac7ba8d16b5fa2d7a2e97b5`, SDK `cf4a9b4154832e7a451f13b8c5f0340e0aca3b03`, daemon `9612ef9955f318a8191f5823e3eec41baf46a753`, CLI `e627c5883751a671a7a9a21007bcd1ed32261450`; each is clean and `git diff --check origin/main...HEAD` passes. Release-note controls and candidate validation report one positive/six negative cases per module; ShellCheck `0.11.0`, `bash -n`, and actionlint `1.7.12` pass. Linux log `/private/tmp/rheic-pretag-strictsemver-linux-20261109.log`, SHA-256 `9faa96a5e4ce9f4d8d3c42c42a48b695776be35119302a54b145f7fe0fe4152b`. No remote state changed.

**CLI installer verification-bypass hardening — 2026-11-09.** Review found `RSBX_NO_VERIFY=1` bypassed checksum and SLSA verification even when the installer downloaded a remote release. CLI `.42` now rejects that override unless the user also specifies an explicit local `--file`; invalid override values are rejected. Added `scripts/test-install.sh` and a Linux `shell-contracts` CI job, documented the behavior, and added the change to the candidate changelog. Exact CLI head `b0c57c0290db996a94c12c559d4202c55c8ccb0f` passed ShellCheck `0.11.0`, shell syntax, installer positive/negative controls, release-note controls, six pre-tag negative controls, actionlint `1.7.12`, and `git diff --check origin/main...HEAD`. Linux log `/private/tmp/rheic-cli-installer-verify-linux-20261109.log`, SHA-256 `347be02fbdf230a725e11996646c696548a0211ee85c26937d706e0df7b8642b`. This is local evidence; the new CI job has not run on GitHub.

**macOS installer fail-closed checks — 2026-11-09.** The installer previously ignored errors from ad-hoc signing and quarantine removal. CLI `.42` now requires signing, strict signature verification, and quarantine removal to succeed before writing the destination binary. `scripts/test-install.sh` injects synthetic failures for each step on Darwin and asserts no output binary is installed. The offline success control uses real macOS `codesign --force --sign -`, `codesign --verify --strict`, and `xattr`; on this macOS 27.0 host the real path and all three mocked failures passed. Linux ShellCheck `0.11.0`, shell syntax, and installer/release controls passed against exact head `010e0ff81ec636532a860abbd8195a6c396ddc4f`, output `/private/tmp/rheic-cli-installer-signed-final-linux-20261109.log`, SHA-256 `12ad4ecb2970abdf5b0b2b772489641707f70a6cc866126e66bc12e6a6cd51df`. macOS/actionlint log `/private/tmp/rheic-cli-installer-macos-review-20261109.log`, SHA-256 `6cea244b128493bd00ad5c4339700e51b0abd9b0fd9c6e9e9e133141751589b3`. Added a macOS runner job; `macos-14` was retired by GitHub on 2026-11-02, so the job uses `macos-15` [per GitHub's runner image documentation](https://github.com/actions/runner-images/blob/main/README.md). The hosted job has not run yet.

**CLI installer exact release-head recheck — 2026-11-09.** Added the macOS hardening to the `.42` changelog at CLI head `28b9da56b9ac069d95417c3efc1d0ef1b01ae6c2`; the Linux and macOS checks were repeated on this exact head. Linux ShellCheck `0.11.0`, `bash -n`, and install/release positive-negative controls: `/private/tmp/rheic-cli-installer-exact-final-linux-20261109.log`, SHA-256 `87cdfcc4a717fcd5860a86c485fd33203e2539db1088247dbd59d0cdf29adc77`. macOS 27.0 `codesign` success, all mocked Darwin fail-closed controls, and actionlint `1.7.12`: `/private/tmp/rheic-cli-installer-exact-macos-20261109.log`, SHA-256 `22aba6f0e19ee1860f1facbe792afbcdc01af9ed62d318333af67a834a76ca84`. `git diff --check origin/main...HEAD` and worktree-clean checks pass. Hosted GitHub jobs remain unrun.

**CLI installer input-boundary follow-up — 2026-11-09.** The installer now validates an explicit or API-resolved release tag against stable `v?major.minor.patch` before calling `gh`/`curl`. `scripts/test-install.sh` stubs both download tools while testing leading-zero, path-like, and option-like values, and proves no download call occurs; positive offline install and Darwin failure controls remain included. Exact CLI head `6de2f556cb2841257d2cbf4d8df0dff8fcb8187b` passed Linux ShellCheck `0.11.0`, shell syntax, installer/release controls, macOS 27.0 installer/signature controls, actionlint `1.7.12`, and `git diff --check origin/main...HEAD`. Linux log `/private/tmp/rheic-cli-installer-hermetic-final-linux-20261109.log`, SHA-256 `0b037c65b94e7ae5099aa863bd309ca414ed70b2dca001b53bc0caaf076d9f9a`; macOS log `/private/tmp/rheic-cli-installer-hermetic-macos-20261109.log`, SHA-256 `c9983b1c09b9fa49a14802e0629605a957b4dad59405a6d86d7ae0e2f38ef2fd`. The new hosted Linux/macOS CI jobs have not run.

**Release and M7 state recheck — 2026-11-09.** Current clean local candidate heads: API `b523c1f48f682e929ac7ba8d16b5fa2d7a2e97b5`, SDK `cf4a9b4154832e7a451f13b8c5f0340e0aca3b03`, daemon `9612ef9955f318a8191f5823e3eec41baf46a753`, CLI `6de2f556cb2841257d2cbf4d8df0dff8fcb8187b`. Read-only GitHub API checks confirm all four exact version tags are absent, no open PRs exist, and each repository has no Actions environment or variable for M7. All four `main` refs still match their local `origin/main` bases. Active tag creation rulesets only enforce creation and give `OrganizationAdmin` an `always` bypass; integrity rulesets block update/deletion without bypass. No required deployment rule exists. No remote state was changed; no PR, tag or release was created.

**Legacy remote MCP header fail-closed regression — 2026-11-09.** Daemon `.49` commit `43a2013ee794caed0fb71e3e6ecdcb8367bc45ab` adds a synthetic upgrade-state regression: a legacy remote registry entry with a literal `Authorization` value remains stored, but a tool call without the trusted host approval provider fails before the injected transport dialer is invoked. This is test-only; it neither rewrites nor deletes user state. Exact source tree `3ccbbcc2c5b2bc848734f70b07554b513a059d04` passed fresh `GOWORK=off go test -race -count=1 ./...` (all packages), `go vet ./...`, and strict `golangci-lint run --timeout=5m` (0 issues). Raw race output `/private/tmp/rheic-daemon-legacy-mcp-failclosed-20261109.log`, SHA-256 `69b9a0a48e2954fd4b24817795afd0f3c349add066d7d6fd78fc66fb880a5b81`. This confirms current fail-closed behavior only. The legacy value would still be applied if a trusted approval provider were enabled, so the owner must choose reject/quarantine/migration and the approval screen must disclose destination/header scope before any production provider is wired. Independent security review remains required.

The same exact daemon source archive (SHA-256 `d0f34d91598a1929724bf7810f6f8c256703e4eb10d8d1dc259493bc5df3d22a`) passed fresh uncached `GOWORK=off GOPROXY=off go test -race -count=1 ./...` on Ubuntu 24.04.5 ARM64 in the isolated Lima VM. Guest output copied to `/private/tmp/rheic-daemon-v049-legacy-mcp-linux-20261109.log`, SHA-256 `082b2bfe0a9d0f1eb7e82148b57c8745a18f984fe218b9facb4204b5aba27a83`. The task-specific archive and guest checkout were removed; the Lima VM was stopped and retained for further owned tests.

**CLI shark logo README alignment — 2026-11-09.** The `.42` candidate TUI already renders the supplied blue shark mask with terminal block glyphs (`█`, `▀`, `▄`), and its three README files embed `docs/assets/rheic-shark.png`. Corrected stale `README.md` wording that still described the previous ember mark; candidate commit `421f0d9cbbac6b19afb2447306bf85eecd49972c`. `git diff --check origin/main...HEAD` passes. The source PNG and all eight release-candidate module README assets have matching SHA-256 `713dab64b20019a1a171600ee177e337d283743200d2db2d134ba2548fcda21c`. This is documentation-only and does not change the prior exact-code-head installer or Linux CLI evidence. Root English/Russian site docs rebuild also passes; raw log `/private/tmp/rheic-docs-check-current-20261109.log`, SHA-256 `c306898d78a8521044070b446c2f7455d488457d59abcf3139a1752a3c603285`.

**Release-note handoff bundle — 2026-11-09.** Ran each candidate's own strict `extract-release-notes.sh` against the exact API `.23`, SDK `.21`, daemon `.49`, and CLI `.42` changelog. All four sections are non-empty and their SHA-256 manifest verifies (manifest SHA-256 `d21b0bdbea8d54f892434c7d0cfde4d289e040c04a4d07fecd77fca2e2b9b67e`). The local handoff bundle is `/private/tmp/rheic-release-notes-bundle-20261109/`; `SOURCE_HEADS.txt` binds each note to the current candidate commit. This prepares review material only; notes are not published and the release remains gated.

**Release state snapshot refresh — 2026-11-09.** Rechecked with `git ls-remote` and GitHub REST API against current candidate heads API `b523c1f48f682e929ac7ba8d16b5fa2d7a2e97b5`, SDK `cf4a9b4154832e7a451f13b8c5f0340e0aca3b03`, daemon `9612ef9955f318a8191f5823e3eec41baf46a753`, CLI `421f0d9cbbac6b19afb2447306bf85eecd49972c`. All four `origin/main` refs match their candidate bases; exact candidate tags are absent; each repo has zero open PRs, Actions environments, and repository variables. Tag creation rulesets still allow `OrganizationAdmin` with `always` bypass; integrity rulesets deny update/deletion without bypass and no required deployment rule is configured. Raw response snapshot `/private/tmp/rheic-release-state-audit-current-20261109/state.txt`, SHA-256 `95ba31079b47bd70ad69499f8e3d78727c033689efa18c214bff40d574681606`. Read-only audit only; no external state changed.

**Linux VSOCK task-delete follow-up — 2026-11-09.** Rebuilt the exact pinned ARM64 libkrun/libkrunfw/kernel/containerd/nerdbox stack in the isolated Lima Ubuntu 24.04.5 VM; verified the official Docker v0.50.1 guest package and extracted rootfs against their pinned SHA-256 values. A held-open AF_VSOCK probe through port 1027 reached only the synthetic host-loopback endpoint. On deleting the task, libkrun logged `deferring proxy removal` for ID `1942715438576174083` at `09:02:32.114Z`; task deletion completed `09:02:32.590Z`. No matching `removing proxy` log appeared after more than 70 seconds while containerd remained responsive. A distinct second task reached RUNNING and its probe successfully reconnected to the same synthetic endpoint. After deleting it, task/container/snapshot lists were empty. Source lifecycle tracing shows the shim calls `krun_free_ctx` during VM shutdown; that destroys the per-VM VSOCK muxer/reaper, and the shim exits about 435 ms after defer, before the reaper's five-second removal interval. Therefore the missing later log does not demonstrate a live proxy leak. The explicit reaper-removal event during task teardown remains unobserved; a separate running-task smoke did confirm deferred removal after about five seconds and successful reconnect on the same live VM. `ss` showed owned listeners plus an accepted Unix relay socket whose peer inode was absent; no owned sandbox task or shim remained. Full raw evidence `/private/tmp/rheic-vsock-taskdelete-final-20261109/evidence.tar.gz`, SHA-256 `c7421fb7b392fc4027b7ca7c39346fff0fc5af32ea5c1bec133deabf72ae5e09`; manifest SHA-256 `552bff1e69aeded40c10e044ed3777583c1d5b8c504851f68fa9e4fc917a4291`. All test-owned processes, mounts, tasks, containers, snapshots and bundle paths were cleaned; Lima was stopped. Nested Lima evidence does not establish native Linux host acceptance, and the daemon `.49` candidate still pins released runtime `.29`.

**M7 approval identity hardening — 2026-11-09.** Independent workflow audit found reusable boolean M7 approval across local release gates. API `.23`, SDK `.21`, daemon `.49`, CLI `.42`, gateway, and guest now require `M7_EXTERNAL_SECURITY_REVIEW_APPROVED_COMMIT` to be exactly 40 lowercase hex characters and equal to `GITHUB_SHA`. Tests cover one matching and four rejected values; they also assert that each gate reads the GitHub `vars` value and declares the `m7-external-security-review` environment. Gated workflow counts: API 1, SDK 1, daemon 2, CLI 5, gateway 1, guest 1. Latest primary candidate heads after provenance-label correction: API `7d1302ff59fb4661f89f621d52e9c6cda2df815f`; SDK `21487900441506ce022e7656929cdfd03b321623`; daemon `836fadd45afbb17e1d7bd67d85d7789329a560aa`; CLI `c97f70f590cbbb43b7f2af36b52eb6b336048c6f`. Gateway `163b00de79a3feb56f416b451a2b4fb74539889a`; guest `c9c02cbf9f9ed6e0635143bfe3568c15b0eefc68`. Release-note/pre-tag/M7 tests and actionlint pass on all four primary candidates; M7 controls pass on gateway and guest; `git diff --check` passes. Latest post-correction raw output `/private/tmp/rheic-action-checkout-label-final-20261109.log`, SHA-256 `0ae3d8e2c2b8d72172f4efbad6fa2faed09311baba38ef735ea96c84a7f2b89d`. Earlier full Linux gate controls remain recorded in `/private/tmp/rheic-m7-gate-wiring-linux-20261109.log`, SHA-256 `99b1a537c8d464978e467af964e137bb3e85456c34a4b489bd6a889a4c959155`; macOS output `/private/tmp/rheic-m7-gate-wiring-final-20261109.log`, SHA-256 `0459427f1bd84458b1758ed5c844fb036537960a0e915d98e7ecb762174cab95`. GitHub's environments remain absent in all six repos, so no reviewer protection exists and no approval/publication occurred. Hosted CI, independent review, native Linux acceptance, and remote tag-rule changes remain open.

**README/TUI brand coverage review — 2026-11-09.** Read-only audit of active release candidates found the supplied shark image in API 1/1, SDK 1/1, daemon 2/2, and CLI 3/3 README files, including CLI agent README relative links. Both root READMEs (`rheic/README.md` and `docs/site/README.md`) include the mark. The CLI TUI mask renders with `█`, `▀`, and `▄`; existing test covers the block-art mark. All candidate PNG assets share SHA-256 `713dab64b20019a1a171600ee177e337d283743200d2db2d134ba2548fcda21c`. No missing branding references were found in that scope.

**Release remote-state recheck — 2026-11-09.** Fresh read-only GitHub checks against the four candidate repositories confirm no candidate tags and zero open PRs; zero repository environments exist in all four repos. Remote `main` SHAs are API `d4f047cd992c7641c0365ff80225714d600acda9`, SDK `c961a81e755c206733aaa7e7d761850d1a0dedd6`, daemon `d6566c9c7ceb3b8ac9101e02e4e89c21a619dc16`, and CLI `ea243c4bcb56dd7d1ab8fcf0ddc762c03c3eef8b`; each local release branch merge-base equals its current remote main. The only active rulesets in each repo are `main`, `release-tag-creation-v1`, and `release-tag-integrity-v1`; creation rule still permits `OrganizationAdmin` with `always` bypass. No remote state was modified. Missing protected M7 reviewer environments, admin-bypass on tag creation, hosted candidate CI, and required owner/reviewer action remain release blockers.

**Gateway/guest M7 and logo follow-up — 2026-11-09.** The active local gate branches in `/private/tmp/m7-release-gate-gateway` and `...-guest` had the same reusable-boolean approval and no README logo. Added exact-`GITHUB_SHA` checks, tests for the GitHub variable/environment wiring, and the approved shark PNG in each README. Final gate branches: gateway `163b00de79a3feb56f416b451a2b4fb74539889a`; guest `c9c02cbf9f9ed6e0635143bfe3568c15b0eefc68`. Linux/macOS synthetic controls and actionlint pass. Raw output is recorded in the M7 identity-hardening entry above. Both new assets match SHA-256 `713dab64b20019a1a171600ee177e337d283743200d2db2d134ba2548fcda21c`. GitHub has no M7 environment in either repo; no PR, tag, or remote change was made. These local gate/README changes do not constitute complete gateway/guest release validation.

**Final release-note handoff bundle — 2026-11-09.** Regenerated all four stable-version notes from the exact final candidate changelog extractors after M7 test hardening; `test-release-notes.sh` passes in every module. Latest bundle `/private/tmp/rheic-release-notes-bundle-final3-20261109/` records primary candidate heads after workflow provenance-label correction and verified checksums; `SHA256SUMS` SHA-256 `842bf413f4b7d2671ba67c9ea19387972b14e4792423094b463bb5a18b57642c`. The bundle is local preparation only; it does not mean the release was approved or published.

**Pinned checkout action provenance label — 2026-11-09.** Independent candidate review found that the four primary `m7-pretag-approval.yml` workflows pinned checkout SHA `11d5960a326750d5838078e36cf38b85af677262` but mislabeled it `v4.2.2`. Read-only upstream ref inspection showed that SHA on `actions/checkout`'s `releases/v4` branch, while the `v4.2.2` tag resolves to `11bd71901bbe5b1630ceea73d27597364c9af683`. Corrected only the inaccurate comments; retained the immutable action SHAs. The four local candidate commits are API `7d1302ff59fb4661f89f621d52e9c6cda2df815f`, SDK `21487900441506ce022e7656929cdfd03b321623`, daemon `836fadd45afbb17e1d7bd67d85d7789329a560aa`, and CLI `c97f70f590cbbb43b7f2af36b52eb6b336048c6f`. `actionlint`, M7 approval tests, pre-tag tests, candidate guard tests, release-note tests, and `git diff --check` pass on all four; raw output `/private/tmp/rheic-action-checkout-label-final-20261109.log`, SHA-256 `0ae3d8e2c2b8d72172f4efbad6fa2faed09311baba38ef735ea96c84a7f2b89d`.

**Gateway/guest CI action pin follow-up — 2026-11-09.** Independent supply-chain review found the local M7 gate branches still used floating `actions/checkout@v4`, `actions/setup-go@v5`, and `actions/upload-artifact@v4` in CI. Cherry-picked the previously verified CI pin commits into the active gateway and guest gate branches, fixing those actions to immutable SHAs and using Ubuntu 24.04 runners. Latest heads are gateway `cc859386131cf79f7e5358f38a7fa088b6bc2b57` and guest `d5854b29009e37e931153a91dd708b378784a9cc`. Full workflow `actionlint`, M7 approval controls, no-floating-version scan, and `git diff --check` pass for both; raw output `/private/tmp/rheic-gateway-guest-action-pin-checks-20261109.log`, SHA-256 `36f2a064a16dcce158d2a4db84141f47da9fb811857e7d26cdee1d750567b9d3`. Changes are local only; hosted CI remains pending.

**Final-head Linux gate checks and CLI-managed VM — 2026-11-09.** Created and booted a dedicated Lima 2.3.0 `rheic-release-linux-review` VM from Ubuntu 24.04 ARM64 cloud image SHA-256 `50e24e1fb79e89116e939d90aa7738f7af48c442fa1bc2510131e0b39c50348e`; guest kernel `6.8.0-147-generic aarch64`. Containerd was disabled because registry-proxy/container runtime tests were not in this workflow-only verification. In the fresh guest, M7 positive/negative controls passed on all six final local branches; the four primary candidates also passed release-candidate and release-note scripts plus `git diff --check`. Raw output `/private/tmp/rheic-final-all-six-linux-gate-checks-20261109.log`, SHA-256 `61d163bd21358e45d201f1c4b6a90e57205dcaa896df162528686495959d6825`. VM is stopped but retained at `~/.lima/rheic-release-linux-review`; temporary verification worktrees were removed. This is Linux guest evidence, not native Linux host acceptance.

**Complete README/TUI logo coverage recheck — 2026-11-09.** Deterministic scan of 24 README files across the four primary candidate worktrees, gateway/guest M7 branches, core/runtime README and branding worktrees, and root English/Russian docs found zero missing shark-logo references. All 16 inspected PNG copies have the supplied asset SHA-256 `713dab64b20019a1a171600ee177e337d283743200d2db2d134ba2548fcda21c`. On the final CLI `.42` worktree, `GOWORK=off go test -count=1 ./internal/command -run '^TestDrawDashboardShowsRHEICBrandAndSandbox$'` passes; TUI artwork uses terminal block glyphs `█`, `▀`, and `▄`. Evidence `/private/tmp/rheic-brand-coverage-final-20261109.log`, SHA-256 `5cfc1ccb6419dfc8d66340b9607c9f2cd81885357dd9d1d158afe8ca5b723f1a`.

**Fresh GitHub release-state recheck — 2026-11-09.** After the final local candidate commits, read-only checks found zero open PRs, Actions environments, or repository variables in all six candidate repos. Primary exact version tags remain absent. Candidate heads: API `7d1302ff59fb4661f89f621d52e9c6cda2df815f`, SDK `21487900441506ce022e7656929cdfd03b321623`, daemon `836fadd45afbb17e1d7bd67d85d7789329a560aa`, CLI `c97f70f590cbbb43b7f2af36b52eb6b336048c6f`; each remains based on the current remote `main` (API `d4f047cd992c7641c0365ff80225714d600acda9`, SDK `c961a81e755c206733aaa7e7d761850d1a0dedd6`, daemon `d6566c9c7ceb3b8ac9101e02e4e89c21a619dc16`, CLI `ea243c4bcb56dd7d1ab8fcf0ddc762c03c3eef8b`). Creation rulesets in all four still allow `OrganizationAdmin` with `always` bypass; exact response snapshot `/private/tmp/rheic-release-remote-recheck-primary-20261109.log`, SHA-256 `972137c4b60950865d84385f12bc285926abf9b86924003c1bdbc2f377186098`. No remote state changed.

**Final six-branch workflow syntax validation — 2026-11-09.** Re-ran `actionlint v1.7.12` over every workflow YAML file in the four primary candidates and gateway/guest gate branches after the final workflow edits. All six passed, along with `git diff --check`; raw output `/private/tmp/rheic-final-six-workflow-lint-20261109.log`, SHA-256 `9b3684662d77a67e11eb88173800ede7214758f6eb35027188f45aff90ce552b`.

**Final workflow action-ref scan — 2026-11-09.** A deterministic scan of every YAML workflow in the six exact local branches found 179 external `uses:` references and zero refs that are not pinned to a 40-character lowercase commit SHA. Checksummed output `/private/tmp/rheic-final-action-ref-scan-20261109.log`, SHA-256 `ec98380f245cd442160b0fa3c496dabcf1bc9d157de864f5c6f13763c76de416`.

**Nested KVM capability probe — 2026-11-09.** A separately named Lima Ubuntu 24.04 ARM64 VM created with nested virtualization enabled exposed `/dev/kvm`; privileged `KVM_GET_API_VERSION` returned `12`. The probe confirms nested KVM capability in a macOS-hosted VZ VM only. Metadata records `HostOS=darwin`, so it does not meet native Linux-host acceptance. The exact daemon `.49` → runtime `.29` live lifecycle is still untested: its available live acceptance harness is Darwin/ARM64-only and the released runtime source has no Linux binary asset bundle. A full Linux test needs a dedicated Linux acceptance recipe/build bundle and exact dependency chain; do not substitute the separate untagged runtime `feature/linux-shim-build` branch. Raw probe `/private/tmp/rheic-nested-kvm-capability-20261109.log`, SHA-256 `23c8617ce17de2e7fbe43a4beafc2ca2de0be6ab63697933d98e23a4871f5787`. The temporary KVM-capability VM was deleted after the probe; the primary stopped review VM remains installed.

**L19 `skills` baseline probe — 2026-11-09.** Inspected installed Docker `sbx v0.50.1` and an official ARM64 Linux package in the isolated Lima Ubuntu 24.04.5 VM. macOS host binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`; Linux `.deb` `2ebbb351dd90b590e32356c10c48af0cf67a3507738f91234f4c84805e324cc6`, extracted guest binary `d3e01d90b60cbceb5ca5624ff2e8d37d10708769a0f534517950b264aa07edcc`. Help and same-version behavior cover `skills add` from Git with optional selected names/force and update tracking, host import from six ordered agent directories, `ls` table/JSON/YAML, `rm`, and persistent-store modes `off/readonly/readwrite` for newly created sandboxes. A synthetic guest-only XDG store confirmed import dry-run/import/list/remove and guest-local Git add v1/update v2/list/remove; all ten CLI invocations exited 0. Import followed a top-level directory symlink, skipped symlinks inside a skill, chose the first matching source directory, and replaced an existing destination directory completely. It imported an empty directory; `add` rejected a repository skill without YAML frontmatter, while a valid local synthetic repository succeeded. Imported entries cannot use repository `update`; re-adding from Git is required. Docker docs: [share agent skills](https://docs.docker.com/ai/sandboxes/workflows/agent-skills/), [skills add](https://docs.docker.com/reference/cli/sbx/skills/add/), [skills update](https://docs.docker.com/reference/cli/sbx/skills/update/). Checksummed commands/stdout/stderr/status evidence: `/private/tmp/rheic-sbx-skills-audit-evidence-20261109/`, manifest SHA-256 `a0e7498bccf9c6a91debd130466704085ab7db9800dc6dec6a2c03568b5617d6`. Only synthetic guest data was used and cleaned; no host skill store or sandbox was read/changed. Rheic CLI/API/SDK/daemon do not implement this feature, so L19 remains absent; wiring it end to end requires an explicit host-store, import/update, trust, default-mode and VM-mount contract. Read-only docs probes do not establish VM mount timing or security of an implementation.

**Registry proxy acceptance and compatibility gap — 2026-11-09.** Independent source review of the daemon `.49` candidate found that `internal/registrycredentials/store.go:205-248` accepts registry authorities with optional ports and bracketed IPv6, while `internal/registry/forward_transport.go:41-48` forwards only an omitted port or `443`. `internal/registry/pull_proxy.go:407-430` rejects redirect authorities with custom ports and IP literals, including IP/custom-port realm authorities; existing tests cover malformed DNS authorities but not this matrix. This is a fail-closed functionality/parity gap; review found no credential leak or bypass from the restriction. Do not broaden accepted authorities until pinned Docker `sbx v0.50.1` runtime behavior is compared on the same Linux platform and redirect/realm credential-scope controls are designed. No live same-version probe was run for this matrix. The gap remains open; adding only negative tests would codify current rejection, not establish compatibility.

**MCP persisted-header upgrade and approval-scope blocker — 2026-11-09.** Independent review of the daemon `.49` candidate found `internal/mcpmanager/manager.go:550-554` accepts stored remote records without revalidating their `Headers`; `internal/mcp/remote.go:291-315,350-352` places stored header values on outgoing requests. Thus persisted v0.0.48 literal `Authorization`, `X-API-Key`, `Cookie`, or custom values can survive an upgrade and be sent if the remote call reaches a configured trusted provider. Current provider absence fails closed; no production provider is wired, so this is an enablement/upgrade blocker rather than a currently reachable production bypass. Approval scope is incomplete: registration approval includes URL but omits header names/value classes (`manager.go:240`); `ApprovalRequest` lacks those fields (`manager.go:62-73`); per-call approval omits destination and header scope (`manager.go:366-371`). Do not enable a provider or alter this security contract without owner direction. Safe implementation direction for a future change: quarantine legacy records with any nonempty headers while preserving recovery data; bind approval to normalized destination and header names/value classes, never values; invalidate pending approvals after scope mutation. Required controls: synthetic v0.0.48 serialized legacy secret/custom headers produce zero fake-endpoint requests and remain recoverable; headerless legacy and benign-static positive controls; destination/header mutation invalidates approval. A separate policy decision is still needed for secret-looking custom static values.

**VSOCK teardown source interpretation — 2026-11-09.** Source trace against pinned nerdbox `28c86e8e16c62a08079531ebe99e24a7bdad3d62` and libkrun `227b2de6ed323fe180e02f871c5f325a90c13cc2` shows that a deferred proxy ID is sent to a detached five-second reaper thread, while shim shutdown calls `krun_free_ctx`, removes the VM context and drops its per-VM resources. In the held-open task-delete smoke, the first shim exited about 435 ms after the defer event; no shim or peer socket remained. The accepted Unix FD was owned by the synthetic Python endpoint and had no live peer inode. Therefore the missing post-delete `removing proxy` line is expected when VM/shim teardown wins the five-second interval; this smoke does not demonstrate a live leaked proxy. The explicit reaper event during task deletion remains unverified, while the separate running-task smoke does prove exact proxy removal after about five seconds and successful same-VM reconnect. Sources: [pinned nerdbox libkrun instance](https://github.com/containerd/nerdbox/blob/28c86e8e16c62a08079531ebe99e24a7bdad3d62/internal/vm/libkrun/instance.go), [pinned libkrun reaper](https://github.com/libkrun/libkrun/blob/227b2de6ed323fe180e02f871c5f325a90c13cc2/src/devices/src/virtio/vsock/reaper.rs), [pinned libkrun proxy update path](https://github.com/libkrun/libkrun/blob/227b2de6ed323fe180e02f871c5f325a90c13cc2/src/devices/src/virtio/vsock/muxer_thread.rs), and [pinned libkrun context release](https://github.com/libkrun/libkrun/blob/227b2de6ed323fe180e02f871c5f325a90c13cc2/src/libkrun/src/lib.rs).

**M7 tag flow hardening and remaining live ruleset blocker — 2026-11-09.** Updated the local release candidates API `06a2ed356221fb9f285904ab35104c3e1a247bf0`, SDK `9578304559f937e2b5182f27eee2dfe1364249be`, daemon `1b9e8ac26c5ddd23bff0ef0ecac0f1260e10b74f`, and CLI `79385cd171e781c92da654ac3bf4a572624e1913`. The pre-tag path validates that the requested version is the newest CHANGELOG entry, runs the full reusable CI, waits for the protected M7 environment and exact commit approval, then creates an annotated tag object and ref through the GitHub API. The tag-creation job uses only `contents: write`, rechecks SemVer/main/workflow SHA, does not checkout or execute candidate scripts, and exposes its token only to the inline API step. A separate daemon/CLI dispatch job has only `actions: write`; it explicitly starts the release workflow because events made with `GITHUB_TOKEN` do not trigger another push workflow. The release job retains the exact-SHA M7 check. Gate controls now run in normal CI and cover both job boundaries, dispatch-repository condition/ref, version binding, tag target, and non-force ref creation. Fresh actionlint v1.7.12, shell syntax, release-note controls, 1 positive/7 negative candidate controls, and 1 positive/4 negative M7 controls pass in all four worktrees. Evidence `/private/tmp/rheic-m7-tagflow-controls-final-20261109.log`, SHA-256 `0ccbbad34c6dcbf1e3ec510abcc56337f03a53d86fa628f7b0cdd5c9c242421b`.

Live GitHub state was rechecked: all four protected environments require `zloymelnik`, disallow self-review and administrator bypass, and have no exact-SHA approval variable yet. Active `refs/tags/v*` creation rulesets have no bypass actors. A least-privilege GitHub Actions `Integration` bypass update was rejected by GitHub with HTTP 422 because that integration is not installed/eligible for the ruleset source or owner organization; response `/private/tmp/rheic-m7-github-actions-bypass-rejection-20261109.log`, SHA-256 `dda4362b3f9a581a1ae3dbfef48c40dffbf23efd32f5eb97ef1c248f561c27d6`. GitHub documents that a tag creation rule permits creation only to bypass actors and lists GitHub Apps as eligible actors ([available rules](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets), [ruleset API](https://docs.github.com/en/rest/repos/rules)). We left the zero-bypass ruleset intact; release-tag creation cannot run until an eligible, narrowly scoped GitHub App is installed and authorized, or the owner chooses a different reviewed policy. The independent human M7 review, exact-SHA variable, hosted CI, native Linux-host acceptance and full `sbx` parity also remain open. No PRs, remote refs, tags, releases, reviewer messages or secrets were created.

**Fresh release-candidate verification and diff review — 2026-11-09.** Revalidated exact clean release heads API `7d1302ff`, SDK `21487900`, daemon `836fadd4`, and CLI `c97f70f5` on Go 1.27.3 Darwin/ARM64. Each passed empty `gofmt -l .`, uncached `GOWORK=off go test -race -count=1 ./...`, `go vet ./...`, `golangci-lint config verify`, strict `golangci-lint run ./...` (0 issues), `govulncheck ./...` (no findings), `go mod tidy -diff`, `go mod verify`, and `go list -m all`; selected test counts were nonzero in all test-bearing packages. Raw outputs: `/private/tmp/rheic-release-candidate-review-20261109/{api,sdk,daemon,cli}.log`; SHA-256 API `0725e603f69522c54a70f202d7199ec6bf86fef9eb4685a6e29f09ded5d208d6`, SDK `64e9e2e60c3d0b22b1886e6fde0d8224a649682af25ded406ca8c2c85aa53676`, daemon `6664d8d77100d30075f0d5120ddba72e767a40ccc45245a40d269c43c3c32099`, CLI `faeb71749726dd3f20fb71874803e9d69b3d6f111e682a0b7e1b88847075e330`. Independent diff review found no new high-confidence security finding; it reconfirmed the existing MCP legacy-header migration and incomplete approval-scope blockers. No source changes were needed. These local checks do not substitute for candidate tag CI, independent external review, native Linux acceptance, exact `sbx` parity, or owner decisions required for security-contract changes.

The same four exact heads also passed fresh `GOWORK=off go build ./...` cross-builds for Linux/amd64, macOS/arm64, and Windows/amd64. Raw outputs in the same directory: API `api-cross-build.log` SHA-256 `eb351deec611f06b95b0c622666534361cd6a6b2ab3d89ee10702d93d815f02b`, SDK `sdk-cross-build.log` `a233f4097f02f4c5288640371b83c4339b9b342ecbcefd95d5e185c077c03ee0`, daemon `daemon-cross-build.log` `ae689212aa14068109493a3d23d0f32e134e59b8fcfd319e388f918f1a822eb1`, CLI `cli-cross-build.log` `4af5168bafc0c7a246375c2e63f8754f80305675e6f6e32a1a436a652ff56180`. Windows runtime/CLI parity remains outside this candidate build check.

**MCP persisted-header migration resolution — 2026-11-09.** Owner explicitly authorized alpha breaking-change deletion of legacy persisted remote MCP static header values. The uncommitted daemon `.49` candidate in `/Users/vladimirzikman/Workspace/opensource/sandboxes/modules/.worktrees/release-sandboxes-daemon-v0.0.49` (branch `release/v0.0.49`, commit `0ac1867850d3814b39e3c90d9eeb2f1236a63db1`, based on `836fadd45afbb17e1d7bd67d85d7789329a560aa`) implements schema-v2 startup migration: remove all legacy remote `Headers` from the active registry and exact managed pre-upgrade sibling backups; preserve registration metadata, host-vault references, unrelated settings/files, and benign static headers added after migration. Backup files are updated in place, not deleted; migration is ordered and fail closed before daemon listen, and is idempotent/retryable. Approval requests now bind normalized destination and deterministic header metadata (names, static/host-vault class, placeholder identifiers) without exposing values; mutable registration maps are cloned; remote host allowlist checks no longer deadlock when listing. Docs and runtime/unit tests cover destructive scope, positive MCP request control, denial of old synthetic secrets, backup preservation/symlink/error/retry behavior, approval scope, and fail-closed startup. Final uncached `go test -race -count=1 -timeout=600s ./...`, vet, strict golangci-lint (0 issues), govulncheck (no findings), build, formatting, module integrity/tidy and diff checks passed; fresh cross-builds for linux/amd64, darwin/arm64 and windows/amd64 passed. Raw daemon test log: `/private/tmp/rheic-mcp-security-migration-final-20261109/daemon.log`, SHA-256 `1e9df30bb4a9c8390781b729d9abf24622d712e47c69e6292f7147bc4d236d9e`. Candidate implementation is committed locally and has not been pushed; it has not received independent security review or hosted candidate CI, so the M7 security gate and release remain blocked. This resolves the owner policy decision and implements the local fix; it does not establish Docker `sbx` parity or native Linux acceptance.

**Daemon MCP migration Linux guest acceptance — 2026-11-09.** Replayed exact daemon candidate commit `0ac1867850d3814b39e3c90d9eeb2f1236a63db1` and exact local API `.23` source in a disposable source copy inside the isolated Lima Ubuntu 24.04.5 ARM64 guest (kernel `6.8.0-147-generic`, Go `1.27.3`, CGO enabled with Ubuntu GCC `13.3.0`). The first attempt correctly failed closed because CGO was disabled and API `.23` is unpublished; the corrected run used a local Go workspace with the exact candidate API checkout, without changing module manifests. Uncached `go test -race -count=1 -timeout=600s ./...` passed (18 packages with tests; version package has no tests), `go vet ./...`, `go build ./...`, and `go mod verify` passed. Raw output `/private/tmp/rheic-mcp-security-migration-linux-20261109/daemon-fixed.log`, SHA-256 `aa3e99669073561cbb284cd3890e385701abdc0677c4f0b24273698bd99e7d7f`. This validates the daemon candidate in Linux ARM64 userspace on a macOS-hosted VM; it does not establish native Linux host/KVM/runtime acceptance, tagged CI, or Docker `sbx` parity. The VM remains running with only toolchain/development packages installed; no sandbox/container was started.

**MCP migration forensic follow-up and re-review — 2026-11-09.** A separate OpenCode source review caught that SQL `UPDATE` alone could leave prior legacy header bytes in SQLite freelist/freeblock pages and WAL history. Daemon `.49` local candidate commit `a77807f29aa945ec695056c4181bc25a7eab250e` enables `secure_delete=ON` in the active store and on each managed backup connection, performs a one-time active-database `VACUUM` before recording MCP schema v2, then requires `wal_checkpoint(TRUNCATE)` after the schema marker and on every current-schema startup (retries an interrupted checkpoint before serving). Raw-file regression fixtures prove the old value exists in an actual WAL before migration, seed an older deleted/freepage value, and check the active DB, WAL, journal and managed backup after completion; managed backup tests verify raw bytes are gone and successful transactions leave no rollback journal. This corrects the prior claim based on logical SQL state alone. SQLite's DELETE-journal mode is retained to preserve backup transaction recovery; if interrupted before a successful startup, recovery may restore the legacy row and journal, and the next startup retries sanitization before accepting RPC. Filesystem snapshots and device-level remanence are explicitly outside the guarantee. The one-time VACUUM may need temporary disk space roughly proportional to DB size and fails closed if it cannot complete.

Exact commit `a77807f` passed fresh Darwin/ARM64 Go 1.27.3 race tests (17 test-bearing packages), vet, strict lint (0 issues), govulncheck (no findings), build, tidy, module verification, format and diff checks. Raw log `/private/tmp/rheic-mcp-security-migration-final-v4-20261109/daemon.log`, SHA-256 `fc7e913f45f777261c3ce56a5a2053b25e8bcb36353fb1aa24141aa00d4a9f07`. Fresh Linux guest replay of exact daemon `a77807f` plus exact local API `.23` candidate source passed race tests (18 test-bearing packages), vet, build and module verification in Ubuntu 24.04.5 ARM64 / Go 1.27.3 / CGO; log `/private/tmp/rheic-mcp-security-migration-linux-final-20261109/daemon.log`, SHA-256 `fed1f604b566b7a6e6999d1376ce98c423d7e595d5e4e0799725ca007a9d58a2`. Three OS cross-builds (linux/amd64, darwin/arm64, windows/amd64) pass; log `/private/tmp/rheic-mcp-security-migration-final-v4-20261109/cross-build.log`, SHA-256 `d5ae0e22d574be64959ca33edda713aac0a19adfa50d5f685241999bac68e485`. Linux evidence is a macOS-hosted VM, not native Linux host/KVM acceptance. The source review's normal-completion finding is addressed; crash recovery remains scoped as above. This local review is not the independent external M7 approval, and hosted tag CI, protected reviewer environment, native Linux runtime acceptance, Docker `sbx` parity and publication remain open.

**DeepSeek V4 Pro security audit — 2026-11-09.** Ran a read-only OpenCode/DeepSeek V4 Pro review of exact local release candidates API `7d1302ff59fb4661f89f621d52e9c6cda2df815f`, SDK `34c0d3c497e931f735f72a2061fb5b39a8d2d97d`, daemon `c200cada65756729a7b14e2060482db800e6bbe6`, CLI `a32dd4c579412c6678e54d02248d35d8f4b5b45b`, against their `origin/main` merge bases. Verdict: no P0 or new exploitable regression; candidates are suitable to submit for human M7 review. The audit confirmed fail-closed secret-header handling, approval-scope binding, startup migration/SQLite erasure, CLI parse-error redaction, and installer checks. Findings: P1 GitHub M7 gate remains configuration-dependent because protected environments/variables and required reviewers are absent and tag creation allows OrganizationAdmin bypass; P2 alpha migration intentionally removes all legacy static remote headers, including benign values (owner-authorized); P2 arbitrary custom header names cannot reliably identify credentials, so the documented contract requires callers to use `secret_headers` for credentials and treats `headers` as public configuration; P3 SQLite does not erase APFS snapshots/device remanence; P3 backup Lstat/open race is limited to same-UID access in trusted daemon state; API contract version `0.0.21` differs from module tag `v0.0.23` but SDK checks the reported contract version correctly. This source audit is neither runtime/parity evidence nor independent human M7 approval. M7/release remain blocked on protected GitHub configuration, exact-SHA external approval, hosted candidate CI, Linux/runtime acceptance and remaining parity gates. Windows runtime remains explicitly deferred. No remote state, tags or releases were changed.

**M7 hardening follow-up — 2026-11-09.** Closed the arbitrary custom-header credential path: API `.24` deprecates static `headers`; SDK `.22` and CLI `.43` reject them; daemon `.50` rejects them in registration and transport and migrates registry schema 1/2 to schema 3 before RPC. The migration also scrubs managed backups and keeps SQLite secure-delete/VACUUM/WAL checkpoint ordering. Exact new local candidates: API `0dd1169e98cc9f4348d80056e6979179f08d55d0` (base `d4f047c`), SDK `3cea82dfe3c337df1aece16900378d29dd2e8074` (base `c961a81`), daemon `9757e6789e601b5b73ed05bd3e8ef69cb71b2610` (base `d6566c9`), CLI `6c7733474c12d0c0d1e4d2f6e9a5cdb34dc0e05c` (base `ea243c4`). Fresh Darwin/ARM64 Go 1.27.3 race suite, vet, strict lint (0), govulncheck, tidy, module verify and build passed for all four; Linux/amd64 cross-builds and release-note/M7/pre-tag controls passed. Logs: `/private/tmp/rheic-vault-only-mcp-api-final-20261109.log` SHA-256 `071b656ca633389042f33bf3f94024304053a16bfe674057403f23fed6a1ee79`; SDK `2057d1c28350c6f3909bd46c5a436e895531973950773612fbb5a690d5ac4d19`; daemon `b695e7ca3b502f8e2efbbc88bccdaa039710835c940a90c8d64762bc51d5b246`; CLI `7a6b95753ac5bf03aa9ae8a42ce6b20fd67ef4ebf7d5a900208d142e9d6e8472`. GitHub config is now fail-closed against tag-admin bypass: each repo has `m7-external-security-review` with required reviewer `zloymelnik`, `prevent_self_review=true`, and tag creation ruleset has zero bypass actors. No approval variable is set yet because it must bind to the exact reviewed/merged commit. The APFS snapshot/device-remanence limit cannot be fixed by SQLite application code; same-UID backup path replacement is inside the trusted host-user boundary. No snapshots were removed. Human review, exact-SHA approval, hosted CI, Linux host/runtime acceptance and full `sbx` parity remain open; no tags or releases were created.

### MCP security follow-up and current M7 state — 2026-11-09

At this checkpoint, the local release candidates were API `06a2ed356221fb9f285904ab35104c3e1a247bf0` (v0.0.24), SDK `9578304559f937e2b5182f27eee2dfe1364249be` (v0.0.22), daemon `1b9e8ac26c5ddd23bff0ef0ecac0f1260e10b74f` (v0.0.50), and CLI `79385cd171e781c92da654ac3bf4a572624e1913` (v0.0.43). The final release-prep addendum below supersedes these identities. Windows behavior was excluded.

Closed DeepSeek follow-ups: remote secret-header injection is pinned to HTTPS hostname plus effective port; persisted remote URLs are revalidated at registry load; SDK and CLI reject malformed/control-byte header names and values; API alpha migration wording is explicit; Unix daemon state directories are enforced as 0700, with symlink and non-directory paths rejected. Tests cover wrong-port requests, malformed stored URLs and state-directory permissions. Managed SQLite backups remain recoverable after interruption and are scrubbed before RPC on successful startup. Same-UID access races remain within the trusted host-user boundary; APFS snapshots and SSD remanence remain outside application control. No user snapshots were touched.

Fresh Darwin/ARM64 Go 1.27.3 race, vet, strict golangci-lint, govulncheck, build, Linux/amd64 cross-build, go mod verify, tidy-diff and module inventory passed on all four final candidates. Existing daemon and CLI fuzz targets passed 30-second runs; API and SDK have no fuzz targets. API buf lint and generated-code drift check passed. Pinned actionlint v1.7.12 and M7/pre-tag/release-note positive-negative controls passed. CycloneDX module SBOMs with license data were generated. Raw race logs: API f5f636346db577e654e46f1946d5e6620d4ef10c980ab82f948402a8eb976679, SDK c41dd99bbd3813a3f569694667187fb927e407e0d478b86040fdc5858aaca9ef, daemon b6994227342d173d1673a0557099f5ce271352e48184e0abf606131df468ecc3, CLI 2f28db9be433b101dc77e31402fa255884d91b6459e70cf79bb3a9acbe34432c; files are /private/tmp/rheic-{api,sdk,daemon,cli}-final-race-20261109.log. Combined static logs are /private/tmp/rheic-{api,sdk,daemon,cli}-final-static-20261109.log; checksums are recorded in the security-review handoff. Fuzz log hashes: daemon 2707e2e3218a2b40730fe5aa413d5678ed304422830ba5d1b77f8c32092cc8ce, CLI b742a9f135c24a1abe73b6cbb99f94fa265712ff7c60a1925f444afd776427e1.

At this checkpoint, API .24 and SDK .22 candidate archives were generated with official golang.org/x/mod/zip.CreateFromDir v0.42.0 and verified against the then-current source. The final release-prep addendum below records recomputed hashes for the final candidate commits. Release order is API → SDK → daemon/CLI. The exact target tags v0.0.24, v0.0.22, v0.0.50, and v0.0.43 were absent at this checkpoint; read-only evidence /private/tmp/rheic-m7-tag-state-final-20261109.log, SHA-256 a675862a362df6237b6a81c7b2382387e6ca693b841045f2a0cec9d9467b7d22.

GitHub environments require reviewer zloymelnik, prevent self-review, and disable admin bypass. Active tag-creation rulesets have zero bypass actors, and the exact-SHA approval variable is unset. An attempted least-privilege GitHub Actions integration bypass was rejected with HTTP 422 because the integration is not installed/eligible for these rulesets. Live settings evidence: /private/tmp/rheic-m7-tagflow-live-state-20261109.log, SHA-256 b1c0cead8843df77c1a26d564c37e6b212673993b32ce4ea2437d710a9550a41f6; rejection evidence: /private/tmp/rheic-m7-github-actions-bypass-rejection-20261109.log, SHA-256 dda4362b3f9a581a1ae3dbfef48c40dffbf23efd32f5eb97ef1c248f561c27d6.

Source-level MCP findings and the earlier configurable admin bypass are addressed, but the current zero-bypass tag rule blocks this automated tag job until an eligible GitHub App is installed and explicitly authorized. M7 also requires independent human review of these exact SHAs, exact-SHA approval, and hosted CI. The candidates remain local; no PRs, reviewer notifications, tags or releases were created. Native Linux-host acceptance and full version-matched Docker sbx parity remain separate open gates.

**Final release-prep integration and security review — 2026-11-09.** Final candidate heads after dependency checksum repair and the portable diagnose-test fix: API `06a2ed356221fb9f285904ab35104c3e1a247bf0`, SDK `ba15e251e33448131a48a56ede25a2f78c21b8d0`, daemon `6d21f3a25da538565744f700aebf3e482b1fe223`, CLI `f1da820a6deaff75a79c99e1afca7a990ded2d3c`. The API .24 and SDK .22 Go proxy archive sums are `h1:LJNPMGWP+/1lnsABz+RzOgaf2R02iSmfxy4pkg6LNf0=` and `h1:0JDbwk+x4uGooUtxaRczTifO5qwO2oSMywwnQSTFF7k=`; SDK, daemon and CLI downstream `go.sum` entries were updated in their own release branches. Exact tagged module archives downloaded with a clean module cache and verified. All four candidates passed uncached `go test -race -count=1 ./...` in an Ubuntu 24.04.5 ARM64 Lima guest with Go 1.27.3, `GOWORK=off`, and a local candidate proxy. Log `/private/tmp/rheic-linux-final-race-20261109.log`, SHA-256 `29aa71f362f00b377c61f3c78d41ea21f9391896c4550c03253612dfacde8da7`. Final CLI also passed `go vet ./...`, `golangci-lint config verify`, strict `golangci-lint run ./...` (0 issues), `go mod tidy -diff`, and `go mod verify`; log `/private/tmp/rheic-cli-final-static-20261109.log`, SHA-256 `24327d14e7d04d0713c16dd4dac10151b585eff8dbaab8f6c2c07f351ac703c1`. The diagnose baseline-shape test injects a positive virtualization result so it does not require `/dev/kvm`; the actual host check is unchanged. All four module worktrees are clean and remain unpublished.

**ВНИМАНИЕ — решения и остаточные риски перед релизом.** (1) Alpha-миграция MCP намеренно удаляет старые статические `headers`, включая безвредные значения; credentials нужно перенести в `secret_headers`/host vault. (2) **Storage boundary принят владельцем:** миграция удаляет активные SQLite/WAL/managed-backup копии до RPC и повторяется после прерывания; SQLite не стирает прежние APFS snapshots или остаточную память накопителя, а same-UID filesystem races остаются внутри доверенной границы пользователя хоста. Это принятое ограничение, не открытый release blocker; не удалять OS snapshots и не заявлять secure erase. (3) Текущий `v*` ruleset без bypass блокирует встроенный GitHub Actions integration; для публикации нужны подходящий установленный GitHub App, независимое exact-SHA approval и hosted CI. Не возвращать admin bypass. (4) Linux evidence получено в Lima VM на macOS-хосте; native Linux-host runtime acceptance и полный same-version Docker `sbx` parity остаются открыты. Windows runtime исключён по запросу. Tags, releases, PR и reviewer messages не создавались.

All four exact candidates also passed Linux `go mod verify`, `go mod tidy -diff` (empty diff), and `go list -m all` with `GOWORK=off` and the final local API/SDK proxy. Evidence `/private/tmp/rheic-linux-final-module-graph-20261109.log`, SHA-256 `799a0ce1ab789298c664468f53e349993eaabb55f90279cf813bd1af1cb42454`. This verifies module resolution without workspace replacements; the API → SDK → CLI and API → daemon → core/gateway/runtime chains use exact module versions.

**SQLite storage state and Linux Go-binary reproducibility — 2026-11-10.** Read-only host check: FileVault is On, `/System/Volumes/Data` has no APFS snapshots, and the listed local snapshots are macOS update snapshots; none were removed. Evidence `/private/tmp/rheic-sqlite-storage-state-20261110.log`, SHA-256 `4f50121917a2d68f90f1e2514853f235be0c027015b3f114516b1f9fd84ed900`. This closes the presence of app-data APFS snapshots on this host at check time, not device-level NAND remanence or external/older backups. Existing migration removes legacy header values from the active DB, WAL and managed backups before RPC; future secret values are host-vault-only. A same-UID hostile process remains outside current isolation and cannot be eliminated by pathname checks alone; a separate daemon identity plus vault broker would be a security/installer architecture change and needs the owner decision requested in this session. Separately, final Linux ARM64 daemon and CLI candidate binaries were built twice from exact sources with Go 1.27.3, `GOWORK=off`, `-trimpath`, VCS stamping disabled, and build ID cleared. Both pairs had identical SHA-256 and byte-for-byte comparison passed. Log `/private/tmp/rheic-linux-reproducible-go-builds-20261110.log`, SHA-256 `bd3d6652a62fed7ec2abd5f0c374c578a7e30af35dd97dfaf77d588afa5131df`. This proves same-environment Go binary repeatability only; it does not prove reproducibility/provenance for libkrun, libkrunfw, kernel, guest EROFS, or a complete release bundle.

**Pinned Linux ARM64 runtime clean-room repeat — 2026-11-10.** In the isolated Ubuntu 24.04.5 ARM64 Lima guest, two independent clean builds used the runtime feature branch's pinned libkrun `227b2de6`, libkrunfw `f14ac64`, Linux `6.12.109` archive (SHA-256 checked by recipe), Rust `1.90.0`, and GCC `13.3.0`. The first comparison exposed nondeterministic Rust source paths from the recipe's random temporary checkout. `scripts/build-libkrun-linux.sh` now remaps that exact checkout to `/usr/src`; two subsequent fresh prefixes matched byte-for-byte for `libkrun.so` (SHA-256 `703d64f6be8cdd4b5c3791350f9a7406d7812e4e26b6f6fdd0133aa20d822acb`), `libkrunfw.so` (`3bdd6fd7bc9f30f0399af04605a5426255dca2a92cdcd8ed0bc05b1429035568`), kernel image (`7393630ad3985b19ee1267f73a793f82bd8d2c841eef9a11533a9ac08f6ae2d3`), and build-info manifest (`f8d301382c9ffbcf1a8b3ef639d5e660e2237dd341ae90398469acae0d3dff4a`). Evidence logs: build E SHA-256 `6916302bb0adb7af0156f3e08c076018a88d5c76dd7e6395be3ef0ee8b6436ac`, build F `fbfd3c0bdbb09be94a7132f721d03ee03bf5da4c7b8639ea0a868d0bbbe602d9`, comparison `737e1bb66df95fd622517cc89410c5180125326d864be15e47b9b86926dc3fa9`, under `/private/tmp`. This closes same-guest recipe repeatability for those artifacts only; build-image/package-set digest, independent expected checksums/signing, loader hardening, Rheic guest init/rootfs, daemon integration, and Linux-host end-to-end acceptance remain open. The run used pinned upstream source, not a releasable Rheic guest bundle.

**Linux runtime branch validation and shim build — 2026-11-10.** Exact runtime feature-branch commit `b02f915` (archive SHA-256 `c181eab27898c0c90b03d8f03e024f0e595aa19f30f74943ee29c15025933034`) passed uncached Linux ARM64 `GOWORK=off go test -race -count=1 ./...`, `go vet ./...`, `go build ./...`, `go mod tidy -diff`, `go mod verify`, `go list -m all`, `gofmt -l .` (empty), golangci-lint v2.14.0 (0 issues), govulncheck v1.9.0 (no findings), and the `FuzzParseManifest` 30-second run (211,526 executions; PASS). Evidence `/private/tmp/rheic-runtime-linux-race-vet-build-20261110.log` SHA-256 `11b9ccbbd270bef8763d70cf7a770be5fdfdc983687a66308e2848074041ea23`; `/private/tmp/rheic-runtime-linux-security-checks-20261110.log` `66bc3170d63a92be2f3682a16ade7f738d9806d9e176132f808e209878dd64fb`.

The pinned nerdbox `28c86e8e16c62a08079531ebe99e24a7bdad3d62` Linux ARM64 shim built successfully against the clean reproducible prefix and its `--version` command ran. ELF SHA-256 `12c0e676729ce9d5b4d7202488b31767688d3d3a7e4570d3d60c17dacdbd8588`; evidence `/private/tmp/rheic-linux-nerdbox-shim-build-20261110.log` SHA-256 `96ac1fd3acd25cd99ddf87d0e4b8253738c7afc9d7952a5b7553d779d6f03ad1`. This is a native Linux compile/CLI smoke, not containerd/KVM task boot or daemon-level Linux acceptance. The current daemon candidate contains no Linux-tagged service live-acceptance equivalent; its owned-VM P-04 service test is build-tagged Darwin-only. Linux is therefore still not fully integrated: the guest module has no Rheic `vminitd`/rootfs, the runtime feature branch is not a published dependency of daemon `.50`, and end-to-end start/exec/network/stop/cleanup has not been shown on a native Linux host. Do not claim Linux release support until those gaps close.

**Linux shim loader hardening proposal — 2026-11-10, owner decision pending.** Review found that pinned nerdbox v0.2.5 searches `PATH` before `LIBKRUN_PATH`, accepts empty entries as the current directory, and can mix library/kernel/rootfs assets from separate directories. A local patch to the uncommitted runtime feature branch changes lookup order: a non-empty `LIBKRUN_PATH` list is authoritative as a search list, invalid/relative entries are rejected, and lookup does not fall back to PATH; when unset, absolute system directories precede absolute PATH entries. It does not require every asset to be in that list or co-located: library, kernel, and rootfs are selected independently, so cross-directory mixing remains possible. Patch SHA-256 `46d88dd8586bb0b961de9eb2e531f49cd86daaa0ce50f84da992c771faaf8119`. Unit tests cover search-list precedence and invalid entries, but not asset co-location. Pinned source vet/build and targeted `go test -race` passed; shim rebuilt and `--version` ran (SHA-256 `1056f222beaad6f742e63554e8271ef0dbfbf3cb0851547394c830793405e839`). Evidence: `/private/tmp/rheic-nerdbox-loader-audit-final-source-checks-20261110.log` SHA-256 `f664966bb03f82a3cc21e38455c90a30cbc2b401e5e6629afef2224b947c519c`, `/private/tmp/rheic-linux-nerdbox-shim-final2-build-20261110.log` `13f0247ab8b98bb5b85e1de0f6e156d83f47bb336087be195ce63e1d5c7f38de`, runtime module validation `/private/tmp/rheic-runtime-linux-loader-hardening-final-checks-20261110.log` `1eb59f0136fbe20c114bb3f62792da421ff9fda78fe41b773a78daa44e41aeed`. Full nerdbox upstream tests were not completed: they require a prebuilt shim fixture and KVM access not granted to the guest user; the owned VM currently exposes `/dev/kvm` to group `kvm`, while this user is not a member. Log `/private/tmp/rheic-linux-loader-hardening-full-20261110.log`, SHA-256 `69f4f2d0ff5cb7817d4c09077aaa9f77bcb82c18587f9b4b9f16b4d747be035a`. This intentionally changes upstream search behavior; exact-version `sbx` parity and caller updates remain required before release. The proposal is not committed pending the owner decision required by AGENTS.md; it is retained as an untracked review artifact and is not wired into the runtime manifest or shim build script. Daemon `.50` still depends on runtime `.29`, so it does not contain this mitigation.

**Loader proposal follow-up review — 2026-11-10.** Static review of the uncommitted patch found that an explicit `LIBKRUN_PATH` with multiple absolute entries is filtered and accepted, while library, kernel and rootfs are selected independently from the resulting search list. Tests cover invalid entries and precedence, but do not require all assets to resolve from one directory or prove their manifest identities at load time. Thus the proposal does not establish the single-bundle property; the local build README was corrected to avoid claiming it does. This is an unresolved integrity issue in uncommitted code, not a finding against the current runtime candidate. Keep the patch out of the candidate pending owner direction on the intentional loader contract; any accepted change needs a regression test for cross-directory asset mixing and exact caller configuration evidence.

**Runtime module follow-up checks — 2026-11-10.** Fresh `GOWORK=off` race tests passed in all three packages at committed HEAD `b693e395f3de74d266d4e3ac8dbc67eec622badd`; vet, strict golangci-lint (0 issues), govulncheck (no vulnerabilities), lint config verification and gofmt also passed. Raw log `/private/tmp/rheic-runtime-linux-followup-validation-20261110.log`, SHA-256 `2cbbf3d9f51853d62608317424af6e07e9f1389369485cb823ef38c7d39853bb`. The worktree contains a separate uncommitted loader proposal, so this is module/build-manifest validation evidence and does not establish that proposal's all-assets co-location or Linux crash recovery.

The proposed nerdbox resolver patch also cross-compiled its targeted test package for macOS/arm64 and Linux/amd64 (`GOOS=darwin/linux GOARCH=arm64/amd64 CGO_ENABLED=0`, `go test -run=^$ -exec=/bin/true ./internal/vm/libkrun`); both builds passed. Evidence `/private/tmp/rheic-nerdbox-loader-hardening-crossbuild-20261110.log`.

**Linux/ARM64 KVM runtime task acceptance and abrupt-shim fault — 2026-11-10.** In the isolated Ubuntu 24.04.5 ARM64 Lima guest (macOS-hosted, not a native Linux host), containerd `2.4.2` loaded the EROFS snapshotter after `modprobe erofs`. A pinned `docker.io/library/alpine@sha256:2e0b81d60597f449baa56dc25d355367869d2dca4cd57e866f1e2b52af3eb55f` image ran through the locally built Linux ARM64 shim, pinned libkrun/libkrunfw, kernel `6.12.109`, and the owned EROFS fixture (`bb7b4ba4df5047d67d0af0ffc9c92b891d8553d4c78a30c14219d079dd003cc3`). Guest printed the positive marker and `aarch64`; exec printed `exec-ok`; exit status 7 propagated; SIGTERM stopped a long-lived guest task; successful `--rm` and graceful stop left task/container lists empty. Evidence: task smoke `/private/tmp/rheic-linux-runtime-kvm-task-smoke-20261110.log` SHA-256 `cf0140a59558dd15c13821ddc92cc7598cb9549df92c4c0db7480b6861a30a25`; exec/exit/graceful-stop controls `/private/tmp/rheic-linux-runtime-kvm-fault-controls-20261110.log` `fdb423a686b7b1431a4321a9f6f109e72726067ae4a54f57824b75c0f1554264`; pinned image pull `/private/tmp/rheic-linux-runtime-smoke-pinned-image-pull-20261110.log` `396e043abf769d7c065afeb344e295b0a0820ac09d3e8967a80dd62a3f88531a`.

The abrupt-shim fault control SIGKILLed only its uniquely named own shim. Containerd removed the task/container records but logged `failed to clean up after shim disconnected`; an EROFS `/dev/loop0` mount remained at the exact task's `state/.../.rheic-kvm-shimkill-20261110/mounts/0`. Evidence `/private/tmp/rheic-linux-runtime-shimkill-fault-20261110.log` SHA-256 `aeed9276da4902fb13cf8669021625b3164f1da4c20e6c40a2201d0247a4b627` and residual mount proof `/private/tmp/rheic-shimkill-residual-mount-proof-20261110.log` `94f9838e6980e7f65e557f6e9e66a7292aa679717ec9ffa3b9d81a18864c21ef`. I verified the exact unique target/source and empty task/container lists, then unmounted and removed only this test-owned path; cleanup passed (`/private/tmp/rheic-linux-runtime-shimkill-residual-mount-cleanup-20261110.log`, SHA-256 `9f58952db7e3f3ee80336f9ae1ab2dd5149c82be355b29760fcd06570afc7741`). Abrupt shim/containerd crash cleanup remains a concrete open fault gate. This acceptance used upstream nerdbox vminitd rootfs, not a Rheic guest init; it does not prove daemon `.50` integration, network policy, full lifecycle with the product service, or native Linux-host behavior.

**Linux rootless runtime boundary — 2026-11-10.** A separate unprivileged containerd instance in the same Ubuntu ARM64 VM loaded the EROFS snapshotter and fetched the manifest-pinned Alpine image, but the rootless KVM task failed closed because the host user cannot open `/dev/loop-control` (owned by `root:disk`, mode `0660`). The earlier default overlayfs unpack also failed at an unprivileged bind mount (`operation not permitted`). No broad `disk` group membership or device permission was granted. The uniquely owned rootless containerd process and its state were stopped/removed after the probe; the pinned runtime bundle and separate rootful task evidence were retained. Raw task-gate log `/private/tmp/rheic-linux-rootless-kvm-gate-20261110.log`, SHA-256 `ea21a1c8c38f9af57f330ac2f834b43a77b79c82a70cd43e5544b897b44394e4`. This does not invalidate the earlier KVM task run under the VM's privileged containerd, but rootless EROFS operation is unsupported in this setup and must not be implied by Linux support claims.

**Linux P-04 service acceptance follow-up and candidate archive checksum correction — 2026-11-10 (superseded).** The first archive calculation cited here was incorrect: it used a populated Go module cache and reported SDK `.22` as `h1:3EIAKDBGkgnNpfxsm5HcqvH626kt6dKXT1OpzyzyUII=`. See the canonical isolated-cache correction below; do not use that SDK hash.

The exact corrected candidate module sources were then archived without `.git` metadata and checked uncached in a fresh Go module cache on Ubuntu 24.04.5 ARM64 / Go 1.27.3 with `GOWORK=off`. API `06a2ed3`, SDK checksum-fix `5f6a7f7`, daemon Linux-test branch `5284557`, and CLI checksum-fix `afe34e1` each passed race tests, vet, strict golangci-lint (0 issues), govulncheck (no findings), build, tidy-diff, `go mod verify`, and `go list -m all`; selected test package counts were API 2, SDK 1, daemon 18, CLI 5. Raw `/private/tmp/rheic-linux-candidate-module-checks-20261110.log`, SHA-256 `f33ecf8d547df374edb2eca9f15a45560e4bc9fa3e2710b0f647423b7719dee8`. All seven candidate fuzz targets also passed Linux 30-second fuzz runs: daemon 3 targets and CLI 4 targets; API and SDK have no fuzz targets. Raw `/private/tmp/rheic-linux-candidate-fuzz-20261110.log`, SHA-256 `c59c66f7d238f8c2ba2e32ba4c5eeaf2ce9be311ce6b477b891cbda621002287`. These checks improve candidate source/dependency validation but do not close hosted tag CI, provider-backed gates, independent review, Linux service networking/runtime integration, Docker parity, or M7 approval.

The daemon `.50` P-04 owned-VM service acceptance was ported in an isolated Linux test branch and executed in Ubuntu 24.04.5 ARM64 Lima with the native Secret Service unlocked in a temporary synthetic keyring and a dedicated rootful containerd config. It passed keyring setup, daemon/service initialization, image availability, and sandbox-scoped credential creation far enough to invoke the EROFS runtime task, then failed closed when the normal-user `ctr` client could not read containerd's root-owned snapshot (`failed to handle upperdir option: open .../io.containerd.snapshotter.v1.erofs/snapshots/2/fs: permission denied`). Running only `ctr` as root passed that client-side snapshot view and booted the EROFS VM, but `ctr run` then failed while creating the container network (`creating netlink handle in container netns: protocol not supported`). A separate test running the daemon as root could not use the user's DBus Secret Service session (`connection reset by peer`). Generic namespace controls (`sudo unshare -n true` and add/delete of an owned temporary netns) passed, so the remaining network error is not evidence that all network namespaces are unavailable. Logs: normal-user service `/private/tmp/rheic-p04-linux-service-acceptance-v4-20261110.log`, SHA-256 `acca96b2c7c54d4297dbb338ba4fdc07161b52f7870d99e0ebb76b14233c4761`; root-only `ctr` experiment `/private/tmp/rheic-p04-linux-service-acceptance-ctrroot-20261110.log`, `140122b70e1a0c4bf40969998fd83d71a531ca62937d04565559d1e33dffada7`; root daemon / user keyring experiment `/private/tmp/rheic-p04-linux-root-service-acceptance-20261110.log`, `335f725d59726b65421418131287ec5c2e7874dfe81fe7cda4219a23c3b9e5fc`. No end-to-end P-04 success is claimed. The evidence exposes an integration/security boundary: user-run daemon + rootful containerd needs a privileged `ctr`/snapshot-view design, while rootless containerd cannot use this VM's loop device, and simply running the daemon as root breaks user-session vault access. Do not add sudo wrappers, broaden device groups, weaken snapshot permissions, or claim Linux parity without a reviewed least-privilege host broker/runtime design. The Linux live-test harness is committed locally as daemon commits `88031a3` and `5284557`; the latter removes the earlier recursive privileged `chown`, replacing it with checked cleanup of only the owned temp root. Source compilation passed for the Linux ARM64 live test and Darwin focused package. The test branch remains unmerged/unpublished pending design resolution, review, and CI.

**Linux P-04 root-mode integration and reproducible guest rootfs follow-up — 2026-11-10.** A source trace localized the network failure to pinned nerdbox `v0.2.5` guest `internal/vminit/ctrnetworking`: both `NewHandleAt` for the container namespace and `NewHandle` for host-link lookup opened all netlink families although these paths only use link/address/route operations. The new experimental `nerdbox-network-route-only.patch` restricts both to `NETLINK_ROUTE`; it does not alter host permissions or networking policy. Added `scripts/build-nerdbox-linux-rootfs.sh`, which checks the exact nerdbox commit, base EROFS SHA-256 `bb7b4ba4df5047d67d0af0ffc9c92b891d8553d4c78a30c14219d079dd003cc3`, patch SHA-256 `521a3370d53515be4f07404b67124e57a387fb62b6c97368d1053fc15ba3f569`, Go 1.27.3, erofs-utils 1.7.1, and refuses output overwrite. Two clean builds produced identical EROFS SHA-256 `96682ae214b6ffe76fd12cc5f3f42a63ba83179733c158b01a213111bb7e6f4a`; the immutable system rootfs intentionally normalizes all file mtimes to the pinned base vminitd timestamp so `mkfs.erofs` metadata is reproducible. Wrong-base digest and existing-output controls passed without creating or modifying outputs. Recipe/repeatability log `/private/tmp/rheic-linux-rootfs-recipe-repro-final3-20261110.log`, SHA-256 `f214da5908c0d6c9dbd57145008d01f72aa488b06ea532ff087c89630ed73adf`; negative controls `/private/tmp/rheic-linux-rootfs-recipe-negative-controls-20261110.log`, `d23d4810aa3f8c1edfc201a90b1ba9a86639df5ff95cc8155448a8697de28d0c`.

With that generated rootfs, the entire P-04 service workflow passed in the isolated Ubuntu ARM64 Lima VM: native synthetic Secret Service credential → Create → guest Exec with placeholder-only environment → Stop → Start → Exec → revoke closes broker and blocks Exec → Delete removes metadata; SQLite scan found no synthetic credential. This specific pass used a root daemon, rootful containerd/`ctr`, and a temporary root-owned synthetic keyring. Raw `/private/tmp/rheic-p04-linux-rootdaemon-final3-acceptance-20261110.log`, SHA-256 `66aafe4c4db97bc5a4262b2ab3403de57d74149629dedf151baa966b0d29f919`. The runtime worktree also passed fresh race tests, vet, strict lint (0), govulncheck, and `runtime-verify`; log `/private/tmp/rheic-runtime-linux-netlink-route-checks-20261110.log`, `c9a0cd2e945b8e8946bb4eb41b98056ea29c7470428692be9c89d560a2970b88`. This supersedes the earlier `no end-to-end P-04 success` statement only for the explicitly root-mode, macOS-hosted VM test. Normal-user integration still fails at root-owned containerd snapshots/FIFO permissions, rootless EROFS still lacks loop-device access, and root daemon access to a user DBus vault is unproven. The patch and build recipe remain experimental/local pending independent security review, product least-privilege privilege/vault integration, native Linux-host acceptance, and version-matched Docker parity; no Linux support claim is closed by this VM result.

**Linux rootfs output race hardening — 2026-11-10.** The EROFS recipe now publishes via a same-filesystem hard link with Linux `ln -T`, so an output file or directory created after the initial check cannot be overwritten or treated as the destination directory. Cleanup removes only the recipe's `mktemp` work/output files, and signal traps exit before cleanup. `sh -n`, `git diff --check`, and Linux positive/existing-file/existing-directory no-clobber controls passed. Runtime commit `b693e39` contains the route-only networking patch and recipe; loader hardening remains unstaged and separate. This is local experimental code, not a supported Linux release path.

**Release preflight and remaining acceptance gates — 2026-11-10.** Per-module release candidates are API `.24`, SDK `.22`, daemon `.50`, CLI `.43`, and experimental runtime `.30`; no publishable product release set or all-green release candidate has been approved. This is a release-preparation checkpoint, not authorization to publish. Windows runtime is excluded as requested. Remaining attention items:

- **Linux support:** P-04 and pinned Alpine task lifecycle pass only in a macOS-hosted ARM64 VM with privileged/root-owned containerd. Normal-user daemon/client access to root-owned snapshots/FIFOs, rootless EROFS loop-device access, a least-privilege runtime/vault broker, and native Linux-host acceptance remain open. The NETLINK_ROUTE guest fix is experimental. Runtime `.30` remains a separate draft candidate; daemon `.50` still pins runtime `.29`, so the Linux runtime work is not yet in the daemon release dependency graph.
- **Docker `sbx v0.50.1` parity:** do not mark the matrix complete. Skills are absent; registry credential storage accepts custom ports that forwarding does not support; remote Docker MCP/OAuth/identity and several agent/runtime behaviors are absent or unprobed. Some signed-in Docker probes could not run without login. Where evidence is docs/help only, runtime behavior stays `unknown`.
- **Cloud/governance/M7:** independent exact-SHA security review/approval is still required. API `.24` draft PR [#21](https://github.com/rheic/sandboxes-api/pull/21), runtime `.30` draft PR [#37](https://github.com/rheic/sandboxes-runtime/pull/37), and M7 gate PRs for [core #10](https://github.com/rheic/sandboxes-core/pull/10), [guest #11](https://github.com/rheic/sandboxes-guest/pull/11), and [gateway #24](https://github.com/rheic/sandboxes-gateway/pull/24) have green hosted CI; none has review/comments. SDK/daemon/CLI candidate hosted PR checks remain dependent on unpublished API `.24`. All eight module repositories now have an `m7-external-security-review` environment requiring `zloymelnik`, preventing self-review, and disallowing admin bypass; no exact-SHA approval variables are set. Active tag rulesets in all eight repositories have zero bypass actors. GitHub Actions tag creation is therefore blocked until an eligible, narrowly scoped GitHub App is installed and authorized. Do not bypass rules or create tags.
- **Fault/reproducibility:** abrupt shim death leaves a test-owned EROFS mount until targeted cleanup. The Go candidate binaries and guest EROFS are repeatable in their recorded environments, but complete native dependency/build-image reproducibility and signed release provenance are not established; the earlier libkrun manual and recipe output hashes differed.

**Abrupt-shim EROFS cleanup source trace — 2026-11-10.** Reproduced on the owned Ubuntu 24.04.5 ARM64 VM: SIGKILL of the owned `containerd-shim-nerdbox-v1` is followed by containerd removing the task/container records, while the exact owned `bundle/mounts/0` remains mounted as `erofs` from `/dev/loop0`; targeted cleanup of that single verified mount succeeds. Raw fault log `/private/tmp/rheic-linux-runtime-shimkill-fault-20261110.log`, SHA-256 `aeed9276da4902fb13cf8669021625b3164f1da4c20e6c40a2201d0247a4b627`; cleanup log `/private/tmp/rheic-linux-runtime-shimkill-residual-mount-cleanup-20261110.log`, `9f58952db7e3f3ee80336f9ae1ab2dd5149c82be355b29760fcd06570afc7741`; residual-mount proof `/private/tmp/rheic-shimkill-residual-mount-proof-20261110.log`, `94f9838e6980e7f65e557f6e9e66a7292aa679717ec9ffa3b9d81a18864c21ef`. Static trace of pinned containerd v2.4.2 shows `cleanupAfterDeadShim` starts the runtime binary's `delete` action; `shim.Delete` invokes `Bundle.Delete`, which recursively unmounts only `bundle/rootfs` before deleting the bundle. Nerdbox's EROFS root image is separately mounted under `bundle/mounts/0`; the existing Rheic patch unmounts recorded host mounts during normal service shutdown, which SIGKILL bypasses. Therefore the current recovery path has no demonstrated owner left to perform the custom mount cleanup after abrupt shim death. Do not add broad mount-table scans or path-derived unmounts: a safe fix needs durable ownership of the exact mount identity plus a supervisor recovery hook that verifies the expected filesystem/source and container/shim state before unmounting. This remains a Linux fault-recovery blocker; the successful targeted cleanup proves recoverability for the owned test resource, not automatic product recovery.

**Linux normal-shutdown mount ownership retry review — 2026-11-10.** Independent review of the runtime `.30` candidate found that the host-mount cleanup patch cleared its path list before stopping the VM. If Stop or recursive unmount failed, mounts were intentionally retained but their retry ownership was lost. Updated the experimental patch so it snapshots paths without clearing them, forgets the cleaned prefix only after Stop and every unmount succeed, preserves concurrently appended ownership, and does not log absolute mount paths on Stop failure. Patch SHA-256 `02b51f9c09a75a5d0efff27aa3f15e5ef5d27d7caf63666eb29ddbaa426995b7`; the patch applies to the pinned nerdbox v0.2.5 source. Fresh Ubuntu 24.04.5 ARM64 / Go 1.27.3 `go test -race -count=1 ./internal/shim/task` and `go vet ./internal/shim/task` passed; raw log `/private/tmp/rheic-linux-mount-retry-review-20261110.log`, SHA-256 `70151820512c9225a72be1486582635d90cd89fd101a25e1a114226dcc768beb`. This fixes retry state for normal shutdown failure, not abrupt shim SIGKILL; supervisor-owned recovery remains open. Candidate changes remain experimental and require hosted CI plus independent review.

Runtime `.30` draft PR [#37](https://github.com/rheic/sandboxes-runtime/pull/37) now contains commits `3161e09` and `21cbe3d` on exact head `21cbe3d5acc2c493a9d6c8d8252e1b17202fee2d`. Hosted run [42776538335](https://github.com/rheic/sandboxes-runtime/actions/runs/42776538335) passed all 12 jobs, including build, race tests, vet, fuzz smoke, lint, vulnerability and SBOM. Windows Build/Test were existing cross-platform CI checks and do not claim Windows runtime support. Run metadata `/private/tmp/rheic-runtime-mount-retry-hosted-ci-20261110.json`, SHA-256 `a5fe622aae3628616290d848395ae1c6a072795ce3262e533d63109413027e8b`. PR remains draft with zero reviews and no review requests; hosted CI does not close M7 or abrupt-shim recovery.

**Linux virtio disk-name overflow review — 2026-11-10.** Runtime `.30` diff review found that the 126-layer raw-disk threshold exceeded the old byte allocator's one-letter `a..z` range, generating invalid `/dev/vd{` paths after 26 devices. The experimental nerdbox patch now generates Linux's base-26 block suffix sequence (`a..z`, `aa..`) consistently for EROFS, multi-device EROFS, and ext4 volume paths and IDs; tests include the 26/27 and later rollover boundaries and the full 126-layer path. Patch SHA-256 `2bd8fc90a7aa823dbdc6a8dfb18470a6927bbd39bd7d983db69259409462c188`. On the pinned v0.2.5 source under Ubuntu 24.04.5 ARM64 / Go 1.27.3, `go test -race -count=1 -json ./internal/shim/task` passed (116 passing test events) and `go vet ./...` passed. Raw JSON `/private/tmp/rheic-linux-layer-index-review-final-20261110.json`, SHA-256 `01d8e7d3a0231f67d23b61cc2b01fcca4b7ddb06ae3f8d34b861c10671e97a15`; selected test names `/private/tmp/rheic-linux-layer-index-review-selected-20261110.txt`, `5de70ca83a1f009009eaca59a31d2b313fdf37584c785f755b39fc0cf9f9f79f`; vet output `/private/tmp/rheic-linux-layer-index-review-vet-20261110.log` is empty (SHA-256 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`). Updated patch and manifest are in runtime candidate `cda946528ed1d11a75105d98d3575867f3a3515b`; hosted run [42777812266](https://github.com/rheic/sandboxes-runtime/actions/runs/42777812266) passed all 12 jobs. Run metadata `/private/tmp/rheic-runtime-virtio-name-hosted-ci-20261110.json`, SHA-256 `dbbde64e8d23df65d529c8a4f42afe66e0253a643edc4c610024eccd365b7b3b`. PR #37 remains draft with no review requests or reviews. Larger than 126 layers still enter the GPT VMDK path, which remains unsupported by the pinned libkrun build.
- **Owner-accepted storage boundary:** migration removes active SQLite/WAL/managed-backup copies before RPC, but cannot erase older APFS snapshots or SSD remanence. Same-UID races remain inside the trusted host-user boundary. These are explicit accepted limits, not application bugs to hide or snapshot deletion tasks; do not claim secure erase.

Release skill preflight is therefore blocked by project gates, independent review, missing exact version selection, and native Linux acceptance. Local candidate checks do not substitute for these gates. Do not tag, publish, or claim Linux/full-parity release readiness until the corresponding evidence is added here.

**Release-note bundle refreshed to Linux candidate heads — 2026-11-10.** Re-extracted API `v0.0.24` (`06a2ed3`), SDK `v0.0.22` (`5f6a7f7`), daemon `v0.0.50` (`5284557`), and CLI `v0.0.43` (`afe34e1`) notes after the candidate archive checksum fixes. All four `scripts/test-release-notes.sh` controls pass. Current local handoff bundle: `/private/tmp/rheic-release-notes-bundle-linux-followup-20261110/`; `SHA256SUMS` SHA-256 `f2a5e549229363013bfb5fb282ba399793aad4962abd5f4caaea668a590a5a0c`. This supersedes the prior `.23/.21/.49/.42` note bundle for these source heads; it remains local preparation, not release approval or publication.

**Canonical candidate module archives and fresh release checks — 2026-11-10.** Generated API `.24` and SDK `.22` ZIPs from clean `git archive` snapshots at API `06a2ed356221fb9f285904ab35104c3e1a247bf0` and SDK `5f6a7f76cd85dc13a7c40ecd217b7436e2ee24df`, then obtained `go mod download -json` sums in a new empty `GOMODCACHE` using only that file proxy (`GOSUMDB=off`). API archive SHA-256 `50b5ab40380ce2d8e80e68b0236101d3e3ba2bc2aaf05a0dc7a8c012de3adae8` resolves to `h1:F0hhBFdEDv7BLMjQQZnpd9eBQhnOk2iXUbMl8ScGSiY=`; SDK archive SHA-256 `51e06c2c1037c8f7caac4fe02163e7528986eb9c9a40c3f10363e0fad42575b7` resolves to `h1:Ydpta9IgSSId72x00mthfoPlzmEbqZKGzEDDDsqejxM=`. The module `go.mod` hashes remain API `h1:R3Hvfvl1WzUaK2f1GVJv7AdPKw5JgHFPqsiWaQYNl94=` and SDK `h1:VKw8YZ7e0yJ7X3ZhUr80CEEgpubaFZgJ2SCx6qENU/0=`. Downstream CLI `.43` `go.sum` was corrected in commit `ee30683`; API/SDK/daemon sums match the canonical archive hashes. Raw archive-resolution evidence `/private/tmp/rheic-canonical-module-archive-verification-final-20261110.log`, SHA-256 `5b721abd7f7e45af2307452bf3b59c78beb91b100cb3f5001a87c150286c80a1`.

API `06a2ed3`, SDK `5f6a7f7`, daemon `5284557`, and CLI source state with the checksum correction in `ee30683` passed uncached standalone Go 1.27.3 checks with `GOWORK=off`: race tests, vet, strict lint (0 issues), govulncheck (no findings), build, `go mod verify`, `go mod tidy -diff`, and module graph. Fresh cache/proxy log `/private/tmp/rheic-canonical-final2-module-validation-20261110.log`, SHA-256 `4316a761baaa2a955d183288fa56d7fe4f6d97de3cdcd977e5f3bc11772f7705`. The host default Go cache still contains an older SDK `.22` archive (`h1:Mo1b…`, created 2026-11-09) from a prior unpublished candidate; its mismatch is correctly rejected. Do not use that populated cache for candidate verification; keep using an isolated module cache until the final tags are published. No candidate tag, hosted CI or remote repository state changed.

**Final local release handoff bundle — 2026-11-10.** Refreshed notes and CycloneDX 1.6 SBOMs with license evidence for API `.24` (`06a2ed3`), SDK `.22` (`5f6a7f7`), daemon `.50` (`5284557`), and CLI `.43` (`ee30683`). All four release-note tests pass; bundle scan found no private paths; all 97 dependency components across four SBOMs contain license evidence. Bundle `/private/tmp/rheic-release-candidate-bundle-final-20261110/`, `SHA256SUMS` SHA-256 `521651584e83902ecf83997e88d51181ba5608977936c40f3e2a410e9a74ebdb`. This is handoff preparation only and remains blocked on the release gates above.

**Linux CLI candidate binary smoke — 2026-11-10.** Built CLI `.43` commit `ee30683` on Ubuntu 24.04 ARM64 / Go 1.27.3 with `GOWORK=off`, an isolated module/build cache, and the canonical API `.24`/SDK `.22` candidate proxy. ELF binary SHA-256 `c650d8491ec1c0d71856c756a5b7f0d998709d2fb6350e7ba8f19cf31bbe1f8e`; `rsbx --help` and `rsbx run --help` both exited 0. The help accurately reports unsupported Docker `skills`, remote kits/cloud, and other feature gaps. Raw output `/private/tmp/rheic-linux-cli-candidate-smoke-20261110.log`, SHA-256 `1c03185301c66013780b38388b624c884bf6ac7934969820e994b531791648f7`. The binary, dependency cache, and transferred proxy were removed after capture. This verifies Linux CLI build/help only; it does not prove daemon-connected user lifecycle or Linux product support.

**Linux CLI surface gaps versus Docker baseline — 2026-11-10.** Review of the full retained `.43` help output confirms the CLI explicitly marks `move`, `setup`, `skills`, `ttl`, and `volume` unsupported; registry kits/builders and cloud/remote kits are also unavailable. Codex and shell agents are labeled preview because auth and live-VM behavior are not fully validated. These are evidenced product-surface gaps, not a claim that every Docker feature is a release requirement. Linux daemon-connected lifecycle remains unverified; see `docs/REVERSE-ENGINEERING.md`, “Rheic Linux CLI candidate surface comparison.”

**Current release-review guest capability check — 2026-11-10.** Read-only inspection of the existing `rheic-release-linux-review` Lima guest reports Ubuntu ARM64 (`aarch64`), `vmType=vz`, `nestedVirtualization=false`, no `/dev/kvm`, and login UID 501 without membership in privileged groups. This guest can run unprivileged CLI/build checks, but it cannot supply KVM-backed sandbox lifecycle or host-mount qualification. Do not conflate it with the separate Ubuntu guest used for the earlier nested-KVM smoke; neither hosted-VM result establishes native Linux-host acceptance. No package, service, or sandbox was started during this check. Sanitized output `/private/tmp/rheic-release-review-guest-capability-20261110.txt`, SHA-256 `f763bbb852764fb346a24eea4f7c6c15fc20ccab78cc9c1228e7ad592066fbc1`.

**Docker Linux nested-KVM prerequisite and auth control — 2026-11-10.** Created a separate temporary Ubuntu 24.04.5 ARM64 VZ Lima guest from the pinned image, with nested virtualization enabled and no host mounts. After adding the test user to the guest `kvm` group and reconnecting, UID 501 could read/write `/dev/kvm`. The exact Docker `sbx v0.50.1` Linux ARM64 binary was extracted from the digest-verified release archive. With a fresh isolated `HOME` and an empty temporary Secret Service keyring unlocked using a one-time synthetic password, `sbx ls --format json` exited 1: `not signed in to Docker; try sbx login`. No login or sandbox creation was attempted. Docker's [install documentation](https://docs.docker.com/ai/sandboxes/install/) places sign-in before the first local sandbox; runtime comparison therefore remains blocked on using an authorized Docker account session. Raw output `/private/tmp/rheic-sbx-linux-runtime-control-20261110.txt`, SHA-256 `efca914a5f4481ffe0af6ca42b766105aebbcbb9fa14322d9c6794b100687db6`. This verifies only the nested-KVM/device-access prerequisites and the pre-runtime auth gate; it is not sandbox runtime evidence. The owned temporary guest was stopped/deleted and its transferred guest binary disappeared with the guest. The host-side verified archive and extracted CLI remain at `/private/tmp/rheic-sbx-runtime-control-20261110/` because the command guard rejected the attempted `rm -rf` as a disallowed deletion pattern; no further deletion method was attempted.

**Pinned Linux Docker CLI registry-credential probe — 2026-11-10.** Downloaded the official Docker Sandboxes `v0.50.1` Ubuntu 24.04 ARM64 `.deb` into the isolated Lima Ubuntu guest and verified the publisher's SHA-256 `2ebbb351dd90b590e32356c10c48af0cf67a3507738f91234f4c84805e324cc6`; extracted and ran the binary without installing it or signing in. `sbx --help`, `sbx run --help` and `sbx secret set --help` were read-only; help advertises `--registry-auth-endpoint` and registry credential commands. A separate synthetic loopback authority probe (`127.0.0.1:59337`, no listener) showed `sbx secret set --registry ... --password-stdin` accepts/stores that authority and exits 0. Docker warned that no keychain was available; its isolated temporary HOME stored the synthetic credential in its own config with mode `0664`. The content was not read or emitted; the uniquely owned temporary HOME, package and extracted binary were removed after capture. Raw logs are retained in `/private/tmp/rheic-sbx-linux-registry-probe-evidence-20261110/`: help SHA-256 `6f5f46b5bc92d81f5021528fb5af012d98aa766fbd7959c4f75e5fadbb5177d6`; synthetic probe SHA-256 `89f7052bfa12921cb48c770c7a0e04863c43bd79fb0062f6e8f106ee85419e5e`. This establishes only CLI-side custom-port credential configuration, not sandbox pull, forwarding, redirect/realm handling, or credential confinement. The Linux runtime parity gap remains open; do not broaden Rheic forwarding based on this result. No Docker login, sandbox creation, service installation or user data access occurred.

**Stale global SDK candidate cache identified — 2026-11-10.** Compared the pre-existing cached `sandboxes-go-sdk@v0.0.22` ZIP (`h1:Mo1b…`, mtime 2026-11-09 21:46 Samara) with `git archive` from current candidate `5f6a7f7`: 11 tracked files differ, including `client.go`, `mcp.go`, README/changelog and M7 workflows. This cache belongs to prior work and was not deleted. The mismatch is expected for different unpublished source trees; use an isolated `GOMODCACHE` for the current candidate until tag publication. File-difference inventory `/private/tmp/rheic-sdk-old-global-cache-compare-20261110/diff.txt`, SHA-256 `a182e2501d5d582163c489fbcd1c1d78c21d2fa47b9d9c99d49f19b0e6c2153c`.

**API `.24` hosted candidate CI — 2026-11-10.** Pushed the clean API candidate SHA `06a2ed356221fb9f285904ab35104c3e1a247bf0` as draft PR [#21](https://github.com/rheic/sandboxes-api/pull/21) on branch `feature/MCP-secret-header-migration`; hosted CI run [42755344406](https://github.com/rheic/sandboxes-api/actions/runs/42755344406) completed successfully (Build, Contract, Dependencies, Format, Lint, Module Tidy, SBOM, Test, Vet and Vulnerability: all pass). PR review and comments are still absent. The PR remains draft for independent review of the security-contract change; this CI does not satisfy M7 exact-SHA approval, does not authorize merge/tag, and does not close dependent SDK/daemon/CLI hosted CI. No reviewer was assigned or notified.

**Runtime `.30` Linux candidate hosted CI — 2026-11-10.** Added experimental Linux ARM64 build notes and an exact-SHA M7 workflow to runtime candidate branch `feature/linux-shim-build`, head `fc1ba3b91aa591704cd07883c879abec7c12dbbc`, then opened draft PR [#37](https://github.com/rheic/sandboxes-runtime/pull/37). Hosted run [42756250940](https://github.com/rheic/sandboxes-runtime/actions/runs/42756250940) completed successfully across 12 jobs (Dependencies, Module Tidy, Build, Format, Vet, Test, Fuzz Smoke, Lint, Vulnerability, SBOM, Windows Build, Windows Test). Windows jobs were existing cross-platform CI checks and do not claim Windows runtime support. Release-note, pre-tag, M7 approval negative/positive controls, `bash -n`, and actionlint v1.7.12 passed locally. Raw CI metadata `/private/tmp/rheic-runtime-v0.0.30-hosted-ci-20261110.json`, SHA-256 `0f36b11eaf37ead241111f2feace1ee978181e5158c0bb1c0c6e16e1ab1eebb9`. The PR has no reviews/comments and remains draft. Runtime `m7-external-security-review` now requires `zloymelnik`, prevents self-review, and disallows admin bypass; no exact-SHA approval variable is set. The active tag rules have no bypass actors, so tag creation remains blocked until an eligible GitHub App is configured and exact-SHA human approval is granted. Linux root-mode VM limits, abrupt-shim mount recovery, and the excluded loader-hardening proposal remain unresolved; this PR is not release approval.

**M7 governance gap PRs for core/guest/gateway — 2026-11-10.** Added `workflow_call` to reusable CI and exact-SHA pre-tag approval workflows with release-note and candidate controls on the current `main` bases. `core` uses only the minimal tag-creation job because it has no release-assets workflow. `guest` and `gateway` add `workflow_dispatch` to their existing release workflows and dispatch those workflows from a separate job with only `actions: write`; the tag job has only `contents: write`, does not checkout candidate code, and never force-updates refs. PRs [core #10](https://github.com/rheic/sandboxes-core/pull/10) head `d67ea783c912ec117e1de1496e261e3362d581be`, [guest #11](https://github.com/rheic/sandboxes-guest/pull/11) head `fc9313d9376bea11b80031ef9d11351cc6a72ae3`, and [gateway #24](https://github.com/rheic/sandboxes-gateway/pull/24) head `6d8a90baf6eb13cb4471c1966eebc9744454dd43` are draft; all PR CI jobs pass. Local actionlint v1.7.12, shell syntax, release-note controls, 1 positive/7 negative candidate controls, and 1 positive/4 negative M7 controls pass. Hosted run metadata hashes: core [42757329216](https://github.com/rheic/sandboxes-core/actions/runs/42757329216), SHA-256 `70b723d97170de43bd1d594905a45e1a7f6115181035e1d60be12768b6555564`; guest [42757329493](https://github.com/rheic/sandboxes-guest/actions/runs/42757329493), `ea46c4faf0f6efc6edb2e03d764b2e1f1494ba5506d9b51d579e76248f781698`; gateway [42757330001](https://github.com/rheic/sandboxes-gateway/actions/runs/42757330001), `363c2cbe8457ef2a848408139618c9ffaf6f31e0c0616b8a975c063ee981533b`. Their protected M7 environments are configured and exact-SHA approval remains unset. Zero-bypass tag rules still require an eligible GitHub App for tag creation; PRs are not release authorization.

**Linux shim candidate re-review: disk budget and cross-platform cleanup helper — 2026-11-10.** Review of the exact patch chain exposed two issues missed by the previous hosted run. First, the allocator's `vda..vdaa` naming tests did not account for `service.go` still rejecting more than 26 aggregate block devices (including the reserved rootfs disk), while the 126-layer test could switch to a GPT VMDK format the pinned libkrun build rejects. The candidate now fails closed before generating that GPT image when Linux would exceed 25 container block disks; a boundary test accepts 25/rejects 26, and the 126-layer integration case now expects rejection on Linux. The multi-letter naming code remains useful for deterministic mapping but does not claim support beyond the enforced aggregate cap. An attempted 128-device limit was discarded: pinned libkrun ARM64 source has 128 MMIO IRQ slots shared among virtio devices, so the full safe disk budget cannot be inferred from a block-disk count alone. Second, the mount-retry helper was defined only in the Linux-suffixed source file while shared service code called it on all targets. Added the matching non-Linux helper; this was caught by the macOS test compile and is now covered by the same patch chain. Both candidate patch files apply in build order to a clean nerdbox v0.2.5 checkout. Fresh macOS/arm64 race tests and vet passed; Linux ARM64 guest race tests and vet passed on the existing isolated Ubuntu 24.04.5 Lima VM; package test binaries compile for Linux arm64/amd64, macOS arm64, and Windows amd64. Raw logs: macOS race `/private/tmp/rheic-linux-disk-cap-review-20261110-race.log` SHA-256 `5ca215ffbf073e913176389764fd44079732edc2cb444036f2c4d77a8984978e`; macOS vet empty log `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`; Linux guest race+vet `/private/tmp/rheic-linux-disk-cap-review-20261110-linux-guest.log` SHA-256 `308bbc3427b51557de66a76a2a6f46975f4af8eef493c38d8185af52826a3948`. Patch hashes: disk cap and allocator `1abfa98b9843118699653fc7f24c8db6b4ae1036ec5c5d6fe0eefb8064a9131f`; cross-platform retry helper `3dc42778b5ed614e456acc466144a826046bc0bb669ec94704d517b1b57d2ec6`. This is package/fault-prevention evidence, not full Linux product or native-host acceptance; abrupt shim SIGKILL still leaves a mount, Linux daemon/rootless qualification and full `sbx` parity remain open. This addendum supersedes the prior inference that the 126-layer raw path was supported end to end.

**Runtime disk-budget review hosted verification — 2026-11-10.** Runtime PR #37 head `3aa3108b75d8e91790a8a6fbfda1e3efec964042` passes all 12 jobs in run [42781128671](https://github.com/rheic/sandboxes-runtime/actions/runs/42781128671), including Linux/macOS tests, Windows tests/build, lint, fuzz, SBOM and vulnerability scan. The first run at `70eac20` correctly failed the manifest digest check after patch updates; commit `3aa3108` refreshes only the two affected tracked patch hashes and the clean rerun passes. Run metadata `/private/tmp/rheic-runtime-disk-cap-hosted-ci-20261110.json`, SHA-256 `31fccaf2c197ae0dd20e72ff1f742b6d99b855a360d0605e5b38b602a8b6b865`. PR #37 remains draft, with no reviews or review requests. The hosted result validates the runtime repository gates; it does not close M7 owner approval, independent security review, native Linux VM acceptance, SIGKILL mount recovery, or full Docker parity.

**Linux block-limit documentation and hosted CI — 2026-11-10.** Corrected `build/README.md` and the shim builder comment to state that Linux declines raw block mappings above 25 container disks plus the reserved rootfs disk before unsupported GPT VMDK generation; `setupMounts` then uses its existing host-mount/virtiofs fallback. The Linux acceptance limits are detailed in the following source recheck. This replaces the earlier misleading claim that Linux supported 126/128 raw layers. Runtime PR #37 head `6d17e07b5ca1d12985b35166755866885bb8f0ee` passes all 12 hosted jobs in [run 42800034679](https://github.com/rheic/sandboxes-runtime/actions/runs/42800034679); metadata `/private/tmp/rheic-runtime-linux-cap-doc-hosted-ci-20261110.json`, SHA-256 `4367b4170f5dc4c808f1e4c379c476f0349000497bbfeb54df898050d571af18`. The PR remains draft without reviews. This documentation correction does not close the Linux native-host, abrupt-shim recovery, parity, or M7 gates.

**Linux large-EROFS fallback semantics recheck — 2026-11-10.** Source trace found that `setupMounts` catches `errdefs.ErrNotImplemented` from `transformMounts` and calls Linux `mountutil.All(ctx, rootfs, lmounts, originalMounts)`, then exposes the assembled rootfs through virtiofs. Therefore the 25-container-block-disk guard declines the raw block/GPT representation; it does not reject the whole task. Large stacks may proceed through host EROFS mounts if the host permits them. This is a higher-privilege path and rootless acceptance is not established. The existing Lima Ubuntu guest has no `/dev/kvm` and no `mkfs.erofs`; no live host-mount or VM fallback control was run. Package race/vet evidence only verifies the sentinel boundary, not a successful privileged mount. Candidate README and builder comments now describe this fallback. Review hashes: nerdbox patch SHA-256 `3df47b5267861607b37d9a1f1baf3b5b2c6e36abdd62b1f864fcf75deb9e2`; Linux guest package race+vet log `/private/tmp/rheic-linux-fallback-review-20261110-linux-guest.log`, SHA-256 `d2b0a54e64f25af0c67e2b971fa8a77af6ead7eb161d4d0806d06bb5e11eb6fb`. **Owner attention:** the host-mount fallback is unqualified for rootless Linux, and its behavior against the Docker v0.50.1 baseline is unknown. This does not resolve abrupt-shim mount recovery; SIGKILL still bypasses the shim's normal cleanup owner.

Runtime PR #37 carries this correction at head `3535a23e343d5a7ba421509a6c1a9e5d8f7f1168`; hosted run [42801154715](https://github.com/rheic/sandboxes-runtime/actions/runs/42801154715) passes all 12 jobs. Metadata `/private/tmp/rheic-runtime-linux-host-fallback-ci-20261110.json`, SHA-256 `1b06383ca9753f84aabb2aacb5ebbb6f7ba999e7e05ff34f438cd7e033bd5ce3`. PR #37 remains draft without reviews; hosted CI does not provide live fallback, rootless, native Linux, SIGKILL recovery, or parity evidence.


**Linux large-EROFS host fallback live control — 2026-11-10.** Follow-up to the source-only recheck above: an isolated Ubuntu 24.04.5 ARM64 Lima guest with EROFS enabled and a uniquely owned synthetic EROFS image successfully ran the patched `setupMounts` path as root with 26 EROFS mount entries, crossing the 25-container-disk raw-mapping budget. The call returned one virtiofs mount, exposed the assembled rootfs, and the synthetic marker was readable. Test output `/private/tmp/rheic-linux-large-erofs-host-fallback-live-20261110-retry.log`, SHA-256 `5862325ba7447469262bcb81737030d9f2fbe88d333962351e5acd7a369fe062`. Test cleanup removed its exact mount paths; the uniquely associated `/dev/loop0` was verified against the test image, detached, and the temporary guest directory was removed. This proves privileged host mount and virtiofs fallback mechanics in this VM only. It does not test a libkrun VM boot, rootless operation, native Linux host, Docker parity, abrupt-shim recovery, or production policy around privileged mount setup. The earlier statement that no live host-mount control was run is superseded by this addendum.

**M7 tag-bypass audit and correction — 2026-11-10.** A fresh detail-level audit found that four repositories still allowed `OrganizationAdmin` to bypass the active release tag-creation rule, contrary to the earlier inventory: runtime, core, gateway, and guest. Removed only those bypass actors; the active `refs/tags/v*` creation rules were preserved. A verification pass across all eight module repositories (API, Go SDK, daemon, CLI, core, gateway, guest, runtime) now reports an active rule, zero bypass actors, and `current_user_can_bypass=never` in each. Sanitized audit output `/private/tmp/rheic-m7-tag-ruleset-audit-20261110.txt`, SHA-256 `f34441b3aab0616a1c3ce28480fa7933c0ea0e037362b2e2900397f52c13c166`; runtime protected environment readback `/private/tmp/rheic-runtime-m7-environment-20261110.json`, SHA-256 `42f6fa15ee370119fc00a2e1eaaa5e46a6a1d70db470802304db314141490ec4`, confirms required reviewer protection with self-review prevented. No exact-SHA approval variable was set, no tag was created, and no PR was merged. This closes the administrator-bypass gap only; independent review and exact candidate approval remain required.

**Rheic shark logo across module READMEs and TUI — 2026-11-10.** Prepared local documentation branches for all eight modules. The supplied blue shark PNG (`SHA-256 713dab64b20019a1a171600ee177e337d283743200d2db2d134ba2548fcda21c`) is linked from all 12 tracked README files: API `1bb6d9e`, SDK `b17a81a`, daemon `ee2d959`, CLI `29207df`, core `8306cbc`, gateway `c2f270d`, guest `42889be`, runtime `6eab0fc`. The CLI branch also renders a compact block-character shark in the TUI; fresh `GOWORK=off go test -race -count=1 ./internal/command` passed (`/private/tmp/rheic-cli-tui-brand-20261110.log`, SHA-256 `4761710387c5c30f26b58e30bd98cca0cdb80b3c309755bf3819cac1d76d3f57`). A static check confirmed all 12 relative logo links resolve and `git diff --check` passed. These commits remain local and unpushed; they need normal PR/CI review before integration. No product runtime behavior changed beyond the CLI TUI presentation.

**M7 protected environment readback across all modules — 2026-11-10.** Queried the live `m7-external-security-review` environment and its environment-level variables endpoint in API, Go SDK, daemon, CLI, core, gateway, guest, and runtime. Each environment currently has one required user reviewer and `prevent_self_review=true`; `M7_EXTERNAL_SECURITY_REVIEW_APPROVED_COMMIT` is absent in all eight. The existing active tag-creation rulesets also remain zero-bypass per the separate audit above. Sanitized readback `/private/tmp/rheic-m7-environment-audit-20261110.txt`, SHA-256 `d13428cc2583a3da0585d683b1944d929306fdaa769715664916048e0c3eaaa7`. This confirms fail-closed configuration, not approval: no reviewer was contacted, no variable was set, and no tag or release was created.

**Shark branding PR/CI follow-up — 2026-11-10.** Published draft PRs for the prepared module branches: API [#22](https://github.com/rheic/sandboxes-api/pull/22), SDK [#20](https://github.com/rheic/sandboxes-go-sdk/pull/20), daemon [#86](https://github.com/rheic/sandboxes-daemon/pull/86), CLI [#61](https://github.com/rheic/sandboxes-cli/pull/61), core [#11](https://github.com/rheic/sandboxes-core/pull/11), gateway [#25](https://github.com/rheic/sandboxes-gateway/pull/25), guest [#12](https://github.com/rheic/sandboxes-guest/pull/12), runtime [#38](https://github.com/rheic/sandboxes-runtime/pull/38). Hosted checks pass on seven branding PRs; daemon #86 has one confirmed race failure in pre-existing `TestRunWiresPolicySync`. The isolated daemon test fix is draft PR [#87](https://github.com/rheic/sandboxes-daemon/pull/87), commit `1e719d5`; its required hosted checks pass (draft attestation skipped), 10 focused race repetitions and the full daemon race suite pass locally. No PR has reviews or review requests. Keep #86 open; rerun its CI after the separate fix is integrated. No PR was merged and no tag/release was created.

**Linux ARM64 Docker CLI baseline capture — 2026-11-10.** The official Docker install guide supports local Linux sandboxes on Ubuntu 24.04+ with KVM enabled and user access to `/dev/kvm` ([install requirements](https://docs.docker.com/ai/sandboxes/install/)); therefore Linux runtime remains a required parity platform. Downloaded the official [`sbx v0.50.1` release](https://github.com/docker/sbx-releases/releases/tag/v0.50.1) Linux ARM64 tarball; local SHA-256 matched the release API digest `2bccab5812d5728e96ff860389ff4ed150c0a81dc7d188d8b95136c6de8b64bd`, and its attached provenance subject named that same archive digest. Extracted only the `sbx` ELF into the owned Ubuntu 24.04.5 ARM64 Lima VM; binary SHA-256 `d3e01d90b60cbceb5ca5624ff2e8d37d10708769a0f534517950b264aa07edcc`, version `v0.50.1 ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`. Compared Linux and macOS/arm64 help output: root, `run`, `env`, `mcp`, `diagnose`, `policy approval`, and `policy approval ls` matched byte-for-byte. Linux `policy --help` alone omits its `approval` child from the listing, but explicit `policy approval` help/ls exist and match; do not treat this as an unsupported command. Captures: `/private/tmp/rheic-sbx-linux-arm64-cli-surface-20261110.log` SHA-256 `de8d4038edf414fc21bc17c050c6dd62b934372fb2e4f801c9f9b1e227a5feea`; comparison `/private/tmp/rheic-sbx-linux-arm64-cli-help-compare-20261110.txt` SHA-256 `8e84fd52de59af38b28905b9110ff61e5dab97db7e9fe6f328227c4fd28436cd`. The VM lacked `/dev/kvm`; no sandbox, package installation, daemon or service was started. The temporary binary and archive were removed. This closes only sampled Linux CLI surface evidence; it does not close Linux runtime lifecycle, native-host acceptance or full `sbx` parity.

**Live open-PR and CI refresh — 2026-11-10.** Queried all eight module repositories. Fourteen open PRs remain draft with zero reviews; thirteen have no failed or pending checks (daemon branding #86 has only `Test` failed; daemon test-fix #87 has all required checks passing and its draft attestation skipped). The seven other README/TUI branding PRs remain green. The API #21, core #10, gateway #24, and guest #11 M7 workflow PRs are green but unreviewed and unmerged. Exact PR heads and check summaries: `/private/tmp/rheic-open-pr-gate-refresh-20261110.txt`, SHA-256 `4ea47ed83486ce4dc68e6489898c8944304f229d874803a4d10e01fcfdde4928`. This readback changes no remote state and does not satisfy M7 approval, external review, or merge requirements.

**Release authorization and tag refresh — 2026-11-10.** Read back the live `m7-external-security-review` environment, its exact-SHA variable, and active release-tag creation rules in all eight module repositories. All eight require one reviewer, prevent self-review, have no `M7_EXTERNAL_SECURITY_REVIEW_APPROVED_COMMIT`, and have one active tag-creation rule with zero bypass actors. Candidate tags API `v0.0.24`, SDK `v0.0.22`, daemon `v0.0.50`, CLI `v0.0.43`, and runtime `v0.0.30` remain absent. Sanitized output `/private/tmp/rheic-release-gate-refresh-20261110.txt`, SHA-256 `06c4e58d6a64930e479796c29639b8c07e22ce4ef75cb5360be1edb69d0dc904`. No reviewer was contacted, no variable/ruleset was changed, and no tag was created. The release cannot enter tag phase without the required human exact-SHA M7 approval and an eligible authorized tag actor.

**Committed Linux runtime HEAD live smoke — 2026-11-10.** Built exact runtime commit `3535a23e343d5a7ba421509a6c1a9e5d8f7f1168` from its committed archive (`cd051eb1a0961deaba3cec37c1a3878704aa41f886c49c75c8dc4493b44e695e`) in a fresh Ubuntu 24.04.5 ARM64 Lima VM with nested KVM and no host mounts. The first pinned libkrun build exposed missing Ubuntu `python3-pyelftools`; after installing that package in the disposable VM, the full pinned libkrun `227b2de6ed323fe180e02f871c5f325a90c13cc2`, libkrunfw `f14ac64ca8a04c6c9d76cac1c61ee050809c88c9`, and kernel 6.12.109 recipe completed and the prefix verifier passed. The production shim (`9ba96154b3443403494346b75e32570dfa141913d93873d45fc37dba4253d9d1`) and rebuilt guest EROFS rootfs (`96682ae214b6ffe76fd12cc5f3f42a63ba83179733c158b01a213111bb7e6f4a`) were generated. The official containerd/nerdctl 2.4.2 ARM64 archive passed its pinned SHA-256 `fe0ef0e9840ee8932640e6058f84b7fa98050f9726e44af44883a5b804ae830e`; a task using the pinned Alpine index `sha256:2e0b81d60597f449baa56dc25d355367869d2dca4cd57e866f1e2b52af3eb55f` printed `RHEIC_RUNTIME_HEAD_3535A23_OK` and containerd logged exit status 0. A live `/proc/94173/maps` capture confirms the shim loaded this build's `libkrun.so.1.19.6`. After normal task shutdown, both task/container lists were empty and the task's exact `bundle/mounts/0` path was not mounted; the runtime prefix verifier passed again. The smoke required rootful containerd/`ctr` because the owned overlay snapshot is root-owned; this is not normal-user product integration. Containerd again logged libkrun `deferring proxy removal` warnings during shutdown, so the existing teardown-warning/reaper gate stays open. This is macOS-hosted nested-KVM ARM64 evidence only: it does not establish native-Linux-host support, least-privilege daemon/vault integration, bit-for-bit reproducibility, Docker parity, abrupt-shim mount recovery, or M7 approval. Raw evidence is under `/private/tmp/rheic-runtime-head-3535a23-live-20261110/`; `SHA256SUMS` SHA-256 `841be25f9f553051876fa7659eacd3a8563781e7add57c14392066734bd9e7a3`. The failed first build and an initial task setup with an incorrect asset search path are retained in the evidence directory rather than counted as successful runs.

**MCP header CLI syntax compatibility — 2026-11-10.** CLI candidate branch `feature/P-39-mcp-header-syntax-parity`, commit `704019544ec232a7ca275ee4cb844abbe4a32582`, adds Docker-compatible `rsbx mcp add --header` syntax as a vault-reference-only alias. Both `--header` and `--secret-header` flow into the typed `secret_headers` contract; literal values and case-insensitive duplicates across the two flags are rejected, and static `Headers` remains empty. Regression tests cover alias routing, literal rejection, duplicate rejection, and redaction. Fresh race suite, vet, build, strict golangci-lint (0 issues), govulncheck, module verification/tidy, and Linux/arm64, Darwin/arm64, Windows/amd64 compile-only checks passed using an isolated module cache and checksum-verified proxy fallback. Evidence manifest `/private/tmp/rheic-cli-mcp-header-parity-20261110/SHA256SUMS`, SHA-256 `aac4881e842e751b1ab2cecc85a4aaa3c78dd48131367cf9a95c0467ad5c85e1`. This closes the flag-name discrepancy only. Docker's public/literal custom-header behavior remains deliberately unsupported under Rheic's vault-only contract; full MCP runtime parity, hosted candidate CI, independent M7 review, and tag authorization remain open. No Docker login, remote registration probe, push, PR, merge, or tag was performed.

**Branding merge train and daemon policy-sync CI recovery — 2026-11-10.** The README/TUI shark branding branches were promoted after their complete required CI passed: API PR #22 → `001eecdaa88944eda937bd98a1115a564e8df6a8`; Go SDK #20 → `589f326c82fb87263ef87473b9223ba3bf38586b`; CLI #61 → `1a5409766b410425bc0ff3be97dae1c5497b64b0`; core #11 → `7e3d75dc1348cf709b800eebf18e5660f0dccacd`; gateway #25 → `b520b091c9e6aab7b5ef9cdddb8c6b9fa862dd4b`; guest #12 → `991e2b37c47b43a2193c9c8fdcf1647e59145faa`; runtime #38 → `cac308b62f9f3588e1fd6448b0bb893e66bb2487`; daemon #86 → `62e123fe0e9230db1e08d9c51fa1bee552c4d1df`. Daemon #86 initially failed `TestRunWiresPolicySync` on the pre-fix branch; daemon PR #87 added deterministic startup request synchronization and cleanup, passed all required CI jobs, and was squash-merged as `2a0af075c766ab579969874770df960b3e00d9a5`. Rebasing #86 onto that main commit triggered fresh all-green CI run `42846619431`, after which #86 merged. This closes the README/TUI branding work and this CI test flake; no release candidate was tagged. Fresh open-PR inventory now contains only API #21 (MCP vault migration), core #10, gateway #24, guest #11 (M7 workflow gates), and runtime #37 (Linux ARM64); required checks are green on all five. These remain draft/unreviewed. All eight M7 environments still lack exact-SHA approval, and tag rules still have zero bypass actors. The release dependency chain (API `.24` → SDK `.22` → daemon `.50` → CLI `.43`, plus runtime `.30`) remains unpublished; native Linux/user-privilege acceptance, abrupt-shim mount recovery, independent reproducible-build evidence, and complete `sbx` parity remain unresolved. No reviewer was contacted and no tag/release was created.

**All-module M7 gate activation and final blocker refresh — 2026-11-10.** Added the protected exact-SHA pre-tag release gate to every module `main`: API PR #21 `6414dc6ae7b0c45e849e4cc6b2c9e926814dcf54`; SDK #21 `62c3d646227231e8e24a7f7f23ca41649a1a9214`; daemon #88 `15c799f261828b2e5e1d7d49ac8114c59e5576df`; CLI #62 `ea041f9a98d1698475c45b2b1eebe0a3b415cefd`; core #10 `2f5351ab923bf18ebca994d1da31f0d131f0e0ec`; gateway #24 `8a639919a87bc30ac3f6376c269afdf2f93d4a33`; guest #11 `024560b7eb63346455f9c42d4548f55881de17c3`; runtime #39 `787956d4d8c84b20a6a37638b6d9a0f4cd304aa4`. These workflows validate the exact main SHA, SemVer/changelog and tag absence, require approval in the protected M7 environment, isolate tag creation and optional release dispatch permissions, and contain positive/negative controls. Candidate PR CI and post-merge `main` CI passed for every gate; the daemon first gate run exposed a missing `workflow_dispatch` addition to its release workflow and the CLI first run caught an omitted M7 workflow file in the commit. Both were fixed and the final exact SHAs passed. The gate-only CLI PR also carries the already-reviewed installer offline/source-denial controls and exact-SHA checks for image publication. The runtime gate PR contains governance only; Linux runtime implementation remains separate in draft PR #37. All eight M7 environment variable readbacks still show `M7_EXTERNAL_SECURITY_REVIEW_APPROVED_COMMIT` absent; active tag rules still have zero bypass actors. No approval was invented, no external reviewer contacted, no tag or release created.

The vault-only Docker MCP `--header` compatibility change was cherry-picked into local CLI release candidate `release/v0.0.43` as `4623c4ccd675529ce810cd96c3a1cc2d18a0953c`; its source tree exactly matches tested feature commit `704019544ec232a7ca275ee4cb844abbe4a32582` (tree `60aa3e7e04a4abd0e8715d935483c9ed87595da5`). This candidate remains local and untagged because API/SDK dependency tags and exact-SHA M7 authorization are not available.

Fresh open-PR inventory: only runtime PR #37 remains open/draft, with all required candidate CI green. Release remains blocked by independent exact-SHA M7 approval and an authorized tag-creation actor. Product/security blockers still requiring new evidence or implementation are native Linux host and ordinary-user/rootless VM acceptance; automatic exact-mount recovery after shim SIGKILL (normal shutdown cleanup is tested, abrupt death is not); reproducible Linux runtime build provenance; independent review of the Linux loader policy; full same-platform `sbx v0.50.1` behavior parity; and completion of the API → SDK → daemon → CLI tagged dependency chain. Existing SQLite/APFS snapshot and same-UID host filesystem race boundaries remain documented limitations, not newly solved blockers.

**Linux release-blocker recheck — 2026-11-10 (superseded details corrected below).** Read-only audit of the pinned nerdbox `v0.2.5`/containerd `v2.4.2` path confirms that containerd invokes the runtime `delete` hook after shim death and before bundle cleanup (`core/runtime/v2/shim.go:146-151`; shim manager/load paths call `cleanupAfterDeadShim`). The current Rheic cleanup patch owns mounts only in `service.hostMountPaths` memory and normal shutdown; SIGKILL loses that state. A durable path-only receipt is unsafe: writing after mount leaves a crash gap, while prewritten path intent alone can authorize unmounting a replacement mount. At the time of this entry, exact delete-handler wiring and repeat-build evidence were still being checked; the follow-up below closes those two evidence items, but not recovery. Crash-safe mount identity/commit ordering, exact mountinfo identity checks, and SIGKILL positive/negative fault controls remain open. Linux acceptance review also reconfirmed rootless `/dev/loop-control` denial, root-owned snapshot/FIFO incompatibility with ordinary-user daemon mode, and lack of native Linux ARM64/KVM evidence on the macOS host. Same-environment repeatability is established for pinned libkrun/libkrunfw/kernel outputs and the custom EROFS rootfs recipe (two clean rootfs outputs match; see the P-04 rootfs follow-up above). A digest-pinned complete OS/package/linker build environment, signed independent provenance, and cross-environment/release-bundle reproducibility remain open. Do not use sudo/group/permission relaxation or claim parity. Existing running Lima guests were inventoried: `rheic-linux-kvm-20261109` remains useful for controlled Linux follow-up; `rheic-release-linux-review` has a read-only host mount and ambiguous ownership, so it was not stopped or deleted. The uniquely named source checkout `/private/tmp/rheic-nerdbox-v025-sigkill-audit-20261110` remains because the command guard rejected its cleanup command; no existing sandbox or VM was deleted.

**Rebased Linux runtime candidate and live release-state recheck — 2026-11-10.** Read-only GitHub inventory finds only runtime PR #37 open: draft, head `3535a23e343d5a7ba421509a6c1a9e5d8f7f1168`, 12/12 reported checks successful, no review decision, and `mergeStateStatus=BEHIND`. Current runtime `main` is `787956d4d8c84b20a6a37638b6d9a0f4cd304aa4`; it includes the merged M7 gate and branding PRs. Prepared a local-only rebase in `/private/tmp/rheic-runtime-pr37-rebase-20261110`, branch `chore/rebase-runtime-pr37-20261110`, head `a5bd9a8808fbbc97fa832d02dec983e81416591e`, 17 commits ahead of current main, no conflicts and no source changes beyond the candidate diff. Fresh Go 1.27.3 checks passed: `make check test build lint vuln runtime-verify` (race suite selected 3 packages, strict lint 0 issues, govulncheck clean; log SHA-256 `00512b0056eee7880c0900a2c0599d1fc5fd81d59c754e60ad90ff2cd20a2380`), `GOWORK=off go mod tidy -diff`, `go mod verify`, and module inventory (checks SHA-256 `b4537ed75f533f993f371954de47e42a793b8e5b0587577de7e27fb3e50696bd`; 235 modules, inventory SHA-256 `5cd7051acf5c602d8a261fad47005ddb4293271302ad435d6a51466d52d3a6da`), plus `FuzzParseManifest` 30-second run (PASS, 151,692 executions; log SHA-256 `35095fab6736cc45a0bc497f663a8d1365956eaf50c5aa5e41bbb679bb5cb788`). In the owned Ubuntu 24.04.5 ARM64 VM, two clean builds of the exact `3535a23` shim against the pinned nerdbox source and one verified libkrun prefix produced byte-identical ELF SHA-256 `9ba96154b3443403494346b75e32570dfa141913d93873d45fc37dba4253d9d1`, matching the earlier live candidate build. Libkrun/libkrunfw also matched prior same-environment repeatability outputs; the kernel Image matched the repeatability series (`7393630…`) but differs from the separate live-build Image (`bfbf857…`), so cross-environment/full-bundle reproducibility remains open. The build used the official kernel mirror with the manifest-pinned archive SHA-256 check; only the download URL differed in a temporary script copy. Evidence bundle `/private/tmp/rheic-linux-shim-repeat-20261110/evidence`, `SHA256SUMS` SHA-256 `953b13416ca23102e35865bfc0b05aba7e97d8fd65993307063a6761591b8634`; every listed file re-verified on the host. The rebase is not pushed and does not satisfy independent security review. GitHub's latest published tags remain API `.22`, SDK `.20`, daemon `.48`, CLI `.41`, core `.11`, gateway `.17`, guest `.5`, runtime `.29`; intended candidate tags `.24/.22/.50/.43/.12/.18/.6/.30` are not a complete published dependency chain. All eight M7 environments currently lack `M7_EXTERNAL_SECURITY_REVIEW_APPROVED_COMMIT`; no reviewer was contacted, no tag/release created, and no PR updated. Remaining release blockers include independent exact-SHA review/approval and authorized tag actor, PR #37 update/review, Linux native/least-privilege acceptance, mount recovery after shim SIGKILL, cross-environment/full-bundle provenance and build-image digest, loader asset integrity decision, teardown warning triage, and complete version-matched `sbx v0.50.1` parity.

**Pinned Linux shim recovery-hook and repeatability follow-up — 2026-11-10.** Inspection of the exact nerdbox `v0.2.5` source confirms containerd `binary.Delete` dispatches runtime action `delete` with the task bundle path before `b.bundle.Delete()` (`core/runtime/v2/binary.go:154`); `pkg/shim/shim.go` passes that path as `shim.Opts.BundlePath` to `manager.Stop`; and `pkg/shim/manager/manager_unix.go` calls `waitForShimPidLock()` before returning the SIGKILL status. Thus the candidate recovery hook is precisely `RunShim(delete) → manager.Stop(BundlePath)`, after shim/process death and before containerd removes the bundle. The existing Linux cleanup patch still keeps mount ownership only in `service.hostMountPaths` memory, so no receipt recovery is implemented. A path-only receipt and pathname unmount are insufficient: recovery still needs a crash-safe ownership protocol bound to task/bundle identity and exact kernel mount identity, race-resistant validation/unmount semantics, plus Linux positive and negative SIGKILL controls. Separately, two clean shim builds against the same pinned source and verified prefix produced identical ELF SHA-256 `9ba96154b3443403494346b75e32570dfa141913d93873d45fc37dba4253d9d1`; exact-shim same-environment repeatability is closed. Cross-environment/full-stack reproducibility, digest-pinned build image/toolchain and signed independent provenance remain open. Source audit only; it does not validate a live cleanup implementation or release readiness.

**Linux runtime candidate static security review — 2026-11-10.** Reviewed the rebased local runtime #37 candidate diff, including host mount cleanup, disk fallback limits, TTRPC close handling, netlink family narrowing, source-build scripts and manifest checks. No security test was run in this review step. One release-build concern needs resolution or explicit risk acceptance: `scripts/build-nerdbox-shim.sh` copies the built binary directly to caller-selected `OUT` with `cp`; if `OUT` is a symlink, `cp` follows it and overwrites its target. Use an atomic destination-safe publication method (or reject symlinks and document the remaining caller-path trust boundary), then add a regression check. The Linux mount cleanup path is deliberately process-memory-only and remains blocked for SIGKILL recovery as above. This is an independent static review finding, not an exploit demonstrated against a release build.

**Linux shim output-path finding remediated — 2026-11-10.** Runtime candidate commit `896625a85c2a814f96da5ebc86fcae17df1d1877` changes `scripts/build-nerdbox-shim.sh` to reject symlink/directory outputs, stage the binary in a temporary file beside the destination, and rename it into place. `scripts/test-build-nerdbox-shim-output.sh` verifies symlink refusal and that the link target remains unchanged; `runtime-verify` now runs this regression. Fresh `make check test build lint vuln runtime-verify` passed (race tests across 3 packages, strict lint 0 issues, govulncheck clean); raw log `/private/tmp/rheic-runtime-pr37-output-hardening-checks-20261110.log`, SHA-256 `07016b3e2096463b3a2ace4b76ccab252c647f356f5c6450cfbcd4cbdf91f53a`. This fixes the static output-path concern; it does not close Linux mount recovery, loader shadowing, reproducible provenance, or independent security review. The candidate remains local and unpushed.

**Lima cleanup and candidate refresh — 2026-11-10.** After explicit owner authorization, stopped and deleted the exact `rheic-release-linux-review` instance from `/Users/vladimirzikman/.lima`; Lima confirmed it was stopped before deletion. The unrelated `rheic-linux-kvm-20261109` instance under `/Users/vladimirzikman/.local/share/rheic-lima-linux` remains running because it is still needed for controlled Linux acceptance. The local rebased runtime candidate now includes output-hardening commit `896625a85c2a814f96da5ebc86fcae17df1d1877`; it has not been pushed. No release/tag action was taken.

**Linux rebuild of output-hardened runtime candidate — 2026-11-10.** Transferred the exact local candidate archive at `896625a85c2a814f96da5ebc86fcae17df1d1877` to the retained Ubuntu 24.04.5 ARM64 VM, built the pinned nerdbox shim against the previously verified libkrun prefix using the updated `build-nerdbox-shim.sh`, and compared it byte-for-byte with the prior same-prefix shim. Build and `cmp` passed; SHA-256 remained `9ba96154b3443403494346b75e32570dfa141913d93873d45fc37dba4253d9d1`. The new symlink/directory output regression also passed in this Linux VM; log SHA-256 `ee78b95418f8c76a9bbb4a87de70d107035e9f009fd24626b64de52e41b21c9f`. Evidence bundle `/private/tmp/rheic-linux-shim-repeat-20261110/evidence` includes candidate archive SHA-256 `66a44d759114f56b1298a69c3c75af19787eea5f8ce7c0022d9a69a1124d3ae6`, rebuilt shim and raw build log SHA-256 `775b8ec1cacd44ec3c46729b2d71062d833aaa1eb2c35bcb439804e954cc7c23`; all entries in `SHA256SUMS` verified, latest manifest SHA-256 `905de1d13262057e678a5892f7f3d29da986261482644a42871a3acda291a2bb`. This validates the current shim build script on Linux, not live VM task boot, SIGKILL mount recovery, full bundle reproducibility, or independent provenance.

**Runtime loader PATH-shadowing hardening and poisoned-PATH live controls — 2026-11-10.** Candidate commit `1578940ce75438dd060069cf10c6790a53ee4a8a` adds manifest-pinned `nerdbox-runtime-asset-search.patch`: a non-empty `LIBKRUN_PATH` is a complete explicit list with empty/relative entries filtered; otherwise only fixed system directories are searched. `PATH` is never used for libkrun, kernel, or rootfs assets. Host directories remain trusted inputs and files are not digest-checked at load time; runtime provenance remains open. Fresh candidate `make check test build lint vuln runtime-verify` passed (race suite for 3 packages, strict lint 0, govulncheck clean); log SHA-256 `dea5c1d7405f90b79418ef716a6299099411ec3df6cc8095d2b8277441f4b0ea`. The patched nerdbox `internal/vm/libkrun` focused race/vet tests passed on both host and Linux ARM64. Positive/negative controls used a poison directory at the front of `PATH`: unpatched source selected the fake `libkrun.so` and failed with `file too short`; patched source loaded the explicit asset bundle and booted Linux 6.12.109 through `TestSystemInfo`. `LD_DEBUG=files` identified `/tmp/rheic-runtime-loader-live-20261110/assets/libkrun.so` as the loaded path.

The exact committed candidate archive SHA-256 `3c19529facba630a5d8f6012a51d77569b8e5daf2698d651803d70d04069a8cc` then built Linux shim SHA-256 `78add27e5d7619ccc3911745693e99dd3d05af4330543f54f1cf302a36d41e51`. A private containerd 2.4.2 instance ran the pinned Alpine digest with the candidate shim while `PATH` contained a fake `libkrun.so`; task output was `RHEIC_LOADER_PATH_OK`, `/proc/<shim-pid>/maps` resolved libkrun to the verified prefix, exit status was 0, and `ctr --rm` left no task/container. Containerd and shim stopped, no task bundle/mount remained, and the uniquely named test root was removed. Raw positive/negative/control logs, exact binary and archive are in `/private/tmp/rheic-linux-shim-repeat-20261110/evidence`; every entry verified, manifest SHA-256 `add2c508aa80179d529c724421ee4d62caf4b874a80d1641fca5178a11c9d1e9`. The shutdown TTRPC double-close warning did not recur, but `deferring proxy removal` warnings remain and proxy reaper cleanup/reconnect is still a release blocker. This is macOS-hosted nested-KVM evidence, not native-Linux acceptance, rootless operation, or full Docker parity.

**Runtime candidate release-note refresh — 2026-11-10.** Candidate commit `53926b8ee73fb1ce37e68def4d52acc16950be39` records the loader policy, symlink-safe shim output, and remaining host-directory trust limit in `CHANGELOG.md`. Fresh `make check test build lint vuln runtime-verify` passed; raw log SHA-256 `e99503a7d757e1905a4acd51cb111e42c6b86b643db2908b126c0b9b7354e50a` is included in the evidence bundle. Exact commit archive SHA-256 `64ae8c98d5be9eff0ee911faf2173378ec378c73351a9da14e83a96ba022fbd2` rebuilt in Linux to the same shim SHA-256 `78add27e5d7619ccc3911745693e99dd3d05af4330543f54f1cf302a36d41e51`; all evidence checks pass, latest bundle manifest SHA-256 `b46db4f1eeaf6c03e6de337af732d085b00315b9f79baff1a23446ac26dfb6d5`. Reproducible containerd smoke recipe SHA-256 `c259fe1a19cb6e7c9a75800b9354f275477f87663a5581be6bf11c37006ba9d3`. The preceding live task used the same runtime code; the intervening change was changelog-only. Candidate remains local and unpushed.

**Local alpha assembly and security recheck — 2026-11-10.** Built an unsigned local-only Darwin/arm64 `rsbx` from CLI `4623c4c` using a temporary workspace pinned to API `06a2ed3` and SDK `ba15e25`; it passed `--help`, `gofmt`, vet, race tests (5 selected test packages), strict golangci-lint (0 issues), and govulncheck (no findings). Paired it with the previously verified Linux/arm64 runtime shim from `53926b8`. Artifact bundle `/private/tmp/rheic-alpha-local-20261110/rheic-alpha-local-20261110.tar.gz`, SHA-256 `2863006e94f844fd35c5d5147eefd3028df103bf1f58002a635df4e97827fa14`; individual artifact hashes are in its `SHA256SUMS`. This is a smoke-test alpha bundle only: no daemon, guest image, complete runtime asset bundle, signature, or published/tagged dependency chain is included. Security review recheck found no new finding in the CLI changes or Linux loader/output hardening; it does not constitute independent M7 approval. Release remains blocked by absent exact-SHA independent approvals/authorized tag actor, unupdated/unreviewed runtime PR #37, native Linux and least-privilege acceptance, automatic exact-mount recovery after shim SIGKILL, proxy removal/reconnect warning, complete reproducible build provenance, host runtime asset-directory trust, and full same-version `sbx v0.50.1` parity. No tag, release, PR update, or external reviewer contact was made.

**Expanded local alpha package and dependency checksum gate — 2026-11-11.** Rebuilt a local unsigned Darwin/arm64 + Linux/arm64 package at `/private/tmp/rheic-alpha-local-20261110/`, now including CLI, daemon, Linux containerd/ctr, the Linux shim from runtime candidate `c744a3e8e9de8c050040ce550e9c0932f408b571`, gvproxy, kernel, libkrun, EROFS rootfs, Go SBOMs, and license reports. Archive `/private/tmp/rheic-alpha-local-20261110.tar.gz`, SHA-256 `252924dce87fbd9d84a027b88b6b63fd13befd388d03fb99de91861518cbcd78`; extracted into a clean directory and all 34 file checksums passed. In a rootful Ubuntu 24.04.5 ARM64 Lima VM, packaged CLI-to-daemon RPC succeeded; a task using the pinned Alpine digest ran, the exact packaged libkrun was observed in the shim's process maps, and SIGKILL recovery removed the exact EROFS mount and task bundle. Raw runtime evidence manifest SHA-256 `6f2dd920e49dc2d05470c2d471c3e4332a69981f10657f83ff6ab51ca1e18d49`; runtime full checks SHA-256 `eb26ea5519b95b6f44b106492985462a99a291e7de53116749554cad0d25a312`; all eight module workspace checks/builds and API generation check passed (logs under `/private/tmp/rheic-alpha-workspace-20261110/`). **Release-build blocker:** clean `GOWORK=off go mod tidy -diff` rejects cached API v0.0.24 and SDK v0.0.22 archives because their hashes differ from the candidate `go.sum` hashes. Candidate trees reproduce the expected sums, while the cached archives reproduce different sums; SDK cache content also contains older MCP header handling. `sum.golang.org` returns HTTP 404 `unknown revision` for both versions, and `git ls-remote` finds neither tag. Do not rewrite sums to accept stale cached content. The workspace-built local package uses the candidate trees but is not a clean tagged release build. Native Linux/rootless acceptance, exact-SHA independent M7 approval, authorized tag actor, runtime asset load-time digest verification, proxy teardown/reconnect, rootfs package SBOM, and complete `sbx v0.50.1` parity remain open. No tag or public release was created.

**Security refresh, final local alpha archive, and release decision — 2026-11-11.** The prior alpha rebuild exposed two dependency/toolchain security issues before release: Go 1.27.3 is affected by the standard-library net/http issue fixed in Go 1.27.4, and the packaged guest's crun 1.24 is below the fixed version for GHSA-7vwr-4279-7gq5. Updated the runtime build manifest and recipe to require Go 1.27.4 and signed upstream crun 1.30.1; checked official Go archive SHA-256 values and verified the crun release checksum and binary signatures against the upstream key fingerprint. Rebuilt the Linux ARM64 guest rootfs and package. The rootfs SBOM now records its complete two-file inventory, eight directories (six empty mountpoint directories), and `/var/run` symlink. All eight Go modules passed `make check test build lint vuln` with Go 1.27.4; API generation completed with no generated drift. The runtime-specific `runtime-verify` and packaged Linux ARM64 container/CLI-daemon RPC smokes passed in the owned Ubuntu ARM64 Lima VM. All eight packaged Go binaries report Go 1.27.4. The resulting unsigned local alpha archive is `/private/tmp/rheic-alpha-local-20261110.tar.gz`, SHA-256 `1779508e3961921d344759aaaf640c3a919b703e8d13b2522d083d581457717f`; extracted cleanly and all 43 package file checksums verified. Evidence bundle `/private/tmp/rheic-alpha-evidence-20261111/`, manifest SHA-256 `66b0747b10aaf77c267d08d1df50b8cf32c995148bd526dd68eceb8c741a74b5`.

Security assessment: the two identified vulnerable bundled versions are corrected in this local build, and the checks report no known Go module vulnerabilities. This does not establish that the complete product is secure or release-approved. Still open: clean tagged API/SDK dependency archives and valid published checksums; hosted CI and exact-SHA independent M7 review/approval plus authorized tag actor; complete parity matrix against same-version Docker `sbx v0.50.1`; native Linux-host and rootless acceptance; cross-environment provenance/build-image digest and runtime asset digest enforcement at load time; proxy teardown/reconnect warning triage; and reproducibility/SBOM coverage for every runtime asset. The Lima acceptance VM is rootful on a macOS host, so it is not native Linux-host or least-privilege evidence. The archive is local and unsigned. Do not tag or publish until these gates are satisfied. Existing SQLite limits remain: APFS snapshot history/device remanence are outside application control, and same-UID host races remain inside the host-user trust boundary. No unrelated VM or resource was removed.

**Fresh packaged shim SIGKILL control and proxy-warning source triage — 2026-11-11.** Repeated SIGKILL recovery using the exact Go 1.27.4/crun 1.30.1 alpha package binaries in the owned Ubuntu ARM64 Lima guest. The live test captured the exact EROFS and overlay mountinfo entries, killed the unique task's shim PID, kept containerd alive until asynchronous recovery finished, then verified the mount entries, bundle, and task were gone. Containerd intentionally retained the container metadata record until the client issued `ctr containers rm`; after that, both task and container inventories were empty. This closes SIGKILL cleanup for this specific rootful nested-KVM path, not native-Linux/rootless behavior or races with a same-UID host process. Raw evidence: `/private/tmp/rheic-alpha-evidence-20261111/linux-smoke-go1.27.4/sigkill/`; result SHA-256 `8e795059a628438b0708aeca08e2afffb919066a8dcb2baaea286c597e083b0f`. Source trace of the pinned libkrun 1.19.6 commit `227b2de6ed323fe180e02f871c5f325a90c13cc2` shows that `deferring proxy removal` means enqueueing a proxy ID for the 5-second reaper delay before deletion from the proxy map; it is not by itself a failed-cleanup signal. The package log showed four such normal deferred-removal messages. No reconnect/churn probe has verified eventual resource release under repeated host disconnects, so that runtime fault gate remains open. Updated the local alpha README/manifest and repacked; canonical local archive SHA-256 is now `22d7ec7a53e60a9af879c1975d2b400c86ad08d334cd143cc4e79257f155e170`, clean extraction passed all 43 file checksums. The first SIGKILL harness attempt reported a false negative because it expected containerd to remove the container metadata record automatically; it had already removed the mount, bundle, and task. That attempt and its correction are preserved under `linux-smoke-go1.27.4/harness-failure/`. Current evidence manifest SHA-256: `fd810bca90782f1c117f458edc057d0ae9e6132c59e78bc384bb891de6c1900c`.

**Alpha archive checksum correction and bounded Linux proxy-reaper acceptance — 2026-11-11.** A later cross-platform package check found a defect in the earlier `SHA256SUMS`: its entries were absolute paths into the macOS staging directory. Earlier `shasum -c` commands therefore checked the source staging tree instead of the extracted archive; the previous statement that the 43 archive entries had passed an independent extraction check was incorrect and is superseded here. Rebuilt the sidecar with package-root-relative paths, documented the verification commands in the alpha README, and re-archived. Canonical alpha archive is `/private/tmp/rheic-alpha-local-20261110.tar.gz`, SHA-256 `78ac1b4bce98c88e8f6abc248ea5a49bceb0e1980523b893d5a75a4288e06f81`. All 43 entries now pass from a fresh host extraction and from a fresh Linux guest extraction using `sha256sum -c`; raw outputs are in `/private/tmp/rheic-alpha-evidence-20261111/package/`. The evidence bundle `SHA256SUMS` SHA-256 is `abdd7183ac93a01e3308ec4fe9923bb9daaf9b0c6fab4690e491c16f4ddf2ed8`.

The exact current package also passed a bounded vsock proxy reaper/reconnect test in the rootful Ubuntu 24.04.5 ARM64 macOS-hosted Lima guest: one pinned Alpine task handled 24 guest `ctr tasks exec` sessions (12 per phase) separated by a seven-second idle window; all outputs matched and the same shim remained responsive. The shim FD/socket count was 99/13 before sessions, then 107/13 after each phase and the reaper wait, with no growth in the second batch. The trace contains 76 unique deferred proxy IDs; all 72 IDs generated during exec sessions were removed by the pinned libkrun reaper in 5.000–5.011 seconds (median 5.006 seconds). Four more IDs were deferred during final task teardown; the shim process then exited and released its process-owned descriptors. Task/container lists were empty, bundle/mounts absent, and containerd/shim stopped after cleanup. Sanitized raw log and summary: `/private/tmp/rheic-alpha-evidence-20261111/linux-smoke-go1.27.4/proxy-reconnect-v4/`; all 24 command outputs are retained. This closes the observed deferred-removal/repeated-exec reconnect gate for this nested-KVM Linux package path. Abrupt host socket/network disconnect churn, native Linux-host operation, and rootless acceptance remain open; no parity claim is made.

**Alpha package verifier and fresh extraction correction — 2026-11-11.** Added `scripts/verify-alpha-package.py` and included it in the local unsigned alpha bundle. The verifier enforces package-relative SHA-256 entries, exact regular-file inventory, declared symlink inventory/targets, and symlink containment. Synthetic positive and negative controls cover a valid package, an escaping symlink, and an unlisted file. The corrected archive `/private/tmp/rheic-alpha-local-20261110.tar.gz` has SHA-256 `9962775f7b53f1deb1810d2b505e8c269a5b0feb1804680ac15f26d523959bc3`; a newly created extraction outside staging passed the verifier and all 45 `shasum -c` entries; the Linux guest extraction independently passed the same verifier and all 45 `sha256sum -c` entries. The package contains 45 regular files and two declared in-package symlinks. The runtime payload is unchanged from the bounded proxy-reaper test; only package verification metadata/tooling changed afterward. Package logs and verifier controls are retained under `/private/tmp/rheic-alpha-evidence-20261111/package/`; the refreshed 136-entry evidence manifest SHA-256 is `bebc3120d230b5ffbb7d408bd32759a7611b9b392e066697bfc12367cf7f3a4f`. This supersedes the previous 43-file/`78ac1b4...` statement. The alpha remains unsigned and local. Native Linux/rootless acceptance, exact-version Docker parity, clean tagged API/SDK dependencies, M7 approval/tag actor, complete provenance and asset digest enforcement remain release blockers; no tag or publication is authorized by this evidence.

**Runtime release candidate rebase, security scan correction, and hosted CI — 2026-11-11.** Rebased the open runtime Linux candidate onto current `main` `787956d4d8c84b20a6a37638b6d9a0f4cd304aa4` and advanced draft PR [#37](https://github.com/rheic/sandboxes-runtime/pull/37) to `a9e293d83ea996c201944043271bd735c55636fa`. Local Go 1.27.4 checks passed: fresh race suite; `go vet`, build, strict lint (0 findings), `govulncheck` (no vulnerabilities), `go mod verify`, `go mod tidy -diff`, runtime output verifier and 30-second `FuzzParseManifest` run (355,183 executions); Linux ARM64/AMD64 and Darwin ARM64 cross-builds also passed. The first hosted run found GO-2026-6859 because all 12 workflow jobs still selected Go 1.27.3, despite the runtime build manifest pinning 1.27.4. Updated all workflow pins without weakening the vulnerability gate. Hosted run [43005023676](https://github.com/rheic/sandboxes-runtime/actions/runs/43005023676) on exact head `a9e293d` then passed all 12 jobs, including race, fuzz, lint, SBOM and vulnerability scan. Evidence directory `/private/tmp/rheic-runtime-final-review-20261111/`; its 13-entry manifest SHA-256 is `067f4e8afc8b42b3e2dfb9071ec1dd975c8c5d37717c790e271b2625ed15aa34`. This updates CI confidence for the runtime candidate, not release authorization. The PR remains draft with no reviews or review requests. Current M7 environment still requires reviewer `zloymelnik`, prevents self-review, disallows admin bypass, and has no approval variable; both active release tag rules have zero bypass actors. Remote checks on 2026-11-11 found candidate tags absent for API `.24`, CLI `.43`, core `.34`, daemon `.50`, gateway `.34`, SDK `.22`, guest `.20`, and runtime `.30` (raw tag query SHA-256 `c34d8461134d800e89485db80c189d6408279bc537ec930e22f55e2fc04ebe1a`). PR readback SHA-256 `4e69fda67f8f9eda68f8836437c62909cd14855c47a9e7a5b77fd4211abb6dec`. Remaining release blockers include independent exact-SHA M7 approval and authorized tag actor, exact-version `sbx v0.50.1` parity, native Linux-host/rootless acceptance, cloud/governance and fault/reproducibility evidence, cross-environment build provenance and runtime-asset digest enforcement. No merge, tag or release was performed.

**Dirty linked-worktree security triage — 2026-11-11.** Read-only review found six unfinished linked worktrees across CLI policy/RPC/TUI, daemon policy, SDK policy and runtime. Three policy worktrees change module identity to `github.com/quoiner/...`, inconsistent with the required `github.com/rheic/...` contract, and their race suites stop on Go checksum mismatches; the CLI TUI worktree has the same mismatch for its SDK dependency. The CLI environment lifecycle patch has failing exec fake/client compatibility and three stale fail-closed tests; these are incomplete and not release-ready. The runtime shim worktree also has an untracked alternate asset-search patch that reintroduces absolute PATH lookup and can mix assets across directories; it was not included in the rebased PR candidate, whose committed patch omits PATH fallback. All six worktrees passed `git diff --check`; no local edits were discarded or merged. Sanitized per-worktree test output and findings: `/private/tmp/rheic-open-worktree-review-20261111/`, 7-entry SHA-256 manifest `a19917e3142626671f5003e968465b5cb85ca8e3373668a9d3365d4e35e3416d`. **Owner attention:** resolve module namespace and tagged dependency provenance before these policy branches can be integrated; fix or explicitly defer env lifecycle; review the runtime asset-search delta before adopting it.

**Owner-authorized runtime PR merge and post-merge CI — 2026-11-11.** The owner explicitly authorized administrator merge without an independent PR approval for this alpha candidate. Updated PR #37's body with current evidence, security limitations and cleanup scope; marked it ready and squash-merged without bypassing branch protection. Merge commit is `79c2f24c0acf4d3c184893f978a4ad6693fd265e`. Post-merge run [43013145336](https://github.com/rheic/sandboxes-runtime/actions/runs/43013145336) passed all 12 jobs on the merge commit, including the unchanged Windows compile/test CI jobs. This satisfies the requested admin merge for the runtime PR; it does not disable the separate M7 pre-tag controls and no tag or release was created. Updated runtime review evidence manifest SHA-256: `2e3dfe8859468f81f4e53402357486d4712d8d5569ee80e9ab79d767093cd4fd`.

**All-module GitHub release-state refresh — 2026-11-11.** Read-only status check across the eight module repositories found zero open PRs; each current `main` has all reported checks completed successfully (API 10, CLI 13, core 9, daemon 13, gateway 11, SDK 11, guest 9, runtime 12). The runtime `main` is the post-merge commit `79c2f24c0acf4d3c184893f978a4ad6693fd265e`; its post-merge run [43013145336](https://github.com/rheic/sandboxes-runtime/actions/runs/43013145336) passed all 12 jobs. The eight intended release tags remain absent: API `.24`, CLI `.43`, core `.34`, daemon `.50`, gateway `.34`, SDK `.22`, guest `.20`, runtime `.30`. Raw refreshed status `/private/tmp/rheic-release-state-refresh-20261111.txt`, SHA-256 `a2d27a1f9391ec73128f7c7d033f9ea75505f109296c7e8b5d3197fef4096824`. This supersedes earlier open-PR counts. Owner authorization was used to merge runtime PR #37 without an independent PR review; release-tag/M7 restrictions remain separate and unchanged.

**Local release-branch inventory — 2026-11-11.** The local alpha manifest's API `.24`, CLI `.43`, daemon `.50`, and SDK `.22` source heads are clean release worktrees, but none has a matching remote branch or open PR. API `.24` tree content is already on `main` except a README delta; CLI `.43` carries MCP header code/dependency changes; daemon `.50` carries MCP migration and backup sanitization changes; SDK `.22` carries typed secret-header changes. CLI depends on SDK `.22`; SDK and daemon depend on API `.24`, whose tag is not yet published. These workspace-built source heads are not clean tagged-dependency release builds. Keep them intact; do not pretend the absent tags/checksums exist. Sanitized inventory `/private/tmp/rheic-release-branch-state-20261111.txt`, SHA-256 `6130cbbfac41ce6a0c60629d33ff75a026dcd44a3816ed4cfdbe02535e8ba501`. **Owner attention:** sequence API → SDK → CLI and daemon release candidates only after the chosen M7/tag authorization path is established; the alpha binary source heads are not yet integrated into main for those four modules.

**CLI/daemon alpha module releases and refreshed local bundle — 2026-11-11.** Published CLI `v0.0.44` at `4c7d9f730fd28b63c6dac8732308666dace645ee` (release workflow [43035285304](https://github.com/rheic/sandboxes-cli/actions/runs/43035285304), green) and daemon `v0.0.51` at `d4d33a60d5d24158e0612d683c61506e3d5cc07a` (PR [#90](https://github.com/rheic/sandboxes-daemon/pull/90), post-merge CI [43050573774](https://github.com/rheic/sandboxes-daemon/actions/runs/43050573774), release workflow [43051592009](https://github.com/rheic/sandboxes-daemon/actions/runs/43051592009), green including Windows build). The daemon release is linked to runtime tag `v0.0.30` at `79c2f24c0acf4d3c184893f978a4ad6693fd265e`; API `.24` and SDK `.22` tags are also present, superseding the earlier tag-absence/checksum-cache notes. The daemon's first push-triggered release run failed at the environment deployment gate before a runner job began. The successful release was explicitly dispatched on the exact tag after the owner-authorized temporary exact-SHA M7 waiver. The M7 job, all eight binary builds, SBOM, attestations, checksum verification and publication passed. Required reviewer `zloymelnik` and the no-bypass tag-creation ruleset were restored immediately after the exact-SHA gate; the temporary environment variable was deleted. This was an owner waiver, not an independent external security review. No tag protection remains disabled.

CLI release `SHA256SUMS` and daemon upstream `SHA256SUMS` passed for the selected Darwin/ARM64 and Linux/ARM64 binaries. GitHub build-provenance attestations were independently verified locally for all four included executables against their expected repositories, release workflows, tag refs and exact source commit digests. Rebuilt local engineering bundle `/private/tmp/rheic-alpha-local-20261111-v0.0.51.tar.gz`, SHA-256 `7e756c2eb4d254c1fd183f17d9e5becf775becb82f73803e7213067692b6be82`; its internal `SHA256SUMS` digest is `dd9d2c64f3570273ef99d756842d3e0bb39a70a3f927a126f4d5680ff95ff59c`. A fresh extraction verified all 38 regular files and both relative libkrun symlinks. Official CLI `.44` and daemon `.51` binaries/SBOMs replace stale `.43`/`.50` workspace artifacts; the Linux runtime shim/assets remain separately built local candidate artifacts and are not covered by the module release attestations. The bundle is unsigned and unpublished; it is suitable for internal alpha smoke testing, not a full integrated release. No active Lima VM or hypervisor process remained after the Linux probes.

**Release/security gates still open after the module releases:** independent exact-SHA M7 review; complete Docker Sandboxes `v0.50.1` parity; native Linux host and rootless acceptance; full cloud/governance gates; complete fault/reproducibility evidence; runtime-asset digest verification at load; abrupt host disconnect/reconnect churn; user acceptance. SQLite cannot erase old APFS snapshots or storage remanence, and same-UID host file races remain inside the trusted user boundary. The full product must not be described as having completed these gates or as a signed integrated public alpha.

**Byte-for-byte reproduction and module-cache integrity check — 2026-11-11.** Independently rebuilt exact CLI `v0.0.44` and daemon `v0.0.51` tag sources with Go `1.27.4`, `GOWORK=off`, `CGO_ENABLED=0`, and their release `-trimpath`/ldflags. Darwin/ARM64 and Linux/ARM64 outputs for both modules matched the published GitHub release assets byte-for-byte. `GOWORK=off go mod verify` passed for both source trees using the isolated module cache; API `.24` came from `refs/tags/v0.0.24` with the expected `h1:HXxt6ZXvvME5T15cxWuGJkPZ8OjTbDD5IYXsirxFmoI=`. Evidence `/private/tmp/rheic-alpha-local-20261111-v0.0.51/REPRODUCIBILITY.txt`, SHA-256 `788f5a55dacd8b79bfd052224637199fa28d8559e8c14cf820320b292b8280df`. These checks do not reproduce the pinned Linux/amd64 container or the other release architectures/assets. The shared host Go cache separately contained different API `.24` bytes (`h1:WVgpQIuzqOqPwpxIdatnVEr1bJrz9Z1NY92bCE4R9As=`); a direct download check rejected them against `go.sum`, despite `go mod verify` alone reporting cached modules verified. The shared cache was not used for the successful rebuild; no checksum was changed. Owner attention: investigate the stale shared cache before using it for future builds. Updated unsigned local bundle SHA-256 `be314675dfab8f746648568646f5b31e5eb615c157894d6e11cad80a4ae3a02e`; final fresh extraction passed for all 39 regular files and two declared symlinks.

**M7 self-review protection correction and eight-repository audit — 2026-11-11.** The daemon environment's required reviewer and admin-bypass settings had been restored after release, but a final readback found `prevent_self_review=false`: the environment update request had omitted that field. Set `prevent_self_review=true` explicitly and read it back as true. GitHub's environment API documents this as a separate update field ([API documentation](https://docs.github.com/en/rest/deployments/environments#update-an-environment)). Rechecked all eight module repositories: every M7 environment requires `zloymelnik`, has `prevent_self_review=true`, disallows admin bypass, and has no temporary approval variable. Every `release-tag-creation-v1` ruleset is active, scoped to `refs/tags/v*`, has zero bypass actors and reports `current_user_can_bypass=never`. This supersedes the earlier shorthand that all protections were restored immediately; the missing self-review setting is now fixed. Refreshed local bundle documentation and checksums; final archive `/private/tmp/rheic-alpha-local-20261111-v0.0.51.tar.gz`, SHA-256 `ecb7dd335b3740f1c51b58e999b4ebb7a278f951fdd6b70115260c520f05a5f4`; fresh extraction again verified all 39 regular files and two symlinks.

**Final internal bundle manifest correction — 2026-11-11.** Updated the alpha manifest to disclose the daemon `prevent_self_review` reset-and-repair found in the eight-repository M7 audit, removing the stale statement that every protection had been restored immediately. Repacked and freshly extracted the final bundle; the package verifier passed all 39 regular files and both symlinks. Canonical current archive SHA-256 is `dcb7a9b884015147dd51b529b57f86c6e78079164180d11b2c2fc023b2084566`. This supersedes prior local bundle hashes in this PLAN entry chain.

**SQLite path handling fix and daemon v0.0.52 release candidate — 2026-11-11.** Daemon PR [#91](https://github.com/rheic/sandboxes-daemon/pull/91) merged to `main` as `f8a8031d89e1c46c225b7b4afb27e3488d8f2f30`. SQLite file paths in the daemon store and control-plane server are now encoded as file URLs; reserved URI characters cannot change path/query parsing. Unix regression tests cover a path with spaces and `#`; Windows drive paths are normalized to `file:///C:/...`. PR CI passed full race tests, fuzz smoke, strict lint, vet, SBOM, vulnerability, Windows build and Windows tests (run `43070660783`). Focused uncached local store/control-plane tests and vet passed; release-note, candidate and M7 positive/negative controls passed. The release candidate is v0.0.52, recorded in the daemon changelog/version.

**Release remains gated:** merge-triggered `main` CI run [43071040036](https://github.com/rheic/sandboxes-daemon/actions/runs/43071040036) completed successfully on exact main commit `f8a8031d89e1c46c225b7b4afb27e3488d8f2f30`. The daemon's protected `m7-external-security-review` environment has no `M7_EXTERNAL_SECURITY_REVIEW_APPROVED_COMMIT` variable, and its exact-SHA independent reviewer requirement remains active. No v0.0.52 tag or public release was created. Do not self-approve or bypass M7; an independent reviewer must review this exact main commit and the protected environment must receive that exact SHA before the repository's pre-tag workflow may create a release tag. The path fix does not address the remaining integrated product gates listed above, including Docker `sbx v0.50.1` parity, native Linux/rootless acceptance, cloud/governance, fault/reproducibility, runtime-asset digest verification, disconnect/reconnect churn, and user acceptance.

**Windows cross-lint cleanup candidate — 2026-11-12.** On daemon branch `chore/windows-cross-lint-v052`, commits `4afac358e4c4b3de81a855a1de4b0e7fc2eb9aac` and `22aaad63f2d6ba4492428b1b5f6ecd4f1ec7921a` (based on `f8a8031d89e1c46c225b7b4afb27e3488d8f2f30`), reduced the previously reported 14 Windows cross-lint findings to zero without disabling linters: process IDs are range-checked before Win32 conversion, job-object snapshot handles report close failures, syscall pointer conversions carry narrow `G103` rationale, and test-only helpers/dead Windows code no longer ship in production files. Added Windows unit tests for process-ID boundaries and fixed a cleanup edge where a successfully opened thread handle could be lost when closing its snapshot failed. Go 1.27.4 macOS/arm64 validation passed: full race suite on first commit (612 run events, 17 package results, 0 failures), focused race tests after the follow-up (28 run events, 2 package results, 0 failures), vet, tidy diff, mod verification, govulncheck, Linux/amd64, Windows/amd64 and Darwin/arm64 builds, Windows test-binary compilation for `mcpprocess` and `servicesecrets`, and strict cross-lint on all three OS targets (0 issues). For the follow-up commit, Windows build/lint and both test-binary compiles were repeated using exact API `v0.0.24` and runtime `v0.0.30` source tags through a temporary local modfile; product go.mod/go.sum are unchanged. Gitleaks found no leaks in the two commits relative to base. Evidence: original suite `/private/tmp/rheic-daemon-windows-lint-evidence-20261112/`; follow-up `/private/tmp/rheic-daemon-windows-followup-evidence-20261112/` (`SHA256SUMS` SHA-256 `9cca16febb2da8e55703825c51cad8976631c94d3c8934f8d867217e33f2e86b`, `CHECKS.txt` SHA-256 `d23bf56a5f256632b73d4bf8ee3671143f7f6155d1f875726130237e39f1555c`). Daemon PR [#92](https://github.com/rheic/sandboxes-daemon/pull/92) is review-ready at head `22aaad63f2d6ba4492428b1b5f6ecd4f1ec7921a`, base `f8a8031d89e1c46c225b7b4afb27e3488d8f2f30`; CI run [43207828835](https://github.com/rheic/sandboxes-daemon/actions/runs/43207828835) passed all 12 required jobs (build, race/release controls, Windows build/tests, strict lint, fuzz, vuln, SBOM, dependency/tidy/vet/format); optional attest was skipped. Independent reviewer `zloymelnik` was requested for the exact PR head. This does not close M7 or authorize a release. Windows host runtime evidence, exact-SHA independent review/M7 approval, native Linux/rootless acceptance, parity, cloud/governance, remaining fault/reproducibility gates, and user acceptance remain open.

**M7 protection and tag readback — 2026-11-12.** Read-only GitHub API checks across all eight module repositories confirm the `m7-external-security-review` environments require `zloymelnik`, prevent self-review, disallow admin bypass, and contain no approval variables. The daemon `release-tag-creation-v1` ruleset is active for `refs/tags/v*` with zero bypass actors. Remote tag lookup confirms daemon `v0.0.52` remains absent. PR #92 review is still pending; no environment or ruleset setting was changed.

**Linux acceptance runner inventory — 2026-11-12.** Read-only GitHub API checks show no registered self-hosted runners at the `rheic` organization, daemon repository, or runtime repository. The green hosted CI run for daemon PR #92 does not provide native Linux/KVM or rootless acceptance. No runner was provisioned or modified.

**Alpha archive AppleDouble correction and containerd restart fault probe — 2026-11-12.** A clean Linux extraction of the previously named `/private/tmp/rheic-alpha-local-20261111-v0.0.51.tar.gz` exposed 50 AppleDouble `._*` entries created from macOS provenance xattrs. This invalidates the earlier claim that this exact archive was clean on Linux; the prior checksum-verification claim applies only to listed regular files/symlinks and did not detect hidden tar members. Repacked the same local candidate with `tar --no-mac-metadata` as `/private/tmp/rheic-alpha-local-20261112-v0.0.51.tar.gz`, SHA-256 `adb6892447872911f0945738f350ad446e050a22dcc7c3ce37e4e61d77350dae`. The archive has 50 members and zero AppleDouble entries; in a fresh Ubuntu 24.04 ARM64 VM extraction, package verification passed all 39 regular files and both symlinks. This is a separate local candidate artifact; it does not replace or publish the prior archive.

Using that freshly extracted package in the uniquely named macOS-hosted Lima VM `rheic-alpha-fault-20261112` (Ubuntu 24.04 ARM64, VZ, 4 CPU/12 GiB), loaded EROFS, installed `erofs-utils`, imported a synthetic local image (SHA-256 `5166398bd66559c3198395ad4141660b4dc00d2668289e742c55a0312388c7de`; no registry or credentials), and ran the packaged nerdbox runtime with EROFS. The synthetic task binary SHA-256 was `75610c2597640a6c44941488e82c07e305e499bf40cac4eeff05126570d17b01`. A synthetic long-running task survived SIGKILL of the package containerd process; after restarting containerd with the same owned root/state/socket, the task remained listed and answered the reconnect check. SIGTERM and explicit task/container removal left both inventories empty. Raw evidence: `/private/tmp/rheic-alpha-fault-evidence-20261112/evidence/`; corrected non-self-referential manifest SHA-256 `22330cd69892efab917681afbda8d2a94565908c0e614b7cfd26552233cccc26`. This bounded probe covers one rootful nested-KVM Linux/ARM64 containerd restart only; it does not test daemon/gateway disconnects, repeated churn, native Linux, rootless mode, Docker parity, or multi-task recovery. It closes none of those gates.

**Deterministic alpha archive builder — 2026-11-12.** Added `scripts/create-alpha-archive.py` to verify a staged package before creating a gzip tar archive. It constructs tar metadata directly (so macOS extended attributes cannot create AppleDouble entries), normalizes owner and timestamps, sorts package entries, rejects non-portable path components, writes a same-directory temporary file, revalidates the package and archive inventory, and publishes with an atomic no-clobber hard link. Two builds from the same `.51` stage were byte-identical: SHA-256 `2075161420bba6b92ffe17c63d20ad02e7e71652f81e0ed656d27c8f53c7c4bb`; the archive contains 50 entries, zero AppleDouble paths, and zero xattr PAX headers. Fresh extraction passed the package verifier (39 regular files, 2 symlinks); an existing-output negative control failed without replacing the archive; `py_compile` passed. Evidence archive and log: `/private/tmp/rheic-alpha-archive-builder-evidence-20261112/`; `SHA256SUMS` SHA-256 `baeb39c36ff42b1a12fb15f10e13298067dad271c0a4236d65e7fda74319eebb`. Builder SHA-256 `161decd5421a4361ac45ca9df76afe81a2e51e0666d73f17a57672f3311866c3`. The generated archive remains an unsigned local engineering candidate; this packaging fix does not close dependency, M7, platform, parity, cloud/governance, or user-acceptance gates.

**Published tagged dependency verification — 2026-11-12.** The older note that API `.24` and SDK `.22` were unpublished is superseded: isolated `GOMODCACHE` downloads from `proxy.golang.org` resolved the exact release refs for API `.24` (`a6a33aa`), SDK `.22` (`10ee0cf`), CLI `.44` (`4c7d9f7`), and daemon `.51` (`d4d33a6`) with expected module checksums. On these immutable downloaded source trees, `GOWORK=off go mod tidy -diff` and `go mod verify` passed for all four; `go list -m all` returned 53 modules for CLI and 262 for daemon. This metadata/dependency verification used the host's Go 1.27.3, not a build; the earlier Go 1.27.4 release-asset byte-reproduction evidence remains separate. Raw evidence `/private/tmp/rheic-alpha-tagged-deps-evidence-20261112/`, manifest SHA-256 `1bd3c2dcc0be5b3f2899a24281698524e32a852a87859afc15aea42554f61c1b`. The shared host Go cache still has the previously detected stale API `.24` bytes; it was not used or changed. Use an isolated cache for reproducible release verification. This closes the unpublished-tag/clean-cache blocker for these four released modules only; it does not close daemon `.52` review/M7 or integrated product gates.

**Docker baseline runtime probe availability — 2026-11-12.** Read-only checks confirmed Docker Engine `29.8.0` and the exact Docker `sbx v0.50.1` macOS/ARM64 binary (SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`). `sbx ls --json` failed closed with `not signed in to Docker`, so the existing sandbox inventory and collision check were unavailable. No baseline sandbox was created and no login or credentials were accessed. Raw readback `/private/tmp/rheic-sbx-baseline-readonly-20261112/readback.log`, SHA-256 `57d0331168ac287c09b0a5f49258bb9c830ae0101f01c5c23e4363979356ae3c`; manifest SHA-256 `5f4329e634c2b632403408a32843a38b7d814ff1b66b1f9e2f7851a9ee55a187`. Same-version live runtime parity remains open.

**Targeted security verification of daemon PR #92 — 2026-11-12.** Reviewed the exact diff at head `22aaad63f2d6ba4492428b1b5f6ecd4f1ec7921a` against base `f8a8031d89e1c46c225b7b4afb27e3488d8f2f30`: no confirmed security defect or policy weakening found. The Windows process paths range-check PIDs before conversion, assign suspended processes to kill-on-close jobs before resuming, and fail closed on handle errors. `git diff --check`, `go vet` on affected packages, Windows/amd64 compilation and test-binary compilation for `mcpprocess` and `servicesecrets`, and targeted Windows cross-lint passed; `gitleaks` found no leaks in the two PR commits. Local `govulncheck ./...` on host Go 1.27.3 reported GO-2026-6859 in the standard library (`net/http`, fixed in Go 1.27.4) and no dependency findings. Re-running against the same source and isolated module cache with Go 1.27.4 returned `No vulnerabilities found` (exit 0). Logs: `/private/tmp/rheic-daemon-pr92-security-20261112/govulncheck-isolated.log`, SHA-256 `4a70f8340b77dbe936724bfb8c9dce510a122b843dfa9f6fba50d9ea857aa512`; `/private/tmp/rheic-daemon-pr92-security-20261112/govulncheck-go1.27.4.log`, SHA-256 `3016e51e4eac0d421674d2128bbbdefb2924b4646e0c14a1ab034977ad73fae5`. Exact-SHA GitHub CI run `43207828835` passed all 12 required checks, including Windows Build/Test and Vulnerability; optional attest was skipped. This local verification is not an independent M7 review. GitHub still shows no PR review decision, and M7 requires the configured independent reviewer; live Windows host process-tree runtime evidence also remains open. No PR, environment, ruleset, tag, or release state was changed.

**Docker Sandboxes documentation feature audit — 2026-11-12.** Read the official [Docker Sandboxes documentation](https://docs.docker.com/ai/sandboxes/) landing page and local guides for installation, quickstart, workflows, configuration, editor integrations, MCP, kits, architecture, security, CLI and troubleshooting. Version-specific read-only `sbx version`/`sbx --help` checks on macOS/ARM64 confirmed Docker v0.50.1, commit `ddb0268d7124b9cf98955d0b08ffd71a0dfcebe4`, binary SHA-256 `a1e506d1b1f2e17bbc54a3b8e9850592860777689fe3f49098be6279b728c45e`; no sandbox or credentials were accessed. The current Rheic source implements a local subset: VM-backed lifecycle paths, direct/mountless workspaces, exec/cp, loopback ports, deny-default network rules, host-vault credentials, Docker account login, TUI, basic local MCP, local templates, and partial kits/environment files. Confirmed local gaps against Docker v0.50.1 include: no `df`; incomplete diagnostics and daemon supervision; no `setup ssh`/`.sbx` SSH proxy or editor connections; no shared skills store; no GPU/USB/display passthrough; no private in-VM clone and host worktree workflow; incomplete `sbxenv.yaml` fields/lifecycle; local kits lack complete Docker v2/v3 workload/mixin/OCI packaging/signing/provenance lifecycle; MCP CLI has `add/ls/call/rm` but lacks `auth/load/unload` and per-sandbox static/dynamic server workflows; policy lacks approval handling and HTTP method/path enforcement. The filesystem policy and HTTP controls described by Docker are not supported end to end. Docker-managed cloud sandboxes are explicitly out of the current scope by owner decision below. `docs/site` had stale status statements about env lifecycle; the English and Russian CLI pages now describe the supported `env create/run/exec/rm` subset and its fail-closed limits. Render check passed for both languages, log `/private/tmp/rheic-local-docs-env-check-20261112.log`, SHA-256 `fe5a7a77ea0291a423b99405fc46e2d2d863c63b05099535b70b8f01f8300546`. Other platform and feature-status pages still need reconciliation against candidate evidence. Local alpha is not ready to claim full Docker local parity until applicable gaps are implemented and validated, or the owner records explicit intentional divergences. Sources: [local quickstart](https://docs.docker.com/ai/sandboxes/get-started/), [architecture](https://docs.docker.com/ai/sandboxes/architecture/), [security](https://docs.docker.com/ai/sandboxes/security/), [workflows](https://docs.docker.com/ai/sandboxes/workflows/), [integrations](https://docs.docker.com/ai/sandboxes/integrations/), [MCP](https://docs.docker.com/ai/sandboxes/mcp-gateway/), [kits](https://docs.docker.com/ai/sandboxes/customize/), [configuration](https://docs.docker.com/ai/sandboxes/configuration/), [CLI](https://docs.docker.com/reference/cli/sbx/), [troubleshooting](https://docs.docker.com/ai/sandboxes/troubleshooting/).


**Owner scope decision — local parity scope — 2026-11-12.** The owner explicitly deferred Docker-managed cloud sandboxes for now; cloud account/billing/API/TTL/volume/move/schedule features are out of the immediate alpha target and must not block a local-only alpha. This supersedes the cloud portion of the audit above, but does not waive the mandatory Docker behavioral baseline for features that run on the user's machine. Re-scoping the comparison to local `sbx v0.50.1` (read-only binary/version/help checked above) shows the following concrete local parity blockers: full microVM-backed agent lifecycle/platform acceptance; private in-VM clone and host Git-worktree workflows; shared agent skills store; SSH proxy integration (`setup ssh`, `<name>.sbx`, editor and desktop connections); local GPU/USB/display options; full local `sbxenv.yaml` fields/lifecycle; Docker kit formats and lifecycle (v2/v3, workloads/mixins, OCI pack/pull/push, signatures/provenance); MCP auth and per-sandbox load/unload/static/dynamic modes; network/file policy reset, approvals and HTTP method/path/filesystem enforcement; Docker-compatible daemon lifecycle/setup; disk-usage `df` and full structured diagnostics/recovery. Rheic already has local `run/create/start/stop/attach/rm`, exec/cp, loopback TCP/UDP ports, deny-default network policy, host-vault secret/registry storage, Docker account login, a TUI, local MCP `add/ls/call/rm`, templates, settings, and a limited local kit/env subset; these are implementation claims only where source exists and remain subject to same-version runtime evidence. The English and Russian CLI/environment pages now describe the supported environment lifecycle subset; the remaining platform and feature-status pages still require reconciliation against the release candidate. Local acceptance remains gated on M7 independent review, security evidence and native runtime validation; no Docker sandbox or credential was created/accessed by this documentation audit. Source baseline pages: [local quickstart](https://docs.docker.com/ai/sandboxes/get-started/), [architecture](https://docs.docker.com/ai/sandboxes/architecture/), [security](https://docs.docker.com/ai/sandboxes/security/), [workflow patterns](https://docs.docker.com/ai/sandboxes/workflows/), [editor integrations](https://docs.docker.com/ai/sandboxes/integrations/), [MCP gateway](https://docs.docker.com/ai/sandboxes/mcp-gateway/), [kits](https://docs.docker.com/ai/sandboxes/customize/), [configuration](https://docs.docker.com/ai/sandboxes/configuration/), [CLI reference](https://docs.docker.com/reference/cli/sbx/), and [troubleshooting](https://docs.docker.com/ai/sandboxes/troubleshooting/).

**Local diagnostics format slice — 2026-11-12.** CLI branch `feature/P-22-diagnose-github-issue`, commit `5ddbde285b565874bae8ad0e3421ffde5bfb9297`, implements the already-advertised `rsbx diagnose --format github-issue` output. It produces copyable Markdown with check labels/status counts and omits `Detail` values, which can include host paths and OS errors. Added tests cover format acceptance and omission of synthetic private path/token values. `gofmt` and `git diff --check` passed. The focused fresh CLI race tests did not start: module verification rejected downloaded `github.com/rheic/sandboxes-go-sdk@v0.0.22` (`h1:Mo1b1uBmsZRxwKieSbALjDKfC3sm0YEssmu+/bok9GQ=`) against committed `go.sum` (`h1:OKsWApnKtVv3ikBeHtwko0/NxtbCFyHHnRpRFxjn2rg=`). Further read-only comparison against the GitHub tag `v0.0.22` at commit `10ee0cf67acb04273955a9a17f3f136cfe4df5a1` found 11 differing files in the local Go module cache extraction (`client.go`, `mcp.go`, tests, README/changelog, `go.sum`, CI/release scripts); no extra files. Evidence `/private/tmp/rheic-sdk-v0.0.22-integrity-20261112.txt`, SHA-256 `942d4476f8b12159e10fdfbea8a549c727d58e461f8139bbb980bb4ccc205ff5`. This is an unresolved dependency-integrity incident; neither `go.sum` nor the module cache was changed, deleted, or bypassed. This slice is unvalidated and must not merge/release until integrity is established and tests/static gates pass. It does not reduce the remaining local parity blockers or close M7.
