# Настройки

CLI читает настройки из `~/.config/rheic/settings.toml` по умолчанию (имя каталога осталось с прежнего бренда). Переменная `GYREL_SETTINGS_FILE` задаёт другой файл (устаревшая `RHEIC_SETTINGS_FILE` также работает с предупреждением). Используйте `bourn settings set`, чтобы CLI провалидировал и записал поддерживаемые ключи. Daemon принимает явный путь через `--settings`; перезапускайте его после изменения DNS и gateway-настроек. Каталог состояния по умолчанию — `$HOME/.sandboxes`, переопределяется переменной `GYREL_STATE_DIR`; устаревшая `RHEIC_STATE_DIR` по-прежнему поддерживается с предупреждением deprecation.

`bourn settings ls` показывает полную закреплённую матрицу настроек Docker Sandboxes (49 ключей Docker и 5 расширений Gyrel). Каждый ключ показывает действующее значение, источник (`default` или `override`), встроенное значение по умолчанию, тип, необходимость перезапуска и описание. Неизвестные ключи отклоняются; значения валидируются по типу ключа (`bool`, `int`, `string` или `json`).

Ключи, которые локальный runtime использует сегодня:

```sh
bourn settings set dns.upstream 192.0.2.53:53
bourn settings set policy.profile sbx-compat
bourn settings set defaults.cpus 2
bourn settings set defaults.memory_mib 2048
bourn settings set sandbox.disk.dockerVolume 10g
```

Остальные каталожные ключи сохраняются как провалидированные overrides и отображаются в `settings ls`; они начнут действовать по мере появления соответствующей поддержки в runtime. `bourn settings get KEY --json` показывает полную запись, `bourn settings unset KEY` удаляет override. JSON и YAML используют схему настроек Docker `sbx`: `key`, типизированное `value`, `type`, `source`, типизированное `default`, `env_var` там, где Docker определяет переменную, и `requires_restart`, когда нужен перезапуск daemon.

Новые sandboxes по умолчанию используют профиль egress `allow-all`, как и Docker `sbx`. Явные deny-правила, приоритет org deny и все fail-closed контроли продолжают действовать. `deny-all` остаётся доступным через `--policy-profile deny-all`, `bourn policy init deny-all` или `policy.profile`. Также доступен `balanced`; `sbx-compat` — это alias `allow-all` для settings и kits.

DNS-адрес выше — пример из documentation-only диапазона; замените его на resolver, доступный через ваш gateway. Укажите `policy.profile` со значением `deny-all`, если workload должен запускаться без исходящего доступа. Файлы настроек содержат конфигурацию, не секреты; credentials храните через `bourn secret`. Плоские ключи файла daemon: `dns_upstream`, `default_policy_profile`, `default_cpus`, `default_memory_mib`, `docker_volume_size`; это не TOML-таблицы.

Пути daemon и runtime-флаги см. в [Quick start](quickstart.md) и документации модулей runtime. Флаги зависят от сборки и платформы; используйте `sandboxesd --help` из установленного бинарника.
