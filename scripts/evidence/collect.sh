#!/bin/sh
# Evidence harness (PLAN §5.7 S0.3): collect identity/method/limits + sha256 for one slice run.
# Usage: collect.sh START <slice-id> <os> <arch>   # returns artifact dir, echoed once
#        collect.sh FINISH <dir> ["limits text"]   # writes manifest, canary-scans, hashes all
set -eu
die() { echo "collect: $1" >&2; exit 1; }
[ "${1:-}" = START ] || [ "${1:-}" = FINISH ] || die "usage: collect.sh START|FINISH ..."

if [ "$1" = START ]; then
    slice=${2:?slice id}; os=${3:?os}; arch=${4:?arch}
    root=${EVIDENCE_ROOT:-/tmp/rheic-evidence}
    utc=$(date -u +%Y%m%dT%H%M%SZ)
    dir="$root/$slice/$os-$arch/$utc"
    mkdir -p "$dir" || die "cannot create $dir"
    umask 077
    {
        echo "identity:"
        echo "  date_utc: $utc"
        echo "  host: $(uname -srm)"
        echo "  user_uid: $(id -u)"
        echo "  rsbx: $( (rsbx --version 2>/dev/null || echo absent) | head -1)"
        echo "  sandboxesd: $( (command -v sandboxesd >/dev/null && sandboxesd --version 2>/dev/null || echo absent) | head -1)"
        echo "  git: $(git -C "$(dirname "$0")/.." rev-parse --short HEAD 2>/dev/null || echo n/a)"
        echo "method:"
        echo "  args: $*"
        echo "limits:"
        echo "  (declare at FINISH)"
    } > "$dir/env.txt"
    echo "$dir"
    exit 0
fi

dir=${2:?artifact dir}
limits=${3:-unspecified}
[ -d "$dir" ] || die "missing dir $dir"
echo "$limits" > "$dir/LIMITS.txt"
# Canary discipline: reject planted markers.
if grep -rInE 'RHEIC_CANARY_SECRET|sk-[A-Za-z0-9]{20,}|BEGIN (RSA|EC|OPENSSH) PRIVATE' "$dir" >/dev/null 2>&1; then
    die "canary hit inside evidence dir - scrub before storing"
fi
( cd "$dir" && find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 shasum -a 256 > SHA256SUMS )
[ -s "$dir/SHA256SUMS" ] || die "empty evidence tree"
echo "$dir"
