# Настройки

По умолчанию CLI читает `~/.config/lickren/settings.toml`. Переменная `LICKREN_SETTINGS_FILE` задаёт другой файл. Используйте `lsbx settings set`, чтобы CLI проверил и записал поддерживаемые ключи. Для daemon путь можно указать через `--settings`; после изменения DNS или настроек gateway, используемых daemon, его нужно перезапустить.

В текущих CLI и daemon поддерживаются, в частности, такие ключи:

```sh
lsbx settings set dns.upstream 192.0.2.53:53
lsbx settings set policy.profile deny-all
lsbx settings set defaults.cpus 2
lsbx settings set defaults.memory_mib 2048
lsbx settings set sandbox.disk.dockerVolume 10g
lsbx settings ls
```

DNS-адрес выше взят из документационного диапазона IP и служит примером; замените его resolver, доступным через настроенный gateway. Политика по умолчанию — deny-all. В файле настроек хранится конфигурация, но не секретные значения; credentials сохраняйте через `lsbx secret`. Плоские ключи файла daemon: `dns_upstream`, `default_policy_profile`, `default_cpus`, `default_memory_mib` и `docker_volume_size`; это не TOML-таблицы.

При обновлении CLI может прочитать старый `~/.config/klorq/settings.toml`, если новый файл Lickren отсутствует. Credentials также могут мигрировать из старого namespace системного keychain. См. [Credentials](credentials.md).

Пути daemon и runtime-флаги описаны в [Быстром старте](quickstart.md) и документации модулей. Флаги зависят от сборки и платформы; смотрите `sandboxesd --help` установленной версии.
