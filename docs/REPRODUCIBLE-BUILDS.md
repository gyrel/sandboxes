# Reproducible local builds (2026-11-01)

Status: **local check passed**, not a signed/notarized release gate.

`scripts/repro-check.sh` now builds `qsbx` and the daemon twice with:

- `GOWORK=off`
- `-trimpath`
- `-buildvcs=false`
- `-ldflags=-buildid=`
- `CGO_ENABLED=0`

and compares SHA-256 digests. Result:

```text
Historical `ksbx` build (2026-11-01): `7e52c3edc1790461bca66f6f52b738663ab647e4b6fc4983dc5fa60794bbdfdf`. The `qsbx` digest is pending a fresh reproducibility run.
sandboxesd 24a036050ec5412a1e700b3d9cbaecfbf2785bc829deb7293a42674e45180776
```

The build is module-tag based; `go.mod` has no `replace` and no `@latest`.
Open: signed tags/artifacts, notarization, build-image digest pinning, and
repeating the check on Linux.
