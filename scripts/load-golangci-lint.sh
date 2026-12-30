#!/usr/bin/env bash
# Loads the release binary of golangci-lint that `make check` runs.
#
#   scripts/load-golangci-lint.sh <version> <program>
#
# It loads the archive of that version for this system from the
# releases of the project, holds it to the SHA-256 that
# scripts/golangci-lint.sha256 states for it, and puts the program at
# <program>, which the Makefile names. It needs the network, so it is no part of
# the check: run it once, with `make lint-tool`, and again when the
# version changes. A new version needs its lines in the checksum file,
# from golangci-lint-<version>-checksums.txt of the release.
set -euo pipefail
export LC_ALL=C

die() {
  printf 'load-golangci-lint: %s\n' "$*" >&2
  exit 1
}

[ $# -eq 2 ] || die 'usage: load-golangci-lint.sh <version> <program>'
version=$1
program=$2
cd "$(dirname "$0")/.."
sums=scripts/golangci-lint.sha256

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case $(uname -m) in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) die "no archive is named for the machine $(uname -m)" ;;
esac
name=golangci-lint-$version-$os-$arch
line=$(grep -F "  $name.tar.gz" "$sums") || die "$sums holds no checksum of $name.tar.gz"

mkdir -p "$(dirname "$program")"
work=$(mktemp -d .cache/load.XXXXXX)
trap 'rm -rf "$work"' EXIT
curl --fail --silent --show-error --location --proto '=https' \
  --output "$work/$name.tar.gz" \
  "https://github.com/golangci/golangci-lint/releases/download/v$version/$name.tar.gz"
if command -v sha256sum > /dev/null; then
  (cd "$work" && printf '%s\n' "$line" | sha256sum --check --quiet -) || die 'the archive has another checksum'
else
  (cd "$work" && printf '%s\n' "$line" | shasum -a 256 --check --quiet -) || die 'the archive has another checksum'
fi
tar -xzf "$work/$name.tar.gz" -C "$work" "$name/golangci-lint"
mv "$work/$name/golangci-lint" "$program"
printf 'golangci-lint %s is at %s\n' "$version" "$program"
