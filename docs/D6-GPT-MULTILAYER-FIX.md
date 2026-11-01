# D6-fix: multi-layer EROFS (GPT VMDK) — исполнительный план

Статус: план исследования готов 2026-11-01. Live-прогон — только по явному
разрешению пользователя (AGENTS.md §6). Секретов нет; ресурсы — uniquely
named, cleanup обязателен.

## 1. Проблема

Образы с >8 EROFS-слоями (например, codex, 19 слоёв) не стартуют в Klorq VM:
guest падает на монтировании `/dev/vdc1`, `/dev/vdc2`, … Образы ≤8 слоёв
работают. Workaround до починки — flatten в single-layer.

Корень: `github.com/containerd/nerdbox v0.2.5` (open-source), shim.

- `internal/shim/task/mount.go:48` — `const gptLayerThreshold = 8`.
  - `len(candidates) <= 8` → каждый слой = отдельный virtio-диск
    (`/dev/vda`, `/dev/vdb`, …), mount source `/dev/vdX` (`mount.go:330-346`).
  - `len(candidates) > 8` → все слои упаковываются в один GPT VMDK
    (`merged_fs_gpt.vmdk`, `mount.go:262-296`), mount source
    `/dev/vdX1`, `/dev/vdX2`, … по одному разделу на слой.
- GPT-дескриптор пишется в `internal/erofs/vmdk.go`.
  `var gptUseZeroExtents = true` (`vmdk.go:135`): padding-регионы GPT
  эмитятся как `RW <count> ZERO` extents. Комментарий в исходнике: если
  libkrun не поддерживает ZERO-extents — переключить на `false` (тогда
  пишется zero-filled pad-файл и используются FLAT extents, `vmdk.go:248-257`).

Отдельная проблема пересборки shim: shim должен быть подписан с entitlement
`com.apple.security.hypervisor`
(`cmd/containerd-shim-nerdbox-v1/containerd-shim-nerdbox-v1.entitlements`),
иначе `krun_start_enter` возвращает `-22` (EINVAL) ещё до загрузки гостя.
Шаг codesign есть в `Taskfile.yml:38` (`task build:shim`), но легко
пропустить при ручной сборке.

## 2. Что уже известно (verified 2026-11-01)

- Исходники nerdbox: `/private/tmp/klorq-nerdbox-source` (v0.2.5 + D6-патчи,
  dirty: `internal/vminit/runc/klorq_privileged.go`). Не трогать чужие
  изменения; работать копией.
- Рабочий shim (подписан, hypervisor=true): sha256 `0512f3bb…462e`
  (`/private/tmp/klorq-cmp/e2e/bin/containerd-shim-nerdbox-v1`) — 8 слоёв ОК.
- Падающая пересборка (без entitlement): sha256 `0632a4d2…721b6`
  (`/private/tmp/klorq-poc-bin/containerd-shim-nerdbox-v1`) — `-22` до гостя.
  Причина именно подпись, не toolchain sbx: entitlement воспроизводится
  локально через adhoc codesign.
- libkrun: homebrew `1.19.6` (`/opt/homebrew/opt/libkrun/lib`), загружается
  через `LIBKRUN_PATH` (`internal/vm/libkrun/instance.go:72-84`). В e2e bundle
  своей libkrun нет.
- Готовы оба варианта пересборки с правильной подписью (adhoc, hypervisor):
  `/tmp/klorq-gpt-fix/shim-zeroext-true` и `…-false` (sha256 снять заново
  перед прогоном, файлы в /tmp нестабильны).
- Unit-тесты GPT (`go test ./internal/erofs/ -run GPT`) проходят на обоих
  значениях флага — юнит-уровень недостаточен, нужен live VM.
- Рецепт live-окружения: `/tmp/klorq-d7-live.py` (D7 harness) — шаблон
  запуска containerd + sandboxesd + gvproxy, импорт образа через
  `ctr images import`, uniquely named sandbox, cleanup.

## 3. Гипотезы (проверяются прогоном)

- H1: с корректно подписанным shim (`shim-zeroext-true`) >8 слоёв падает так
  же, как production (`/dev/vdc1` fail) — reproduce baseline.
- H2: `gptUseZeroExtents=false` чинит >8 слоёв (libkrun 1.19.6 парсит
  ZERO-extents неправильно/не поддерживает; FLAT+pad — workaround).
