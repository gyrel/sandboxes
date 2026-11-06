# Parity batch 2026-11-01: D2, D2b, D4 storage, D5, P-37

Status: implemented and live-tested on macOS 27 ARM64 against owned Rheic
sandboxes. Full Docker `sbx` parity is not claimed; the open gaps are listed
at the end.

## Released contracts

| Module | Tag | Content |
|---|---|---|
| API | `v0.0.9` | domain/rule-id network rules, global policy RPCs, service-secret RPCs, GetVersion |
| core | `v0.0.8` | domain/rule-id `NetworkRule` |
| gateway | `v0.0.6` | domain-aware policy; DNS upstream required for domain rules |
| runtime | `v0.0.13` | domain rule input, DNS-bound gvproxy policy, nerdbox 128-layer patch/build scripts |
| SDK | `v0.0.10` | global policy and service-secret clients |
| daemon | `v0.0.23` | settings, global policy live reapply, keychain service secrets, exec-time env refs, mathutil NOTICE, fail-closed proxy ref |
| CLI | `v0.0.30` | domain/filesystem policy, settings, attach, kit seeds, service secrets, dsh, env refs, daemon status, reset, template ls/inspect, six more preview agents; proxy refs documented fail-closed |

## What works

### D2 policy v2 (network scope)

- `policy allow|deny|rm network [--sandbox NAME] TARGET` accepts IPv4 CIDRs and
  domains (`example.com`, `*.example.com`, `**.example.com`, single-label
  `?`/`[]` globs), with optional `:PORT`.
- Global rules apply to new and running sandboxes; deny wins across scopes.
- Rules carry `rule_id`, `scope`, `resource_type`, `action`, `provenance`,
  `protocol`, target and port in table/JSON/YAML.
- Domain rules require a DNS upstream. The patched gvproxy authorizes only
  matching DNS names, records returned addresses in a bounded ten-minute cache,
  and enforces the domain/protocol/port rule at TCP/UDP connect time. Denied
  names receive DNS REFUSED.
- `ksbx settings` provides `dns.upstream` and a default policy profile without
  daemon flags; `default_policy_profile = "sbx-compat"` closes the default
  egress setup once the daemon is restarted.

Live evidence:

```text
allowed domain: nslookup example.com -> A records; wget https://example.com -> 200 HTML
denied domain:  nslookup example.org -> REFUSED; wget -> bad address
sandbox deny:   policy check -> denied; wget -> bad address
remove deny:    wget -> 200 HTML
default profile: sandbox d2c -> allow-all; wget -> 200 HTML
```

### D2b settings

`~/.config/rheic/settings.toml` is strict, mode-checked, atomic and contains no
secrets. Keys: `dns_upstream`, `default_policy_profile`, `default_cpus`,
`default_memory_mib`, `docker_volume_size`. CLI `settings ls|get|set|unset`.
DNS and existing gateway consumers require a daemon restart; new sandboxes use
profile/resource/volume overrides.

### D4 service-secret storage

> Historical implementation snapshot. Its `${secret:service}` guest-environment
> expansion was withdrawn on 2026-11-05 to comply with accepted decision D4b;
> use a supported host proxy route instead.

`ksbx secret set|ls|rm|import` stores service keys in the OS credential vault
(global or sandbox scope). Values are request-only bytes, never returned by
`List`, never written to SQLite, logs or argv, and sandbox-scoped entries are
removed with the sandbox. `secret ls` also shows registry credentials.

Live evidence: set/list/remove synthetic `groq`; `strings sandboxes.db` did not
contain the value. `-e KEY=${secret:service}` is resolved by the daemon at exec
time (unit-tested, sandbox scope wins over global, missing secret fails closed).
The CLI strips references from create-time env so no sentinel is baked into the
VM config. Direct secret env is explicit and weaker. `${proxy:service}` is reserved for a
host reverse proxy but **currently fails closed**: the proxy manager and header
injection are unit-tested, yet the pinned guest network has no reliable
guest-to-host route for an arbitrary loopback listener. D4 remains partial:
working guest-to-host transport, OAuth service secrets, `--ref`/`--command` and
request-level proxy audit are missing.

### D5 agents and kits

- `kimi` and `codex` are `available`, pinned by public GHCR digest.
- `gemini`, `opencode`, `claude`, `copilot`, `devin`, `docker-agent`, `droid` and
  `kiro` are preview entries using official Docker template images. Auth
  provisioning is still absent. `cursor` has no matching official template tag
  and remains unsupported.
- At the time of this historical test, `dsh` (`ghcr.io/rheic/sandbox-dsh-preview@sha256:f37c7065…`) was public,
  MIT-licensed upstream, anonymous, and serves the DeepSeek Harness UI on guest
  port 8080. `ksbx run -d dsh` publishes an ephemeral loopback port and starts
  the entrypoint in the background.
