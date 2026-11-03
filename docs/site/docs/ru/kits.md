# Kits

Kit — локальный YAML-файл, который объединяет агента или образ с небольшой конфигурацией sandbox. Сейчас kits — неподписанные локальные файлы. Считайте их исполняемой конфигурацией и проверяйте содержимое перед запуском.

## Проверка и запуск

```sh
lsbx kit inspect ./kit.yaml
lsbx kit ls
lsbx run --kit ./kit.yaml .
```

Доступные команды и поля зависят от версии CLI. Для установленной сборки ориентируйтесь на registry CLI и `lsbx --help`.

## Минимальный пример

```yaml
apiVersion: lickren.dev/v1alpha1
kind: Kit
metadata:
  name: review
spec:
  agent: shell
  policy:
    profile: deny-all
  mounts:
    - path: /reference
      read_only: true
  workspace:
    seed: https://github.com/example/project.git
```

Нужно указать `agent` или `image`. Поддерживаются профили `deny-all`, `balanced` и `sbx-compat`. Seed workspace клонируется в локальный cache один раз; lifecycle hooks для этого пути отключены. Используйте URL репозитория только после проверки источника и получившейся workspace.

## Текущие ограничения

- Kits — локальный YAML; распространение через OCI и проверка подписей не реализованы.
- Непустой MCP allowlist отклоняется, а не игнорируется.
- Kit не делает preview-агентов или заблокированные функции runtime готовыми к production.
- Перед запуском проверьте итоговую конфигурацию, пути mounts и сетевую политику.
