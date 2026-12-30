#!/usr/bin/env bash
# Run the link-refusal check against the real doc.Resolve on Windows semantics.
set -euo pipefail
root="$(cd "$(dirname "$0")/../../.." && pwd)"
cd "$root"
export CGO_ENABLED=0

run_windows_test() {
  local bin="$1"
  if command -v wine >/dev/null 2>&1; then
    WINEDEBUG=-all wine "$bin" -test.run TestLinkRefusal -test.v -test.count=1
    return
  fi
  echo "internal/doc uses Windows file metadata, and this machine is not Windows." >&2
  echo "Install Wine, or run this script on Windows." >&2
  exit 2
}

case "$(go env GOOS)" in
  windows)
    go test -tags linkrefusal ./internal/doc -run TestLinkRefusal -count=1 -v
    ;;
  *)
    bin="$(mktemp /tmp/linkrefusal.XXXXXX.exe)"
    trap 'rm -f "$bin"' EXIT
    GOOS=windows GOARCH=amd64 go test -c -tags linkrefusal -o "$bin" ./internal/doc
    run_windows_test "$bin"
    ;;
esac
