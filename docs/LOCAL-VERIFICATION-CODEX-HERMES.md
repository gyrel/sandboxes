# Локальная проверка: Codex и Hermes

Этот сценарий проверяет локально собранный Rheic alpha bundle на macOS arm64
с двумя агентами:

- **Codex** — встроенный preview-агент (`rsbx agents ls`).
- **Hermes Agent** не входит в built-in registry. Он проверяется как custom
  agent с локальным образом, поэтому сценарий не заявляет parity с Hermes.

Bundle под проверкой:

| Компонент | Версия | Источник |
|---|---|---|
| `rsbx` | `v0.0.62` | релиз `rheic/sandboxes-cli` |
| `sandboxesd` | `v0.0.70` | релиз `rheic/sandboxes-daemon` |
| `gvproxy` | runtime `v0.0.37` | локальная сборка из pinned egress-policy patch |

Bundle не имеет aggregate provenance attestation; локальная ad-hoc или
self-signed подпись допустима и не является Developer ID. Перед запуском
проверьте checksums каждого файла.

## 1. Проверка bundle

```sh
cd rheic-alpha-20261119
shasum -a 256 -c SHA256SUMS
python3 /path/to/sandboxes/scripts/verify-alpha-package.py .
./bin/rsbx version          # rsbx version v0.0.62
./bin/sandboxesd -version   # 0.0.70
```

Ожидается: все checksums `OK`, verifier сообщает 13 regular files и 0 symlinks,
обе версии совпадают с таблицей.

## 2. Запуск daemon

State-only режим (без VM, подходит для проверки CLI/daemon):

```sh
./bin/sandboxesd \
  --state /private/tmp/rheic-local/state \
  --socket /private/tmp/rheic-local/daemon.sock
```

Для полного режима с агентами нужны containerd, nerdbox shim, kernel, rootfs и
libkrun для хоста. Укажите daemon на runtime хоста:

```sh
./bin/sandboxesd \
  --state "$HOME/.sandboxes" \
  --socket "$HOME/.sandboxes/sandboxesd.sock" \
  --containerd /path/to/containerd.sock \
  --gvproxy "$PWD/bin/gvproxy" \
  --allow-unmanaged-runtime
```

`--allow-unmanaged-runtime` — явный opt-in для локальной проверки из finding 5.
Для managed-режима вместо него передайте `--artifact-digests` и по одному
`--runtime-artifact name=absolute-path` на каждый артефакт; тогда daemon
проверяет manifest, patch digests и артефакты перед каждым create/start.

Общая предварительная проверка:

```sh
export SOCKET="$HOME/.sandboxes/sandboxesd.sock"
./bin/rsbx --socket "$SOCKET" diagnose
./bin/rsbx --socket "$SOCKET" agents ls
./bin/rsbx --socket "$SOCKET" policy profile
```

Ожидается: `diagnose` показывает версию daemon и отсутствие failed checks;
`agents ls` показывает `codex` как `preview`. `hermes` появится только после
настройки custom registry в разделе 4.2.

## 3. Сценарий Codex

### 3.1 Аутентификация

OpenAI OAuth через host broker:

```sh
./bin/rsbx --socket "$SOCKET" secret set openai --oauth
```

Или API key через stdin, чтобы значение не попало в shell history:

```sh
printf '%s' "$OPENAI_API_KEY" | ./bin/rsbx --socket "$SOCKET" secret set openai
./bin/rsbx --socket "$SOCKET" secret ls
```

Ожидается: `openai` виден в global scope. Значение секрета не должно
печататься.

Не используйте для этой проверки `--command`: у released daemon нет
OS-backed host approval provider, поэтому command-источники fail closed по
дизайну. Используйте `--oauth`, `--token`/stdin или `--ref`.

### 3.2 Smoke-тест версии

```sh
mkdir -p /private/tmp/rheic-codex-demo/project
cd /private/tmp/rheic-codex-demo/project
git init -q && printf '# demo\n' > README.md

/path/to/rheic-alpha-20261119/bin/rsbx --socket "$SOCKET" \
  run --name codex-smoke --new --rm codex . -- --version
```

Ожидается: печатается версия Codex, exit status 0, а `codex-smoke` удаляется
через `--rm`. Это доказывает запуск образа, обработку agent argv и mount
workspace. Реальный вызов модели здесь не проверяется.

### 3.3 Интерактивная задача

```sh
/path/to/rheic-alpha-20261119/bin/rsbx --socket "$SOCKET" \
  run --name codex-dev codex .
```

Попросите Codex внести небольшое изменение, например:

> Добавь файл `VERSION` со значением `0.0.1` и одну строку использования в README.md.

Выйдите из Codex и проверьте, что host workspace изменился:

```sh
test -f VERSION && cat VERSION
git diff -- README.md
```

Ожидается: файл появился в host project, потому что workspace примонтирован.
Переподключиться можно через `rsbx run --name codex-dev codex .` или открыть
shell:

