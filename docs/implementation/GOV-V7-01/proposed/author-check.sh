#!/bin/sh
# Author gate (draft, will install at scripts/author-check.sh).
# Usage: author-check.sh --base <sha> --head <sha> [--plan <path>] [--code]
set -eu

base=""
head="HEAD"
plan=""
code=0
while [ $# -gt 0 ]; do
  case "$1" in
    --base) base="${2:?}"; shift 2 ;;
    --head) head="${2:?}"; shift 2 ;;
    --plan) plan="${2:?}"; shift 2 ;;
    --code) code=1; shift ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done
[ -n "$base" ] || { echo "author-check: --base is required" >&2; exit 2; }
root=$(git rev-parse --show-toplevel)
cd "$root"
fail=0

# 1) applied migrations must not be modified (new files only).
mods=$(git diff --diff-filter=M --name-only "$base" "$head" -- 'migrations/*/*.sql' || true)
if [ -n "$mods" ]; then
  echo "[author-check] modified applied migrations:"; echo "$mods"; fail=1
fi

# 2) plan must carry the author gate + model + e2e sections.
if [ -n "$plan" ]; then
  [ -f "$plan" ] || { echo "[author-check] plan not found: $plan"; fail=1; }
  if [ -f "$plan" ]; then
    grep -Eq '^## (Author Check|作者门)' "$plan" || { echo "[author-check] plan missing Author Check"; fail=1; }
    grep -Eq '^## (Model|模型)' "$plan" || { echo "[author-check] plan missing Model table"; fail=1; }
    grep -Eq '^## (E2E|端到端)' "$plan" || { echo "[author-check] plan missing E2E command"; fail=1; }
  fi
else
  echo "[author-check] --plan not provided; author gate sections not checked" >&2
fi

# 3) changed specs must not carry author-prefilled AC status.
changed_specs=$(git diff --diff-filter=AM --name-only "$base" "$head" -- 'specs/*/spec.md' || true)
for f in $changed_specs; do
  [ -f "$f" ] || continue
  bad=$(awk -F'|' '/^\| AC-/ {gsub(/^ +| +$/,"",$5); if ($5 != "—" && $5 != "" && $5 != "status") print NR": "$0}' "$f" || true)
  if [ -n "$bad" ]; then
    echo "[author-check] AC status must be blank (—) in $f:"; echo "$bad"; fail=1
  fi
done

# 4) cited paths exist (backticked path:line, existing files only).
for f in $changed_specs; do
  [ -f "$f" ] || continue
  grep -oE '`[A-Za-z0-9_./-]+:[0-9]+(-[0-9]+)?`' "$f" 2>/dev/null | tr -d '`' | while IFS=: read -r path _; do
    [ -e "$path" ] || echo "[author-check] missing cited path: $path (from $f)"
  done
done

# 5) code stage: test refs and old direct-refund calls.
if [ "$code" = 1 ]; then
  for f in $changed_specs; do
    [ -f "$f" ] || continue
    grep -oE '`[A-Za-z0-9_./-]+_test\.go`' "$f" 2>/dev/null | tr -d '`' | while read -r p; do
      [ -e "$p" ] || echo "[author-check] missing test ref: $p (from $f)"
    done
  done
  if git diff --name-only "$base" "$head" -- 'internal/**/*.go' | grep -v '_test.go' | xargs grep -lE '\.RefundOrder\(|\.RefundBatch\(|\.Refund\(' 2>/dev/null | grep -q .; then
    echo "[author-check] direct Payment refund calls remain; provide flag/retirement evidence" >&2
  fi
fi

exit "$fail"
