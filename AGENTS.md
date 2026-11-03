# AGENTS.md — правила проекта Lickren

Это обязательные правила для людей и coding-агентов. Перед изменением кода прочитать [PLAN.md](PLAN.md) и [docs/REVERSE-ENGINEERING.md](docs/REVERSE-ENGINEERING.md). При конфликте: безопасность и evidence важнее скорости; PLAN важнее локальных предпочтений.

## 1. Границы репозитория

- В корне продукта только два текстовых файла: `PLAN.md` и `AGENTS.md`; код и docs — в каталогах.
- `docs/REVERSE-ENGINEERING.md` — единственный консолидированный RE-документ. Не добавлять новые планы/отчёты в корень; обновлять PLAN.
- Не коммитить: секреты, токены, private keys, реальные credentials, чужие sandbox/tenant IDs, raw proprietary binaries, дампы памяти, персональные данные.
- Для экспериментов использовать synthetic credentials, controlled endpoints, отдельные временные каталоги и uniquely named sandboxes; cleanup обязателен.
- Не удалять чужие/неопознанные ресурсы. Удалять только own experiment; при сомнении — остановиться и сообщить.

## 2. Go 1.27 и модульность

- Язык: **Go 1.27**; toolchain pin в CI (`GOTOOLCHAIN=local`), версия и digest build image фиксируются.
- **Один модуль = один отдельный git-репозиторий.** В продукте нет `replace`; локальные checkout-ы лежат в `modules/<repo>`, а `modules/go.work` связывает их для разработки. Каталог `modules/` исключён через `.git/info/exclude` и не коммитится в план-репозиторий.
- Каждый модуль имеет собственный `go.mod`, `go.sum`, semver-теги и CI. Зависимости только на tagged versions; `@latest` запрещён в воспроизводимой сборке.
- `github.com/lickren/sandboxes-api` — единственный публичный контракт API/protobuf/OpenAPI. Доменные модули не импортируют `internal` друг друга.
- Направление зависимостей: `cli/tui → sandboxes-go-sdk → sandboxes-api`; `daemon → api/core/runtime/gateway`; `api` не зависит от core/daemon/runtime; `guest` не зависит от host keychain/cloud. Циклы запрещены.
- `modules/go.work` использовать только для локальной разработки; CI собирает модули по тегам без workspace-подмен. Каждый `modules/<repo>` остаётся отдельным git-репозиторием со своим remote.
- Ломающее изменение публичного API = major tag + migration note + contract test. Generated protobuf/OpenAPI коммитится с source hash/version.
- Новый модуль добавляется только с owner, назначением, зависимостями, тестами и ADR/PLAN update.

### 2.1 SDK family

- Официальный SDK сейчас один: `sandboxes-go-sdk` для local daemon. CLI/TUI/native UI используют его, а не внутренние пакеты daemon.
- `sandboxes-go-sdk` зависит только от `sandboxes-api`. Ему запрещено импортировать `core`, `runtime`, `daemon` и принимать решения о policy/security.
- SDK — это generated raw layer + идиоматичный curated layer. Публичные типы не светят protobuf; для необёрнутых RPC допускается явный `Raw()`.
- SDK обязан покрывать: auth/token refresh, retries, idempotency, operation wait/watch, stream reconnect, pagination, typed errors, fake client для тестов.
- Local и cloud SDK — разные контуры. `sandboxes-go-sdk` не тащит tenant/quota/billing; cloud SDK — HTTPS/OpenAPI.
- Именование: `sandboxes-go-sdk`, `sandboxes-cloud-ts-sdk`, `sandboxes-python-sdk`. Общий `sandboxes-sdk` без языка запрещён.
- Новый официальный SDK языка добавляется только при реальном потребителе, стабильном spec, conformance suite, CI, docs и release-процессе. Generated/community SDK не считается официальным.
- При появлении второго SDK обязателен `sandboxes-conformance` с общими fixtures; нельзя копировать поведение руками.

### 2.2 CLI naming and grammar

