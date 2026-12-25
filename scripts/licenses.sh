#!/usr/bin/env bash
# Collects the licenses of everything that ends up in the program. Run this
# after changing dependencies.
set -euo pipefail
cd "$(dirname "$0")/.."

add() {
  local dir=$2 file found=false
  printf '\n%s\n%s\n%s\n\n' "$(printf '=%.0s' {1..78})" "$1" "$(printf '=%.0s' {1..78})"
  for file in "$dir"/LICENSE* "$dir"/LICENCE* "$dir"/COPYING* "$dir"/NOTICE*; do
    if [[ -f $file ]]; then
      cat "$file"
      echo
      found=true
    fi
  done
  $found || {
    echo "No license found for $1" >&2
    return 1
  }
}

{
  echo "VerbrauchsTracker contains the following third-party software."
  add "Go standard library" "$(go env GOROOT)"
  go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}	{{.Dir}}{{end}}{{end}}' ./cmd/verbrauchstracker |
    sort -u | while IFS=$'\t' read -r name dir; do add "$name" "$dir"; done
  for name in svelte esm-env; do
    add "$name $(node -p "require('./web/node_modules/$name/package.json').version")" "web/node_modules/$name"
  done
} >THIRD_PARTY_LICENSES.txt
