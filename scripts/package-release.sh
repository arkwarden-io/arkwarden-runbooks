#!/usr/bin/env bash
# Copyright 2026 Gabriel Ignat
# SPDX-License-Identifier: AGPL-3.0-only

# Turns the binaries the release build produced into release archives and a
# checksums file. Runs on Linux (GNU tar, gzip and zip).
#
# <bindir> holds one folder per build, named bin-<os>-<arch>, each holding the
# `arkwarden-runbooks` binary (`arkwarden-runbooks.exe` on Windows). The archives
# are named arkwarden-runbooks_<version>_<os>_<arch>.tar.gz (.zip on Windows).
# The files are sorted and carry the commit's timestamp, so the same binaries
# always give the same archives.
#
# Usage: scripts/package-release.sh <version> <bindir> <outdir>
#   <version>  without the leading v, for example 1.2.3
set -euo pipefail

if [ $# -ne 3 ]; then
  echo "usage: $0 <version> <bindir> <outdir>" >&2
  exit 2
fi
version=$1
bindir=$(cd "$2" && pwd)
mkdir -p "$3"
outdir=$(cd "$3" && pwd)

cd "$(dirname "$0")/.."
epoch=${SOURCE_DATE_EPOCH:-$(git log -1 --format=%ct)}

for want in linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64 windows-arm64; do
  if [ ! -d "$bindir/bin-$want" ]; then
    echo "package-release: the $want build is missing" >&2
    exit 1
  fi
done

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT

count=0
for dir in "$bindir"/bin-*; do
  rest=$(basename "$dir")
  rest=${rest#bin-}
  goos=${rest%%-*}
  goarch=${rest#*-}
  base="arkwarden-runbooks_${version}_${goos}_${goarch}"

  bin=arkwarden-runbooks
  [ "$goos" = windows ] && bin=arkwarden-runbooks.exe
  if [ ! -f "$dir/$bin" ]; then
    echo "package-release: $(basename "$dir") has no $bin" >&2
    exit 1
  fi

  root="$stage/$base"
  mkdir -p "$root/LICENSES"
  install -m 0755 "$dir/$bin" "$root/$bin"
  install -m 0644 LICENSE README.md THIRD_PARTY_NOTICES "$root/"
  install -m 0644 LICENSES/AGPL-3.0-only.txt "$root/LICENSES/"
  find "$root" -exec touch -h -d "@$epoch" {} +

  if [ "$goos" = windows ]; then
    (cd "$root" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | zip -X -q "$outdir/$base.zip" -@)
  else
    tar -C "$root" --sort=name --owner=0 --group=0 --numeric-owner \
      --mtime="@$epoch" -cf - . | gzip -n -9 >"$outdir/$base.tar.gz"
  fi
  count=$((count + 1))
done

sums="arkwarden-runbooks_${version}_SHA256SUMS"
(cd "$outdir" && find . -maxdepth 1 -type f \( -name '*.tar.gz' -o -name '*.zip' \) -printf '%f\n' | LC_ALL=C sort | xargs sha256sum >"$sums")
echo "$count archives, checksums in $sums"
cat "$outdir/$sums"
