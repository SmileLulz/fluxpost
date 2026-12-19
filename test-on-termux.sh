#!/usr/bin/env bash
set -Eeuo pipefail

if ! command -v pkg >/dev/null 2>&1; then
    printf 'This helper is intended for Termux.\n' >&2
    exit 1
fi

./scripts/check-tools.sh go git checksum

exec "$(dirname -- "${BASH_SOURCE[0]}")/test.sh" "$@"