- H3: если H2 false тоже падает — проблема глубже (GPT layout/alignment
  `gptAlignSectors`, partition entry vs libkrun парсер, `vmdk` subformat
  `twoGbMaxExtentFlat`); тогда следующий шаг — чтение парсера VMDK в libkrun
  1.19.6 (`libkrun/src/vmm…`) и сверка layout из `internal/erofs/gpt.go`.

## 4. План работ для исполнителя

### 4.0 Подготовка (без VM)

```sh
SRC=/private/tmp/klorq-nerdbox-source
WORK=$(mktemp -d /tmp/klorq-gpt-work.XXXXXX)
cp -R "$SRC" "$WORK/nerdbox"   # работаем в копии, не в чужом dirty tree
cd "$WORK/nerdbox"
go test ./internal/erofs/ ./internal/shim/task/ -count=1   # baseline зелёный
```

Зафиксировать: sha256 копии shim-вариантов, `go version`, `libkrun` версия
(`shasum -a256 /opt/homebrew/opt/libkrun/lib/libkrun.1.19.6.dylib`), коды
всех бинарных bundle-файлов (kernel/rootfs/gvproxy — см. §5).

### 4.1 Сборка synthetic multi-layer образа (9 слоёв)

9 тонких слоёв, по одному файлу на слой. Вариант A — через `ctr images import`
из собранного OCI layout; проще — Dockerfile + buildx, если docker доступен;
иначе собрать tar-слои вручную и сделать `docker import`-style. Для VM важно,
чтобы snapshotter получил 9 отдельных erofs-файлов (проверить в
daemon/services.log, что mount count >8 и в bundle появился
`merged_fs_gpt.vmdk`).

Приёмка образа: `ctr -n klorq images ls` показывает image с 9 layer digest'ами;
`--platform linux/arm64`.

### 4.2 Reproduce с `shim-zeroext-true`

Запустить harness по шаблону `/tmp/klorq-d7-live.py`:

```sh
env PATH="$WORK/bin:/opt/homebrew/opt/e2fsprogs/sbin:/opt/homebrew/bin:$PATH"
env LIBKRUN_PATH="$WORK/bin:/opt/homebrew/opt/libkrun/lib"
# containerd (config из e2e), sandboxesd, gvproxy; импорт образа;
# ksbx create/start/exec: cat /layer1..9/marker в guest
```

Ожидание (H1): sandbox создаётся, старт падает; в daemon log ошибка erofs mount
`/dev/vdcN`; guest не доходит до exec. Если вместо этого стартует — H1 опровергнута,
сразу проверить H2.

### 4.3 Тест `shim-zeroext-false`

Заменить shim в bundle (`$WORK/bin/containerd-shim-nerdbox-v1`), перезапустить
containerd (shim выбирается по имени из PATH containerd), повторить create/start/exec.

Pass-критерий: guest монтирует все 9 слоёв, `cat /layer{i}/marker` возвращает
ожидаемое значение для i=1..9, `mount | grep erofs` показывает `/dev/vdc1..9`.
Зафиксировать: логи, sha256 shim, результат JSON.

### 4.4 Граничные случаи (если 4.3 pass)

- Ровно 8 и ровно 9 слоёв (порог срабатывания с обеих сторон).
- 19 слоёв (codex-parity) — либо synthetic 19, либо реальный codex-образ,
  если лицензия/доступ позволяют.
- stop/start (restore path: `merged_fs_gpt.vmdk` кешируется stat-check'ом,
  `mount.go:265-275` — проверить, что повторный старт не пересоздаёт и не
  ломается).
- rm без остатков: bundle dir удалён, `merged_fs_gpt.vmdk` не остался.

### 4.5 Патч-решение (после подтверждения H2)

Варианты, выбрать по результату:
1. Дефолт `gptUseZeroExtents=false` в нашем форке/патче nerdbox (просто, но
   всегда пишет 1 MiB pad-файл на sandbox).
2. Auto-detect: пробовать ZERO, при `-22`/mount-fail fallback на FLAT (сложнее,
   требует ошибку из VM старта — может не детектиться надёжно).
3. Поднять порог `gptLayerThreshold` (не решает codex 19 > 26 дисков; отклонить
   как полное решение, максимум как временный).

Критерий выбора: если H2 pass и pad-файл не мешает — вариант 1 (минимальный
дифф, легко апстримить). Записать решение + ADR-заметку в PLAN.md §16.4.

### 4.6 Статические проверки патча

```sh
cd "$WORK/nerdbox"
gofmt -l .                 # пусто
go vet ./...
golangci-lint run ./internal/erofs/ ./internal/shim/task/
go test -race ./internal/erofs/ ./internal/shim/task/ -count=1
```

