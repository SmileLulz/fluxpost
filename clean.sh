#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"

printf 'Removing generated build artifacts...\n'

rm -rf -- \
    "$ROOT/build" \
    "$ROOT/dist" \
    "$ROOT/man" \
    "$ROOT/packaging/arch/src" \
    "$ROOT/packaging/arch/pkg"

rm -f -- \
    "$ROOT/fluxpost" \
    "$ROOT/fluxpost.exe"

shopt -s nullglob

arch_artifacts=(
    "$ROOT"/packaging/arch/*.pkg.tar*
    "$ROOT"/packaging/arch/*.sig
)

if ((${#arch_artifacts[@]})); then
    rm -f -- "${arch_artifacts[@]}"
fi

printf 'Clean complete. Source files were left untouched.\n'
