#!/usr/bin/env bash
# Copyright 2026 Gabriel Ignat
# SPDX-License-Identifier: AGPL-3.0-only

# Writes THIRD_PARTY_NOTICES: the licence text of every Go module the
# arkwarden-runbooks binary links, read from the module cache, plus the note
# the MPL-2.0 asks for. The release archives ship the file.
#
# It fails when a linked module has no licence file, when that file does not
# look like the licence the table below says it is, or when a linked module is
# not in the table (so a new dependency gets its licence looked at). The
# modules come from `go list -deps` for the three release operating systems.
#
# Usage: scripts/third-party-notices.sh          write THIRD_PARTY_NOTICES
#        scripts/third-party-notices.sh --check  fail if the file is out of date
set -euo pipefail

cd "$(dirname "$0")/.."
out=THIRD_PARTY_NOTICES
check=0
[ "${1:-}" = --check ] && check=1

# module path -> SPDX identifier, checked against the module's LICENSE file
declare -A spdx=(
  [github.com/agext/levenshtein]=Apache-2.0
  [github.com/apparentlymart/go-textseg/v15]=MIT
  [github.com/apparentlymart/go-textseg/v17]=MIT
  [github.com/hashicorp/hcl/v2]=MPL-2.0
  [github.com/mitchellh/go-wordwrap]=MIT
  [github.com/santhosh-tekuri/jsonschema/v6]=Apache-2.0
  [github.com/yuin/goldmark]=MIT
  [github.com/zclconf/go-cty]=MIT
  [go.yaml.in/yaml/v3]='MIT AND Apache-2.0'
  [golang.org/x/text]=BSD-3-Clause
)

# phrases a licence of that kind always contains (one grep -F pattern per line)
signature() {
  case $1 in
    Apache-2.0) printf '%s\n' 'Apache License' 'Version 2.0, January 2004' ;;
    MIT) printf '%s\n' 'Permission is hereby granted, free of charge' 'THE SOFTWARE IS PROVIDED "AS IS"' ;;
    MPL-2.0) printf '%s\n' 'Mozilla Public License, version 2.0' ;;
    'MIT AND Apache-2.0') printf '%s\n' 'Permission is hereby granted, free of charge' 'Licensed under the Apache License, Version 2.0' ;;
    BSD-3-Clause) printf '%s\n' 'Redistribution and use in source and binary forms' 'Neither the name of' ;;
  esac
}

mods=$(for goos in linux darwin windows; do
  CGO_ENABLED=0 GOOS=$goos go list -deps \
    -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' \
    ./cmd/arkwarden-runbooks
done | LC_ALL=C sort -u)

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

# The version of hcl the binary links, for the MPL-2.0 source-availability
# note: taken from the same module list as the sections below, never typed.
hcl_version=$(awk '$1 == "github.com/hashicorp/hcl/v2" { print $2; exit }' <<<"$mods")
if [ -z "$hcl_version" ]; then
  echo "third-party-notices: github.com/hashicorp/hcl/v2 is not linked; update the MPL-2.0 note in this script" >&2
  exit 1
fi

{
  cat <<'HEAD'
Third-party notices for arkwarden-runbooks

arkwarden-runbooks is licensed under AGPL-3.0-only (see LICENSE). The binary
statically links the Go modules below. Each one's licence text, and any
NOTICE or PATENTS file it ships, follows, as found in the module at that version.

Source availability (MPL-2.0): github.com/hashicorp/hcl/v2 is covered by the
Mozilla Public License 2.0. It is linked unmodified, and its complete source
HEAD
  printf 'for the version below is available from https://github.com/hashicorp/hcl/tree/%s\n' "$hcl_version"
  printf 'and from the Go module proxy as github.com/hashicorp/hcl/v2 %s. The MPL\n' "$hcl_version"
  printf 'applies to those files only; it does not change the licence of this program.\n'
} >"$tmp"

failed=0
while read -r path version dir; do
  [ -n "$path" ] || continue
  id=${spdx[$path]:-}
  if [ -z "$id" ]; then
    echo "third-party-notices: $path $version is linked but has no entry in the licence table; check its licence and add it" >&2
    failed=1
    continue
  fi
  mapfile -t files < <(find "$dir" -maxdepth 1 -type f \( -iname 'LICENSE*' -o -iname 'COPYING*' -o -iname 'NOTICE*' -o -iname 'PATENTS*' \) -printf '%f\n' | LC_ALL=C sort)
  lic=
  for f in "${files[@]}"; do
    case ${f^^} in LICENSE*|COPYING*) lic=$f; break ;; esac
  done
  if [ -z "$lic" ]; then
    echo "third-party-notices: $path $version has no licence file in $dir" >&2
    failed=1
    continue
  fi
  while read -r phrase; do
    if ! grep -qF -- "$phrase" "$dir/$lic"; then
      echo "third-party-notices: $path $version $lic does not look like $id (missing \"$phrase\")" >&2
      failed=1
    fi
  done < <(signature "$id")
  {
    printf '\n================================================================================\n'
    printf '%s %s\nLicence: %s\n' "$path" "$version" "$id"
    for f in "${files[@]}"; do
      printf '\n--- %s ---\n\n' "$f"
      cat "$dir/$f"
      [ -z "$(tail -c1 "$dir/$f")" ] || printf '\n'
    done
  } >>"$tmp"
done <<<"$mods"

[ "$failed" -eq 0 ] || exit 1

if [ "$check" -eq 1 ]; then
  if ! diff -q "$tmp" "$out" >/dev/null 2>&1; then
    echo "third-party-notices: $out is out of date; run scripts/third-party-notices.sh and commit it" >&2
    exit 1
  fi
  echo "$out is up to date"
else
  cp "$tmp" "$out"
  echo "wrote $out"
fi
