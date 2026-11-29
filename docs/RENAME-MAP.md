# RENAME-MAP — Rheic → Gyrel (2026-11-25, владелец)

Единственный источник правды для переименования. Исполнители (DeepSeek) меняют строго по карте; архитектор ревьюит и мержит. GitHub-орг уже `gyrel` (редиректы с rheic/* работают; все локальные remote переведены).

## 1. Идентичность
| Было | Стало | Область |
|---|---|---|
| `github.com/rheic/…` | `github.com/gyrel/…` | go.mod module, все imports, go.work, README install-строки |
| Rheic SandBoxes / Rheic | Gyrel SandBoxes / Gyrel | доки (EN/RU), site_name, CHANGELOG-заголовки, help-тексты |
| `Rheic` в комментариях кода | `Gyrel` | комментарии/doc.go |
| `rsbx` (CLI binary) | `bourn` (каноничный бинарник) | CLI cmd/bourn; `rsbx` остаётся переходным argv0-алиасом с warning |

`sandboxesd`, `ctr`, `gvproxy`, `nerdbox-*`, `sbx`-совместимость — **не меняются** (нейтральные имена бинарей). `rsbx` остаётся переходным symlink/argv0-псевдонимом для `bourn`.

## 2. Дисковые и wire-контракты (осторожно!)
| Артефакт | Было | Стало | Миграция (alpha-правило) |
|---|---|---|---|
| journal marker | `<name>.rheic-token` | `<name>.gyrel-token` | новые маркеры только gyrel; старые `.rheic-token` после rename = MarkerMissing → **LEAVE + отчёт** (ничего не удалять молча); записать в docs/README-ALPHA |
| journal file | `run-<id>.rheic-journal` | `run-<id>.gyrel-journal` | то же: orphan-файлы старые не трогать |
| env var | `RHEIC_STATE_DIR` | `GYREL_STATE_DIR` | приоритет GYREL_; если задан только RHEIC_ — использовать с WARN «deprecated, rename by 2026-12-XX»; оба места чтения: cli internal/daemonctl + daemon cmd |
| gRPC metadata | `rheic-op-id/rheic-req-id/rheic-parent-req-id` | `gyrel-op-id/gyrel-req-id/gyrel-parent-req-id` | hard switch (daemon↔cli один релиз; невалидное = регенерация, safety unchanged) |
| containerd label | `rheic.op-id` | `gyrel.op-id` | hard switch (только наблюдение) |
| slogx события | `rheic.*` (33 имени) | `gyrel.*` | каталог slogx = первый в волне; потребители бампят deps; JSONL-доки везде |
| gvproxy audit | `"event":"rheic.egress.decision"` (patch string) | `"event":"gyrel.egress.decision"` | в runtime-патче + docs/gvproxy-audit.md; digest патча пересчитать |
| gateway audit поля | не брендированы (`op_id`…) | без изменений | — |
| helper binary | `rheic-proxy-helper-<os>-<arch>` | `gyrel-proxy-helper-<os>-<arch>` | имя в guest-copy пути (daemon), launcher-флаги `--proxy-helper`, scripts/package-native-bundle.py inventory, тесты |
| bundle dir prefix | `rheic-sandboxes-alpha-<os>-<arch>` | `gyrel-sandboxes-alpha-<os>-<arch>` | scripts/alpha regex+тесты, README-ALPHA |
| launcher | `bin/rheicd-launch.sh` | `bin/gyreld-launch.sh` | bundle содержимое + quickstart/user-cases EN/RU + docs PATHS |
| env RHEIC_OP_ID (shim) | — | не введён (blocker задокументирован) | пропустить |
| canary маркеры тестов | `RHEIC_CANARY_SECRET` | `GYREL_CANARY_SECRET` | evidence harness + тесты синхронно |
| settings/env `RHEIC_*` прочие | grep на Each-репо | `GYREL_*` | тем же sed-проходом, список — в отчёте исполнителя |
| `rheic.obs.*`, `rheic.diagnose.*` | → `gyrel.obs.*`, `gyrel.diagnose.*` | через slogx | см. выше |

Файловые пути `~/.sandboxes`, `/tmp/.rsbx-<uid>`: **не меняем** (brand-neutral; `/tmp/.rsbx` = историческое имя сокета, зафиксировать как нейтральное в комментариях при случае — не срочно).

## 3. Волны (порядок зависимостей!)
- **W1**: `slogx` (путь + все 33 имени событий + docs/events.md + тесты) и `core` (путь) — параллельно, независимы.
- **W2**: `sandboxes-api` (модуль + protobuf go_package! ген и specs), `sandboxes-guest`, `sandboxes-gateway` — после их go-get на W1-теги.
- **W3**: `sandboxes-go-sdk` (path + imports из api v-new), `sandboxes-runtime` (path + патч-строки audit + маркеры `.gyrel-*` + package-native-bundle/helper-имена + launcher-шаблон linux + scripts/alpha prefix + тесты).
- **W4**: `sandboxes-daemon` (path + metadata keys + env fallback + helper-имя + label? label у runtime) — ПОСЛЕ мержа #181/#183 (не потерять открытые PR!).
- **W5**: `sandboxes-cli` (path + env + metadata keys + tui/bundle тексты) — после W4-тега.
- **W6**: план-репо (PLAN/AGENTS/RE/AGENTIC-WORKFLOW/PATHS/evidence scripts/.claude-агенты) — архитектор руками; site `docs/site` EN/RU + mkdocs.yml `site_name` + user-cases/quickstart (rename-имена launcher/env) → site-sync PR в `gyrel/sandboxes`.
- Каждая волна: PR → CI → merge → **следующий тег серии с CHANGELOG-заметкой «module path renamed github.com/rheic→gyrel; breaking, pre-1.0 alpha policy»**.

## 4. Правила для исполнителей
- Только точечный sed по карте (никаких «похожих» слов; слово `rheic` внутри base64/hash/URL прошлого релиза не трогать — трогать только живой код/доки).
- Артефакты прошлых релизов/тегов/релизных body НЕ переписываются (история); в новом CHANGELOG — одна строка о rename.
- GitHub release `alpha-2026-11-25` (old org) остаётся как есть; следующий r5 выходит уже как Gyrel.
- Каждый PR: gates волного репо полный набор; в PR-body — таблица «изменённые контрактные имена» из этого файла.
- Логи/скриншотыEvidence: `/tmp/rheic-obs-evidence-20261125/` продолжает имя пути (не бренд).

## 5. Открытые PR до rename (закрыть/пересобрать до W3/W4!)
daemon #181 (a639b8b6→8c0ea388), #183 (949c3e44) — CI dispatcher не создаёт runs (GitHub-инцидент, не наши коммиты); локальные гейты зелёные. Решение об мерже без CI — только явное согласие владельца; иначе после восстановления раннеров PR'ы мержатся ДО W4.