Сохранить raw output с sha256 в evidence dir.

## 5. Evidence и cleanup

- Evidence dir: `/tmp/klorq-gpt-evidence-<runid>/`: result.json, services.log,
  daemon log, containerd log, `commands.json` (как в D7), sha256 всех
  бинарей (shim обоих вариантов, kernel, rootfs, gvproxy, libkrun, ksbx,
  sandboxesd).
- Cleanup (в `finally`): `pkill -f` по путям $WORK (shim/gvproxy/containerd/
  sandboxesd), `ksbx rm` всех созданных sandbox'ов, проверка
  `pgrep -fl "klorq-gpt"` пусто; `rm -rf $WORK` только после проверки, что
  удаляем exclusively own каталог.
- В PLAN.md добавить запись: гипотеза→результат, выбранный патч, ограничения.
- В `docs/REVERSE-ENGINEERING.md` §D-наблюдения: поведение nerdbox GPT-порога
  8 и ZERO-extents vs libkrun 1.19.6 — отделяя RE-факты от Klorq-решений.

## 6. Риски / не делать

- Не менять `modules/` код продукта в этом прогоне — это фикс shim/runtime
  bundle, не API/CLI. Продакт-интеграция патча — отдельный workstream после
  подтверждения.
- Не пушить в апстрим nerdbox без отдельного решения (сначала локальный
  патч-план, PR — по запросу).
- Не использовать `/tmp/klorq-cmp/e2e/bin/nerdbox-rootfs-arm64.erofs` hash
  `d428d66d…` (netlink «protocol not supported»); использовать patched
  rootfs `/tmp/klorq-rootfs-patched.erofs` (hash `9f1e28c6…`).
- Не удалять чужие процессы/каталоги; cleanup только по собственным путям.

## 7. Результат прогона 2026-11-01

Выполнено на подписанных shim-вариантах, 9-слойный synthetic image
(flattened codex + 9 `RUN mkdir/touch` слоёв) и 19-слойный codex-вариант.

- H1 подтверждена: `shim-zeroext-true` с 9 слоями падает на
  `/dev/vdc1 ... erofs invalid argument`.
- H2 **опровергнута**: `shim-zeroext-false` падает так же; ZERO-extents не
  причина.
- H3: корень — GPT VMDK path. Поднятие `gptLayerThreshold` до 128 оставляет
  9/19 слоёв на raw virtio-дисках; оба варианта загружаются, все markers
  читаются.
- 19-слойный codex с patched shim: `docker info` → Docker 29.9.2/overlayfs,
  `codex --version` → `codex-cli 0.165.0`.

Патч: `patches/nerdbox-gpt-threshold.patch`; сборка:
`scripts/build-nerdbox-shim.sh` (копирует source, применяет патч, собирает,
подписывает adhoc с hypervisor entitlement).

Evidence: `/private/tmp/ksbx-gpt-evidence.rD9H9G`, manifest
`1e2fd83951c793bc037d62b63321669b44726995d955a549dde36d0a216573b7`.

Ограничение: 128 — выше практического лимита virtio-дисков; для >26 слоёв
нужен отдельный GPT-фикс. Патч проверен для 19 слоёв (codex parity).
Продуктовая интеграция (доставка shim в bundle/PATH) — следующий шаг;
`modules/` в этом прогоне не менялись.

## Product integration result (2026-11-01)

- Patch moved into the runtime module:
  `modules/sandboxes-runtime/build/patches/nerdbox-gpt-threshold.patch`, with
  manifest SHA-256 and `scripts/build-nerdbox-shim.sh` (build + ad-hoc sign with
  `com.apple.security.hypervisor`).
- The gvproxy patch also moved to the runtime module; `scripts/build-gvproxy.sh`
  builds it from a pinned clean checkout. Both patches were applied to clean
  source trees in the evidence run.
- Released-tag E2E: CLI `v0.0.19` + daemon `v0.0.19` booted a 13-layer Alpine
  image on raw virtio EROFS disks; all 12 layer markers were readable and the
  sandbox was removed. This is the product path, not a manual shim swap.
- Containerd must resolve the patched shim before the stock one on PATH; Klorq
  does not mutate an existing containerd installation. The installer/release
  bundle still has to place it there.
- The GPT path above 128 layers remains untested; the raw-disk limit is 26
  virtio letters, so 27+ still needs a different design.
