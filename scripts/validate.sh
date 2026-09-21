#!/usr/bin/env bash
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
mode=${1:-all}
companion_go_cache="${TMPDIR:-/tmp}/let-us-go-further-code-go-build"
mkdir -p "$companion_go_cache"

case "$mode" in
  test|race|vet|all) ;;
  *)
    echo "usage: $0 [test|race|vet|all]" >&2
    exit 2
    ;;
esac

module_count=0
while IFS= read -r module_file; do
  module_count=$((module_count + 1))
  module_dir=$(dirname "$module_file")
  echo "==> $mode $module_dir"
  (
    cd "$module_dir"
    case "$mode" in
      test) GOCACHE="$companion_go_cache" go test ./... ;;
      race) GOCACHE="$companion_go_cache" go test -race ./... ;;
      vet) GOCACHE="$companion_go_cache" go vet ./... ;;
      all)
        GOCACHE="$companion_go_cache" go test -race ./...
        GOCACHE="$companion_go_cache" go vet ./...
        ;;
    esac
  )
done < <(find "$repo_root" -name go.mod -type f | sort)

if [ "$module_count" -eq 0 ]; then
  echo "no Go modules found" >&2
  exit 1
fi

echo "Validated $module_count Go modules."