- Local kits: `--kit FILE` / `kit inspect` / `kit ls`; agent, image, profile,
  mounts and a host-side `workspace.seed` git clone (hooks disabled, depth 1,
  deterministic cache). Signatures and MCP allowlists fail closed.

Live evidence: source build `run -d dsh` -> loopback port 59926 -> token UI
returned HTTP 200 and 37,971 bytes; released-tag E2E pulled the public digest,
served the UI on loopback port 60911 and returned HTTP 200/37,971 bytes;
sandbox removed.

Current registry state (2026-11-03): the old `ghcr.io/rheic` DSH path returns
`not found`; the same digest is public at
`ghcr.io/quoiner/sandbox-dsh-preview@sha256:f37c7065aca89c14b0b45418c68cda74b451047688a34df6364694381d97d772`.
CLI PR #35 updates the registry entry and publication workflow; released CLI
still requires a follow-up version to consume it.

### D6 multi-layer runtime

The nerdbox shim is built from `v0.2.5` with
`gptLayerThreshold = 128` and signed with the hypervisor entitlement. A locally
built 13-layer Alpine image booted on raw virtio EROFS disks and all 12 marker
files were readable; cleanup passed. The runtime now owns the patch, manifest
hash and reproducible build scripts.

### P-37 cp metadata

Documented sanitize contract in `docs/P-37-CP-METADATA.md`: payload and
permission bits preserved, setuid/setgid stripped, ownership/xattrs/ACLs/times/
sparse/hardlinks/symlinks/special files not preserved. New test pins the
contract. This is a documented gap, not full metadata parity.

## Evidence

Directory: `/private/tmp/ksbx-parity-batch-evidence.HvMGrH`
(`/private/tmp/ksbx-parity-evidence-path`).

Manifest SHA-256: `d1fff2f22d5a338fa5f118e94d8a4fd7618ea3bad1095ef691fb96a49e358fb1`.

Files: `d2-domain-live.log`, `dsh-live.log`, `dsh-index.html`,
`secrets-keychain.log`, `multilayer-13-live.log`, `runtime-build-*.log`,
`gvproxy-tests.log`, per-module `*-tests.log`, `released-tag-*.log`
(13-layer, domain policy, public dsh UI, kit run, service secrets),
`kit-inspect.log`,
released `ksbx`/`sandboxesd` binaries and `binary-hashes.txt`.

Selected binary hashes:

- `gvproxy` test build: `fc1e432839d872593b6929d31ce20c587fc6032d967c9f8347c7dd5e5659e636`
- patched nerdbox shim: `3fc8c23e9c702a6fb27baa564a4f4d8669c845c5119beddb0e7c3eed29588e34`
- gvproxy patch: `20794276e94b1929ac59090407a2575248f2fae618d3b73838617724ed3362f2`
- nerdbox patch: `251b1af0c07b915cf3b55f6440b73dbf1337dd371f4926b625ab4399df1fc091`

## Checks

All eight modules: `go test -race -count=1 ./...`, `go vet ./...`, strict
`golangci-lint run ./...` passed. gvproxy patched packages passed `go test
./pkg/...`. API `buf generate` is drift-free. `go.mod` files use published
tags; no `replace` and no `@latest`.

## Security gate progress

`docs/SECURITY-REVIEW-2026-11-01.md` records the internal D4/D6/gateway review.
`govulncheck` (GOWORK=off) reported no reachable vulnerabilities for all eight
modules. CycloneDX SBOMs and `go-licenses` reports are under
`<evidence>/sbom/`. `modernc.org/mathutil` is still reported `Unknown` by the scanner, but its
upstream BSD-3-Clause text is now recorded in the daemon NOTICE (v0.0.21). Independent review,
signing/notarization, clean-room rebuild and upgrade/rollback are still open.

## Still open

1. D4 guest-to-host proxy transport, request-level audit/identity, OAuth service secrets, `--ref`/`--command`; direct secret env remains as a weaker opt-in.
2. D2 HTTP policy, IPv6 CIDRs, domain SNI/Host binding; global filesystem rules against
   direct-IP reuse of an allowed address, DoH/DoT/QUIC matrix.
3. D5 kits from OCI, signatures, MCP; other agents. Host-side workspace seed is implemented.
4. P-39 `template`, `volume`, `env`, `daemon`, `mcp`, TUI, cloud move/TTL.
5. M7 clean-room rootfs, signed/notarized release, full sbx parity audit,
   independent security review, upgrade/rollback.
6. Service-secret values are not injected; the current broker is host-only.
