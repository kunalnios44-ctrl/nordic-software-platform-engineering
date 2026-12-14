#!/usr/bin/env sh
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT_DIR"

printf '%s\n' "Verifying Go module checksums..."
go mod verify

printf '%s\n' "Checking tracked files for private-key material..."
if git grep -n -I -E -- '-----BEGIN (RSA |EC |OPENSSH |DSA )?PRIVATE KEY-----' -- ':!go.sum'; then
  printf '%s\n' "Potential private-key material found in tracked files." >&2
  exit 1
fi

printf '%s\n' "Running go vet..."
go vet ./...

printf '%s\n' "Security checks passed."
