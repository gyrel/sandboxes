#!/bin/sh
# Build release binaries twice with trimpath and no VCS stamping, then compare
# their SHA-256 digests. This is a local reproducibility check, not a signature.
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/lickren-repro.XXXXXX")
trap 'rm -rf "$WORK"' EXIT INT TERM
export CGO_ENABLED=0
build() {
  out=$1
  (cd "$ROOT/modules/sandboxes-cli" && GOWORK=off go build -trimpath -buildvcs=false -ldflags='-buildid=' -o "$out/qsbx" ./cmd/qsbx)
  (cd "$ROOT/modules/sandboxes-daemon" && GOWORK=off go build -trimpath -buildvcs=false -ldflags='-buildid=' -o "$out/sandboxesd" ./cmd/sandboxesd)
}
mkdir "$WORK/a" "$WORK/b"
build "$WORK/a"
build "$WORK/b"
status=0
for name in qsbx sandboxesd; do
  first=$(shasum -a 256 "$WORK/a/$name" | awk '{print $1}')
  second=$(shasum -a 256 "$WORK/b/$name" | awk '{print $1}')
  printf '%s %s\n' "$name" "$first"
  if [ "$first" != "$second" ]; then
    printf '%s MISMATCH %s\n' "$name" "$second" >&2
    status=1
  fi
done
exit "$status"
