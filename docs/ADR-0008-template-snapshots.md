# ADR-0008: templates save/load/export (P1.5)

Статус: **accepted** (решение владельца 2026-11-21: «прими ADR» после probe-серии и поведенческой
сверки с оригиналом; правки приняты с учётом найденных фактов об upper-слое).
Дата: 2026-11-21. Владелец: runtime. Связано: §23 P1.5, L16, `--pull`, PARITY P-14.

## Контекст

`sandbox-templates` у sbx — это не VM-снапшоты: help-baseline 2026-11-21 даёт
`template save --output tar`, `template load`, `ls/rm/export`, а статические следы
бинаря v0.50.1 — `commit original container %s`, `tar extract failed (exit %d) in
sandbox %q` и `--pull never` boot. То есть модель — **container commit + tar
artifact**, не checkpoint гипервизора. В Rheic `Capabilities.Snapshots=false`,
snapshot-механика v0.0.40/41 — это private copy общего skills-store на macOS, не
коммиты контейнеров; commit-примитива в ctr-адаптере нет вообще.

Проблемное ядро: runtime использует **erofs snapshotter** (read-only, append-only).
Стандартный containerd commit берёт diff поверх rw-snapshot'а; на erofs diff
писателя нет. Нужно установить, что делает Docker при save-е шаблона в такой же
конфигурации, прежде чем проектировать наше исполнение.

## Решение (предлагаемое, gated)

Три варианта, по растущей цене; решение принимает владелец после probe-серии.

1. **Template = image build from guest fs tar (рекомендуемый первый срез).**
   `template save` делает tar гостевой ФС через native exec (механизм cp/guest
   tar уже есть и протестирован), строит OCI image в host containerd
   (`ctr images import` после сборки слоя) и пишет `--output tar`. `load` —
   зеркальный import. Плюс: работает на erofs (не требует snapshot diff),
   даёт exactly-тот артефакт (tar), что baseline. Минус: сохраняет ФС, не
   metadata контейнера; env/workdir шаблона реконструируются из sandbox-записи.
2. **Overlayfs-rw фаза для commit-источника.** Шаблоны создаются только из
   sandbox'ов, запущенных с rw-snapshotter'ом; commit стандартным
   `ctr containers commit`. Менее таргетно, ломает erofs-модель read-only
   изоляции — не рекомендуется без отдельного security-обзора.
3. **Полный checkpoint (CRIU-подобный)** — вне scope P1.5: baseline его не
   показывает, blast radius максимальный.

Acceptance-гэп любого варианта: одинаковый с sbx fixture (save → load →
run `--pull never` → предсказуемое состояние гостя; экспорт/импорт tar;
исключения mounts и `/var/lib/docker`; предупреждение о guest-resident
secrets; cleanup owned-ресурсов) на macOS и Linux/KVM, positive/negative
controls, evidence-хэши. До этого L16 остаётся `partial (ls/inspect only)`.

## Probe-результаты (2026-11-21, live на owned `rheic-tpl-probe-9a41*`, cleanup подтверждён)

> Состояние артефактов: сырые PTY-логи/eksport-tar лежали в `/tmp` и удалены вместе с
> probe-ресурсами по правилу cleanup; факты задокументированы из живых выводов ниже.
> Сценарий deterministically воспроизводим (тот же fixture обязателен как
> контрактный тест реализации — см. «Уточнённое решение»).

1. **Tar = двойная раскладка, слой — канонический OCI-diff, не squash.** Экспорт
   включает `oci-layout`/`index.json`/`blobs/sha256/*` (аннотация
   `io.containerd.image.name: docker.io/library/<tag>`) и корневой `manifest.json`
   формата `docker save` (`Config`/`RepoTags`/`Layers`). Новый слой (17-й, 31 MiB):
   additions присутствуют (`home/agent/tpl-marker.txt`), удалённый базовый файл —
   whiteout `home/agent/.wh..bashrc`, исключения — opaque-маркеры
   `var/lib/docker/.wh..wh..opq` и `<workspace-mount>/.wh..wh..opq`; содержимое
   workspace в слой не попало (grep=0). Base-слои переиспользованы по digest'ам
   (16 совпадений), полный tar 683 MiB.
2. **Save требует остановленный sandbox**: промпт `Sandbox X is running and must be
   stopped before saving. Stop it now? (y/N)` + стадия `stopping sandbox …`. В
   non-TTY ошибка советует `--force`, но у `template save` этого флага нет
   (`unknown flag`) — баг UX baseline; копировать буквально не нужно.