```sh
./bin/rsbx --socket "$SOCKET" exec -it codex-dev bash
```

### 3.4 Негативный контроль сети

```sh
./bin/rsbx --socket "$SOCKET" \
  run --name codex-deny --new --rm --policy-profile deny-all codex . -- --version
```

Ожидается: либо sandbox создаётся, но Codex не может достучаться до API, либо
запуск завершается non-zero; сеть не должна быть доступна молча. Для контроля
на уровне shell:

```sh
./bin/rsbx --socket "$SOCKET" \
  create --name net-deny --policy-profile deny-all shell .
./bin/rsbx --socket "$SOCKET" exec net-deny curl -sS -m 5 https://api.openai.com
# ожидается non-zero / нет ответа
./bin/rsbx --socket "$SOCKET" rm --force net-deny
```

### 3.5 Проверка утечек в debug-выводе

```sh
./bin/rsbx --socket "$SOCKET" --debug \
  run --name codex-debug --new --rm codex . -- --version \
  > /private/tmp/rheic-codex-debug.out 2> /private/tmp/rheic-codex-debug.log

grep -E 'sk-|OPENAI_API_KEY|api_key|Authorization' /private/tmp/rheic-codex-debug.log
# ожидается: совпадений нет
```

Ожидаемые debug-события: `command.start`, `run.prepare`, `client.connect`,
`run.sandbox`, `run.attach`, `command.finish`. Аргументы, пути workspace,
имена sandbox и credentials не должны появляться.

### 3.6 Очистка

```sh
./bin/rsbx --socket "$SOCKET" rm --force codex-dev
```

## 4. Сценарий Hermes (custom image)