- Canonical user-facing binary — `lsbx` (Lickren SandBoxes). Репозиторий/модуль остаётся `sandboxes-cli`; binary `sandboxes` не выпускается.
- `sbx` — сокращение Docker Sandboxes. Мы **не занимаем** это имя: `sbx` допускается только как opt-in compatibility alias, если `command -v sbx` пуст и пользователь явно согласился.
- Не перезаписывать существующий Docker `sbx`, не менять PATH и не править shell rc без согласия. Для Docker-интеграции использовать отдельный plugin `docker lickren`, не `docker sbx`.
- Грамматика CLI: `lsbx <verb>`. Основная команда — `lsbx run [agent] [path]`; остальные — `lsbx ls`, `lsbx get`, `lsbx start`, `lsbx stop`, `lsbx rm`, `lsbx exec`.
- `lsbx run` = create + start + attach; `--detach` завершает после start; workspace по умолчанию — текущий каталог; `--name`, `--template`, `--kit` и аргументы агента после `--`.
- В документации и примерах использовать `lsbx`; `sbx` показывать только в разделе compatibility alias.

## 3. Ветки и PR

- `main` — защищённая ветка; прямой push запрещён.
- Рабочие ветки: `feature/<requirement-id>-<slug>`, `fix/<id>-<slug>`, `chore/<slug>`, `docs/<slug>`.
- Одна ветка — одна логическая задача; не смешивать рефакторинг и функциональность без необходимости.
- PR обязателен: минимум 1 review, green CI, no force-push в `main`, squash merge (или принятый repo policy).
- PR body: requirement IDs, что изменено, evidence/recipe, риски, cleanup, обратная совместимость, static analysis results.
- Язык GitHub — английский: все публичные материалы (commit messages, PR, issues, описания, release notes, review-комментарии, тексты релизов) пишутся на английском. Русский допустим только во внутренних плановых документах (PLAN.md, docs/REVERSE-ENGINEERING.md).
- Перед PR — rebase на актуальный `main`; конфликты решать в ветке, не в main.
- Коммиты: императивный заголовок, тело с «почему», ссылки на ID; без секретов и больших бинарников.
- Release tag только из `main` после M7 gates; hotfix — отдельная ветка и PR.

## 4. Обязательная статическая проверка

Локально и в CI:

```sh
gofmt -l .                     # должен быть пустым
go vet ./...
golangci-lint config verify
golangci-lint run ./...        # strict v2 baseline, не отключать правила без причины
govulncheck ./...
go test -race ./...
go test -run=^$ -fuzz=Fuzz -fuzztime=30s ./...   # для fuzz-targets
```

Дополнительно:

- `go mod tidy` и проверка diff `go.mod/go.sum`.
- `go list -m all` + SBOM/license check для каждого модуля.
- Generated code check: `buf generate`/`protoc` не оставляет drift.
- Contract tests: fake DNS/HTTP/TLS/OAuth/MCP/registry; positive control для каждого deny.
- Cached test run не считается свежим runtime evidence; сохранять raw output, selected-test count, artifact hashes.
- Security-изменения требуют отдельного review и evidence; нельзя «починить» тест отключением policy.

`golangci-lint` baseline: strict v2-конфиг в каждом репозитории. Включены complexity (`gocyclo`, `cyclop`, `gocognit`, `funlen`, `maintidx`, `nestif`), bug/security (`govet`, `staticcheck`, `errcheck`, `errorlint`, `gosec`, `nilnil`, `nilerr`, `ineffassign`), style (`misspell`, `whitespace`, `unconvert`, `unparam`, `revive`), performance (`prealloc`, `makezero`, `bodyclose`) и practice (`goconst`, `gocritic`, `goprintffuncname`, `nolintlint`, `nakedret`, `dupl`, `dogsled`, `durationcheck`). Порог: `gocyclo/cyclop=15`, `gocognit=20`, `funlen=100/50`, `nestif=4`. Generated-код исключается через `generated: lax`; test-исключения ограничены complexity/errcheck/gosec/dupl. `issues.max-same-issues=0`; `//nolint` только точечно и с причиной.

## 5. Код и архитектура