3. **`--pull never -t <tag>`** = boot из локального образа без registry за секунды;
   гостевое состояние совпало: маркер есть, `.bashrc` отсутствует (whiteout
   применён снапшоттером при mount), nested-дерево цело. Tag нормализуется в
   `docker.io/library/…`; `template ls` показывает FLAVOR (у шаблона — flavor базы).
4. **`template load FILE [NAME]`** импортирует тот же tar (~2s, листинг подтверждает);
   `template rm` без `--force` — confirm (здесь флаг есть).
5. **Важная поправка к «проблемному ядру»:** Docker считает diff в своём
   containerd-overlayfs — probe ничего не говорит о diff-писателе на erofs. У нас
   `Config.Snapshotter` конфигурируем (дефолт `erofs` на всех платформах), а
   containerd несёт overlayfs на Linux → Linux-путь variant-2 (стандартный
   diff-commit) возможен выбором конфигa без смены модели изоляции macOS.

## Поведенческая сверка с оригиналом (probe 2026-11-21, owned `rheic-tpl-check-7c2e`, cleanup подтверждён)

1. **Изменения ФС персистны через stop/start** (маркер выжил; `exec` по stopped
   автоматически стартует — та же семантика, что у нашего `run/exec`). Шаблон —
   снимок этой персистной ФС, не отдельная копия данных.
2. **Save stopped-sandbox headless** (~2s, `✓ snapshotted image…`, без промпта);
   save running — всегда stop-подтверждение; **save не меняет состояние источника**.
3. **Non-TTY + running = fail-closed без сайд-эффектов** (ошибка до действий,
   состояние цело); рекомендованный `--force` у save отсутствует — реально
   headless-путь только «остановил → save». Копируем семантику, добавляем
   работающий `--force` (auto-stop) как documented-расхождение: non-interactive
   parity у baseline нет.

## Принятое решение (accepted 2026-11-21)

**Коррекция прежнего текста:** «Linux = host containerd diff-commit» **снят** —
статические следы нашего shim (`containerd-shim-nerdbox-v1`: `overlayfs missing
workdir or upperdir`, `cannot use virtiofs for upper dir in overlay`,
`erofs-layer-%d`, GPT-packing) показывают writable-upper в гостевом/дисковом
слое с неподтверждённой host-видимостью; предположение было верифицировано
только для docker-архитектуры (overlayfs внутри Docker-VM), не для нашей.

Принятая модель первого среза:
1. **Guest/disk-side diff-capture с OCI-конформным выводом** (whiteouts,
   opaque-исключения, переиспользование base blobs) — единый механизм для обеих
   платформ; канал native-exec/tar уже есть и протестирован. Host-видимость
   upper (virtiofs-конфиг) — оптимизация вторым шагом после sub-probe, не блокер.
2. **Артефакт повторяет baseline структурно**: двойная раскладка OCI-layout +
   docker-save `manifest.json`, tag-norm `docker.io/library/<tag>`, FLAVOR
   наследуется от базы в `template ls`.
3. **Семантика**: stop-before-save (running→confirm, stopped→headless), save не
   трогает состояние источника, non-TTY-runnning ошибается с подсказкой, у нас
   `--force` работает (auto-stop); `run --pull never -t` = локальный boot.
4. **Обязательные исключения**: workspace-mounts (`<mount>/.wh..wh..opq`),
   `var/lib/docker`, durable-startup, apt-lists — равный baseline-набор.
5. **Предупреждение о guest-resident secrets** при save.
6. **Squash без whiteouts запрещён** на обеих платформах.
7. **Acceptance** = контрактный тест по воспроизведённому probe-fixture
   (маркер/whiteout/exclusions → headless save stopped → load → `--pull never`
   boot → совпадение guest-state + двойная раскладка) с negative controls
   (busy-state, missing-tag при `--pull never`, digest-mismatch), на macOS и
   Linux/KVM; до прохождения L16 остаётся `partial`.

## Последствия

Реализация добавит контрактные методы (api→sdk→daemon), runtime-примитив
commit/export и CLI `rsbx template save/load/export` c destructive-gates
(`rm` без `--force` — confirm). ADR accepted; реализация начинается с runtime-примитива diff-capture и contract-тестов, статусы поднимаются только по evidence.