Hermes Agent устанавливается официальным POSIX installer
(<https://hermes-agent.nousresearch.com/docs/getting-started/installation>).
Так как это не встроенный агент Rheic, соберите локальный образ и
зарегистрируйте его как custom agent.

### 4.1 Сборка локального образа Hermes

`Dockerfile.hermes`:

```dockerfile
FROM debian:bookworm-slim

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      ca-certificates curl git libatomic1 xz-utils \
 && rm -rf /var/lib/apt/lists/*

RUN useradd --create-home --shell /bin/bash hermes
USER hermes
ENV HOME=/home/hermes
ENV PATH=/home/hermes/.local/bin:$PATH

# Официальный installer; non-interactive пропускает prompts.
RUN curl -fsSL https://hermes-agent.nousresearch.com/install.sh \
      | bash -s -- --non-interactive

WORKDIR /workspace
CMD ["bash", "-l"]
```

Соберите образ на хосте (сеть нужна только на время сборки):

```sh
docker build -f Dockerfile.hermes -t rheic/hermes-sandbox:local .
```

### 4.2 Регистрация Hermes как custom agent

```sh
mkdir -p "${XDG_CONFIG_HOME:-$HOME/.config}/rheic"
cat > "${XDG_CONFIG_HOME:-$HOME/.config}/rheic/agents.yaml" <<'YAML'
agents:
  - name: hermes
    image: rheic/hermes-sandbox:local
    command: ["hermes"]
    status: preview
    notes: local Hermes image, provider login stays in the guest
YAML
chmod 600 "${XDG_CONFIG_HOME:-$HOME/.config}/rheic/agents.yaml"

./bin/rsbx --socket "$SOCKET" agents ls | grep hermes
```

Ожидается: `hermes` появляется как `preview` рядом со встроенными агентами.
Registry — host-owned файл; он не может перекрыть built-in имя, а записи
`available` обязаны pin-ить образ через `@sha256:`. `preview` намеренно
разрешает mutable локальный tag, например `rheic/hermes-sandbox:local`.

### 4.3 Создание и проверка sandbox

```sh
mkdir -p /private/tmp/rheic-hermes-demo/project
cd /private/tmp/rheic-hermes-demo/project

/path/to/rheic-alpha-20261119/bin/rsbx --socket "$SOCKET" \
  create --name hermes-dev hermes .

./bin/rsbx --socket "$SOCKET" exec hermes-dev hermes --version
./bin/rsbx --socket "$SOCKET" exec hermes-dev hermes doctor
```

Ожидается: версия печатается; `hermes doctor` показывает состояние установки и
storage. Warning про provider ожидаем до настройки и не означает ошибку
sandbox.

### 4.4 Настройка provider внутри guest

Hermes credentials **не** проходят через host broker в этой интеграции.
Держите их в guest и не передавайте через `rsbx run -e` или shell history:

```sh
./bin/rsbx --socket "$SOCKET" exec -it hermes-dev bash
# внутри sandbox:
hermes setup          # или: hermes model
hermes doctor
```

Интерактивная настройка может использовать Nous Portal или ключ provider.
Не копируйте host `~/.hermes` в workspace и не коммитьте его.

### 4.5 Задача и проверка host workspace

```sh
./bin/rsbx --socket "$SOCKET" run hermes .
# или подключитесь к именованному sandbox:
./bin/rsbx --socket "$SOCKET" exec -it hermes-dev bash
# внутри sandbox, из /workspace:
hermes
```

Попросите Hermes создать `/workspace/HERMES-RESULT.md` с кратким итогом.
Выйдите и проверьте на хосте:

```sh
test -f HERMES-RESULT.md && cat HERMES-RESULT.md
```

Ожидается: файл виден в host project. Если нет — проверьте, что путь workspace
был передан в `create`/`run`, а mount не read-only.

### 4.6 Негативные контроли сети и файловой системы

```sh
./bin/rsbx --socket "$SOCKET" \
  create --name hermes-deny --policy-profile deny-all hermes .

./bin/rsbx --socket "$SOCKET" exec hermes-deny \
  curl -sS -m 5 https://hermes-agent.nousresearch.com
# ожидается non-zero / нет ответа
```

Проверка read-only workspace:

```sh
./bin/rsbx --socket "$SOCKET" \
  create --name hermes-ro --deny-write . hermes .
./bin/rsbx --socket "$SOCKET" exec hermes-ro -- \
  sh -c 'printf x > /workspace/forbidden'   # ожидается ошибка
```

### 4.7 Очистка

```sh
./bin/rsbx --socket "$SOCKET" rm --force hermes-dev hermes-deny hermes-ro
```

## 5. Что это доказывает

Позитивные контроли:

- checksums bundle и версии компонентов;
- daemon/CLI RPC и `diagnose`;
- запуск встроенного образа Codex, обработка argv, workspace bind и cleanup;
- запуск custom образа Hermes, guest-only настройка provider и запись в workspace;
- structured debug output без аргументов, путей, имён и секретов.

Негативные контроли:

- `deny-all` блокирует egress из guest;
- read-only workspace запрещает запись;
- command secret sources fail closed без host approval provider.

Этот сценарий не доказывает: качество модели, полный parity аутентификации
Codex, Hermes как встроенный агент, подписанные runtime manifests, поведение
native Linux/rootless или cross-VM изоляцию. Записывайте точный SHA-256 архива
bundle и версии daemon/CLI вместе с результатом.

## 6. L19 shared skills на macOS (для проверки 2026-11-20)

Нужны текущие релизы: CLI `v0.0.64`, daemon `v0.0.74`, guest `v0.0.8`,
runtime code `v0.0.41` и проверенные native assets `v0.0.36`. Store:
`~/.config/rheic/skills` (или `$XDG_CONFIG_HOME/rheic/skills`).

```sh
# synthetic skills
mkdir -p "$HOME/.config/rheic/skills/alpha"
cat > "$HOME/.config/rheic/skills/alpha/SKILL.md" <<'SKILL'
---
name: alpha
description: Synthetic alpha skill.
---
Alpha.
SKILL

# daemon должен быть запущен с --skills-store и --skills-helper
./bin/rsbx --socket "$SOCKET" create --name skills-mac \
  --skills=readonly claude .
./bin/rsbx --socket "$SOCKET" exec skills-mac -- sh -c \
  'ls -l "$HOME/.agents/skills"; cat "$HOME/.agents/skills/alpha/SKILL.md"'
```

Ожидается ссылка `alpha` и читаемый `SKILL.md`. Проверка read-only и
writable-каталога:

```sh
./bin/rsbx --socket "$SOCKET" exec skills-mac -- sh -c \
  'printf x >> "$HOME/.agents/skills/alpha/SKILL.md"; echo skill_write=$?; \
   printf local > "$HOME/.agents/skills/local.txt"; echo local_write=$?'
```

Ожидается `skill_write=1` (`Read-only file system`) и `local_write=0`.

**Важно:** на macOS источник — private snapshot, а не live mount. Изменения,
добавление и удаление skills на хосте не видны до пересоздания sandbox
(`--replace` или `rm` + `create`). На Linux/KVM те же действия live.

Проверка рестарта daemon:

```sh
./bin/rsbx --socket "$SOCKET" stop skills-mac
# перезапустить daemon
./bin/rsbx --socket "$SOCKET" run --detach --name skills-mac claude
./bin/rsbx --socket "$SOCKET" exec skills-mac -- sh -c \
  'ls -l "$HOME/.agents/skills"'
```

CLI `v0.0.64` сам вызывает `Start` для состояния `unknown`; runtime `v0.0.41`
повторно привязывает snapshot, если каталог и identity совпали. Если daemon
потерял state-каталог или snapshot удалён, старт должен fail closed.

`--skills=readwrite` должен завершаться ошибкой: режим не поддерживается.
Очистка:

```sh
./bin/rsbx --socket "$SOCKET" rm --force skills-mac
```

Запишите версии, SHA-256 бинарей, точные команды и вывод. macOS snapshot-тест
не доказывает Linux live-семантику и не заменяет Linux/KVM acceptance.
