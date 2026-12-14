#!/usr/bin/env sh
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT_DIR"

printf '%s\n' "Checking Go formatting..."
unformatted=$(gofmt -l $(find . -type f -name '*.go' -not -path './.git/*' | sort))
if [ -n "$unformatted" ]; then
  printf '%s\n' "$unformatted"
  exit 1
fi

printf '%s\n' "Running go vet..."
go vet ./...
