# Kits

Kit — локальный YAML-файл или каталог Docker v2 с `spec.yaml` (либо `spec.yml`), который объединяет агента или образ с конфигурацией sandbox. Сейчас kits — неподписанные локальные файлы. Считайте их исполняемой конфигурацией и проверяйте содержимое перед запуском.

## Проверка и запуск

```sh
bourn kit inspect ./kit.yaml
bourn kit ls
bourn run --kit ./kit.yaml .
```

Доступные команды и поля зависят от версии CLI. Для установленной сборки ориентируйтесь на registry CLI и `bourn --help`.

## Минимальный пример

```yaml
apiVersion: gyrel.dev/v1alpha1
kind: Kit
metadata:
  name: review
spec:
  agent: shell
  policy_profile: deny-all
  mounts:
    - path: /reference
      read_only: true
  workspace:
    seed: https://github.com/example/project.git
```

Нужно указать `agent` или `image`. Парсер принимает значения `policy_profile`: `deny-all`, `balanced` и `sbx-compat` (alias для `allow-all`). Если поле не указано, используется значение daemon по умолчанию — `allow-all`, если не настроено иначе. Seed workspace клонируется в локальный cache один раз; lifecycle hooks для этого пути отключены. Используйте URL репозитория только после проверки источника и получившейся workspace.

Kits объявляют `apiVersion: gyrel.dev/v1alpha1`. Kit со старым `rheic.dev/v1alpha1` загружается с предупреждением deprecation; обновите поле до удаления старой группы.

## Текущие ограничения

- Парсер принимает строгий subset Docker Kits v2 `spec.yaml` sandbox и вложенных OAuth-полей. Пока запускается только встроенное объявление `openai` с фиксированным маршрутом daemon на `api.openai.com`. Generic OAuth daemon отклоняет при создании, пока не реализованы TLS interception на хосте, маршрутизация сервисов, запись credential-файлов в guest и очистка по жизненному циклу.
- Встроенный `bourn run codex` сначала проверяет сохранённый API key, затем использует OpenAI OAuth на хосте. Приём схемы kit не означает parity runtime с Docker; удалённые kits, mixins и проверка подписей не реализованы.
- Kits — локальный YAML; распространение через OCI и проверка подписей не реализованы.
- Непустой MCP allowlist отклоняется, а не игнорируется.
- Kit не делает preview-агентов или заблокированные функции runtime готовыми к production.
- Перед запуском проверьте итоговую конфигурацию, пути mounts и сетевую политику.
