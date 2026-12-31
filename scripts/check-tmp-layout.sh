#!/usr/bin/env bash
# Fail when .tmp contains anything outside the agreed top-level allowlist.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$root/.tmp"

if [ ! -d "$tmp" ]; then
  echo "tmp-check: .tmp not present"
  exit 0
fi

allowed="bin gocache gotmp gopath modcache golangci-cache dockerconfig review"
failed=0

while IFS= read -r -d '' path; do
  name="${path##*/}"
  case " $allowed " in
    *" $name "*) ;;
    *)
      echo "tmp-check: unexpected .tmp entry: $name" >&2
      failed=1
      ;;
  esac
done < <(find "$tmp" -mindepth 1 -maxdepth 1 -print0)

if [ "$failed" -ne 0 ]; then
  echo "tmp-check: allowed top-level entries: $allowed" >&2
  echo "tmp-check: see docs/development.md §1 and AGENTS.md §6" >&2
  exit 1
fi

echo "tmp-check: OK"
