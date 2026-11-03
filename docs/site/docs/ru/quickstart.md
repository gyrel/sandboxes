# Быстрый старт

Соберём локальные CLI и daemon и запустим control plane в state-only режиме. Lickren находится в pre-alpha. В текущем исходнике пока нет проверенного сквозного интерактивного VM-сценария: runtime backend daemon ещё не поддерживает exec/PTY. Команды ниже не означают, что агентская сессия уже работает.

## Требования

- macOS на Apple silicon для проверенного нативного VM-пути.
- Go 1.27 и checkout-ы модулей Lickren для сборки из исходников.
- `containerd`, `ctr`, `libkrun`, patched nerdbox shim и guest image, `mkfs.erofs`, policy-enabled сборка `gvproxy`.
- Локальные бинарники CLI и daemon, собранные с совместимыми tagged-версиями модулей.

Development bundle собирает CLI и daemon, но не устанавливает системную службу и не готовит VM-артефакты. Проверенный нативный VM-путь нацелен на macOS ARM64, но ограничения текущего исходника не позволяют подтвердить интерактивную работу guest. Руководство не устанавливает приложение и не готовит машину для production. Runtime требует закреплённых артефактов и явных путей; незакреплённые зависимости автоматически не загружаются.

## Запустите daemon

Для разработки в режиме хранения состояния:

```sh
sandboxesd \
  --state "$HOME/.sandboxes" \
  --socket "$HOME/.sandboxes/sandboxesd.sock"
```

Daemon владеет каталогом состояния и локальным сокетом. Он не заменяет уже существующий путь сокета. Эта команда предназначена для разработки с хранением состояния и сама по себе не запускает VM-backend. Для VM-backend укажите явные пути к containerd, gateway, image и guest helper согласно документации модулей runtime и daemon. Не используйте сокет или каталог состояния другой установки.

В другом терминале укажите тот же сокет:

```sh
lsbx --socket "$HOME/.sandboxes/sandboxesd.sock" ls
```

## Проверьте локальную control plane

```sh
lsbx --socket "$HOME/.sandboxes/sandboxesd.sock" ls
lsbx --socket "$HOME/.sandboxes/sandboxesd.sock" diagnose
```

Команды проверяют связь CLI с daemon и состояние control plane. Они не загружают guest и не подтверждают изоляцию VM. Сценарий `run`, `exec` и TTY недоступен до реализации exec/PTY в runtime и завершения live acceptance-проверки. Границы компонентов описаны в разделах [Архитектура](architecture.md) и [Безопасность](security.md).

## Следующие шаги

Перед сборкой runtime прочитайте [системные требования](requirements.md). В [справочнике CLI](cli.md) описан интерфейс команд, отдельно доступны [workspace](workspaces.md), [сеть](networking.md) и [credentials](credentials.md). [Руководство Docker](docker.md) объясняет различие входа в аккаунт и Docker в guest. Перед подключением проекта или сохранением credentials изучите [модель безопасности](security.md).
