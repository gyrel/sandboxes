# AGENTS.md — правила проекта Klorq

Это обязательные правила для людей и coding-агентов. Перед изменением кода прочитать [PLAN.md](PLAN.md) и [docs/REVERSE-ENGINEERING.md](docs/REVERSE-ENGINEERING.md). При конфликте: безопасность и evidence важнее скорости; PLAN важнее локальных предпочтений.

## 1. Границы репозитория

- В корне продукта только два текстовых файла: `PLAN.md` и `AGENTS.md`; код и docs — в каталогах.
- `docs/REVERSE-ENGINEERING.md` — единственный консолидированный RE-документ. Не добавлять новые планы/отчёты в корень; обновлять PLAN.
- Не коммитить: секреты, токены, private keys, реальные credentials, чужие sandbox/tenant IDs, raw proprietary binaries, дампы памяти, персональные данные.
- Для экспериментов использовать synthetic credentials, controlled endpoints, отдельные временные каталоги и uniquely named sandboxes; cleanup обязателен.
- Не удалять чужие/неопознанные ресурсы. Удалять только own experiment; при сомнении — остановиться и сообщить.

## 2. Go 1.27 и модульность

- Язык: **Go 1.27**; toolchain pin в CI (`GOTOOLCHAIN=local`), версия и digest build image фиксируются.
- **Один модуль = один отдельный git-репозиторий.** В продукте нет `replace`; локальная разработка нескольких репозиториев — через `go.work` в отдельном workspace-каталоге (не коммитить в релизный корень).
- Каждый модуль имеет собственный `go.mod`, `go.sum`, semver-теги и CI. Зависимости только на tagged versions; `@latest` запрещён в воспроизводимой сборке.
- `github.com/klorq/klorq-api` — единственный публичный контракт API/protobuf. Доменные модули не импортируют `internal` друг друга.
- Направление зависимостей: `cli → api/control`; `control → store/runtime/network/credentials/mcp/oci/environment/agent`; `api` не зависит от control; `guest` не зависит от host keychain/cloud. Циклы запрещены.
- `go.work` использовать только для локальной разработки; CI собирает модули по тегам без workspace-подмен.
- Ломающее изменение публичного API = major tag + migration note + contract test. Generated protobuf коммитится с source hash/version.
- Новый модуль добавляется только с owner, назначением, зависимостями, тестами и ADR/PLAN update.

## 3. Ветки и PR

- `main` — защищённая ветка; прямой push запрещён.
- Рабочие ветки: `feature/<requirement-id>-<slug>`, `fix/<id>-<slug>`, `chore/<slug>`, `docs/<slug>`.
- Одна ветка — одна логическая задача; не смешивать рефакторинг и функциональность без необходимости.
- PR обязателен: минимум 1 review, green CI, no force-push в `main`, squash merge (или принятый repo policy).
- PR body: requirement IDs, что изменено, evidence/recipe, риски, cleanup, обратная совместимость, static analysis results.
- Перед PR — rebase на актуальный `main`; конфликты решать в ветке, не в main.
- Коммиты: императивный заголовок, тело с «почему», ссылки на ID; без секретов и больших бинарников.
- Release tag только из `main` после M7 gates; hotfix — отдельная ветка и PR.

## 4. Обязательная статическая проверка

Локально и в CI:

```sh
gofmt -l .                 # должен быть пустым
go vet ./...
staticcheck ./...
golangci-lint run ./...    # конфиг в репозитории, не отключать правила без причины
gosec ./...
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

`golangci-lint` baseline (адаптировать под версию): `errcheck`, `govet`, `staticcheck`, `ineffassign`, `unused`, `gosec`, `revive`, `misspell`, `bodyclose`, `noctx`, `rowserrcheck`, `sqlclosecheck`, `errorlint`, `nilerr`, `prealloc`, `unconvert`. Не добавлять линтер, который не запускается в CI.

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
- Integration: real VM только на выделенном runner; fake services — по умолчанию.
- Contract: одинаковый fixture для Docker baseline и Klorq; нормализовать только random IDs/ports/time.
- Fault: daemon/gateway/shim/guest kill, disk full, stale PID/socket, interrupted migration, concurrent create/stop/rm, power-loss simulation.
- Security: positive + negative controls; DNS rebind/TTL, redirect, TLS hostname, wrong-host injection, IPv6/QUIC/DoH bypass, hardlink/symlink races.
- Cleanup в `finally`/t.Cleanup; проверять, что удалён только owned resource; при cleanup failure — отдельный fail.

## 7. Документация и evidence

- Каждое требование имеет ID (L/C/GOV/AUD/API/AG/KIT/X) и три статуса: research/implementation/validation.
- Утверждение без evidence = `unknown`/`planned`, не parity.
- Raw evidence хранить в артефактах/CI, не в корне; в PLAN/RE — identity, method, limits.
- При обновлении версии/платформы пересмотреть зависимые выводы; не переносить результаты на другую ОС/cloud.
- Секреты и персональные данные не попадают даже в raw evidence.
- RE-выводы отделять от проектных решений Klorq; не копировать проприетарный код/брендинг.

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
