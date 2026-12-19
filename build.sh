#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
cd "$ROOT"

APP_NAME="fluxpost"
MAIN_PACKAGE="./cmd/fluxpost"

VERSION="$(tr -d '[:space:]' < VERSION)"
COMMIT="$(git rev-parse --short=12 HEAD 2>/dev/null || printf 'unknown')"
BUILD_DATE="$(date -u '+%Y-%m-%dT%H:%M:%SZ')"

if [[ -z "$VERSION" ]]; then
    printf 'Error: VERSION is empty.\n' >&2
    exit 1
fi

LD_FLAGS="-s -w -X main.version=$VERSION -X main.commit=$COMMIT -X main.buildDate=$BUILD_DATE"

usage() {
    cat <<'USAGE'
Fluxpost build system

Usage:
  ./build.sh <command> [arguments]

Commands:
  go       Build for the current OS/architecture
  test     Run formatting checks, go vet and go test
  cross    Build all supported targets into ./dist
  linux    Build Linux binaries only
  darwin   Build macOS binaries only
  windows  Build Windows binaries only
  termux   Build Android/arm64 binary
  arch     Build an Arch Linux package (requires makepkg)
  deb      Build a Debian/Ubuntu package
  rpm      Build a Fedora/RHEL package

Other scripts:
  ./clean.sh
  ./test.sh
  ./test-on-termux.sh

Environment:
  MAIN_PACKAGE   Go package to build (default: ./cmd/fluxpost)

Examples:
  ./build.sh go
  ./build.sh cross
  ./build.sh linux ./build/linux
USAGE
}

require_license() {
    if [[ ! -s LICENSE ]] || grep -q 'REPLACE THIS PLACEHOLDER' LICENSE; then
        printf 'Error: replace LICENSE with the full license text before packaging.\n' >&2
        exit 1
    fi
}

make_checksums() {
    local outdir="$1"

    [[ -d "$outdir" ]] || return 0

    (
        cd "$outdir"

        rm -f checksums.txt
        shopt -s nullglob

        local files=()

        for file in *; do
            [[ -f "$file" ]] && files+=("$file")
        done

        ((${#files[@]})) || exit 0

        if command -v sha256sum >/dev/null 2>&1; then
            sha256sum "${files[@]}" > checksums.txt
        elif command -v shasum >/dev/null 2>&1; then
            shasum -a 256 "${files[@]}" > checksums.txt
        else
            printf 'Warning: no SHA-256 utility available.\n' >&2
        fi
    )
}

build_current() {
    ./scripts/check-tools.sh go

    CGO_ENABLED="${CGO_ENABLED:-0}" go build \
        -trimpath \
        -buildvcs=false \
        -ldflags "$LD_FLAGS" \
        -o "$APP_NAME" \
        "$MAIN_PACKAGE"
}

build_targets() {
    local outdir="$1"
    shift

    mkdir -p "$outdir"

    for target in "$@"; do
        local os="${target%/*}"
        local arch="${target#*/}"
        local output="$outdir/$APP_NAME-$VERSION-$os-$arch"

        [[ "$os" == windows ]] && output+=".exe"

        printf 'Building %s/%s -> %s\n' "$os" "$arch" "$output"

        local env_args=(
            "CGO_ENABLED=0"
            "GOOS=$os"
            "GOARCH=$arch"
        )

        [[ "$arch" == arm ]] && env_args+=("GOARM=7")

        env "${env_args[@]}" go build \
            -trimpath \
            -buildvcs=false \
            -ldflags "$LD_FLAGS" \
            -o "$output" \
            "$MAIN_PACKAGE"
    done

    make_checksums "$outdir"
}

run_linux() {
    build_targets "${1:-dist}" \
        "linux/amd64" \
        "linux/arm64" \
        "linux/arm" \
        "linux/riscv64"
}

run_darwin() {
    build_targets "${1:-dist}" \
        "darwin/amd64" \
        "darwin/arm64"
}

run_windows() {
    build_targets "${1:-dist}" \
        "windows/amd64" \
        "windows/arm64"
}

run_termux() {
    build_targets "${1:-dist}" \
        "android/arm64"
}

run_arch() {
    if [[ "$(uname -s)" != Linux ]]; then
        printf 'Error: Arch packaging is Linux-only.\n' >&2
        exit 1
    fi

    ./scripts/check-tools.sh go makepkg
    require_license

    mkdir -p dist

    PKGDEST="$ROOT/dist" makepkg \
        --dir "$ROOT/packaging/arch" \
        --syncdeps \
        --cleanbuild \
        --clean \
        "$@"

    make_checksums dist
}

run_nfpm() {
    local packager="$1"

    if [[ "$(uname -s)" != Linux ]]; then
        printf 'Error: %s packaging is Linux-only.\n' "$packager" >&2
        exit 1
    fi

    ./scripts/check-tools.sh go
    require_license

    build_current

    local arch
    arch="$(go env GOARCH)"

    case "$arch" in
        arm)
            arch="armv7"
            ;;
    esac

    local host_goos
    local host_goarch

    host_goos="$(go env GOHOSTOS)"
    host_goarch="$(go env GOHOSTARCH)"

    printf 'Packaging %s/%s using native tool %s/%s\n' \
        linux "$arch" "$host_goos" "$host_goarch"

    mkdir -p dist

    env -u GOARM \
        GOOS="$host_goos" \
        GOARCH="$host_goarch" \
        ARCH="${NFPM_ARCH:-$arch}" \
        VERSION="$VERSION" \
        GOTOOLCHAIN=auto \
        go run github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.49.0 pkg \
        --packager "$packager" \
        --config packaging/nfpm.yaml \
        --target dist/

    make_checksums dist
}


if (($# == 0)); then
    usage >&2
    exit 2
fi

COMMAND="$1"
shift

case "$COMMAND" in
    -h|--help)
        usage
        ;;

    go)
        build_current
        ;;

    test)
        exec ./test.sh "$@"
        ;;

    cross)
        exec ./scripts/build-static-binaries.sh "${1:-dist}"
        ;;

    linux)
        run_linux "${1:-dist}"
        ;;

    darwin)
        run_darwin "${1:-dist}"
        ;;

    windows)
        run_windows "${1:-dist}"
        ;;

    termux)
        run_termux "${1:-dist}"
        ;;

    arch)
        run_arch "$@"
        ;;

    deb)
        run_nfpm deb
        ;;

    rpm)
        run_nfpm rpm
        ;;

    *)
        printf 'Error: unknown command: %s\n' "$COMMAND" >&2
        usage >&2
        exit 2
        ;;
esac
