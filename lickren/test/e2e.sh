#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
BIN=${LICKREN_BIN:-$ROOT/bin/lickren}
NAME="e2e-$$"
WS=$(mktemp -d "${TMPDIR:-/tmp}/lickren-e2e-XXXXXX")
HOST_FILE="$WS/host.txt"
GUEST_FILE="$WS/guest.txt"
OUT_FILE=$(mktemp "${TMPDIR:-/tmp}/lickren-e2e-out-XXXXXX")

cleanup() {
  "$BIN" rm -f "$NAME" >/dev/null 2>&1 || true
  rm -rf "$WS" "$OUT_FILE"
}
trap cleanup EXIT

echo "doctor"
"$BIN" doctor

echo "create $NAME"
"$BIN" create --name "$NAME" --agent shell "$WS"

echo "exec and workspace visibility"
echo host-marker > "$HOST_FILE"
"$BIN" exec "$NAME" /bin/sh -c "test \"\$(cat '$HOST_FILE')\" = host-marker"
"$BIN" exec "$NAME" /bin/sh -c "echo guest-marker > '$GUEST_FILE'"
test "$(cat "$GUEST_FILE")" = guest-marker

echo "copy roundtrip"
echo copy-marker > "$WS/copy.txt"
"$BIN" cp "$WS/copy.txt" "$NAME:/tmp/"
"$BIN" exec "$NAME" /bin/sh -c "test \"\$(cat /tmp/copy.txt)\" = copy-marker"
"$BIN" cp "$NAME:/tmp/copy.txt" "$OUT_FILE"
test "$(cat "$OUT_FILE")" = copy-marker

echo "exit code"
set +e
"$BIN" exec "$NAME" /bin/sh -c 'exit 37'
code=$?
set -e
test "$code" = 37

echo "stop/start"
"$BIN" stop "$NAME"
"$BIN" start "$NAME"
"$BIN" exec "$NAME" /bin/sh -c 'test -f '"'$GUEST_FILE'"

echo "policy"
"$BIN" policy ls "$NAME"
"$BIN" policy allow "$NAME" 127.0.0.1/32:443
"$BIN" policy clear "$NAME"

echo "PASS $NAME"
