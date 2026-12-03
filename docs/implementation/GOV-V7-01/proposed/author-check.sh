#!/bin/sh
# Structural author gate (draft). Fails on: modified applied migrations,
# missing model table, missing check-ref paths, author-prefilled AC status.
set -eu
base="${BASE_SHA:-origin/main}"
fail=0
root="$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)"
cd "$root"

# 1) applied migrations must not be modified (new files only).
mods=$(git diff --name-only "$base"...HEAD -- 'migrations/*/*.sql' | while read -r f; do
  [ -n "$f" ] && git cat-file -e "$base:$f" 2>/dev/null && echo "$f"
done)
if [ -n "$mods" ]; then
  echo "[author-check] modified applied migrations:"; echo "$mods"; fail=1
fi

# 2) R3 plan must carry the author gate section.
if ! grep -Rqs 'Author Check\|作者门' docs/implementation/*/plan.md; then
  echo "[author-check] no author gate/model table marker in plan"; fail=1
fi

# 3) cited test paths must exist (test paths only).
grep -RhoE '`[A-Za-z0-9_./-]+_test\.go`' specs docs/implementation 2>/dev/null | tr -d '`' | sort -u | while read -r p; do
  [ -e "$p" ] || { echo "[author-check] missing test path: $p"; exit 1; }
done || fail=1

# 4) AC status must be blank for the reviewer in new specs.
if grep -RqsE '^\| AC-[^|]+\|.*\| (未验证|有引用|已验证) \|' specs/*/spec.md; then
  echo "[author-check] AC status appears author-prefilled; reviewer must fill"; fail=1
fi

exit "$fail"
