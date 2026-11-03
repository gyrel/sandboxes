# Settings

The CLI reads settings from `~/.config/lickren/settings.toml` by default. Set `LICKREN_SETTINGS_FILE` to use another file. Prefer `lsbx settings set` so the CLI validates and writes supported keys. The daemon accepts an explicit path with `--settings`; restart it after changing daemon-owned DNS or gateway settings.

Supported keys in the current CLI and daemon include:

```sh
lsbx settings set dns.upstream 192.0.2.53:53
lsbx settings set policy.profile deny-all
lsbx settings set defaults.cpus 2
lsbx settings set defaults.memory_mib 2048
lsbx settings set sandbox.disk.dockerVolume 10g
lsbx settings ls
```

The DNS address above is an example from a documentation-only IP range; replace it with a resolver reachable through your configured gateway. The default policy is deny-all. Settings files contain configuration, not secret values; store credentials with `lsbx secret`. The daemon's flat file keys are `dns_upstream`, `default_policy_profile`, `default_cpus`, `default_memory_mib`, and `docker_volume_size`; they are not TOML tables.

On upgrade, the CLI can read the legacy `~/.config/klorq/settings.toml` when no Lickren settings file exists. Existing credentials may also be migrated from the legacy OS keychain namespace. See [Credentials](credentials.md).

For daemon paths and runtime flags, see [Quick start](quickstart.md) and the module runtime documentation. Flags vary with build and platform; use `sandboxesd --help` from the installed binary.
