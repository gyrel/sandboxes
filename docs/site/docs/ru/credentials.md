# Credentials и вход

В Lickren отдельно устроены авторизация аккаунта Docker, credentials реестров и secrets для сервисов агентов. Наличие записи не означает, что она доступна внутри любой guest-среды.

## Аккаунт Docker

```sh
lsbx login
lsbx logout
```

`login` использует device authorization Docker Hub и сохраняет данные аккаунта в хранилище credentials хоста. Для headless-сценария `lsbx login --username USER --password-stdin` читает personal access token Docker Hub из стандартного ввода. Не помещайте токен в историю shell или аргументы процесса.

Перед удалением credentials команда `logout` может остановить запущенные локальные sandbox. Она спрашивает подтверждение; `--force` пропускает только этот вопрос. Credentials реестров, добавленные отдельно через `lsbx secret set --registry`, сохраняются. Вход в аккаунт Docker пока не передаёт credentials в guest для скачивания образов; см. [Docker](docker.md).

## Secrets сервисов

```sh
lsbx secret set openai --sandbox agent-task
lsbx secret ls
lsbx secret rm openai --sandbox agent-task
```

Интерактивная команда `set` запрашивает значение без отображения. Secrets хранятся в системном хранилище credentials хоста; SQLite содержит только несекретные метаданные. Secret может быть глобальным или ограниченным sandbox. `lsbx exec -e KEY=${secret:openai} ...` запрашивает разрешение ссылки для поддерживаемых путей запуска. Proxy сервисных secrets остаётся pre-alpha и fail-closed; перед использованием проверьте поддержку текущим runtime. Не выводите раскрытые значения в логи.

Для скриптов используйте `--token` только с источником, который не раскрывает его в аргументах процесса; предпочтительны интерактивный ввод или защищённый поток stdin, если он поддерживается. `secret import --dry-run` показывает план миграции credentials хоста, а `secret import --all` импортирует подходящие записи.

## Credentials реестров

```sh
lsbx secret set --registry ghcr.io --username USER --password-stdin
lsbx secret ls
lsbx secret rm --registry ghcr.io
```

Пароль читается из стандартного ввода. Credentials реестра хранятся на хосте. Само сохранение не включает загрузку образов из guest. Не делитесь sandbox с задачей, которой нельзя использовать scoped credential.

## Что пока не подключено

`lsbx login` — это вход в аккаунт Docker, а не авторизация в Codex, Claude, Gemini или другом провайдере агента. Хранение provider secret и авторизация агента внутри guest — отдельные возможности; их статус указан в документации агента и runtime.