- `context.Context` первым аргументом для IO/операций; не хранить context в struct.
- Ошибки: wrap `%w`, typed sentinel/`errors.Is/As`, стабильные machine codes; не логировать секреты/пути пользователя без redaction.
- Не `panic` в библиотеках/CLI; panic только в main для невозможного состояния.
- Интерфейсы определять у потребителя, маленькие; не делать «God interface».
- Явная инъекция зависимостей; глобальное состояние и `init()` с IO запрещены.
- SQL: параметризованные запросы, `database/sql`, WAL, busy timeout, транзакции короткие; миграции только вперёд и с backup.
- Файлы: descriptor-relative/race-safe resolution для workspace/cp; проверять traversal/symlink/hardlink/quota; не доверять guest path.
- Сеть: fail closed; каждый путь (TCP/UDP/DNS/HTTP/HTTPS/IPv6/QUIC) либо enforced, либо явно unsupported; не добавлять permissive fallback.
- Секреты: только host broker/keychain; не писать значения в SQLite/logs/snapshots; sentinel не считать полномочием.
- Логи: `log/slog`, structured, request/operation/sandbox IDs; redaction; без токенов, query/body и чужих имён.
- Производительность: bounded buffers/queues, backpressure, deadlines; не блокировать daemon на VM boot/network IO.

## 6. Тесты

- Unit/table tests для policy, parsers, path/merge, state machine.
- Fuzz для config/kit/tar/API framing; сохранять regression seeds.
- Integration: real VM на выделенном runner или на локальном Mac по явному разрешению пользователя; использовать изолированные временные каталоги и только собственные uniquely named ресурсы с проверяемой очисткой. Fake services — по умолчанию.
- Contract: одинаковый fixture для Docker baseline и Lickren; нормализовать только random IDs/ports/time.
- Fault: daemon/gateway/shim/guest kill, disk full, stale PID/socket, interrupted migration, concurrent create/stop/rm, power-loss simulation.
- Security: positive + negative controls; DNS rebind/TTL, redirect, TLS hostname, wrong-host injection, IPv6/QUIC/DoH bypass, hardlink/symlink races.
- Cleanup в `finally`/t.Cleanup; проверять, что удалён только owned resource; при cleanup failure — отдельный fail.

## 7. Документация и evidence

- Каждое требование имеет ID (L/C/GOV/AUD/API/AG/KIT/X) и три статуса: research/implementation/validation.
- Утверждение без evidence = `unknown`/`planned`, не parity.
- Raw evidence хранить в артефактах/CI, не в корне; в PLAN/RE — identity, method, limits.
- При обновлении версии/платформы пересмотреть зависимые выводы; не переносить результаты на другую ОС/cloud.
- Секреты и персональные данные не попадают даже в raw evidence.
- RE-выводы отделять от проектных решений Lickren; не копировать проприетарный код/брендинг.

## 8. Безопасность и approvals

- Host Docker socket не монтировать; TSI не использовать как production default.
- Workspace direct — явное доверие; safe profile — private copy/clone.
- Host hooks/MCP stdio/lifecycle commands — только с явным approval, ограниченным env/cwd и cleanup process group.
- Любая security-функция при ошибке запрещает доступ (fail closed), а не откатывается в permissive.
- Managed/org policy не должна ослабляться локально; org deny приоритетен.
- Не тестировать чужие tenant/sandbox; cloud — только отдельный budgeted test tenant с лимитом.

## 9. Definition of Done для PR

- [ ] Код собирается, `gofmt/vet/staticcheck/golangci-lint/gosec/govulncheck` зелёные.
- [ ] Unit/contract/fuzz/race tests добавлены и проходят; selected-test count > 0.
- [ ] Обновлены PLAN/RE/ledger/API docs, если изменён контракт.
- [ ] Нет секретов/бинарников/чужих данных; cleanup проверен.
- [ ] Security invariants не ослаблены; negative test имеет positive control.
- [ ] Review пройден; PR содержит риски и evidence.

## 10. Инструкции coding-агенту

1. Прочитать `PLAN.md`, этот файл и релевантный раздел `docs/REVERSE-ENGINEERING.md`.
2. Проверить текущее состояние (`git status`, tests, generated code) до изменений.
3. Работать только в feature/fix ветке; не менять `main`.
4. Делать минимальный проверяемый шаг; не переписывать несвязанные модули.
5. Перед изменением security-контракта — остановиться, описать риск и получить решение.
6. После изменения — запустить checks, сохранить evidence, обновить статусы.
7. Не удалять чужие/неопознанные ресурсы; cleanup только own.
8. Не добавлять `replace`, `@latest`, секреты, новые планы в корень.
